// Package meta holds the project's identity. The tool's name lives here and
// nowhere else in the Go code, so renaming the project is a one-line change
// (plus the module path in go.mod and the cmd/ directory name).
package meta

// Name is the command name shown to users and used for the state directory.
const Name = "catchcheck"

// StateDir is the directory, relative to the project root, where reports and
// the baseline for the re-check loop are written.
const StateDir = "." + Name

// Version is overwritten at build time with -ldflags "-X ...meta.Version=v1.2.3".
var Version = "dev"
