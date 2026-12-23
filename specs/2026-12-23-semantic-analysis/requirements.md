# Semantic Analysis — Requirements

## Scope

Extend the existing `internal/resolver/` package to complete Phase 1: resolve every valid program into a fully typed representation and reject every statically invalid program before execution.

When complete, the resolver produces a `TypedProgram` containing typed AST wrappers that attach `TypeId` and `SymbolId` references to every expression and statement node. The interpreter will consume this `TypedProgram` directly with no further name or type resolution.

## What already exists

- `TypeRegistry` — resolves type declarations (primitives `Int`/`Bool`/`String`, user-defined structs, `Vec(T)` interning), handles deduplication, reserved-name checks, and parser-poisoned type nodes.
- `SymbolRegistry` — registers function signatures and their parameters, handles deduplication between functions and reserved global names.
- `resolve_error.go` — 7 diagnostic tags (duplicate type/field/function/parameter, reserved type/global name, unknown type) with tested message formatting.
- `reserved_names.go` — reserved-name table shared between type and value namespaces.

## Key decisions

| Decision | Rationale |
|---|---|
| Single global value namespace for `let` and `def` | README says "funzioni e variabili top-level condividono il namespace globale dei valori." A top-level `let x` and `def x()` conflict—whichever comes second is a semantic error. |
| Shadowing always allowed | Inner blocks may reuse outer names without a diagnostic. Simpler mental model for script authors; consistent with Go. |
| `TypedProgram` with typed AST wrappers in the resolver package | Each expression and statement gets a wrapper type (`TypedExpr`, `TypedStmt`, etc.) carrying resolved `TypeId` and `SymbolId` references. The original AST nodes are embeded, not rewritten. |
| Empty `[]` allowed where type context exists | `let x Vec(T) = []` requires the annotation. But `f([])` or `T { field = [] }` are valid when the parameter/field type is already annotated. Only bare `[]` without a surounding type expectation is an error. |
| Single entry-point function for remaining analysis | `Resolve(program, src) (*TypedProgram, []Diag)` takes the already-resolved type and symbol registries and a parsed AST, then walks statements and expressions in a single interleaved pass to resolve scopes, infer types, and type-check. |
| Poisond ASTs produce a `TypedProgram` with a poison type marker | An AST containing `ast.ErrorExpr` nodes does not block `TypedProgram` output. Poisoned expressions carry a sentinel type. The contract that prevents execution of invalid programs is enforced by parser diagnostics, not by a nil `TypedProgram`. |

## Scope of static rules

### Already implemented
- Type declaration deduplication and reserved-name checks
- Struct field resolution and field-name deduplication
- Function signature registration and parameter-name deduplication
- Global reserved-name enforcement (`print`, `cmd`, `env`, `set_env`, `args`, `exit`, `fs`)
- `Vec(T)` type construction and interning

### To implement
1. **Local scope resolution**: block nesting, `let` bindings, function parameters, `for`-loop iteration variables. Identifiers resolve to the innermost enclosing scope.
2. **Built-in symbol registration**: `print`, `cmd`, `env`, `set_env`, `args`, `exit`, and `fs` module functions registered as global symbols so the interpreter needs no name resolution.
3. **Local type inference**: `let x = expr` infers the type from `expr`. `let x T = expr` checks that `expr` has type `T`.
4. **Operator type rules**: arithmetic restricted to `Int`; `+` also on `String`; comparisons on matching `Int`/`String`/`Bool`; logical ops on `Bool`; unary `-` on `Int`, `!` on `Bool`.
5. **Expression type-checking**: every expression AST node yields a resolved `TypeId` (or poison). Literals, identifiers, calls, field access, indexing, object literals, array literals, binary/unary ops, fallback.
6. **Call argument checking**: argument count must match parameter count; each argument's type must match the corresponding parameter's type.
7. **Return type checking**: a function with a return type annotation must have `return expr` where `expr` matches the declared type. A function without a return type may only use bare `return`. No exhaustive path analysis in V1.
8. **Fallback (`else`) type compatibility**: both sides must have the same `TypeId`.
9. **Control-flow placement**: `break` and `continue` only valid inside a `for` body. `return` only valid inside a function body.
10. **Assignment compatibility**: the right-hand side of `x = expr` must have the same type as `x`'s declared/inferred type.
11. **Struct initializer checking**: field names must exist on the struct type; exactly one value per field; each value must match the field's type.
12. **Array literal typing**: all elements must have the same type; empty `[]` requires a type context (annotation or expected type from parameter/field).

## Explicit non-goals

- No execution, interpretation, or runtime behavior.
- No CLI wiring (deferred to the intermediate Phase 1.5).
- No dead-code detection beyond control-flow placement checks.
- No exhaustive return-path analysis (every code path must return). V1 only checks that `return` statements inside a typed function match the declared return type.
- No inference across function boundaries—return types remain explicit or void.
- No generics, interfaces, or type parameters.
- No implicit conversions between types (no `Int` → `String`, no numeric promotion).
- No method resolution or method call syntax beyond what the README defines.