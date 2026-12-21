---
description: Interview and create feature spec (requirements, plan, validation)
agent: plan
---

## Context

Planning: $ARGUMENTS
Read only @specs/mission.md and @specs/tech-stack.md (plus @specs/roadmap.md if needed for phase boundaries).

## Goal

Interview me to define the feature spec, then create a new directory `specs/YYYY-MM-DD-<feature-name>/` containing:

- `requirements.md`: scope, explicit non-goals, key decisions, and context.
- `plan.md`: numbered task groups in execution order.
- `validation.md`: concrete criteria and checks to verify the implementation can be merged.

## Constraints

- Do NOT write any files, create branches, or run git commands until I answer your questions and confirm.
- Ask up to 4-5 blocking or high-leverage questions per file (`requirements.md`, `plan.md`, `validation.md`). Skip a group if nothing is ambiguous.
- List your assumed defaults for minor details upfront so I only need to confirm or override them.
- Keep everything grounded in `mission.md` and `tech-stack.md`—avoid speculative features or over-engineering.

## Expected Output

- First response: a short list of assumed defaults, followed by up to 4-5 grouped questions per file (skipping any file with no ambiguities). Then stop and wait for my reply.
- After I answer: generate the three Markdown files under `specs/YYYY-MM-DD-<feature-name>/` and reply with a concise summary (max 5 bullets).
