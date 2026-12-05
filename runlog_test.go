package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// fakeLog records the run-log commands and answers data.create with a run.
type fakeLog struct{ calls [][]string }

func (f *fakeLog) run(_ context.Context, argv []string) ([]byte, error) {
	f.calls = append(f.calls, slices.Clone(argv))
	if slices.Contains(argv, "data.create") {
		return []byte(`{"kind": "run", "id": "r1"}`), nil
	}
	return []byte("{}"), nil
}

// TestRunLog: a verb from the command line is one run in the log, with its
// argv, status and output, related to the culprit it named; under mtm
// (MTM_RUN_ID) it adds to mtm's run; run_log [] logs nothing.
func TestRunLog(t *testing.T) {
	env := fixture(t)
	log := &fakeLog{}
	env.Log = log.run
	if _, err := run(t, env, "clean", "npm-cache", "--yes"); err != nil {
		t.Fatal(err)
	}
	if len(log.calls) != 2 {
		t.Fatalf("calls = %q", log.calls)
	}
	create := log.calls[0]
	if !slices.Equal(create[:4], []string{"mtm", "mcp", "call", "data.create"}) {
		t.Fatalf("create = %q", create)
	}
	var payload struct {
		Kind   string         `json:"kind"`
		Fields map[string]any `json:"fields"`
	}
	if err := json.Unmarshal([]byte(create[4]), &payload); err != nil {
		t.Fatal(err)
	}
	f := payload.Fields
	// The run keeps the argv without --yes, so mtm's rerun asks first; the
	// output says what actually ran.
	if payload.Kind != "run" || f["command"] != "o-df clean npm-cache" || f["runStatus"] != "done" || f["exitCode"] != 0.0 ||
		!strings.HasPrefix(f["output"].(string), "ran: o-df clean npm-cache --yes\n") ||
		!strings.Contains(f["output"].(string), `"name": "npm-cache"`) || f["startedAt"] == nil || f["cwd"] == nil {
		t.Fatalf("run fields = %v", f)
	}
	if args, _ := f["args"].([]any); len(args) != 3 || slices.Contains(args, any("--yes")) {
		t.Fatalf("run args = %v", f["args"])
	}
	for _, tc := range []struct{ in, want []string }{
		{[]string{"o-df", "trim", "x", "--apply", "-y"}, []string{"o-df", "trim", "x"}},
		{[]string{"o-df", "culprit", "clear-all", "--yes=true"}, []string{"o-df", "culprit", "clear-all"}},
		{[]string{"o-df", "show", "--", "--yes"}, []string{"o-df", "show", "--", "--yes"}},
	} {
		if got, _ := rerunArgs(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("rerunArgs(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// That argv run with no terminal (as mtm's runner starts it) cancels.
	var none bytes.Buffer
	if err := Main([]string{"clean", "downloads"}, env, strings.NewReader(""), &none, &none); err == nil || !strings.Contains(none.String()+err.Error(), "cancelled") {
		t.Fatalf("clean with no answer: err=%v out=%s", err, none.String())
	}
	if want := []string{"mtm", "run", "relate", "r1", "subject", "df.culprit:npm-cache"}; !slices.Equal(log.calls[1], want) {
		t.Fatalf("relate = %q, want %q", log.calls[1], want)
	}

	// A failed verb is a failed run with its error in the output.
	log.calls = nil
	if _, err := run(t, env, "show", "no-such-culprit"); err == nil {
		t.Fatal("show of an unknown culprit succeeded")
	}
	_ = json.Unmarshal([]byte(log.calls[0][4]), &payload)
	if payload.Fields["runStatus"] != "failed" || payload.Fields["exitCode"] == 0.0 || !strings.Contains(payload.Fields["output"].(string), "no-such-culprit") {
		t.Fatalf("failed run fields = %v", payload.Fields)
	}

	// Started by mtm: no second run, only what it named.
	log.calls = nil
	env.RunID = "m7"
	if _, err := run(t, env, "size", "pnpm"); err != nil {
		t.Fatal(err)
	}
	if want := [][]string{{"mtm", "run", "relate", "m7", "subject", "df.culprit:pnpm-store"}}; len(log.calls) != 1 || !slices.Equal(log.calls[0], want[0]) {
		t.Fatalf("under mtm calls = %q", log.calls)
	}

	// run_log [] turns the log off.
	log.calls = nil
	env.RunID = ""
	if err := os.MkdirAll(strings.TrimSuffix(env.UserFile, "/culprits.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(env.UserFile, []byte(`{"run_log": [], "culprits": []}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, env, "size", "pnpm"); err != nil {
		t.Fatal(err)
	}
	if len(log.calls) != 0 {
		t.Fatalf("run_log [] still logged: %q", log.calls)
	}
}
