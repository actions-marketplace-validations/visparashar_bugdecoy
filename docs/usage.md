# Using bugdecoy

Everything about the commands, what a pass means and what the report can and
cannot say. The [README](../README.md) has the short version.

## Commands

```sh
bugdecoy run                  # compare with origin/main (or --base <ref>) and save a baseline
bugdecoy verify               # re-run the same mutants and compare with the baseline
bugdecoy changed              # show the changed lines and which engine owns each file
bugdecoy run --format json    # machine-readable output; markdown prints the agent report
bugdecoy run --engines java   # limit to some engines (java, go, python, js, rust)
bugdecoy run --engine-arg pit=-Dthreads=4   # pass an option to one engine's tool
```

`run` defaults to comparing with `$GITHUB_BASE_REF` in GitHub Actions, then
`origin/main`, `origin/master`, `main` or `master`. Use `--base HEAD` to check
only uncommitted changes.

## Inspect the last run

`bugdecoy explain` shows each unaccepted escape, the mutation, why it went
undetected and a suggested test. For simple integer comparisons it suggests
values on either side of the threshold and at equality. Check expected
behaviour against the specification.

`bugdecoy blindspots` lists changed line ranges with no reported mutant.
Each changed line in a file owned by a selected engine counts once, even
when several mutants start there. This includes comments and blank lines.
A reported mutant counts even if skipped. Engine failures can leave gaps.
Use this alongside the mutation score. Neither measure proves correctness.

Both commands read the saved run report without running tests. They accept
`-C` and `--format text|markdown|json`. They do not reflect subsequent
edits or verification runs. JSON flags incomplete results with `incomplete`.

## Agent Guard

```sh
bugdecoy run --guard
bugdecoy explain
bugdecoy blindspots
# Add tests.
bugdecoy verify --guard
```

A guarded baseline stores file and test-line hashes locally. Verification
automatically enforces the guard for that baseline. Passing `--guard` to
verify also rejects a missing snapshot. Guard findings fail verification
with exit 2, with incomplete engine results taking precedence (exit 3).

The guard checks tracked and non-ignored untracked source files in the
supported languages and protects `.bugdecoy-accepted`. It allows new tests
and requires existing nonblank test lines to remain in order. It flags
increases in lines matching common skip, focus and mock patterns. Review
legitimate refactors or new mocks before starting a fresh guarded run.

This is a heuristic for test additions. File naming determines which files
are tests. Inline Rust tests in production files count as production edits.
Comments can trigger matches and inserted code can change behaviour without
editing existing assertions. The guard cannot prove assertion strength or
protect against someone replacing the local baseline.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Done. With `run`, escaped mutants do not fail unless `--fail-on-escaped` is set. |
| 1 | Usage error or the tool itself failed. |
| 2 | Mutants escaped (`run --fail-on-escaped`), or `verify` did not pass. |
| 3 | An engine could not run, or could not check every changed file, so the result is incomplete. |

## What `verify` counts as a pass

Every mutant that escaped must now be caught by a test, and no new one may
escape. A mutant that has merely disappeared, because its code was edited,
reverted or deleted, fails the re-check: nothing shows that a test would have
caught it. If the code was meant to change, `bugdecoy run` checks the new
code and starts from there. Mutants of an engine left out with `--engines`
count as not re-checked.

If the baseline had an engine failure, `verify` also needs results for the
files that failure left unchecked. If those files are out of scope because
the changes were intentionally removed, use `bugdecoy run` to start a new
baseline.

## Mutants no test can catch

Some mutants do not change what the code does, so no test can catch them
(*equivalent mutants*). List them in `.bugdecoy-accepted` at the project
root and commit it. Each line is the mutant's key from the report and the
reason:

```text
# Reviewed like code: each line is an exception to the check.
3f2a9c41d07e  the third clause already rules out Object.prototype
```

Accepted mutants no longer fail `run --fail-on-escaped` or `verify` and are left
out of the score, but every report still lists them with their reasons. An agent
may propose a line; review it in the pull request like any other change.

## Warnings

Mutants are made from code that exists, so some changes cannot show up as an
escaped mutant. `run` and `verify` name them in a warning, without changing the
exit code:

- production code that was deleted, such as a removed check,
- test files with fewer lines of code than before,
- generated Go files, which are left out,
- mutants on the changed lines that an engine chose to skip.

## A score you can trust

If an engine cannot run (it is not installed, the tests fail without any
mutation, the build breaks), you get **"No result"** with the cause, the fix
and the end of the log, and exit code 3. You never get a 0% that really means
"nothing ran". The same goes for a changed file the engine skipped, such as
Python code outside mutmut's `source_paths`: the report names it instead of
letting it pass for clean.

## Options for one engine

`--engine-arg ENGINE=ARGUMENT` (repeatable) adds an argument to that engine's
own command. The engines are `pit`, `gremlins`, `mutmut`, `stryker` and
`cargo-mutants`; a language name such as `java` or `rust` works too. For
example, to leave out a test that fails only inside PIT:

```sh
bugdecoy run --engine-arg pit=-DexcludedTestClasses=com.example.FlakyTest
```

`verify` reuses the arguments of the run it compares with.

## Files

| File | What it is |
| --- | --- |
| `.bugdecoy/report.md` | The task list for the last `run`. |
| `.bugdecoy/report.json` | The same as data. |
| `.bugdecoy/baseline.json` | What `verify` compares with. |
| `.bugdecoy/verify.md` | The result of the last `verify`. |
| `.bugdecoy-accepted` | Mutants no test can catch, each with a reason. Commit this one. |

`.bugdecoy/` ignores itself in git, so nothing in it ends up in a commit.
