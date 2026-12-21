# Maki Specification Workflow

## Sources of truth

The [README](../README.md) is the working language definition, and the documents under `specs/` define the product's purpose, boundaries, technical constraints, delivery order, and conventions. Together they are the sources of truth. Implementation must not silently diverge from them.

## Changing behavior

A behavior change follows this flow:

1. Identify the affected README, `specs/` document, or convention document.
2. Update the documentation first or alongside the implementation, recording deliberate decisions rather than leaving a silent gap.
3. Update or add the relevant unit, fixture, or integration tests, including diagnostics and error paths.
4. Run `scripts/check.sh` and any applicable validation checklist.

Contradictions between documents are resolved by an explicit document update, never by assuming that one document overrides another.

## Scope and feature specifications

Behavior outside V1 is parked as post-V1 rather than inserted into a phase.

Dated feature specifications use the layout `specs/YYYY-MM-DD-<feature-name>/` and contain:

- `requirements.md`
- `plan.md`
- `validation.md`

## Phase 0 status

In Phase 0 this workflow is documentation-only. No CI enforcement, PR template, or automated documentation check is added.
