# bugdecoy

[![CI](https://github.com/visparashar/bugdecoy/actions/workflows/ci.yml/badge.svg)](https://github.com/visparashar/bugdecoy/actions/workflows/ci.yml)
[![Security](https://github.com/visparashar/bugdecoy/actions/workflows/security.yml/badge.svg)](https://github.com/visparashar/bugdecoy/actions/workflows/security.yml)
[![CodeQL](https://github.com/visparashar/bugdecoy/actions/workflows/codeql.yml/badge.svg)](https://github.com/visparashar/bugdecoy/actions/workflows/codeql.yml)
[![Release](https://img.shields.io/github/v/release/visparashar/bugdecoy)](https://github.com/visparashar/bugdecoy/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/visparashar/bugdecoy.svg)](https://pkg.go.dev/github.com/visparashar/bugdecoy)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)

**Coverage tells you your code ran. bugdecoy tells you whether your tests would
catch a bug.**

It plants small bugs in the lines a change touched and shows which ones your
tests miss. It hands those to your coding agent as tasks, and once the agent
has added tests, it checks the same bugs again.

![bugdecoy finds four mutants the tests missed; after the coding agent adds a real test, verify passes](docs/demo.svg)

Works with Java, Kotlin, Go, Python, JavaScript, TypeScript and Rust, through
each language's established mutation engine. It is a single binary with no telemetry.

[Quick start](#quick-start) · [With a coding agent](#with-a-coding-agent) ·
[In CI](#in-ci) · [Languages](#supported-languages) ·
[Full usage](docs/usage.md) · [Real-project results](VALIDATION.md) ·
[Security](#security) · [Contributing](CONTRIBUTING.md)

Use `bugdecoy explain` for suggested test cases and `bugdecoy blindspots`
for changed lines without reported mutants. Start with `bugdecoy run --guard`
to [check for changes to existing tests and production code](docs/usage.md#agent-guard)
during verification.

## Quick start

### npm and npx

With Node.js and npm, run [bugdecoy](https://www.npmjs.com/package/bugdecoy) without a global install. You still need
your [language's mutation engine](#supported-languages).

```sh
npx bugdecoy engines
npx bugdecoy run
# Strengthen the tests, then check the same changes again.
npx bugdecoy verify
```

To pin the CLI in your project, run `npm install --save-dev --save-exact bugdecoy`
and commit the lockfile. Keep using `npx bugdecoy` in that project.
For a global `bugdecoy` command, use `npm install -g bugdecoy`.

The package includes the native binaries for macOS, Linux and Windows on
x64 and arm64. It needs no Go toolchain or install scripts.

### Go and prebuilt binaries

With Go, install the CLI globally.

```sh
go install github.com/visparashar/bugdecoy/cmd/bugdecoy@latest
```

Then, in a repository with a change on a branch or not yet committed:

```sh
bugdecoy engines     # is your language's mutation engine installed?
bugdecoy run         # which bugs would the tests miss on the changed lines?
# add the tests that .bugdecoy/report.md asks for, then:
bugdecoy verify      # do they catch those bugs now?
```

Without Go, on Linux or macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/visparashar/bugdecoy/main/install.sh | sh
```

The script checks the download against the release's checksums. Prebuilt
binaries and the GitHub Action start with release v0.1.0. Windows binaries are
on the [releases page](https://github.com/visparashar/bugdecoy/releases), but
Windows is untested.

## Why

Coding agents write code and the tests for it. Those tests often call the code
without checking what it does:

```java
@Test
void totalIsPositive() {
    assertTrue(new PriceCalculator().total(12, 5.0) > 0);   // passes, 100% line coverage
}
```

If `quantity >= 10` became `quantity > 10`, or the discount `* 0.9` became
`/ 0.9`, this test would still pass. Mutation testing makes exactly those small
changes and runs your tests against each one. A change that no test notices is
a bug that no test would notice either.

Tools for this have existed for years, but on a whole project they take hours
and write reports for people. bugdecoy fits the way code is written now:

1. **Only the change.** It mutates the lines your branch changed, committed or
   not. Most runs on [real projects](VALIDATION.md) took under two minutes.
2. **A task list, not a dashboard.** Each escaped mutant becomes a short item:
   the line, the change, why the tests missed it and the test that would catch
   it.
3. **Proof, not opinion.** `bugdecoy verify` runs the same mutants again. A test
   either fails on a mutant or it does not.

## What you get

```console
$ bugdecoy run
4 of 5 mutants on the changed lines escaped the tests
Score on changed lines: 20% (1 of 5 detected)
  src/main/java/com/example/pricing/PriceCalculator.java:16  Replaced double multiplication with division
  src/main/java/com/example/pricing/PriceCalculator.java:17  changed conditional boundary
  src/main/java/com/example/pricing/PriceCalculator.java:17  negated conditional
  src/main/java/com/example/pricing/PriceCalculator.java:18  Replaced double multiplication with division

Agent-ready report: .bugdecoy/report.md
After adding tests, run: bugdecoy verify
```

One item from `.bugdecoy/report.md`:

```markdown
### 2. `src/main/java/com/example/pricing/PriceCalculator.java:17` (survived)

- **Code:** `if (quantity >= 10) {`
- **Change:** changed conditional boundary
- **In:** `PriceCalculator.total`
- **Why the tests missed it:** 1 test ran this line and still passed with the change in place: `PriceCalculatorTest.totalIsPositive()`.
- **Test to add:** Add a test at the exact boundary of this comparison: for `x >= 10`, call it with 9, 10 and 11 and assert the result of each.
```

After the agent writes a real test:

```console
$ bugdecoy verify
Re-check passed: 4 of 4 escaped mutants are now caught
Now caught: 4, still escaping: 0, newly escaping: 0, no longer present: 0
```

If an engine cannot run, you get "No result" with the cause and the fix, never
a 0% that really means nothing ran. [docs/usage.md](docs/usage.md) explains the
commands, exit codes, what `verify` counts as a pass and how to accept a
mutant that no test can catch. The full output for every language is in
[docs/demo-output](docs/demo-output).

## With a coding agent

Add this to your `CLAUDE.md`, `AGENTS.md` or equivalent:

```markdown
After changing code and its tests, run `bugdecoy run`. For every item in
`.bugdecoy/report.md`, add or strengthen a test that fails on the described
change. Do not change production code to make an item disappear and do not
weaken existing tests. If no test can catch a change, add its key and the
reason to `.bugdecoy-accepted` and tell me. Then run `bugdecoy verify` and
repeat until it passes.
```

Or give the agent the tools directly over the Model Context Protocol. For
Claude Code:

```sh
claude mcp add bugdecoy -- bugdecoy mcp
```

You can also register it without a global install
with `claude mcp add bugdecoy -- npx -y bugdecoy mcp`.

Any MCP client can run `bugdecoy mcp` as a stdio server. It offers two tools:
`mutation_check` (with optional `base` and `engines`) and `mutation_verify`.

## In CI

```yaml
# .github/workflows/mutation.yml
on: pull_request              # not pull_request_target: this runs the pull request's code
permissions:
  contents: read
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
          fail-on-escaped: "true"
```

The report is written to the job summary. With `comment: "true"` and the
permission `pull-requests: write` it is also kept on the pull request, as one
comment that later runs update. [docs/action.md](docs/action.md) has every input
and output, and [examples/github-workflow.yml](examples/github-workflow.yml) sets
up each language.

## Supported languages

| Language | Engine | How the run is scoped | Setup your project needs |
| --- | --- | --- | --- |
| Java, Kotlin (Maven) | [PIT](https://pitest.org) | changed methods (Java) or classes (Kotlin), then changed lines | none: the JUnit 5 plugin is added on the command line |
| Java, Kotlin (Gradle) | [PIT](https://pitest.org) via gradle-pitest-plugin | changed methods (Java) or classes (Kotlin), then changed lines | none: the plugin is applied by a temporary init script |
| Go | [Gremlins](https://github.com/go-gremlins/gremlins) | changed lines (native `--diff`) | `gremlins` on `PATH` |
| Python | [mutmut](https://github.com/boxed/mutmut) 3 | changed functions, then changed lines | `mutmut` and `pytest` installed; `[tool.mutmut]` if your code is not in `src/` or a top-level package |
| JavaScript, TypeScript | [StrykerJS](https://stryker-mutator.io) | changed line ranges (native `--mutate file:a-b`) | `@stryker-mutator/core` and your runner plugin as dev dependencies |
| Rust | [cargo-mutants](https://mutants.rs) | changed lines (native `--in-diff`) | `cargo install cargo-mutants` |

Your build files are never edited. For Java, if PIT stops because classes
compiled on another branch are still in the build output, bugdecoy runs
the build once more from clean, which deletes `target/` (Maven) or `build/`
(Gradle) as `mvn clean` or `gradle clean` would, and says so in its output
and the report. Several languages in one repository work:
every engine whose files changed runs, and their results are merged.

## How it differs

| | Scope | Mutants | Agent hand-off | Re-check | Languages |
| --- | --- | --- | --- | --- | --- |
| PIT, Stryker, mutmut, … on their own | whole project (some can narrow it) | real engine | report for people | run again and compare by hand | one each |
| [Mutahunter](https://github.com/codeintegrity-ai/mutahunter) | no diff mode documented | generated by an LLM | not documented | not documented | many ("language agnostic") |
| [MutantGate](https://github.com/luckystore1/mutantgate) | changed lines | Stryker | yes (MCP; fix prompts in a paid tier) | rescan | JS, TS |
| [Chaos-MCP](https://github.com/AraneaDev/Chaos-MCP) | changed lines | Stryker, cosmic-ray, cargo-mutants, Infection | yes (MCP) | yes | JS, TS, Python, Rust, PHP |
| [brakecheck](https://github.com/btsouth/brakecheck) | changed lines | its own Tree-sitter mutator | MCP, Claude Code hook | implied | JS, TS, Python, Go, Rust |
| **bugdecoy** | changed lines | real engine per language | Markdown report, JSON, MCP | `verify`, matched by stable keys | Java, Kotlin, Go, Python, JS, TS, Rust |

What `bugdecoy` adds over those: Java and Kotlin with Maven and Gradle and no
build changes, Go through Gremlins, one static binary, and a re-check that
recognises the same mutant after lines move.

Mutahunter takes a different approach: an LLM writes the mutants. That can
produce more realistic bugs, but the mutants vary between runs and each run
costs API calls. `bugdecoy` uses deterministic engines, so the same code gives
the same mutants, and `verify` can prove that a specific mutant is now killed.

## Limitations

- Mutation testing needs a green test suite. If tests fail without any
  mutation, the engine reports that and `bugdecoy` shows it as a failed engine.
- Java is scoped by method and Python by function before the line filter,
  falling back to the whole class or module when a file cannot be
  understood. Kotlin is scoped by class, so a one-line change in a large
  Kotlin class still pays for that class's mutants.
- mutmut runs the tests inside its own process. Projects whose tests
  depend on process-wide state can fail its clean run, and Click cannot be
  checked this way because mutmut itself uses Click (see VALIDATION.md).
- Gremlins has a small set of mutation operators; some Go changes produce no
  mutants at all, which the report says plainly.
- An *equivalent mutant* changes the code without changing its behaviour, so
  no test can kill it. Engines avoid most of them; accept the rest
  [with a reason](docs/usage.md#mutants-no-test-can-catch).
- Deleted code and shorter tests only give a [warning](docs/usage.md#warnings), based on
  counting lines. A test weakened without getting shorter gives none.
- The GitHub Action installs the newest Go and leaves it on the `PATH` for the
  steps after it, because Gremlins needs a recent release.
- Windows is untested. Cancelling a run there stops the engine but not the
  processes the engine started.

## Security

bugdecoy runs your project's build and tests, so run it only on code you would
test yourself. It has no telemetry, no network code and no third-party Go
dependencies. Releases come with checksums, a list of contents and a signed
record of where they were built. [SECURITY.md](SECURITY.md) has the details,
shows how to check a download and says how to report a problem privately.

## Contributing

The most useful report is a real project where bugdecoy breaks or misleads you.
[CONTRIBUTING.md](CONTRIBUTING.md) says how to build, test and send a change, and
[ARCHITECTURE.md](ARCHITECTURE.md) how the code is organised and how to add a
language. The tool [tests its own tests](VALIDATION.md#the-tool-on-itself).

Next on the list, and votes are welcome as issues:

- Run the test suite on Windows in CI.
- Scope Kotlin runs by function, as Java and Python already are.
- More engines, if people ask for them: Infection for PHP, Stryker.NET for C#.

[SUPPORT.md](SUPPORT.md) says where to ask for help, [GOVERNANCE.md](GOVERNANCE.md)
who decides, and everyone follows the [code of conduct](CODE_OF_CONDUCT.md).

## License

[Apache License 2.0](LICENSE).
