package mutant

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Kind is a language-neutral family of mutation. It decides what kind of test
// the report suggests, independent of which engine produced the mutant.
type Kind string

// Mutation families shared by all engines.
const (
	KindBoundary   Kind = "boundary"   // >= became >, < became <=
	KindCondition  Kind = "condition"  // a condition was negated or forced true/false
	KindLogical    Kind = "logical"    // && became ||
	KindArithmetic Kind = "arithmetic" // * became /, sign flipped
	KindIncrement  Kind = "increment"  // ++ became --
	KindReturn     Kind = "return"     // the return value was replaced
	KindRemoved    Kind = "removed"    // a call or statement was removed
	KindLiteral    Kind = "literal"    // a constant or literal was changed
	KindAssignment Kind = "assignment" // += became -=, an assignment was dropped
	KindOther      Kind = "other"
)

// keywordKinds is checked in order; the first match wins. Keywords are matched
// against the lower-cased mutator name and description.
var keywordKinds = []struct {
	words []string
	kind  Kind
}{
	{[]string{"boundary"}, KindBoundary},
	{[]string{"invert_negatives", "invertnegs"}, KindArithmetic},
	{[]string{"invert_logical", "logicaloperator", "logical"}, KindLogical},
	{[]string{"negat", "conditionalexpression", "removeconditional", "remove_conditional", "equalityoperator", "condition"}, KindCondition},
	{[]string{"increment", "updateoperator"}, KindIncrement},
	{[]string{"returnvals", "returns", "fnvalue", "return value", "replaced return", "nullreturn", "emptyobject", "primitivereturn"}, KindReturn},
	{[]string{"voidmethodcall", "nonvoidmethodcall", "constructorcall", "removed call", "blockstatement", "remove_self", "statement", "fnbody"}, KindRemoved},
	{[]string{"assign", "bwassign"}, KindAssignment},
	{[]string{"math", "arithmetic", "invert_negatives", "invertnegs", "unaryoperator", "bitwise"}, KindArithmetic},
	{[]string{"literal", "constant", "inlineconstant", "arraydeclaration", "objectliteral", "regex"}, KindLiteral},
}

// Classify maps an engine's mutator name and description to a Kind. When the
// names are not conclusive, the operator change in description decides.
func Classify(mutator, description string) Kind {
	text := strings.ToLower(mutator + " " + description)
	for _, kk := range keywordKinds {
		for _, w := range kk.words {
			if strings.Contains(text, w) {
				return kk.kind
			}
		}
	}
	if from, to, ok := replacedOperator(description); ok {
		return ClassifyChange(from, to)
	}
	return KindOther
}

var (
	replaceRe = regexp.MustCompile(`replace (\S+) with (\S+)`)
	becameRe  = regexp.MustCompile("`([^`]*)` became `([^`]*)`")
)

// replacedOperator extracts "a" and "b" from descriptions shaped like
// "replace a with b" (cargo-mutants) or "`a` became `b`" (this tool).
func replacedOperator(description string) (from, to string, ok bool) {
	for _, re := range []*regexp.Regexp{becameRe, replaceRe} {
		if m := re.FindStringSubmatch(description); m != nil {
			return m[1], m[2], true
		}
	}
	return "", "", false
}

var (
	relational = map[string]bool{"<": true, "<=": true, ">": true, ">=": true, "==": true, "!=": true, "===": true, "!==": true}
	logical    = map[string]bool{"&&": true, "||": true, "and": true, "or": true}
	arithmetic = map[string]bool{"+": true, "-": true, "*": true, "/": true, "%": true, "**": true, "//": true, "<<": true, ">>": true, "&": true, "|": true, "^": true}
	assignment = map[string]bool{"+=": true, "-=": true, "*=": true, "/=": true, "%=": true, "=": true, "&=": true, "|=": true, "^=": true, "<<=": true, ">>=": true}
	boundary   = map[[2]string]bool{
		{"<", "<="}: true, {"<=", "<"}: true, {">", ">="}: true, {">=", ">"}: true,
	}
	numberRe = regexp.MustCompile(`^-?\d+(\.\d+)?$`)
)

// ClassifyChange classifies a mutation from the token it replaced and the
// token it put in its place. It accepts whole lines too: the shared prefix
// and suffix are removed before the tokens are compared.
func ClassifyChange(before, after string) Kind {
	from, to := DiffCore(before, after)
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	switch {
	case boundary[[2]string{from, to}]:
		return KindBoundary
	case relational[from] && relational[to]:
		return KindCondition
	case logical[from] || logical[to]:
		return KindLogical
	case assignment[from] && assignment[to]:
		return KindAssignment
	case arithmetic[from] && arithmetic[to]:
		return KindArithmetic
	case (from == "++" || from == "--") && (to == "++" || to == "--"):
		return KindIncrement
	case isBool(from) || isBool(to):
		return KindCondition
	case numberRe.MatchString(from) || strings.HasPrefix(from, `"`) || strings.HasPrefix(from, `'`) || insideQuotes(before, after):
		return KindLiteral
	case strings.HasPrefix(strings.TrimSpace(after), "return") && strings.HasPrefix(strings.TrimSpace(before), "return"):
		return KindReturn
	case strings.Contains(to, "None") || to == "" || to == "pass":
		return KindRemoved
	}
	return KindOther
}

// insideQuotes reports whether the first difference between before and
// after falls inside a string literal.
func insideQuotes(before, after string) bool {
	p := 0
	for p < len(before) && p < len(after) && before[p] == after[p] {
		p++
	}
	prefix := before[:p]
	return strings.Count(prefix, `"`)%2 == 1 || strings.Count(prefix, "'")%2 == 1
}

func isBool(s string) bool {
	switch strings.ToLower(s) {
	case "true", "false", "not":
		return true
	}
	return false
}

// DiffCore returns the parts of a and b that differ once their common prefix
// and suffix are removed. "x >= 10" and "x > 10" give ">=" and ">". The cut
// keeps operators and UTF-8 characters intact.
func DiffCore(a, b string) (string, string) {
	p := 0
	for p < len(a) && p < len(b) && a[p] == b[p] {
		p++
	}
	for p > 0 && p < len(a) && !utf8.RuneStart(a[p]) {
		p--
	}
	for p > 0 && (isOpChar(a, p) || isOpChar(b, p)) && isOpChar(a, p-1) {
		p--
	}
	for p > 0 && isWordChar(a, p-1) && (isWordChar(a, p) || isWordChar(b, p)) {
		p--
	}
	s := 0
	for s < len(a)-p && s < len(b)-p && a[len(a)-1-s] == b[len(b)-1-s] {
		s++
	}
	for s > 0 && !utf8.RuneStart(a[len(a)-s]) {
		s--
	}
	for s > 0 && (isOpChar(a, len(a)-s-1) || isOpChar(b, len(b)-s-1)) && isOpChar(a, len(a)-s) {
		s--
	}
	for s > 0 && isWordChar(a, len(a)-s) && (isWordChar(a, len(a)-s-1) || isWordChar(b, len(b)-s-1)) {
		s--
	}
	return a[p : len(a)-s], b[p : len(b)-s]
}

// isWordChar reports whether s[i] is part of an identifier or number, so a
// cut never splits "10" into "1" and "0".
func isWordChar(s string, i int) bool {
	if i < 0 || i >= len(s) {
		return false
	}
	c := s[i]
	return c == '_' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isOpChar(s string, i int) bool {
	if i < 0 || i >= len(s) {
		return false
	}
	return strings.ContainsRune("<>=!&|+-*/%^", rune(s[i]))
}
