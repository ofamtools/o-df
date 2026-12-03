package main

import "runtime/debug"

// Version is the o-df application version. The release build sets it with
// -ldflags "-X main.Version=<version>"; when unset it is derived from the
// build info.
var Version = ""

func init() {
	if Version == "" {
		Version = devVersion()
	}
}

// devVersion names a development build: the module version, else the VCS
// revision (with -dirty when modified), else "dev".
func devVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	rev, dirty := "", false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return "dev"
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		rev += "-dirty"
	}
	return rev
}
