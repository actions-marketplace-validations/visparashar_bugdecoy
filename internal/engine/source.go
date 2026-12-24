package engine

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SourceLines reads files on demand and caches them, so adapters and the core
// can show the original line of code next to each mutant.
type SourceLines struct {
	Root  string
	cache map[string][]string
}

// Line returns line n (1-based) of path, without its newline and with
// surrounding whitespace removed, or "" when it does not exist.
func (s *SourceLines) Line(path string, n int) string {
	lines := s.lines(path)
	if n < 1 || n > len(lines) {
		return ""
	}
	return strings.TrimSpace(lines[n-1])
}

// Raw returns line n (1-based) of path as written, without its newline.
func (s *SourceLines) Raw(path string, n int) string {
	lines := s.lines(path)
	if n < 1 || n > len(lines) {
		return ""
	}
	return lines[n-1]
}

func (s *SourceLines) lines(path string) []string {
	if s.cache == nil {
		s.cache = map[string][]string{}
	}
	if l, ok := s.cache[path]; ok {
		return l
	}
	var lines []string
	if f, err := os.Open(filepath.Join(s.Root, filepath.FromSlash(path))); err == nil {
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		_ = f.Close()
	}
	s.cache[path] = lines
	return lines
}

// FindUp returns the nearest directory, from dir up to and including root,
// that contains one of the marker files, as a slash path relative to root
// ("." for root itself). ok is false when none does.
func FindUp(root, dir string, markers ...string) (rel string, ok bool) {
	for {
		for _, m := range markers {
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(dir), m)); err == nil {
				return dir, true
			}
		}
		if dir == "." || dir == "" || dir == "/" {
			return "", false
		}
		dir = filepath.ToSlash(filepath.Dir(dir))
	}
}

// GroupByModule groups files under the nearest directory holding one of the
// marker files (a Maven module, a Go module, a Cargo package). Files with no
// such directory are returned in orphans.
func GroupByModule(root string, files []string, markers ...string) (groups map[string][]string, orphans []string) {
	groups = map[string][]string{}
	for _, f := range files {
		mod, ok := FindUp(root, filepath.ToSlash(filepath.Dir(f)), markers...)
		if !ok {
			orphans = append(orphans, f)
			continue
		}
		groups[mod] = append(groups[mod], f)
	}
	return groups, orphans
}

// RelTo returns path relative to the module directory mod.
func RelTo(mod, path string) string {
	if mod == "." || mod == "" {
		return path
	}
	return strings.TrimPrefix(path, mod+"/")
}

// Join joins a module directory and a module-relative path into a project path.
func Join(mod, rel string) string {
	if mod == "." || mod == "" {
		return rel
	}
	return mod + "/" + rel
}

// HasExt reports whether path ends with one of the extensions.
func HasExt(path string, exts ...string) bool {
	for _, e := range exts {
		if strings.HasSuffix(path, e) {
			return true
		}
	}
	return false
}

// InDir reports whether any segment of the slash path equals one of names.
func InDir(path string, names ...string) bool {
	segs := strings.Split(filepath.ToSlash(filepath.Dir(path)), "/")
	for _, s := range segs {
		for _, n := range names {
			if s == n {
				return true
			}
		}
	}
	return false
}

// SortedKeys returns the keys of m in sorted order.
func SortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
