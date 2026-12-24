package cargomutants_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/visparashar/catchcheck/internal/diffscope"
	"github.com/visparashar/catchcheck/internal/engine"
	"github.com/visparashar/catchcheck/internal/engine/enginetest"
	"github.com/visparashar/catchcheck/internal/engines/cargomutants"
	"github.com/visparashar/catchcheck/internal/mutant"
)

func TestOwns(t *testing.T) {
	e := cargomutants.Engine{}
	for path, want := range map[string]bool{
		"src/lib.rs": true, "crates/core/src/x.rs": true,
		"tests/it.rs": false, "benches/b.rs": false, "examples/e.rs": false, "build.rs": false, "src/lib.go": false,
	} {
		if got := e.Owns(path); got != want {
			t.Errorf("Owns(%q) = %v", path, got)
		}
	}
	if e.Name() != "cargo-mutants" || e.Language() != "Rust" || e.Tool() != "cargo-mutants" {
		t.Error("identity is wrong")
	}
}

func TestImportRecordedOutcomes(t *testing.T) {
	for _, path := range []string{"testdata/mutants.out", "testdata/mutants.out/outcomes.json"} {
		ms, err := cargomutants.Engine{}.Import("", path)
		if err != nil {
			t.Fatal(err)
		}
		if len(ms) != 8 {
			t.Fatalf("%s: got %d mutants, want 8", path, len(ms))
		}
		var missed, caught int
		for _, m := range ms {
			switch m.Status {
			case mutant.Survived:
				missed++
			case mutant.Killed:
				caught++
			}
			if m.File != "src/lib.rs" || m.Function != "total" || m.Engine != "cargo-mutants" {
				t.Errorf("mutant = %+v", m)
			}
		}
		if missed != 6 || caught != 2 {
			t.Errorf("missed %d, caught %d; want 6 and 2", missed, caught)
		}
	}
}

func TestParseDetails(t *testing.T) {
	ms, err := cargomutants.Engine{}.Import("", "testdata/mutants.out")
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, m := range ms {
		if m.Description == "replace >= with < in total" {
			found = true
			if m.Line != 4 || m.Kind != mutant.KindCondition || m.Mutated != "if quantity < 10 {" {
				t.Errorf("mutant = %+v", m)
			}
		}
	}
	if !found {
		t.Error("the >= mutant is missing")
	}
}

func TestParseStatusesAndPackageDir(t *testing.T) {
	data := `{"outcomes":[{"scenario":"Baseline","summary":"Success"},` +
		`{"scenario":{"Mutant":{"name":"src/a.rs:1:1: replace f -> bool with true","file":"src/a.rs","span":{"start":{"line":1,"column":1}},"genre":"FnValue"}},"summary":"Timeout"},` +
		`{"scenario":{"Mutant":{"name":"x","file":"src/a.rs","span":{"start":{"line":2,"column":1}},"genre":"FnValue"}},"summary":"Unviable"},` +
		`{"scenario":{"Mutant":{"name":"x","file":"src/a.rs","span":{"start":{"line":3,"column":1}},"genre":"FnValue"}},"summary":"Failure"}]}`
	ms, err := cargomutants.Parse([]byte(data), "crates/core", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []mutant.Status{mutant.Timeout, mutant.NotViable, mutant.Error}
	if len(ms) != len(want) {
		t.Fatalf("got %d mutants", len(ms))
	}
	for i, m := range ms {
		if m.Status != want[i] || m.File != "crates/core/src/a.rs" {
			t.Errorf("mutant %d = %+v", i, m)
		}
	}
	if ms[0].Description != "replace f -> bool with true" {
		t.Errorf("description %q", ms[0].Description)
	}
	if _, err := cargomutants.Parse([]byte("{"), ".", nil); err == nil {
		t.Error("no error for invalid JSON")
	}
}

func TestLoadWithoutOutput(t *testing.T) {
	ms, err := cargomutants.Load(t.TempDir(), ".")
	if err != nil || ms != nil {
		t.Errorf("Load of an empty dir = %v, %v", ms, err)
	}
}

type git struct{ patch string }

func (g git) Run(_ context.Context, _ string, args ...string) (string, error) {
	if args[0] == "diff" {
		return g.patch, nil
	}
	return "", nil
}

func setup(t *testing.T, exec *enginetest.Exec) engine.Request {
	root := t.TempDir()
	enginetest.WriteFile(t, filepath.Join(root, "Cargo.toml"), []byte("[workspace]\n"))
	enginetest.WriteFile(t, filepath.Join(root, "crates/core/Cargo.toml"), []byte("[package]\n"))
	return engine.Request{
		Root:    root,
		Scope:   &diffscope.Scope{Root: root, MergeBase: "abc"},
		Files:   []string{"crates/core/src/lib.rs"},
		WorkDir: t.TempDir(),
		Exec:    exec,
		Git:     git{patch: "diff --git a/crates/core/src/lib.rs b/crates/core/src/lib.rs\n--- a/crates/core/src/lib.rs\n+++ b/crates/core/src/lib.rs\n@@ -1 +1 @@\n-a\n+b\n"},
	}
}

func TestRunWritesPatchAndReadsOutcomes(t *testing.T) {
	outcomes := enginetest.ReadFile(t, "testdata/mutants.out/outcomes.json")
	exec := &enginetest.Exec{Paths: map[string]string{"cargo": "/bin/cargo", "cargo-mutants": "/bin/cargo-mutants"}}
	exec.Handler = func(c engine.Command) (engine.Outcome, error) {
		enginetest.WriteFile(t, filepath.Join(enginetest.Arg(c.Args, "--output"), "mutants.out", "outcomes.json"), outcomes)
		return engine.Outcome{ExitCode: 2}, nil
	}
	req := setup(t, exec)
	req.Args = []string{"--jobs", "2"}
	ms, err := cargomutants.Engine{}.Run(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got := exec.Last(t).Args; strings.Join(got[len(got)-2:], " ") != "--jobs 2" {
		t.Errorf("extra arguments not passed: %v", got)
	}
	if len(ms) != 8 {
		t.Fatalf("got %d mutants", len(ms))
	}
	c := exec.Last(t)
	if c.Dir != req.Root || c.Args[0] != "mutants" {
		t.Errorf("command = %+v", c)
	}
	patch := string(enginetest.ReadFile(t, enginetest.Arg(c.Args, "--in-diff")))
	if !strings.Contains(patch, "+++ b/crates/core/src/lib.rs") {
		t.Errorf("patch paths should stay relative to the workspace root:\n%s", patch)
	}
}

func TestRunRebasesPatchForNestedPackage(t *testing.T) {
	exec := &enginetest.Exec{Paths: map[string]string{"cargo": "c", "cargo-mutants": "m"}}
	req := setup(t, exec)
	if err := os.Remove(filepath.Join(req.Root, "Cargo.toml")); err != nil {
		t.Fatal(err)
	}
	if _, err := (cargomutants.Engine{}).Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	c := exec.Last(t)
	if c.Dir != filepath.Join(req.Root, "crates/core") {
		t.Errorf("ran in %s", c.Dir)
	}
	patch := string(enginetest.ReadFile(t, enginetest.Arg(c.Args, "--in-diff")))
	if !strings.Contains(patch, "+++ b/src/lib.rs") || !strings.Contains(patch, "diff --git a/src/lib.rs b/src/lib.rs") {
		t.Errorf("patch not rebased:\n%s", patch)
	}
}

func TestRunFailures(t *testing.T) {
	cases := map[string]struct {
		paths map[string]string
		exit  int
		want  string
	}{
		"no cargo":         {map[string]string{}, 0, "cargo was not found"},
		"no cargo-mutants": {map[string]string{"cargo": "c"}, 0, "not installed"},
		"red baseline":     {map[string]string{"cargo": "c", "cargo-mutants": "m"}, 4, "tests fail"},
		"usage error":      {map[string]string{"cargo": "c", "cargo-mutants": "m"}, 1, "code 1"},
	}
	for name, tc := range cases {
		exec := &enginetest.Exec{Paths: tc.paths, Handler: func(engine.Command) (engine.Outcome, error) {
			return engine.Outcome{ExitCode: tc.exit}, nil
		}}
		_, err := cargomutants.Engine{}.Run(context.Background(), setup(t, exec))
		var f *engine.Failure
		if !errors.As(err, &f) || !strings.Contains(f.Error(), tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	req := setup(t, &enginetest.Exec{Paths: map[string]string{"cargo": "c", "cargo-mutants": "m"}})
	req.Root = t.TempDir()
	var f *engine.Failure
	if _, err := (cargomutants.Engine{}).Run(context.Background(), req); !errors.As(err, &f) {
		t.Errorf("no Cargo.toml: %v", err)
	}
}

func TestParseNameWithoutPositionAndMissingDiffReader(t *testing.T) {
	data := `{"outcomes":[{"scenario":{"Mutant":{"name":"odd name","file":"src/a.rs","span":{"start":{"line":1,"column":1}},"genre":"FnValue"}},"summary":"MissedMutant","diff_path":"diff/a.diff"}]}`
	ms, err := cargomutants.Parse([]byte(data), ".", nil)
	if err != nil || len(ms) != 1 {
		t.Fatalf("Parse = %v, %v", ms, err)
	}
	if ms[0].Description != "odd name" || ms[0].Mutated != "" {
		t.Errorf("mutant = %+v", ms[0])
	}
}

func TestMutatedLineSkipsFileHeader(t *testing.T) {
	dir := t.TempDir()
	enginetest.WriteFile(t, filepath.Join(dir, "outcomes.json"), []byte(`{"outcomes":[{"scenario":{"Mutant":{"name":"src/a.rs:1:1: x","file":"src/a.rs","span":{"start":{"line":1,"column":1}},"genre":"FnValue"}},"summary":"MissedMutant","diff_path":"d.diff"},`+
		`{"scenario":{"Mutant":{"name":"src/a.rs:2:1: y","file":"src/a.rs","span":{"start":{"line":2,"column":1}},"genre":"FnValue"}},"summary":"MissedMutant","diff_path":"missing.diff"}]}`))
	enginetest.WriteFile(t, filepath.Join(dir, "d.diff"), []byte("--- a/src/a.rs\n+++ b/src/a.rs\n@@ -1 +1 @@\n-x\n+  y   /* ~ changed by cargo-mutants ~ */  z\n"))
	ms, err := cargomutants.Load(dir, ".")
	if err != nil {
		t.Fatal(err)
	}
	if ms[0].Mutated != "y z" || ms[1].Mutated != "" {
		t.Errorf("mutated lines = %q, %q", ms[0].Mutated, ms[1].Mutated)
	}
}

func TestRunPicksOutermostCargoRoot(t *testing.T) {
	exec := &enginetest.Exec{Paths: map[string]string{"cargo": "c", "cargo-mutants": "m"}}
	req := setup(t, exec)
	enginetest.WriteFile(t, filepath.Join(req.Root, "crates/util/Cargo.toml"), []byte("[package]\n"))
	req.Files = []string{"crates/util/src/a.rs", "crates/core/src/lib.rs"}
	if _, err := (cargomutants.Engine{}).Run(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if c := exec.Last(t); c.Dir != req.Root {
		t.Errorf("ran in %s, want the workspace root", c.Dir)
	}
}
