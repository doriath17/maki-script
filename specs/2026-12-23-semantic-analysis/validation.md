# Semantic Analysis — Validation

## How to verify the implementation is mergeable

### 1. Static rules — acceptance fixtures

Every static rule must have at least one positive fixture. The test:

- Parses a valid `.maki` source.
- Runs `ResolveTypes`, `ResolveFunctions`, and `Resolve`.
- Asserts zero diagnostics.
- Asserts `TypedProgram` is non-nil.
- Directly inspects the typed wrappers: at least one expression node's `TypeId` is verified, and at least one identifier's `SymbolId` is verified.

**Check**: `go test ./internal/resolver/ -run "TestAccept" -count=1` passes.\
  Verified: 28 acceptance tests pass covering literals, identifiers, function calls, structs, arrays, if, for, return, fallback, builtins, fs module, indexing, unary/binary ops, shadowing, param scoping, for-iter scoping, empty arrays, and assignment compatibility.

### 2. Static rules — rejection fixtures

Every diagnostic tag (existing 7 + new ~13) must have at least one negative fixture. The test:

- Parses an invalid `.maki` source.
- Runs the full resolve pipeline.
- Asserts at least one diagnostic with the expected `ResolverErrorTag` and source span.
- Asserts the diagnostic's `Span` points to the offending source location (line number check, not exact column).

**Check**: `go test ./internal/resolver/ -run "TestReject" -count=1` passes.\
  Verified: 37 rejection tests covering all 20 tags (7 existing: DuplicateType, BuiltinTypeName, UnknownType, DuplicateField, DuplicateFunction, DuplicateParameter, BuiltinGlobalName; 13 new: TypeMismatch, UndefinedName, InvalidOperator, WrongArgCount, InvalidField, InvalidIndex, BreakOutsideLoop, ContinueOutsideLoop, ReturnOutsideFunction, ReturnWithValue, ReturnWithoutValue, EmptyArrayNoContext, MixedArrayElements) plus assignment/condition, operator, struct-initializer, fallback, and reserved-name variants.

### 3. Integration fixtures

At least 4 integration fixtures combining multiple rules:

1. **Full build script** — types, functions, locals, shadowing, calls, operators, fallback.
2. **Shadowing chain** — 3+ nested scopes with same variable name, verifying each identifier resolves to the correct scope.
3. **Struct + Vec interaction** — struct with `Vec(T)` fields, array literals, field access, indexing.
4. **Poison isolation** — a file with one syntax error, verifying that unrelated valid expressions still resolve correctly and produce a `TypedProgram`.

**Check**: `go test ./internal/resolver/ -run "TestIntegration" -count=1` passes.\
  Verified: 4 integration fixtures (TestIntegrationFullBuildScript, TestIntegrationShadowingChain, TestIntegrationStructVecInteraction, TestIntegrationPoisonIsolation) covering types + functions + locals + shadowing + calls + operators + fallback, 3-level nested shadowing chain, struct + Vec(T) fields + array literals + field access + indexing, and poison isolation with 5 valid expressions resolving correctly alongside one syntax error.

### 4. Poison tolerance

- [x] An AST with at least one `ast.ErrorExpr` still produces a non-nil `TypedProgram`. *(resolve_test.go: TestPoisonProgramProducesTypedProgram)*
- [x] Poisoned expressions carry the poison type marker. *(resolve_test.go: TestPoisonLetBindingTypeIsError verifies let x = undefined binds with TypeIdError; binary/unary ops propagate TypeIdError without error)*
- [x] Expressions unrelated to the poison node resolve to their correct types. *(resolve_test.go: TestPoisonProgramProducesTypedProgram verifies `let x = 42` resolves as Int; TestPoisonFunctionParamPropagation verifies unrelated let resolves correctly)*
- [x] No cascading "undefined name" diagnostics triggered by a poisoned `let` binding. *(resolve_test.go: TestPoisonLetNoCascadeUndefinedName — `let x = undefined; let y = x` produces exactly 1 UndefinedNameDiag, not 2)*

**Check**: `go test ./internal/resolver/ -run "TestPoison" -count=1` passes.\
  Verified: 16 poison tests pass covering TypedProgram production, poison let binding type, non-cascading diagnostics (let + global scope), suppression in binary/unary/call/return/if/for/assign/fallback/index contexts, struct field propagation, function param propagation, and Vec field propagation.

### 5. Diagnostic tag coverage

- [x] Every `ResolverErrorTag` constant is exercised by at least one test. *(all 20 tags: 7 existing + 13 new, verified by TestReject* tests in resolve_test.go and existing registry tests)*
- [x] Each tag's `Title()` and `Details()` output is tested. *(resolve_error_test.go: TestResolverErrorTitleAndDetails — 28 test cases covering all 20 tags, including owner/ownerless variants)*
- [x] Each tag's constructor function is tested with correct field population and hint presence. *(resolve_error_test.go: TestResolverErrorConstructors — 20 test cases, one per constructor)*
- [x] No unused tags. *(manual audit confirmed)*
- [x] Tag matching only: tests assert `diag.Details().(ResolverError).Tag()` equals the expected tag, not the exact message string. Message wording may evolve without breaking tests. *(resolve_test.go uses wantTag helper that matches by tag + line)*

**Check**: `go test ./internal/resolver/ -run "TestResolverError" -count=1` passes.\
  Verified: 28 Title/Details cases + 20 constructor cases covering all 20 ResolverErrorTag constants, plus the zero-related-span edge-case test.

### 6. Shadowing correctness

- [x] Inner-scope `let` shadows outer names without diagnostics. *(scope_test.go: TestScopeShadowing)*
- [x] Identifier resolution walks the full scope chain correctly. *(scope_test.go: TestScopeChainWalk)*
- [x] Module-level `let` and `def` function names conflict (single global value namespace). *(symbol_registry_scope_test.go: TestDeclareGlobalDuplicate)*
- [x] Function parameters are scoped to the function body. *(resolve_test.go: TestAcceptFunctionParamScope)*
- [x] `for x in xs` iteration variable is scoped to the loop body. *(resolve_test.go: TestAcceptForIterVarScope)*

**Check**: `go test ./internal/resolver/ -run "TestShadow" -count=1` passes.

### 7. Operator compatibility

- [x] Each binary operator with valid operand types yields the correct result type. *(resolve_test.go: TestAcceptBinaryOperators + TestAcceptBinaryOpArithmetic, TestAcceptBinaryOpLogical, TestAcceptBinaryOpEquality, TestAcceptBinaryOpComparison, TestAcceptBinaryOpStringConcat — covers all 13 binary ops across +, -, *, /, %, &&, ||, ==, !=, <, <=, >, >= on Int, String, Bool)*
- [x] Each binary operator with invalid operand types produces a `ResolverErrInvalidOperator` diagnostic. *(resolve_test.go: TestRejectInvalidOperator + TestRejectBinaryOpArithOnString, TestRejectBinaryOpLogicalOnNonBool, TestRejectBinaryOpEqualityMismatch, TestRejectBinaryOpComparisonOnBool, TestRejectBinaryOpComparisonMismatch — covers all rejection combinations)*
- [x] Unary `!` on `Bool`, `-` on `Int` succeed; anything else fails. *(resolve_test.go: TestAcceptUnaryOperators + TestAcceptUnaryOpNegation, TestAcceptUnaryOpNot, TestRejectUnaryOpNegOnNonInt, TestRejectUnaryOpNotOnNonBool)*
- [x] `+` on `String` concatenation succeeds. *(resolve_test.go: TestAcceptBinaryOperators, TestAcceptBinaryOpStringConcat)*

**Check**: `go test ./internal/resolver/ -run "TestOperator|TestBinary|TestUnary" -count=1` passes.\
  Verified: 17 operator tests (9 acceptance + 8 rejection) cover every operator from the plan.

### 8. Empty array handling

- [x] `let x Vec(Int) = []` resolves with `x` typed as `Vec(Int)`. *(resolve_test.go: TestAcceptEmptyArrayAnnotation)*
- [x] `f([])` where `f`'s parameter is `Vec(String)` resolves without error. *(resolve_test.go: TestAcceptEmptyArrayFunctionArg — resolveCall now passes parameter types as hints to resolveExpr, letting empty arrays infer their type from the callee's parameter type)*
- [x] Bare `[]` in a `let` without annotation produces `ResolverErrEmptyArrayNoContext`. *(resolve_test.go: TestRejectEmptyArrayNoContext)*
- [x] `[1, "hello"]` produces `ResolverErrMixedArrayElements`. *(resolve_test.go: TestRejectMixedArrayElements)*

**Check**: `go test ./internal/resolver/ -run "TestArray" -count=1` passes.

### 9. Built-in symbol availability

- [x] `print`, `cmd`, `env`, `set_env`, `args`, `exit` resolve as global function symbols. *(symbol_registry_builtins_test.go: TestBuiltinsTopLevelFunctions)*
- [x] `fs.read`, `fs.write`, `fs.glob`, `fs.exists` resolve through the `fs` module symbol. *(symbol_registry_builtins_test.go: TestBuiltinsFSModule)*
- [x] Built-in symbols carry the correct parameter and return types. *(symbol_registry_builtins_test.go: TestBuiltinsTopLevelFunctions, TestBuiltinsFSModule)*
- [x] A user declaration with the same name as a built-in is rejected (already tested). *(symbol_registry_test.go: TestResolveFunctionsReservedGlobalNames; symbol_registry_builtins_test.go: TestBuiltinsReservedNamesRejectedByDeclareGlobal)*

**Check**: `go test ./internal/resolver/ -run "TestBuiltins" -count=1` passes.

### 10. Go toolchain checks

- [x] `go vet ./internal/resolver/` reports zero issues. *(re-verified after Task Group 7)*
- [x] `gofmt -d ./internal/resolver/` reports zero diffs. *(re-verified after Task Group 7)*
- [x] All existing resolver tests continue to pass (no regression). *(re-verified: full test suite passes after Task Group 7)*

**Check**: `go vet ./... && go test ./... -count=1` passes from the repository root.\
  Verified: all packages pass (`cmd/maki`, `parser`, `resolver`, `tokenizer`).

### 11. No interpreter coupling

- [x] The resolver produces a `TypedProgram`; it does not call or import any interpreter or runtime package.
- [x] No execution-side effects (no file I/O, no process spawning, no stdout writes beyond test assertions).

**Check**: `grep -r "internal/interpreter\|internal/runtime" internal/resolver/` returns no matches.\
  Verified: zero matches.