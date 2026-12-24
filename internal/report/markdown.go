package report

import (
	"fmt"
	"strings"

	"github.com/visparashar/catchcheck/internal/meta"
	"github.com/visparashar/catchcheck/internal/mutant"
)

// Headline is a one-line verdict for a run. It never shows a score when
// nothing could be tested or an engine failed, because a 0% there would be
// read as "the tests are useless" when the truth is "we could not tell".
func Headline(r *mutant.Report) string {
	s := r.Summary
	escaped := s.Escaped()
	switch {
	case r.Failed() && s.Tested() == 0:
		return "No result: the mutation engine could not run (see Engine problems)"
	case s.Tested() == 0 && r.ChangedLines == 0:
		return "Nothing to check: no changed lines"
	case s.Tested() == 0:
		return "Nothing to check: the changed lines have no code the engines can mutate"
	case escaped == 0 && s.Tested() == 1:
		return "The one mutant on the changed lines was caught by the tests"
	case escaped == 0:
		return fmt.Sprintf("All %d mutants on the changed lines were caught by the tests", s.Tested())
	case s.Tested() == 1:
		return "The one mutant on the changed lines escaped the tests"
	default:
		return fmt.Sprintf("%d of %d mutants on the changed lines escaped the tests", escaped, s.Tested())
	}
}

// ScoreText renders the score, or says why there is none.
func ScoreText(r *mutant.Report) string {
	score, ok := r.Summary.Score()
	if !ok {
		return "n/a (nothing was tested)"
	}
	text := fmt.Sprintf("%.0f%% (%d of %d detected)", score, r.Summary.Detected(), r.Summary.Tested())
	if r.Failed() {
		text += ", partial: an engine failed"
	}
	return text
}

// Markdown renders a run as a report a coding agent can act on directly.
func Markdown(r *mutant.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Mutation check: %s\n\n", Headline(r))
	fmt.Fprintf(&b, "- **Compared with:** `%s` (merge base `%s`)\n", r.Base, short(r.MergeBase))
	fmt.Fprintf(&b, "- **Changed:** %s, %s\n", plural(r.ChangedFiles, "file", "files"), plural(r.ChangedLines, "line", "lines"))
	fmt.Fprintf(&b, "- **Score on changed lines:** %s\n", ScoreText(r))
	if engines := engineList(r); engines != "" {
		fmt.Fprintf(&b, "- **Engines:** %s\n", engines)
	}
	escaped := r.Escaped()
	if len(escaped) > 0 {
		b.WriteString("\n## Instructions for the coding agent\n\n")
		b.WriteString("Each item below is a small, deliberate bug placed in code that this change touched. ")
		b.WriteString("The tests still passed with the bug in place, so they do not check that behaviour.\n\n")
		b.WriteString("1. For each item, write or strengthen a test that passes on the current code and would fail with the described change.\n")
		b.WriteString("2. Do not change production code to make an item go away, and do not delete, skip or weaken existing tests.\n")
		b.WriteString("3. If an item cannot change behaviour at all (an equivalent mutant), leave it and say why.\n")
		fmt.Fprintf(&b, "4. Run `%s verify`. It re-runs the same mutations; a test either fails on the mutant or it does not.\n", meta.Name)
		b.WriteString("\n## Escaped mutants\n")
		for i, m := range escaped {
			writeMutant(&b, i+1, m)
		}
	}
	writeEngineProblems(&b, r)
	return b.String()
}

func writeMutant(b *strings.Builder, n int, m mutant.Mutant) {
	fmt.Fprintf(b, "\n### %d. `%s:%d` (%s)\n\n", n, m.File, m.Line, statusText(m.Status))
	if m.Original != "" {
		fmt.Fprintf(b, "- **Code:** `%s`\n", code(m.Original))
	}
	fmt.Fprintf(b, "- **Change:** %s\n", m.Description)
	if m.Mutated != "" && m.Mutated != m.Original {
		fmt.Fprintf(b, "- **Becomes:** `%s`\n", code(m.Mutated))
	}
	if m.Function != "" {
		fmt.Fprintf(b, "- **In:** `%s`\n", m.Function)
	}
	fmt.Fprintf(b, "- **Why the tests missed it:** %s\n", Why(m))
	fmt.Fprintf(b, "- **Test to add:** %s\n", Hint(m))
	fmt.Fprintf(b, "- **Key:** `%s`\n", m.Key)
}

func writeEngineProblems(b *strings.Builder, r *mutant.Report) {
	if !r.Failed() {
		return
	}
	b.WriteString("\n## Engine problems\n\nThese engines did not produce a result, so their files are not checked. ")
	b.WriteString("This is not a score of 0%; it means the result is unknown.\n")
	for _, e := range r.Engines {
		if e.Status != mutant.EngineFailed {
			continue
		}
		fmt.Fprintf(b, "\n### %s (%s)\n\n- **Problem:** %s\n", e.Engine, e.Language, e.Reason)
		if e.Hint != "" {
			fmt.Fprintf(b, "- **Fix:** %s\n", e.Hint)
		}
		if len(e.Files) > 0 {
			fmt.Fprintf(b, "- **Files not checked:** %s\n", strings.Join(e.Files, ", "))
		}
		if e.Log != "" {
			fmt.Fprintf(b, "\n```text\n%s\n```\n", e.Log)
		}
	}
}

// VerifyMarkdown renders a re-check against the baseline.
func VerifyMarkdown(v *mutant.Verification) string {
	var b strings.Builder
	total := len(v.NowKilled) + len(v.StillEscaped) + len(v.Gone)
	if v.Passed() {
		fmt.Fprintf(&b, "# Re-check passed: %d of %d escaped mutants are now caught\n\n", len(v.NowKilled), total)
	} else {
		fmt.Fprintf(&b, "# Re-check failed: %s\n\n", verifyProblem(v))
	}
	fmt.Fprintf(&b, "- **Now caught:** %d\n- **Still escaping:** %d\n- **Newly escaping:** %d\n- **No longer present (code changed):** %d\n",
		len(v.NowKilled), len(v.StillEscaped), len(v.NewEscaped), len(v.Gone))
	fmt.Fprintf(&b, "- **Score on changed lines now:** %s\n", ScoreText(v.Current))
	if len(v.StillEscaped) > 0 {
		b.WriteString("\n## Still escaping\n")
		for i, m := range v.StillEscaped {
			writeMutant(&b, i+1, m)
		}
	}
	if len(v.NewEscaped) > 0 {
		b.WriteString("\n## Newly escaping\n")
		for i, m := range v.NewEscaped {
			writeMutant(&b, i+1, m)
		}
	}
	if len(v.NowKilled) > 0 {
		b.WriteString("\n## Now caught\n\n")
		for _, m := range v.NowKilled {
			by := ""
			if len(m.KilledBy) > 0 {
				by = " by " + list(m.KilledBy, 2)
			}
			fmt.Fprintf(&b, "- `%s:%d` %s%s\n", m.File, m.Line, m.Description, by)
		}
	}
	if len(v.Gone) > 0 {
		b.WriteString("\n## No longer present\n\nThe code these mutants were in has changed, so they could not be re-checked. ")
		b.WriteString("If production code was edited to make them disappear, review that edit.\n\n")
		for _, m := range v.Gone {
			fmt.Fprintf(&b, "- `%s:%d` %s\n", m.File, m.Line, m.Description)
		}
	}
	writeEngineProblems(&b, v.Current)
	return b.String()
}

func verifyProblem(v *mutant.Verification) string {
	var parts []string
	if n := len(v.StillEscaped); n > 0 {
		parts = append(parts, plural(n, "mutant still escapes", "mutants still escape"))
	}
	if n := len(v.NewEscaped); n > 0 {
		parts = append(parts, plural(n, "new mutant escapes", "new mutants escape"))
	}
	if v.Current.Failed() {
		parts = append(parts, "an engine failed, so the result is incomplete")
	}
	return strings.Join(parts, "; ")
}

func engineList(r *mutant.Report) string {
	var parts []string
	for _, e := range r.Engines {
		s := e.Engine + " (" + e.Language + ")"
		if e.Status == mutant.EngineFailed {
			s += ": failed"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, ", ")
}

func statusText(s mutant.Status) string {
	switch s {
	case mutant.NoCoverage:
		return "not covered by any test"
	case mutant.Survived:
		return "survived"
	}
	return string(s)
}

// code makes a line safe inside a Markdown code span.
func code(s string) string { return strings.ReplaceAll(s, "`", "'") }

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
