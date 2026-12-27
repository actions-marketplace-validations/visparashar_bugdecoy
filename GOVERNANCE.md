# Governance

bugdecoy is maintained by one person, Vishal Parashar
([@visparashar](https://github.com/visparashar)), who reviews and merges every
change, makes the releases and handles security reports.

**How decisions are made.** Small changes are decided in the pull request.
Anything that changes what a passing `verify` means, the exit codes, the report
format or the list of supported languages starts as an issue, so that people
who depend on it can comment first. The maintainer decides, and says why.

**What does not change.** A result the tool cannot trust is reported as "No
result", never as a score, and `verify` passes only on proof. A change that
weakens either is not accepted.

**Versions.** Releases follow [Semantic Versioning](https://semver.org). Before
1.0, a minor version may change behaviour; CHANGELOG.md says so when it does.

**More maintainers.** People who send good changes and helpful reviews over
time may be invited to help maintain the project.
