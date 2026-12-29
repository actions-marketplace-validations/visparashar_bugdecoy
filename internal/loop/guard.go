package loop

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/visparashar/bugdecoy/internal/engine"
	"github.com/visparashar/bugdecoy/internal/meta"
	"github.com/visparashar/bugdecoy/internal/mutant"
)

var skipPattern = regexp.MustCompile(`(?i)([.](skip(if|unless|now|f)?|only|todo|xfail|disabled)\b|@(disabled|ignore)\b|#\[ignore|\b(xit|xtest|xdescribe|fit|fdescribe)\s*\()`)
var mockPattern = regexp.MustCompile(`(?i)\b(mock|patch|spyOn|mockReturnValue|mockImplementation)\s*\(`)

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

func snapshot(ctx context.Context, o *Options) (map[string]mutant.GuardFile, error) {
	paths, err := o.Git.Run(ctx, o.Root, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--")
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(o.Root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	out := map[string]mutant.GuardFile{}
	for _, p := range strings.Split(paths, "\x00") {
		if strings.HasPrefix(p, relSlash(o.Root, o.StateDir)+"/") {
			continue
		}
		test := engine.IsTest(p)
		if p != meta.AcceptedFile && !engine.HasExt(p, ".go", ".py", ".rs", ".java", ".kt", ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx", ".mts", ".cts") {
			continue
		}
		name := filepath.FromSlash(p)
		info, err := root.Stat(name)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("guard expected regular file %q", p)
		}
		f, err := root.Open(name)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		s := string(data)
		g := mutant.GuardFile{Hash: digest(s)}
		if test {
			for _, line := range strings.Split(s, "\n") {
				line = strings.TrimRight(line, " \t\r")
				if line == "" {
					continue
				}
				g.Lines = append(g.Lines, digest(line))
				if skipPattern.MatchString(line) {
					g.Skips++
				}
				if mockPattern.MatchString(line) {
					g.Mocks++
				}
			}
		}
		out[p] = g
	}
	return out, nil
}

func guardChanges(before, after map[string]mutant.GuardFile) (issues []string) {
	for p := range before {
		if _, ok := after[p]; !ok {
			issues = append(issues, "File removed: "+p)
		}
	}
	for p, g := range after {
		old := before[p]
		if old.Hash == g.Hash {
			continue
		}
		if !engine.IsTest(p) {
			issues = append(issues, "Protected file changed: "+p)
			continue
		}
		// Permit insertions while preserving existing nonblank lines in order.
		i := 0
		for _, line := range g.Lines {
			if i < len(old.Lines) && old.Lines[i] == line {
				i++
			}
		}
		if i < len(old.Lines) {
			issues = append(issues, "Existing test code or assertion changed or removed: "+p)
		}
		if g.Skips > old.Skips {
			issues = append(issues, "New skip or focused test marker: "+p)
		}
		if g.Mocks > old.Mocks {
			issues = append(issues, "Review added mocking: "+p)
		}
	}
	sort.Strings(issues)
	return issues
}
