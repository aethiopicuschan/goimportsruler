package lang

import (
	"path/filepath"
	"strings"
)

// NormalizePathArg converts a Go-style package pattern such as "./..." or "pkg/..."
// into a filesystem path. Directories are always walked recursively, so the
// trailing "/..." is simply removed. Other paths are returned unchanged.
func NormalizePathArg(arg string) string {
	p := filepath.ToSlash(arg)
	if p == "..." {
		return "."
	}
	if after, ok := strings.CutSuffix(p, "/..."); ok {
		if after == "" {
			return "/"
		}
		return filepath.FromSlash(after)
	}
	return arg
}
