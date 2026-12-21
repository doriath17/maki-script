# Maki Diagnostic Quality Bar

## Purpose and scope

This document defines the binding quality bar for Maki syntax, semantic, runtime, and CLI diagnostics. Exact message wording and rendering are settled when each diagnostic is implemented; this quality bar applies to every diagnostic regardless of how it is rendered.

Diagnostics are written to stderr. Operational failures are reported as language or CLI diagnostics, never as raw Go panics or stack traces. A Go panic is an implementation defect.

## Source diagnostics

Syntax and semantic diagnostics describe problems in a script's source code. Every source diagnostic must:

- identify the script path and a 1-based line and column;
- explain the violated rule or invalid construct clearly;
- preserve useful detail from the tool or system where relevant; and
- offer an actionable correction where practical.

## Runtime diagnostics

Runtime diagnostics describe failures while executing a script. Every runtime diagnostic must:

- identify the failed operation;
- identify the script location where available;
- explain the cause clearly;
- preserve useful system or tool detail, such as the failing command, path, or error output; and
- offer an actionable correction where practical.

## CLI diagnostics

CLI usage and script-path errors must:

- identify the offending input, such as an unknown option or unusable script path;
- explain the cause clearly; and
- show the correct usage.

CLI diagnostics are written to stderr and do not run a script.

## Consistency and testing

Diagnostic wording is deterministic and covered by tests. Changes to wording are deliberate and accompanied by updated tests and documentation where applicable. Every diagnostic states the cause clearly, retains useful system or tool detail, avoids raw Go panics and stack traces, and offers an actionable correction where practical.
