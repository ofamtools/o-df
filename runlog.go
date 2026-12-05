package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"ofam.dev/oden"
)

// The run log. Every o-df verb, from the command line or the page, is
// written as one run record to the run log of the program the culprits
// file's run_log names (default ["mtm"]: mtm's run noun and its Runs page),
// with its command, exit status and output, and related (subject) to the
// culprits it named, so their own verbs (show, clean, trim) apply from the
// run. A run mtm started already has a record (MTM_RUN_ID): o-df adds only
// its subjects and path to it. run_log [] turns the log off.

// EnvRunID names the run record of a command mtm started.
const EnvRunID = "MTM_RUN_ID"

// RunLogMaxOutput is the output a run keeps: past it only the tail, as
// mtm's own runs keep.
const RunLogMaxOutput = 64 << 10

// RunLogTimeout bounds the writes of one run to the log.
var RunLogTimeout = 10 * time.Second

// RunEntry is one run of an o-df verb.
type RunEntry struct {
	// Args is the command line, "o-df" first.
	Args []string
	// Cwd is the directory it ran in.
	Cwd string
	// Path is the file or folder the run is about (top's root, relocate's
	// destination).
	Path string
	// Subjects are the culprits the run named.
	Subjects []string
	Output   string
	// Truncated says Output is only the tail.
	Truncated bool
	Err       error
	Started   time.Time
	Finished  time.Time
}

// fields are the run record's fields (mtm's run noun).
func (e RunEntry) fields() map[string]any {
	output := e.Output
	if e.Err != nil {
		output += e.Err.Error() + "\n"
	}
	truncated := e.Truncated
	if len(output) > RunLogMaxOutput {
		output, truncated = output[len(output)-RunLogMaxOutput:], true
	}
	status, code := "done", codeOf(e.Err)
	if code != 0 {
		status = "failed"
	}
	args, stripped := rerunArgs(e.Args)
	if stripped {
		output = "ran: " + shellJoin(e.Args) + "\n" + output
	}
	command := shellJoin(args)
	f := map[string]any{
		"title":      command,
		"command":    command,
		"args":       args,
		"runStatus":  status,
		"exitCode":   code,
		"output":     output,
		"startedAt":  e.Started.UTC().Format(time.RFC3339Nano),
		"finishedAt": e.Finished.UTC().Format(time.RFC3339Nano),
		"durationMs": e.Finished.Sub(e.Started).Milliseconds(),
	}
	if truncated {
		f["outputTruncated"] = true
	}
	if e.Cwd != "" {
		f["cwd"] = e.Cwd
	}
	if e.Path != "" {
		f["path"] = e.Path
	}
	return f
}

// confirmBypass are the flags that skip o-df's own confirm (--yes, -y) or
// turn trim's dry run into the change (--apply).
var confirmBypass = []string{"y", "yes", "apply"}

// rerunArgs is argv without its confirm-bypass flags: the argv a run keeps,
// so running it again (mtm's r) asks first, or, with no terminal to ask
// on, cancels and changes nothing. stripped says a flag was dropped; the
// run's output then starts with the argv that ran.
func rerunArgs(argv []string) (out []string, stripped bool) {
	for i, a := range argv {
		if a == "--" {
			return append(out, argv[i:]...), stripped
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
			if slices.Contains(confirmBypass, name) {
				stripped = true
				continue
			}
		}
		out = append(out, a)
	}
	return out, stripped
}

// logRun writes e to the run log. With no sink (run_log [] or no Env.Log)
// it writes nothing. A sink that is not installed is not an error.
func (a *App) logRun(ctx context.Context, e RunEntry) error {
	sink := a.Cfg.RunLog
	if a.Env.Log == nil || len(sink) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, RunLogTimeout)
	defer cancel()
	call := func(args ...string) ([]byte, error) {
		out, err := a.Env.Log(ctx, append(slices.Clone(sink), args...))
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errNoSink
		}
		return out, err
	}
	id := a.Env.RunID
	switch {
	case id == "":
		payload, _ := json.Marshal(map[string]any{"kind": "run", "fields": e.fields()})
		out, err := call("mcp", "call", "data.create", string(payload))
		if err != nil {
			return quiet(err)
		}
		if id = recordID(out); id == "" {
			return fmt.Errorf("run log: no run id in %q", firstLine(string(out)))
		}
	case e.Path != "":
		payload, _ := json.Marshal(map[string]any{"kind": "run", "id": id, "fields": map[string]any{"path": e.Path}})
		if _, err := call("mcp", "call", "data.update", string(payload)); err != nil {
			return quiet(err)
		}
	}
	if len(e.Subjects) == 0 {
		return nil
	}
	args := []string{"run", "relate", id, "subject"}
	for _, name := range e.Subjects {
		args = append(args, CulpritKind+":"+name)
	}
	_, err := call(args...)
	return quiet(err)
}

var errNoSink = errors.New("run log: the sink is not installed")

func quiet(err error) error {
	if errors.Is(err, errNoSink) {
		return nil
	}
	return err
}

var idField = regexp.MustCompile(`"id":\s*"([^"]+)"`)

// recordID is the id of the record a create printed.
func recordID(out []byte) string {
	var rec struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(out, &rec) == nil && rec.ID != "" {
		return rec.ID
	}
	if m := idField.FindSubmatch(out); m != nil {
		return string(m[1])
	}
	return ""
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
	return s
}

// codeOf is the exit status err gives the process (main's exitCode, unprinted).
func codeOf(err error) int {
	if err == nil {
		return 0
	}
	var oee *oden.ExitError
	if errors.As(err, &oee) {
		return oee.Code
	}
	var ee *exitError
	if errors.As(err, &ee) {
		return ee.Code
	}
	return 1
}

// shellJoin quotes argv for a shell.
func shellJoin(argv []string) string {
	out := make([]string, len(argv))
	for i, a := range argv {
		if a != "" && strings.IndexFunc(a, func(r rune) bool {
			return !(r == '-' || r == '_' || r == '.' || r == '/' || r == ':' || r == '=' || r == ',' || r == '+' || r == '@' || r == '~' ||
				('a' <= r && r <= 'z') || ('A' <= r && r <= 'Z') || ('0' <= r && r <= '9'))
		}) < 0 {
			out[i] = a
			continue
		}
		out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}
	return strings.Join(out, " ")
}

// tailBuffer keeps the last max bytes written to it.
type tailBuffer struct {
	mu        sync.Mutex
	max       int
	buf       []byte
	truncated bool
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if over := len(t.buf) - t.max; over > 0 {
		t.buf, t.truncated = t.buf[over:], true
	}
	return len(p), nil
}

func (t *tailBuffer) text() (string, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf), t.truncated
}

// logPage writes one verb run from the page to the run log as the command
// line that does the same, with what it printed there. A change the page
// confirmed is logged without --yes, so running it again asks again.
func (u *UI) logPage(ctx context.Context, started time.Time, args, subjects []string, path, output string, err error) {
	cwd, _ := os.Getwd()
	_ = u.App.logRun(ctx, RunEntry{Args: append([]string{"o-df"}, args...), Cwd: cwd, Path: path, Subjects: subjects,
		Output: output, Err: err, Started: started, Finished: u.App.Now()})
}

// jsonText is v as the command line prints it.
func jsonText(v any) string {
	var b strings.Builder
	_ = writeJSON(&b, v)
	return b.String()
}
