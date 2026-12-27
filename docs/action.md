# The GitHub Action

Checks the lines a pull request changed and puts the result in the job
summary. It can fail the check when a mutant escapes, and keep the report as a
comment on the pull request.

```yaml
# .github/workflows/mutation.yml
name: Mutation check
on: pull_request              # not pull_request_target: this runs the pull request's code
permissions:
  contents: read
  pull-requests: write        # only for the comment
jobs:
  mutation:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          fetch-depth: 0          # the base branch must be available
      - uses: actions/setup-java@v6
        with: { distribution: temurin, java-version: "21" }
      - uses: visparashar/bugdecoy@v0
        with:
          comment: "true"
```

Set up your language and its mutation engine first, as in
[the longer example](../examples/github-workflow.yml). Java and Kotlin need
nothing beyond a JDK.

## Inputs

| Input | Default | What it does |
| --- | --- | --- |
| `fail-on-escaped` | `true` | Fail the step when a mutant escaped. With `false` the step only reports. |
| `comment` | `false` | Put the report on the pull request, as one comment that later runs update. Needs `pull-requests: write`. |
| `base` | the pull request's base branch | Git ref to compare with. |
| `engines` | all | Limit the check, for example `java,go`. |
| `working-directory` | `.` | The project's root, where `pom.xml`, `go.mod`, `package.json`, `pyproject.toml` or `Cargo.toml` is. |
| `github-token` | the job's own token | Token for the comment. |

## Outputs

| Output | What it is |
| --- | --- |
| `report` | Path of the Markdown report. |
| `escaped` | How many mutants on the changed lines escaped. Empty when the check itself failed. |
| `exit-code` | `0` done, `1` error, `2` mutants escaped and `fail-on-escaped` is on, `3` the result is incomplete. |

## Good to know

- **Forks.** GitHub gives pull requests from forks a token that can only read, so
  they get no comment. The report is still in the job summary, and the check
  still passes or fails as it should.
- **No noise.** When nothing escaped, no comment is added. When a later push
  fixes everything, the existing comment is updated to say so.
- **Versions.** `v0` always points at the newest 0.x release. To decide yourself
  when to update, use a commit: `visparashar/bugdecoy@<commit> # v0.2.0`.
- **Go.** The Action installs the newest Go and leaves it on the `PATH`.
