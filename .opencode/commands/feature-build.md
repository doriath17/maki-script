---
description: Implement a single Task Group from a feature plan
agent: build
---

## Context

Read @specs/$1/requirements.md, @specs/$1/plan.md, and @specs/$1/validation.md.

## Goal

Implement ONLY Task Group $2 from `specs/$1/plan.md` and mark the completed items in `specs/$1/validation.md`.

## Constraints

- Do NOT implement later Task Groups or modify unrelated files.
- Do NOT run `git commit` or any other git write command; only suggest the commit message.
- Check off (`[x]`) only validation items you actually verified with a command or code inspection while implementing Task Group $2.
- Leave items for later Task Groups, unperformed manual checks, and unverifiable items unchecked.
- Only change checkbox state in `validation.md`; do not rewrite its criteria.
- Stop as soon as Task Group $2 is complete and its applicable validation items are marked.

## Expected Output

- Short summary of which files you changed.
- Validation checkboxes marked in `validation.md`, with how each was verified.
- Any applicable checks left unchecked.
- A suggested Conventional Commit message (in a code block, ready to copy) covering the changes made in Task Group $2.
