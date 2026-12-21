# Maki Mission

## Core purpose

Maki exists to make writing a build, system, or automation script pleasant. It is a small, readable, statically typed language that executes directly from a single binary, without project scaffolding or a runtime to deploy.

Maki should fit where a developer would otherwise write a Bash script or invent a small CMake helper for a C++ project. It orchestrates existing tools; it does not replace the compiler, build tools, or system commands it invokes. Its value is not a larger feature set than a shell, but clearer code, static protection against simple mistakes, and errors that explain themselves.

## Target user

Maki is for a Linux developer or technical user who:

- is comfortable with a terminal, files, processes, and environment variables;
- writes personal or local build, system, and automation scripts;
- wants scripts that are easier to read, change, and diagnose than an equivalent shell script;
- values predictable behavior, fast setup, and concise static types more than metaprogramming, extensibility, or ecosystem breadth;
- is not expected to be a language designer or compiler engineer.

The primary motivating workflow is a local C++ build script. General system and automation scripting is equally in scope.

## What V1 must make possible

V1 succeeds when its intended user can:

- run a `.maki` script through the standalone `maki` CLI with no language runtime or service to install;
- express scripts directly at the top level using the V1 declarations, statements, expressions, and types;
- invoke external commands, inspect or update the environment, receive script arguments, read and write files, discover matching paths, and exit with an explicit status;
- let a failing operation stop the script with a clear diagnostic, or provide a deliberate fallback value where the language permits it;
- understand syntax, type, and runtime failures from diagnostics that identify the relevant source location and the failed operation where available;
- learn the language from the README and from documented, realistic examples.

V1 does not need to outperform a shell in every situation. It must make ordinary build and automation scripts easier to reason about without adding a deployment burden.

## Explicit non-goals for V1

The following are excluded from V1 acceptance, even if they could be useful later. They are not permanent prohibitions; each would require an explicit scope and specification change.

- **General-purpose application development.** Maki is not intended for services, graphical applications, large software systems, or reusable third-party libraries. Scripts are finite, command-line-driven processes.
- **Drop-in Bash or CMake compatibility.** Maki is an alternative for new or ported scripts, not an interpreter for existing Bash or CMake files and not a replacement for a full build system.
- **Hosts other than Linux.** Linux process, path, environment, and exit-status behavior is the only supported behavior in V1.
- **A stable embedding API.** The product surface is the `maki` CLI and the language it executes. Internal Go packages may change without a compatibility promise.
- **Sandboxing, permissions, or policy enforcement.** Maki does not mediate access to files, commands, the environment, or the network. It provides no approval prompts, privilege separation, or resource policy. Fail-fast behavior is a correctness feature, not a security boundary.
- **Transactional or reversible effects.** Maki does not provide rollback, snapshots, atomic multi-file updates, or undo for commands and filesystem changes. A script is responsible for the effects it makes.
- **Package management and a module ecosystem.** V1 has no dependency resolver, package registry, or import/module system beyond what the language definition specifies.
- **An editor and developer-tool suite.** A language server, formatter, debugger, and REPL are not V1 product deliverables.
- **Features parked as post-V1 in the README.** String interpolation, command execution with argument lists, live output streaming, additional filesystem primitives, and custom failure helpers are not V1 commitments.

## Trust and data safety

Maki scripts are trusted local software. They run with the authority of the user who invokes them and may intentionally change files, alter the environment of child processes, and run commands with the same access as that user. Failing loudly and supporting explicit fallbacks reduce accidental damage and surprises; they do not make a script safe to run from an untrusted source.

## Working specification

The [README](../README.md) is the working language definition. It is not frozen during V1: implementation can expose ambiguities or awkward corners that justify refinement. Such changes must be intentional and recorded in the specification before or alongside the behavior they change. Silent divergence between the specification and the implementation is not acceptable.

The documents in `specs/` define the product's purpose and boundaries (`mission.md`), its technical constraints (`tech-stack.md`), and its delivery order (`roadmap.md`). When they disagree with one another or with the README, the disagreement is resolved by an explicit document update rather than by assuming one document overrides the others.
