# Semantic Analysis — Validation

## How to verify the implementation is mergeable

### 1. Static rules — acceptance fixtures

Every static rule must have at least one positive fixture. The test:

- Parses a valid `.maki` source.
- Runs `ResolveTypes`, `ResolveFunctions`, and `Resolve`.
- Asserts zero diagnostics.
- Asserts `TypedProgram` is non-nil.
- Directly inspects the typed wrappers: at least one expression node's `TypeId` is verified, and at least one identifier's `SymbolId` is verified.

**Check**: `go test ./internal/resolver/ -run "TestAccept" -count=1` passes.

### 2. Static rules — rejection fixtures

Every diagnostic tag (existing 7 + new ~13) must have at least one negative fixture. The test:

- Parses an invalid `.maki` source.
- Runs the full resolve pipeline.
- Asserts at least one diagnostic with the expected `ResolverErrorTag` and source span.
- Asserts the diagnostic's `Span` points to the offending source location (line number check, not exact column).

**Check**: `go test ./internal/resolver/ -run "TestReject" -count=1` passes.

### 3. Integration fixtures

At least 4 integration fixtures combining multiple rules:

1. **Full build script** — types, functions, locals, shadowing, calls, operators, fallback.
2. **Shadowing chain** — 3+ nested scopes with same variable name, verifying each identifier resolves to the correct scope.
3. **Struct + Vec interaction** — struct with `Vec(T)` fields, array literals, field access, indexing.
4. **Poison isolation** — a file with one syntax error, verifying that unrelated valid expressions still resolve correctly and produce a `TypedProgram`.

**Check**: `go test ./internal/resolver/ -run "TestIntegration" -count=1` passes.

### 4. Poison tolerance

- An AST with at least one `ast.ErrorExpr` still produces a non-nil `TypedProgram`.
- Poisoned expressions carry the poison type marker.
- Expressions unrelated to the poison node resolve to their correct types.
- No cascading "undefined name" diagnostics triggered by a poisoned `let` binding.

**Check**: `go test ./internal/resolver/ -run "TestPoison" -count=1` passes.

### 5. Diagnostic tag coverage

- Every `ResolverErrorTag` constant is exercised by at least one test.
- No unused tags.
- Tag matching only: tests assert `diag.Details().(ResolverError).Tag()` equals the expected tag, not the exact message string. Message wording may evolve without breaking tests.

**Check**: A coverage report or manual audit confirms every tag is hit.

### 6. Shadowing correctness

- [x] Inner-scope `let` shadows outer names without diagnostics. *(scope_test.go: TestScopeShadowing)*
- [x] Identifier resolution walks the full scope chain correctly. *(scope_test.go: TestScopeChainWalk)*
- [x] Module-level `let` and `def` function names conflict (single global value namespace). *(symbol_registry_scope_test.go: TestDeclareGlobalDuplicate)*
- [ ] Function parameters are scoped to the function body.
- [ ] `for x in xs` iteration variable is scoped to the loop body.

**Check**: `go test ./internal/resolver/ -run "TestShadow" -count=1` passes.

### 7. Operator compatibility

- Each binary operator with valid operand types yields the correct result type.
- Each binary operator with invalid operand types produces a `ResolverErrInvalidOperator` diagnostic.
- Unary `!` on `Bool`, `-` on `Int` succeed; anything else fails.
- `+` on `String` concatenation succeeds.

**Check**: `go test ./internal/resolver/ -run "TestOperators" -count=1` passes.

### 8. Empty array handling

- `let x Vec(Int) = []` resolves with `x` typed as `Vec(Int)`.
- `f([])` where `f`'s parameter is `Vec(String)` resolves without error.
- Bare `[]` in a `let` without annotation produces `ResolverErrEmptyArrayNoContext`.
- `[1, "hello"]` produces `ResolverErrMixedArrayElements`.

**Check**: `go test ./internal/resolver/ -run "TestArray" -count=1` passes.

### 9. Built-in symbol availability

- [x] `print`, `cmd`, `env`, `set_env`, `args`, `exit` resolve as global function symbols. *(symbol_registry_builtins_test.go: TestBuiltinsTopLevelFunctions)*
- [x] `fs.read`, `fs.write`, `fs.glob`, `fs.exists` resolve through the `fs` module symbol. *(symbol_registry_builtins_test.go: TestBuiltinsFSModule)*
- [x] Built-in symbols carry the correct parameter and return types. *(symbol_registry_builtins_test.go: TestBuiltinsTopLevelFunctions, TestBuiltinsFSModule)*
- [x] A user declaration with the same name as a built-in is rejected (already tested). *(symbol_registry_test.go: TestResolveFunctionsReservedGlobalNames; symbol_registry_builtins_test.go: TestBuiltinsReservedNamesRejectedByDeclareGlobal)*

**Check**: `go test ./internal/resolver/ -run "TestBuiltins" -count=1` passes.

### 10. Go toolchain checks

- [x] `go vet ./internal/resolver/` reports zero issues. *(re-verified after Task Group 3)*
- [x] `gofmt -d ./internal/resolver/` reports zero diffs. *(re-verified after Task Group 3)*
- [x] All existing resolver tests continue to pass (no regression). *(re-verified: full test suite passes)*

**Check**: `go vet ./... && go test ./... -count=1` passes from the repository root.\
  Verified: all packages pass (`cmd/maki`, `parser`, `resolver`, `tokenizer`).

### 11. No interpreter coupling

- [x] The resolver produces a `TypedProgram`; it does not call or import any interpreter or runtime package.
- [x] No execution-side effects (no file I/O, no process spawning, no stdout writes beyond test assertions).

**Check**: `grep -r "internal/interpreter\|internal/runtime" internal/resolver/` returns no matches.\
  Verified: zero matches.