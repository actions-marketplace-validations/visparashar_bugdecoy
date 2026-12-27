package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gh stands in for the GitHub command line tool: it answers a listing with
// $COMMENTS, records every other call in $CALLS with the comment's text, and
// fails when $DENY is set, as GitHub does without the permission.
const gh = `#!/bin/sh
case "$*" in
*--paginate*) printf '%s' "$COMMENTS"; exit 0;;
esac
[ -z "$DENY" ] || exit 1
echo "$*" >> "$CALLS"
for a in "$@"; do case "$a" in body=@*) cat "${a#body=@}" >> "$CALLS";; esac; done
`

func TestComment(t *testing.T) {
	for _, tool := range []string{"jq", "iconv", "bash"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}
	const pullRequest = `{"pull_request":{"number":7}}`
	const ours = `[{"id":1,"user":{"type":"User"},"body":"<!-- bugdecoy: . --> typed by a person"},` +
		`{"id":2,"user":{"type":"Bot"},"body":"another bot"},` +
		`{"id":3,"user":{"type":"Bot"},"body":"<!-- bugdecoy: . -->\nold report"}]`

	tests := map[string]struct {
		event, comments, escaped, code, report, where string
		deny                                          bool
		want                                          []string // in the recorded calls; none means no call
		output                                        string
	}{
		"a push":              {event: `{}`, comments: `[]`, escaped: "2", code: "2", output: "Not a pull request"},
		"nothing escaped":     {event: pullRequest, comments: `[]`, escaped: "0", code: "0", output: "Nothing escaped"},
		"first comment":       {event: pullRequest, comments: `[]`, escaped: "2", code: "2", want: []string{"-X POST repos/o/r/issues/7/comments", "<!-- bugdecoy: . -->\n# Report"}},
		"report only":         {event: pullRequest, comments: `[]`, escaped: "2", code: "0", want: []string{"-X POST"}},
		"incomplete result":   {event: pullRequest, comments: `[]`, escaped: "0", code: "3", want: []string{"-X POST"}},
		"updates its comment": {event: pullRequest, comments: ours, escaped: "1", code: "2", want: []string{"-X PATCH repos/o/r/issues/comments/3 ", "# Report"}},
		"clean after a fix":   {event: pullRequest, comments: ours, escaped: "0", code: "0", want: []string{"-X PATCH repos/o/r/issues/comments/3 "}},
		"another project":     {event: pullRequest, comments: ours, escaped: "1", code: "2", where: "web app", want: []string{"-X POST", "<!-- bugdecoy: web_app -->"}},
		"no permission":       {event: pullRequest, comments: `[]`, escaped: "1", code: "2", deny: true, output: "::warning title=bugdecoy::The comment could not be added"},
		"a very long report":  {event: pullRequest, comments: `[]`, escaped: "9", code: "2", report: "# Report\n" + strings.Repeat("é", 40000), want: []string{"The report was cut here"}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			r := repo{t, t.TempDir()}
			r.write("bin/gh", gh)
			if err := os.Chmod(filepath.Join(r.dir, "bin/gh"), 0o755); err != nil {
				t.Fatal(err)
			}
			if tt.report == "" {
				tt.report = "# Report\n"
			}
			if tt.where == "" {
				tt.where = "."
			}
			r.write("event.json", tt.event)
			r.write("report.md", tt.report)
			calls := filepath.Join(r.dir, "calls")
			deny := ""
			if tt.deny {
				deny = "1"
			}
			cmd := exec.Command("bash", "comment.sh")
			cmd.Env = append(os.Environ(),
				"PATH="+filepath.Join(r.dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
				"GITHUB_EVENT_PATH="+filepath.Join(r.dir, "event.json"), "GITHUB_REPOSITORY=o/r",
				"REPORT="+filepath.Join(r.dir, "report.md"), "ESCAPED="+tt.escaped, "CODE="+tt.code, "WHERE="+tt.where,
				"COMMENTS="+tt.comments, "CALLS="+calls, "DENY="+deny)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("it must never fail the check: %v\n%s", err, out)
			}
			if !strings.Contains(string(out), tt.output) {
				t.Errorf("output %q, want %q", out, tt.output)
			}
			got, _ := os.ReadFile(calls)
			if len(tt.want) == 0 && len(got) > 0 {
				t.Errorf("unexpected call:\n%.300s", got)
			}
			for _, w := range tt.want {
				if !strings.Contains(string(got), w) {
					t.Errorf("calls lack %q:\n%.300s", w, got)
				}
			}
			if len(got) > 65536 {
				t.Errorf("a comment of %d bytes is too long for GitHub", len(got))
			}
		})
	}
}
