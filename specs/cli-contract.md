# Maki V1 CLI Contract

## Status in Phase 0

This document defines the planned V1 command-line contract for the `maki` executable. It is documentation only in Phase 0: no part of this contract is implemented yet. The Phase 0 placeholder stub in `cmd/maki` is the declared exception; it ignores its arguments, writes `maki: not implemented` followed by a newline to stderr, writes nothing to stdout, and exits with status 1. Later phases replace the stub with the behavior described here.

The CLI owns command-line invocation, script arguments, process streams, and the process exit status. It does not define language syntax or system built-ins; those are specified by the [README](../README.md) and the other `specs/` documents. V1 supports Linux only and ships as the single `maki` executable.

## Invocation forms and option handling

### Help

- `maki -h` and `maki --help` request help when they appear before the script path.
- Help prints usage to stdout, exits with status 0, and runs no script.
- Help flags are recognized only before the script path. Once the script path has been consumed, `-h`, `--help`, and every other token are passed to the script verbatim as script arguments.

### Running a script

The normal invocation form is:

```text
maki [--] <script> [script-args...]
```

- `--` ends CLI option processing before the script path and allows a script path that begins with `-`.
- The first non-option token before the script path is consumed as the script path.
- Every token after the script path is passed to the script verbatim, including option-like tokens and `--`.
- No script path, an unknown option before the script path, or a missing or unreadable script path produces a diagnostic on stderr and exit status 2. A missing script path includes invoking `maki` with no arguments.

## Streams and environment

- A script inherits stdin, stdout, stderr, and the environment of the `maki` process.
- Help output is written to stdout.
- CLI usage and script-path diagnostics and script runtime diagnostics are written to stderr.

## Exit statuses

| Status | Meaning |
| --- | --- |
| `0` | Normal script completion or help. |
| `1` | Script runtime failure, with a diagnostic on stderr. |
| `2` | CLI usage error or script-path error, with a diagnostic on stderr. |
| `0–255` | An explicit script exit status is used directly as the process exit status. |
