package mutant

import "testing"

func TestClassify(t *testing.T) {
	tests := []struct {
		mutator, description string
		want                 Kind
	}{
		// PIT
		{"org.pitest.mutationtest.engine.gregor.mutators.ConditionalsBoundaryMutator", "changed conditional boundary", KindBoundary},
		{"org.pitest.mutationtest.engine.gregor.mutators.NegateConditionalsMutator", "negated conditional", KindCondition},
		{"org.pitest.mutationtest.engine.gregor.mutators.MathMutator", "Replaced double multiplication with division", KindArithmetic},
		{"org.pitest.mutationtest.engine.gregor.mutators.IncrementsMutator", "Changed increment from 1 to -1", KindIncrement},
		{"org.pitest.mutationtest.engine.gregor.mutators.returns.EmptyObjectReturnValsMutator", `replaced return value with ""`, KindReturn},
		{"org.pitest.mutationtest.engine.gregor.mutators.VoidMethodCallMutator", "removed call to java/util/List::clear", KindRemoved},
		{"org.pitest.mutationtest.engine.gregor.mutators.InlineConstantMutator", "Substituted 10 with 11", KindLiteral},
		// Gremlins
		{"CONDITIONALS_BOUNDARY", "", KindBoundary},
		{"CONDITIONALS_NEGATION", "", KindCondition},
		{"ARITHMETIC_BASE", "", KindArithmetic},
		{"INVERT_LOGICAL", "", KindLogical},
		{"INVERT_ASSIGNMENTS", "", KindAssignment},
		{"REMOVE_SELF_ASSIGNMENTS", "", KindRemoved},
		{"INCREMENT_DECREMENT", "", KindIncrement},
		{"INVERT_NEGATIVES", "", KindArithmetic},
		{"INVERT_LOOPCTRL", "", KindOther},
		// Stryker
		{"BooleanLiteral", "", KindLiteral},
		{"BlockStatement", "", KindRemoved},
		{"UpdateOperator", "", KindIncrement},
		{"StringLiteral", "", KindLiteral},
		// cargo-mutants
		{"FnValue", "replace total -> f64 with 0.0", KindReturn},
		{"BinaryOperator", "replace >= with < in total", KindCondition},
		{"BinaryOperator", "replace * with + in total", KindArithmetic},
		{"BinaryOperator", "replace && with || in valid", KindLogical},
		{"BinaryOperator", "replace *= with += in total", KindAssignment},
		{"BinaryOperator", "replace > with >= in total", KindBoundary},
		{"MatchArm", "delete match arm", KindOther},
	}
	for _, tt := range tests {
		if got := Classify(tt.mutator, tt.description); got != tt.want {
			t.Errorf("Classify(%q, %q) = %q, want %q", tt.mutator, tt.description, got, tt.want)
		}
	}
}

func TestClassifyChange(t *testing.T) {
	tests := []struct {
		before, after string
		want          Kind
	}{
		{"if x >= 10:", "if x > 10:", KindBoundary},
		{"if x < 10:", "if x <= 10:", KindBoundary},
		{"if x >= 10:", "if x < 10:", KindCondition},
		{"if a == b:", "if a != b:", KindCondition},
		{"return a and b", "return a or b", KindLogical},
		{"x && y", "x || y", KindLogical},
		{"total = a * b", "total = a / b", KindArithmetic},
		{"total += 1", "total -= 1", KindAssignment},
		{"i++", "i--", KindIncrement},
		{"enabled = True", "enabled = False", KindCondition},
		{"limit = 10", "limit = 11", KindLiteral},
		{`name = "a"`, `name = "XXaXX"`, KindLiteral},
		{"return total", "return None", KindReturn},
		{"cache.clear()", "None", KindRemoved},
		{"foo(bar)", "baz(bar)", KindOther},
	}
	for _, tt := range tests {
		if got := ClassifyChange(tt.before, tt.after); got != tt.want {
			t.Errorf("ClassifyChange(%q, %q) = %q, want %q", tt.before, tt.after, got, tt.want)
		}
	}
}

func TestDiffCore(t *testing.T) {
	tests := []struct{ a, b, wantA, wantB string }{
		{"x >= 10", "x > 10", ">=", ">"},
		{"x > 10", "x >= 10", ">", ">="},
		{"x <= 10", "x < 10", "<=", "<"},
		{"a * b", "a / b", "*", "/"},
		{"if x >= 10:", "if x >= 11:", "10", "11"},
		{"y = 0.9", "y = 1.9", "0.9", "1.9"},
		{"same", "same", "", ""},
		{"", "new", "", "new"},
		{"total += n", "total -= n", "+=", "-="},
		{`return "café"`, `return "cafê"`, "é", "ê"},
		{`return "é"`, `return "ũ"`, "é", "ũ"},
	}
	for _, tt := range tests {
		gotA, gotB := DiffCore(tt.a, tt.b)
		if gotA != tt.wantA || gotB != tt.wantB {
			t.Errorf("DiffCore(%q, %q) = %q, %q; want %q, %q", tt.a, tt.b, gotA, gotB, tt.wantA, tt.wantB)
		}
	}
}

func TestClassifyChangeNeedsBothSides(t *testing.T) {
	tests := []struct {
		before, after string
		want          Kind
	}{
		{"x >= 1", "x + 1", KindOther},   // only one side relational
		{"x && y", "x & y", KindLogical}, // logical on one side is enough
		{"a += 1", "a + 1", KindOther},   // only one side an assignment
		{"a * b", "a <= b", KindOther},   // only one side arithmetic
		{"i++", "i+=", KindOther},        // only one side an increment
		{"i--", "i++", KindIncrement},    // both directions
		{"return ok", "return not ok", KindCondition},
		{"total", "return total", KindOther},
		{"a", "ab", KindOther},
		{"x = 'a'", "x = 'b'", KindLiteral},
		{`x = "a"`, `x = "b"`, KindLiteral},
		{`f(a, "b")`, `f(c, "b")`, KindOther},
	}
	for _, tt := range tests {
		if got := ClassifyChange(tt.before, tt.after); got != tt.want {
			t.Errorf("ClassifyChange(%q, %q) = %q, want %q", tt.before, tt.after, got, tt.want)
		}
	}
}

func TestDiffCoreEdges(t *testing.T) {
	tests := []struct{ a, b, wantA, wantB string }{
		{"ab", "abc", "ab", "abc"},
		{"<=x", "<x", "<=", "<"},
		{"x<=", "x<", "<=", "<"},
		{"a-b", "a+b", "-", "+"},
		{"x", "x>", "", ">"},
		{"x>", "x", ">", ""},
		{"", "", "", ""},
		{"a == b", "a != b", "==", "!="},
		{"if (n > 0)", "if (n >= 0)", ">", ">="},
		{"f(a)", "f(b)", "a", "b"},
	}
	for _, tt := range tests {
		gotA, gotB := DiffCore(tt.a, tt.b)
		if gotA != tt.wantA || gotB != tt.wantB {
			t.Errorf("DiffCore(%q, %q) = %q, %q; want %q, %q", tt.a, tt.b, gotA, gotB, tt.wantA, tt.wantB)
		}
	}
}

func TestIsWordChar(t *testing.T) {
	for _, c := range "_.09azAZ5mQ" {
		if !isWordChar(string(c), 0) {
			t.Errorf("%q is a word character", c)
		}
	}
	for _, c := range "/:@[`{- <" {
		if isWordChar(string(c), 0) {
			t.Errorf("%q is not a word character", c)
		}
	}
	if isWordChar("a", 1) || isWordChar("a", -1) {
		t.Error("out-of-range index counted as a word character")
	}
	if isOpChar("<", 1) || isOpChar("<", -1) || !isOpChar("<", 0) {
		t.Error("isOpChar range handling is wrong")
	}
}

func TestInsideQuotes(t *testing.T) {
	if !insideQuotes(`s = "ab"`, `s = "xb"`) || !insideQuotes(`s = 'ab'`, `s = 'xb'`) {
		t.Error("a change inside quotes was not detected")
	}
	if insideQuotes(`f("a", b)`, `f("a", c)`) || insideQuotes("x", "xy") {
		t.Error("a change outside quotes was reported inside")
	}
}
