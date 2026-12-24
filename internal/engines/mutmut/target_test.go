package mutmut

import (
	"reflect"
	"strings"
	"testing"
)

const module = `"""Pricing."""
import math

RATE = 0.9


def total(q, price):
    def helper(x):
        return x * 2
    return helper(q) * price


@cache
async def fetch(url):
    return url


class Cart:
    """A cart."""

    limit = 3

    def add(self, item):
        if item:
            return 1
        return 0

    @property
    def size(self):
        return 2


TEXT = """
def fake():
"""
`

func TestPatterns(t *testing.T) {
	src := strings.Split(module, "\n")
	cases := []struct {
		name  string
		lines []int
		want  []string
	}{
		{"top-level function and its nested helper", []int{8, 10}, []string{"m.x_total__mutmut_*"}},
		{"async function", []int{15}, []string{"m.x_fetch__mutmut_*"}},
		{"method", []int{23, 24}, []string{"m.xǁCartǁadd__mutmut_*"}},
		{"two functions", []int{25, 30, 9}, []string{"m.x_total__mutmut_*", "m.xǁCartǁadd__mutmut_*", "m.xǁCartǁsize__mutmut_*"}},
		{"def line itself", []int{7}, []string{"m.x_total__mutmut_*"}},
		{"blank and out of range lines are ignored", []int{6, 0, 999, 15}, []string{"m.x_fetch__mutmut_*"}},
		{"module-level code selects the whole module", []int{4, 8}, []string{"m.x*"}},
		{"decorator", []int{13}, []string{"m.x*"}},
		{"class attribute", []int{21}, []string{"m.x*"}},
		{"class docstring", []int{18}, []string{"m.x*"}},
		{"string at column 0", []int{34}, []string{"m.x*"}},
		{"no lines", nil, []string{"m.x*"}},
	}
	for _, c := range cases {
		if got := Patterns("m", src, c.lines); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPatternsEdgeCases(t *testing.T) {
	cases := map[string][]string{
		"  x = 1":                         {"m.x*"}, // no top-level statement above
		"class Empty:\n    x = 1":         {"m.x*"}, // class without methods
		"class (Bad):\n    def f(): pass": {"m.x*"},
		"def (bad):\n    pass":            {"m.x*"},
		"class A:\n    def f(self):\n        pass\nx = 1\n": {"m.xǁAǁf__mutmut_*"},
	}
	for src, want := range cases {
		lines := strings.Split(src, "\n")
		if got := Patterns("m", lines, []int{2}); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: got %v, want %v", src, got, want)
		}
	}
	// Text inside a string can sit at column 0 and look like a def.
	src := "def outer():\n    '''One line.'''\n    s = \"\"\"\ndef fake():\n\"\"\"\n    return s\n"
	if got := Patterns("m", strings.Split(src, "\n"), []int{6}); !reflect.DeepEqual(got, []string{"m.x_outer__mutmut_*"}) {
		t.Errorf("string text taken for code: %v", got)
	}
}

func TestPatternsBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		src   string
		lines []int
		want  []string
	}{
		{"first line", "def f():\n    return 1", []int{1}, []string{"m.x_f__mutmut_*"}},
		{"last line, no trailing newline", "def f():\n    return 1", []int{2}, []string{"m.x_f__mutmut_*"}},
		{"indented code before any statement", "    x = 1\ndef f():\n    pass", []int{1}, []string{"m.x*"}},
		{"attribute between methods", "class A:\n    def f(self):\n        pass\n    x = 1\n    def g(self):\n        pass", []int{4}, []string{"m.x*"}},
		{"identifier with boundary letters", "def zaZA90_():\n    return 1", []int{2}, []string{"m.x_zaZA90___mutmut_*"}},
		{"string closed at column 0", "s = \"\"\"\ndef fake():\n\"\"\"\ndef g():\n    return 1", []int{5}, []string{"m.x_g__mutmut_*"}},
		{"string opened at column 0", "\"\"\"Docs.\ndef fake():\n\"\"\"\ndef g():\n    return 1", []int{5}, []string{"m.x_g__mutmut_*"}},
		{"single-quoted docstring on one line", "def f():\n    '''Docs.'''\n    return 1\ndef g():\n    return 2", []int{5}, []string{"m.x_g__mutmut_*"}},
		{"other quotes inside a string", "s = \"\"\"it's '''x'''\ndef fake():\n\"\"\"\ndef g():\n    return 1", []int{5}, []string{"m.x_g__mutmut_*"}},
		{"double quotes inside a single-quoted string", "s = '''say \"\"\"hi\"\"\"\ndef fake():\n'''\ndef g():\n    return 1", []int{5}, []string{"m.x_g__mutmut_*"}},
	}
	for _, c := range cases {
		if got := Patterns("m", strings.Split(c.src, "\n"), c.lines); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
