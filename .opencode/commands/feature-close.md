---
description: Verify validation.md and prepare feature branch for merge
agent: build
---

## Context

All Task Groups for `$1` are implemented on the current feature branch.
Read @specs/$1/validation.md.

## Goal

Ensure every checkbox in `validation.md` is marked `[x]`, including manual checks, then prepare the branch for merge.

## Constraints

- Do NOT run checks, mark checkboxes, fix code, or modify files; `feature-build` checks items off as each Task Group is completed.
- If ANY checkbox remains unchecked, STOP immediately and list all remaining items. Do NOT commit, merge, check out, or delete the branch.
- Do NOT run `git merge`, `git checkout`, or delete the branch automatically (wait for my confirmation).

## Expected Output

- Confirmation that every item in `validation.md` is marked `[x]`, or a list of unchecked items blocking close.
- Short summary of merge readiness before I commit and merge with `--no-ff`.
- A suggested final Conventional Commit message (in a code block, ready to copy) covering the changes on the feature branch, if every item is marked `[x]`.
