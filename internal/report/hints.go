// Package report renders results for people and for coding agents.
package report

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/visparashar/bugdecoy/internal/mutant"
)

// hints say what kind of test would catch each family of mutation.
var hints = map[mutant.Kind]string{
	mutant.KindBoundary:   "Add a test at the exact boundary of this comparison: for `x >= 10`, call it with 9, 10 and 11 and assert the result of each.",
	mutant.KindCondition:  "Add tests that take both branches of this condition and assert the different results.",
	mutant.KindLogical:    "Add a case where only one side of the `&&`/`||` holds, and assert the outcome.",
	mutant.KindArithmetic: "Assert the exact computed value, using inputs where `+`, `-`, `*` and `/` give different answers (avoid 0, 1 and 2).",
	mutant.KindIncrement:  "Assert the exact value after this line runs, such as a counter or an index.",
	mutant.KindReturn:     "Assert the exact value returned, not just that it is non-null, non-empty or positive.",
	mutant.KindRemoved:    "Assert the effect of this statement (the value it produces, the state it changes or the call it makes) so that removing it fails a test.",
	mutant.KindLiteral:    "Assert behaviour that depends on the exact value of this constant.",
	mutant.KindAssignment: "Assert the value this assignment stores.",
	mutant.KindOther:      "Add an assertion that fails if this line behaves differently.",
}

// Hint returns the suggested test for a mutant.
func Hint(m mutant.Mutant) string {
	h, ok := hints[m.Kind]
	if m.Kind == mutant.KindBoundary {
		if matches := boundary.FindAllStringSubmatch(m.Original, -1); len(matches) == 1 {
			match := matches[0]
			if n, err := strconv.ParseInt(match[3], 10, 32); err == nil {
				equal := strings.Contains(match[2], "=")
				h = fmt.Sprintf("Try %s at %d, %d and %d. At equality the original comparison is %t. Assert the observable result for each input.", match[1], n-1, n, n+1, equal)
			}
		}
	}
	if !ok {
		h = hints[mutant.KindOther]
	}
	if m.Status == mutant.NoCoverage {
		target := "this code"
		if m.Function != "" {
			target = "`" + m.Function + "`"
		}
		return fmt.Sprintf("No test runs this line yet. Write a test that calls %s so that it does, then: %s", target, lowerFirst(h))
	}
	return h
}

// Why explains in one sentence why the tests missed a mutant.
func Why(m mutant.Mutant) string {
	switch m.Status {
	case mutant.NoCoverage:
		return "No test executes this line, so nothing can notice a change to it."
	case mutant.Survived:
		if n := len(m.CoveredBy); n > 0 {
			return fmt.Sprintf("%s ran this line and still passed with the change in place: %s.",
				plural(n, "test", "tests"), list(m.CoveredBy, 3))
		}
		return "The tests ran with this change in place and none of them failed."
	}
	return string(m.Status)
}

func list(items []string, max int) string {
	quoted := make([]string, 0, max)
	for i, s := range items {
		if i == max {
			quoted = append(quoted, fmt.Sprintf("and %d more", len(items)-max))
			break
		}
		quoted = append(quoted, "`"+s+"`")
	}
	return strings.Join(quoted, ", ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

var boundary = regexp.MustCompile(`(?:^|\bif\s+|\bwhile\s+|\breturn\s+|[(])\s*([a-zA-Z_]\w*)\s*(>=?|<=?)\s*(-?(?:0|[1-9][0-9]*))\s*(?:$|[){;&|:])`)

// Gap pairs an escaped mutant with its explanation.
type Gap struct {
	mutant.Mutant
	Why string `json:"why"`
}

// Explain returns test suggestions for unaccepted escapes.
func Explain(r *mutant.Report) []Gap {
	out := []Gap{}
	for _, m := range r.Escaped() {
		m.Hint = Hint(m)
		out = append(out, Gap{m, Why(m)})
	}
	return out
}

// GapText formats the suggested tests for the CLI.
func GapText(gaps []Gap) string {
	if len(gaps) == 0 {
		return "No unaccepted escapes in this report.\n"
	}
	var b strings.Builder
	for i, g := range gaps {
		writeMutant(&b, i+1, g.Mutant)
	}
	return b.String()
}

// ReachText summarizes changed lines with reported mutants.
func ReachText(r *mutant.Report) string {
	x := r.Reach
	if x == nil {
		return ""
	}
	if x.Lines == 0 {
		return "No changed lines in engine scope.\n"
	}
	return fmt.Sprintf("Reported mutants on %d/%d changed lines in engine scope (%.1f%%). %d without mutants. Includes non-executable lines.\n", x.Mutated, x.Lines, 100*float64(x.Mutated)/float64(x.Lines), x.Lines-x.Mutated)
}

// GuardText renders findings from guarded verification.
func GuardText(v *mutant.Verification) string {
	if !v.Guarded {
		return ""
	}
	if len(v.Issues) == 0 {
		return "Agent Guard passed.\n"
	}
	return "Agent Guard flagged changes\n- " + strings.Join(v.Issues, "\n- ") + "\n"
}
