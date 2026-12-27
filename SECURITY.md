# Security policy

## Supported versions

Only the latest release gets security fixes.

## Reporting a problem

Please do not open a public issue. Report it privately through
[GitHub's private vulnerability reporting](https://github.com/visparashar/bugdecoy/security/advisories/new).
Include:

- the version (`bugdecoy version`), your system and the engine you used,
- what an attacker controls and what they gain,
- the smallest project or command that shows it.

You should get a first answer within a week. bugdecoy is maintained in spare
time, so please allow up to 90 days for a fix before you publish the details.
Once a fix is released, the advisory is published with credit to you, unless
you prefer otherwise. There is no bug bounty.

## What bugdecoy trusts

bugdecoy runs your project's own build and tests through the mutation
engine for your language (PIT, Gremlins, mutmut, StrykerJS or
cargo-mutants), so it runs whatever code your project contains, with your
permissions. **Run it only on code you would build and test yourself.** Someone
who can change the project's code, tests, build files or `.bugdecoy/` folder
can already run code on your machine when you test it; that alone is not a
vulnerability in bugdecoy.

These would be vulnerabilities, for example:

- a file name, branch name, diff or engine report that makes bugdecoy run a
  command that building and testing the project would not run,
- bugdecoy writing outside the project, its temporary folders and the build
  folders the engines use,
- an argument to the MCP server that does more than its two tools describe,
- a download that `install.sh` accepts although its checksum is wrong,
- a pull request to this repository that can reach a token with write access.

Problems in an engine itself belong to that engine's project.

## What bugdecoy sends

Nothing: there is no telemetry and no network code in it. The engines may
download their own plugins (for example Maven fetches pitest-junit5-plugin)
from the repositories your build already uses. Reports are written to
`.bugdecoy/` in the project and quote lines of your source code, so treat them
like the code itself.

## Using it safely in CI

- Run it on `pull_request`, never on `pull_request_target`: it executes the
  code in the pull request, and `pull_request_target` would give that code
  your secrets.
- Give the job `permissions: contents: read`. Only a step that posts the
  report as a comment needs more.
- Pin the action to a commit, as with any other action:
  `uses: visparashar/bugdecoy@<commit> # v0.1.0`.

## Checking a download

`install.sh` checks every archive against the release's `checksums.txt`. To
prove that a file was built by this repository's release workflow from its own
source, download it from the releases page and use the
[GitHub CLI](https://cli.github.com):

```sh
gh attestation verify bugdecoy_linux_amd64.tar.gz --repo visparashar/bugdecoy
```

Each archive also has a list of its contents (an SBOM in SPDX format) beside
it, named `<archive>.sbom.json`.

## How this repository is protected

- The tool has no third-party Go dependencies.
- Every GitHub Action is pinned to a commit, and Dependabot proposes updates a
  week after they come out.
- CodeQL, `govulncheck`, dependency review, zizmor (for the workflows) and
  OpenSSF Scorecard run on GitHub; most of them also run every week without a
  change.
- Only two jobs can publish anything: one makes the release and one deploys the
  website. Both run nothing but GitHub's own actions and the commands written
  in the workflow. The tools that build a release run in a separate job that
  can only read.
