// Package model holds the plain types and seams shared by every package.
package model

// BuildInfo is the version and commit stamped into the binary at link time.
// main builds it from its link-time variables and passes it down.
type BuildInfo struct {
	Version string
	Commit  string
}

// Short returns the version alone, as printed by --version.
func (b BuildInfo) Short() string {
	return b.Version
}

// Long returns the version and the commit on two lines, as printed by the
// version subcommand. There is no trailing newline.
func (b BuildInfo) Long() string {
	return "version " + b.Version + "\ncommit " + b.Commit
}
