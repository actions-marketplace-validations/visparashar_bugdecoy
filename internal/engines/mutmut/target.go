package mutmut

import (
	"sort"
	"strings"
)

// Patterns returns the mutmut name patterns that select the mutants of the
// functions holding the changed lines of one module. mutmut only mutates
// top-level functions and class methods, and names them x_f and xǁCǁf, so a
// change inside one function of a large module mutates that function only.
//
// When a changed line is not inside a function the scan can place (module
// level code, a decorator, an unusual layout) the whole module is selected,
// as before: a slower run is better than a missed mutant.
func Patterns(module string, source []string, changed []int) []string {
	all := []string{module + ".x*"}
	seen := map[string]bool{}
	quoted := insideStrings(source)
	for _, line := range changed {
		if line < 1 || line > len(source) || blank(source[line-1]) {
			continue
		}
		name, ok := enclosing(source, quoted, line)
		if !ok {
			return all
		}
		seen[module+"."+name+"__mutmut_*"] = true
	}
	if len(seen) == 0 {
		return all
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// enclosing names the mutmut function that holds line (1-based): "x_f" for a
// top-level function, "xǁCǁf" for a method of a top-level class. Lines that
// start inside a triple-quoted string are not code and are passed over.
func enclosing(source []string, quoted []bool, line int) (string, bool) {
	code := func(i int) bool { return !quoted[i] && !blank(source[i]) }
	top := -1 // index of the top-level statement that holds the line
	for i := line - 1; i >= 0; i-- {
		if code(i) && indent(source[i]) == 0 && !strings.HasPrefix(source[i], "#") {
			top = i
			break
		}
	}
	if top < 0 {
		return "", false
	}
	if name, ok := defName(source[top]); ok {
		return "x_" + name, true
	}
	class, ok := className(source[top])
	if !ok {
		return "", false
	}
	// The method indent is that of the first def in the class body.
	method := -1
	for i := top + 1; i < len(source); i++ {
		if !code(i) {
			continue
		}
		if indent(source[i]) == 0 {
			break
		}
		if _, ok := defName(source[i]); ok {
			method = indent(source[i])
			break
		}
	}
	if method < 0 {
		return "", false
	}
	for i := line - 1; i > top; i-- {
		if !code(i) || indent(source[i]) > method {
			continue
		}
		if name, ok := defName(source[i]); ok && indent(source[i]) == method {
			return "xǁ" + class + "ǁ" + name, true
		}
		return "", false // class-level code between methods
	}
	return "", false
}

// insideStrings marks the lines that start inside a triple-quoted string,
// whose text can sit at any indent and look like code.
func insideStrings(source []string) []bool {
	quoted := make([]bool, len(source))
	open := ""
	for i, s := range source {
		quoted[i] = open != ""
		for {
			if open != "" {
				j := strings.Index(s, open)
				if j < 0 {
					break
				}
				open, s = "", s[j+3:]
				continue
			}
			d, q := strings.Index(s, tripleDouble), strings.Index(s, tripleSingle)
			switch {
			case d < 0 && q < 0:
			case q < 0 || (d >= 0 && d < q):
				open, s = tripleDouble, s[d+3:]
				continue
			default:
				open, s = tripleSingle, s[q+3:]
				continue
			}
			break
		}
	}
	return quoted
}

const (
	tripleDouble = `"""`
	tripleSingle = "'''"
)

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func indent(s string) int { return len(s) - len(strings.TrimLeft(s, " \t")) }

// defName reads "def f(" or "async def f(".
func defName(s string) (string, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "async ")
	if !strings.HasPrefix(s, "def ") {
		return "", false
	}
	return ident(strings.TrimSpace(s[4:]))
}

// className reads "class C:" or "class C(Base):".
func className(s string) (string, bool) {
	if !strings.HasPrefix(s, "class ") {
		return "", false
	}
	return ident(strings.TrimSpace(s[6:]))
}

func ident(s string) (string, bool) {
	end := strings.IndexFunc(s, func(r rune) bool {
		return r != '_' && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r < 0x80
	})
	if end <= 0 {
		return "", false
	}
	return s[:end], true
}
