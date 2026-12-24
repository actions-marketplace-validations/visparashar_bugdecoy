// Package cargomutants adapts cargo-mutants, the mutation testing tool for Rust.
//
// cargo-mutants scopes natively: --in-diff <patch> makes it generate mutants
// only inside the changed lines of the patch it is given.
package cargomutants

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/visparashar/catchcheck/internal/engine"
	"github.com/visparashar/catchcheck/internal/mutant"
)

// Engine drives cargo-mutants.
type Engine struct{}

// Name implements engine.Engine.
func (Engine) Name() string { return "cargo-mutants" }

// Language implements engine.Engine.
func (Engine) Language() string { return "Rust" }

// Tool implements engine.Engine.
func (Engine) Tool() string { return "cargo-mutants" }

// Owns accepts Rust sources outside integration-test, bench and example trees.
func (Engine) Owns(path string) bool {
	return strings.HasSuffix(path, ".rs") && !engine.InDir(path, "tests", "benches", "examples", "target") &&
		filepath.Base(path) != "build.rs"
}

// Run implements engine.Engine. It runs cargo-mutants once per Cargo package
// or workspace root, with a patch restricted to that package's files.
func (e Engine) Run(ctx context.Context, req engine.Request) ([]mutant.Mutant, error) {
	cargo, err := req.Exec.LookPath("cargo")
	if err != nil {
		return nil, &engine.Failure{Engine: e.Name(), Reason: "cargo was not found", Hint: "install Rust from https://rustup.rs"}
	}
	if _, err := req.Exec.LookPath("cargo-mutants"); err != nil {
		return nil, &engine.Failure{Engine: e.Name(), Reason: "cargo-mutants is not installed",
			Hint: "install it with: cargo install --locked cargo-mutants"}
	}
	root, ok := workspaceRoot(req.Root, req.Files)
	if !ok {
		return nil, &engine.Failure{Engine: e.Name(), Reason: "no Cargo.toml found above the changed Rust files"}
	}
	patch, err := req.Scope.Patch(ctx, req.Git, req.Files)
	if err != nil {
		return nil, err
	}
	patch = rebase(patch, root)
	patchPath := filepath.Join(req.WorkDir, "changes.diff")
	if err := os.WriteFile(patchPath, []byte(patch), 0o600); err != nil {
		return nil, err
	}
	cmd := engine.Command{
		Dir:  filepath.Join(req.Root, filepath.FromSlash(root)),
		Name: cargo,
		Args: []string{"mutants", "--in-diff", patchPath, "--output", req.WorkDir, "--no-shuffle", "--colors", "never"},
	}
	cmd.Args = append(cmd.Args, req.Args...)
	res, err := req.Exec.Run(ctx, cmd, req.Log)
	if err != nil {
		return nil, err
	}
	// 0: all caught, 2: some missed, 3: some timed out. 4 means the
	// unmutated tests failed, which makes every verdict meaningless.
	switch res.ExitCode {
	case 0, 2, 3:
	case 4:
		return nil, &engine.Failure{Engine: e.Name(), Reason: "the tests fail without any mutation",
			Hint: "make `cargo test` pass first", Log: engine.Tail(res.Output, 30)}
	default:
		return nil, &engine.Failure{Engine: e.Name(), Reason: fmt.Sprintf("cargo mutants exited with code %d", res.ExitCode),
			Hint: "run `" + cmd.String() + "` to see the full error", Log: engine.Tail(res.Output, 30)}
	}
	return Load(filepath.Join(req.WorkDir, "mutants.out"), root)
}

// Import implements engine.Importer. reportPath is a mutants.out directory
// or the outcomes.json inside it.
func (Engine) Import(_ string, reportPath string) ([]mutant.Mutant, error) {
	dir := reportPath
	if filepath.Base(reportPath) == "outcomes.json" {
		dir = filepath.Dir(reportPath)
	}
	return Load(dir, ".")
}

// workspaceRoot picks the directory cargo-mutants should run in: the
// outermost Cargo.toml above the changed files, so workspaces run once.
func workspaceRoot(root string, files []string) (string, bool) {
	best := ""
	for _, f := range files {
		dir := filepath.ToSlash(filepath.Dir(f))
		found := ""
		for {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(dir), "Cargo.toml")); err == nil {
				found = dir
			}
			if dir == "." {
				break
			}
			dir = filepath.ToSlash(filepath.Dir(dir))
		}
		if found == "" {
			continue
		}
		if best == "" || len(found) < len(best) {
			best = found
		}
	}
	return best, best != ""
}

// rebase rewrites the paths in a git patch so they are relative to dir,
// which is where cargo-mutants runs and how it resolves the patch.
func rebase(patch, dir string) string {
	if dir == "." {
		return patch
	}
	prefix := dir + "/"
	r := strings.NewReplacer("a/"+prefix, "a/", "b/"+prefix, "b/")
	var b strings.Builder
	sc := bufio.NewScanner(strings.NewReader(patch))
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") {
			line = r.Replace(line)
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

type outcomes struct {
	Outcomes []struct {
		Scenario json.RawMessage `json:"scenario"`
		Summary  string          `json:"summary"`
		DiffPath *string         `json:"diff_path"`
	} `json:"outcomes"`
}

type scenario struct {
	Mutant *struct {
		Name     string `json:"name"`
		File     string `json:"file"`
		Function *struct {
			Name string `json:"function_name"`
		} `json:"function"`
		Span struct {
			Start struct {
				Line   int `json:"line"`
				Column int `json:"column"`
			} `json:"start"`
		} `json:"span"`
		Replacement string `json:"replacement"`
		Genre       string `json:"genre"`
	} `json:"Mutant"`
}

// Load reads outcomes.json from a mutants.out directory. dir is the package
// directory relative to the project root; cargo-mutants reports paths
// relative to it.
func Load(outDir, dir string) ([]mutant.Mutant, error) {
	data, err := os.ReadFile(filepath.Join(outDir, "outcomes.json"))
	if os.IsNotExist(err) {
		return nil, nil // an empty diff produces no output directory
	}
	if err != nil {
		return nil, err
	}
	return Parse(data, dir, func(rel string) string {
		return mutatedLine(filepath.Join(outDir, filepath.FromSlash(rel)))
	})
}

// Parse maps outcomes.json onto mutants. readDiff, if not nil, returns the
// mutated line from a mutant's diff file.
func Parse(data []byte, dir string, readDiff func(rel string) string) ([]mutant.Mutant, error) {
	var o outcomes
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("reading cargo-mutants outcomes: %w", err)
	}
	var out []mutant.Mutant
	for _, oc := range o.Outcomes {
		var sc scenario
		if json.Unmarshal(oc.Scenario, &sc) != nil || sc.Mutant == nil {
			continue // the baseline scenario is a plain string
		}
		m := sc.Mutant
		desc := m.Name
		if i := strings.Index(desc, ": "); i >= 0 {
			desc = desc[i+2:]
		}
		mu := mutant.Mutant{
			Engine:      "cargo-mutants",
			File:        engine.Join(dir, filepath.ToSlash(m.File)),
			Line:        m.Span.Start.Line,
			Column:      m.Span.Start.Column,
			Mutator:     m.Genre,
			Kind:        mutant.Classify(m.Genre, desc),
			Description: desc,
			Status:      status(oc.Summary),
		}
		if m.Function != nil {
			mu.Function = m.Function.Name
		}
		if oc.DiffPath != nil && readDiff != nil {
			mu.Mutated = readDiff(*oc.DiffPath)
		}
		out = append(out, mu)
	}
	return out, nil
}

// changeMarker is the comment cargo-mutants puts next to its edit.
const changeMarker = "/* ~ changed by cargo-mutants ~ */"

// mutatedLine returns the first added line of a unified diff file.
func mutatedLine(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, "+") && !strings.HasPrefix(l, "+++") {
			l = strings.ReplaceAll(l[1:], changeMarker, "")
			return strings.Join(strings.Fields(l), " ")
		}
	}
	return ""
}

func status(summary string) mutant.Status {
	switch summary {
	case "CaughtMutant":
		return mutant.Killed
	case "MissedMutant":
		return mutant.Survived
	case "Timeout":
		return mutant.Timeout
	case "Unviable":
		return mutant.NotViable
	default:
		return mutant.Error
	}
}
