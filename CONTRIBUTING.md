# Contributing

Thank you for helping. Everyone taking part follows the
[code of conduct](CODE_OF_CONDUCT.md). This file covers how to set up, what a change needs
before it can be merged, and how the tests are organised. For how the code
fits together, read [ARCHITECTURE.md](ARCHITECTURE.md) first.

## Set up

You need Go 1.24 or newer. Nothing else is needed for the unit tests.

```sh
make build       # ./bugdecoy
make test        # unit and integration tests, with the race detector
make lint        # golangci-lint v2 with the repository's .golangci.yml
make fmt         # gofmt -s
```

The end-to-end demos and the self-check also need the engines:

| For | Install |
| --- | --- |
| Go demo, `make self-check` | `go install github.com/go-gremlins/gremlins/cmd/gremlins@latest` |
| Java demos | JDK 17+, Maven 3.9+, Gradle 8+ |
| Python demo | Python 3.10+, `pip install mutmut pytest` |
| TypeScript demo | Node.js 20+ (the demo installs its own packages) |
| Rust demo | Rust stable, `cargo install --locked cargo-mutants` |

```sh
make demo                    # every example
scripts/demo.sh go           # one example; KEEP=1 keeps the temporary repository
make self-check              # mutation-test this repository with itself
```

## Open a pull request

Create a branch in your fork and open a pull request into `main`. If you have
write access, you can use a branch in this repository. Fill in the pull
request template with what changed and how you tested it.

GitHub requires a pull request, passing CI and security checks, and resolved
review conversations before a change can merge. The maintainer reviews
contributions and approves workflow runs from outside contributors after
reviewing the changes that CI will execute.

## What a change needs

- **Tests.** Every behaviour change comes with a test that fails without it.
  Adapter changes are tested against a report recorded from the real tool
  (see below), not against a hand-written guess of its format.
- **Green checks.** `make test` and `make lint` pass. CI also runs every demo
  on Linux and the unit tests on macOS.
- **Safe workflows.** GitHub Actions are pinned to a full commit with the
  version in a comment, and tokens get only the rights a job needs. The
  Security workflow checks this with zizmor and actionlint, and the Go code
  with `govulncheck` (`make vuln`).
- **No regression in the self-check.** If you add code, run `make self-check`
  and add tests for any new escaped mutant that is not equivalent. Say in the
  pull request which escaped mutants you left and why.
- **Honest output.** A result the tool cannot trust is an engine failure with
  a reason and a fix, never a score. Keep it that way.
- **Docs.** Update the README, `docs/usage.md`, `site/index.html` and
  ARCHITECTURE.md when behaviour, flags or supported setups change, and add a
  line to CHANGELOG.md. `make docs` checks the links between them.

Keep pull requests small and focused. Write commit messages that say what
changed and why, in the imperative ("Scope mutmut runs to changed functions").

## How the tests are organised

| Where | What |
| --- | --- |
| `internal/*/..._test.go` | Unit tests next to the code they test. |
| `internal/engines/*/testdata/` | Reports recorded from real runs of each tool on the examples. `Parse` is tested against these. |
| `internal/engine/enginetest` | A fake executor that records commands and writes recorded reports where the tool would, plus helpers for temporary git repositories. |
| `internal/report/testdata/*.golden` | The exact Markdown the agent reads. Run `go test ./internal/report -update` after an intended wording change and review the diff. |
| `docs/demo.svg` | The README animation, written by `python3 scripts/demo_svg.py > docs/demo.svg`. |
| `site/index.html` | The website, one file with no scripts. Open it in a browser to see a change; the Site workflow publishes it from `main`. |
| `examples/<language>/` | `base/`, `change/` (new code with a weak test) and `agent-fix/` (a real test). `scripts/demo.sh` runs them end to end. |

### Recording a new tool report

When a tool's output format changes, or you add an adapter:

1. Run the tool on the matching example (`KEEP=1 scripts/demo.sh <language>`
   prints the temporary directory).
2. Copy the report it wrote into the adapter's `testdata/`.
3. Update the `Parse` test to match what the tool really reported.

## Adding a language

Follow "Adding a language" in [ARCHITECTURE.md](ARCHITECTURE.md). In short:
an adapter in `internal/engines/<name>/`, registered in `engines.All`, tested
against a recorded report, with an example and a demo that shows escaped
mutants and then a passing re-check.

## Releasing

Releases happen by themselves. When every CI job has passed on `main`,
`scripts/next-version.sh` decides whether the commit is a release:

| What was merged | What is released |
| --- | --- |
| A new version heading at the top of CHANGELOG.md, such as `## v0.2.0` | That version. Name the first release and every minor or major version this way. |
| A change to the command line tool or the GitHub Action (`cmd/`, `internal/`, `go.mod`, `action.yml`) | The next patch version. |
| Only tests, docs, examples, scripts or workflows | Nothing. |

Before the first version heading, nothing is released. The "next-version" job
in a pull request's CI run says what merging it would release.

The Release workflow then builds the binaries and tries the installer on them in
a job that can only read. A second job signs a record of where they were built,
pushes the tag, publishes the release and moves the major tag (`v0`) that the
GitHub Action uses. Last, the published release is installed on Linux and macOS
to see that it works. If it fails, fix the cause or use **Re-run failed jobs**;
it continues where it stopped.

Each release's run says how to list that version on GitHub Marketplace, which
only the owner can do, on the release page. The Action workflow tests
`action.yml` on a sample change in every language, and
`scripts/check-action.py` checks it against what Marketplace asks for.

The Release workflow also packs all six binaries into the `npm-package`
artifact and tests it offline. To automate future releases, configure npm trusted
publishing for `visparashar/bugdecoy` and `release.yml`, then set the GitHub
Actions repository variable `NPM_PUBLISH` to `true`. Prereleases use the
`next` tag.

If npm is missing the latest stable GitHub release, run **Release** on
`main` with that tag and select **Publish only to npm**. This verifies
and packages the existing archives without rebuilding or moving tags.

To release by hand, including pre-releases such as `v0.2.0-rc.1`, use
**Actions > Release > Run workflow** on `main` and type the version.

Actions are updated by Dependabot. The other tools the workflows install
(Gremlins, mutmut, pytest, cargo-mutants, golangci-lint, GoReleaser, zizmor,
actionlint and govulncheck) have their versions written in the workflows and
are updated by hand.

## Reporting problems

Use the [issue forms](https://github.com/visparashar/bugdecoy/issues/new/choose)
for bugs, feature requests and questions. For a bug, include the command,
the tool's version (`bugdecoy version`), the engine's version and relevant
report excerpts. Remove credentials and private source code before posting.
If the problem is on a public repository, include the commit and base you ran
on. Follow the [security policy](SECURITY.md) to report vulnerabilities
privately.

## Licence

By contributing you agree that your contribution is licensed under the
Apache License 2.0, the licence of this project.
