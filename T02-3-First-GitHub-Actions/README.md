# T02-3: First GitHub Actions

## Overview
Automated CI for Bash scripts using GitHub Actions.

## Workflow
- Runner: ubuntu-latest.
- Push: Runs on main when Linux project files or shell.yml change.
- Pull Request: Runs on every PR targeting main without path filtering.

## Jobs
- ShellCheck: Validates all shell scripts.
- Smoke: Executes health-check.sh directly and verifies exit code 2.

## Path Filtering
Path filtering is applied only to push events.
Pull requests are not filtered to prevent required status checks from remaining pending.

## Test Results
- First run: Intentional SC2086 warning.
- Second run: Both jobs passed after fixing the warning.

## Branch Protection
- Required check: shellcheck.
- Required check: smoke.

## Bonus Features
- Path filtering for push events.
- Workflow status badge in the main README.

## CI Evidence
- [Failed run - SC2086](https://github.com/sim0nzy/tecso-internship-sim0nzy/actions/runs/46170361669)
- [Successful run - Both jobs passed](https://github.com/sim0nzy/tecso-internship-sim0nzy/actions/runs/46171186255)
