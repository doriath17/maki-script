# Semantic Analysis — Plan

## 1. Typed AST wrapper types

Define wrapper types in `internal/resolver/` that carry resolved `TypeId` and `SymbolId` references alongside the original AST nodes.

- `TypedProgram` — top-level struct: typed statements, type registry, symbol registry, diagnostics.
- `TypedStmt` — interface wrapping each `ast.Statement` kind with scope and type info.
- `TypedExpr` — interface wrapping each `ast.Expr` kind with a resolved `TypeId`.
- `TypedDecl` — typed function and type declarations.

Each wrapper embeds the original AST node. No rewriting of the underlying `ast.*` types.

**Task**: Create `typed_program.go` with the wrapper type definitions and constructors.

## 2. Scope management

Build a lexical scope chain inside the resolver that tracks local variable bindings and resolves identifiers.

- `Scope` struct holding a map of name → `SymbolId`, with a parent pointer.
- Push/pop scopes on block entry/exit.
- `let` binds a new `LocalVarSymbol` (with its inferred or annotated type) in the current scope.
- Function parameters bound in the function's top-level scope before the body.
- `for x in xs` binds the iteration variable in a scope that wraps the loop body.
- Identifier resolution walks the scope chain upward; unresolved identifiers fall through to the global `SymbolRegistry`.
- Top-level `let` statements bind in the global scope and conflict with function names.

**Task**: Create `scope.go` with `Scope` struct and resolution methods.

## 3. Built-in symbol registration

Register the global built-in functions and the `fs` module as symbols so the interpreter never resolves names.

- `print(String)`, `cmd(String) String`, `env(String) String`, `set_env(String, String)`, `args() Vec(String)`, `exit(Int)` — registered with full parameter types.
- `fs.read(String) String`, `fs.write(String, String) Bool`, `fs.glob(String) Vec(String)`, `fs.exists(String) Bool` — registered under a synthesized `fs` module symbol or as flat `fs_*` symbols.
- Built-in symbols are always available and cannot be shadowed globally (reserved name check already exists).

**Task**: Add built-in registration to `SymbolRegistry`, called once during `Resolve`.

## 4. Expression type-checking (single interleaved pass)

Implement a single `Resolve` entry point that walks the AST in source order, performing scope management and expression type-checking together.

For each statement kind:
- **LetStatement**: resolve the initializer expression → `TypeId`. If annotated, check compatibility. Bind the local.
- **AssignStatement**: resolve target (must be an existing l-value), resolve value expression, check type match.
- **ExprStatement**: resolve the expression, discard its type.
- **BlockStatement**: push scope, resolve each statement, pop scope.
- **IfStatement**: resolve each branch's condition (must be `Bool`), resolve each branch's body in its own scope.
- **ForStatement**: resolve condition (must be `Bool`) or iterable (must be `Vec(T)`, infer iter-var as `T`). Push scope with iter-var, resolve body.
- **ReturnStatement**: check placement (inside a function). If expression present, check against function's declared return type.
- **BreakStatement / ContinueStatement**: check placement (inside a for loop).

For each expression kind:
- **LiteralExpr**: `Int` → `TypeIdInt`, `Bool` → `TypeIdBool`, `String` → `TypeIdString`.
- **IdentifierExpr**: resolve from scope chain or globals. Return the symbol's type.
- **BinaryExpr**: resolve left and right, check operator compatibility (see section 5).
- **UnaryExpr**: resolve operand, check operator compatibility.
- **CallExpr**: resolve callee (must resolve to a `FunctionSymbol` or built-in). Check argument count and types.
- **FieldAccessExpr**: resolve target, check it's a struct type, resolve field name, return field's type.
- **IndexExpr**: resolve target (must be `Vec(T)`), resolve index (must be `Int`), return `T`.
- **ObjectLiteralExpr**: resolve type name, check it's a struct type, check field names and values.
- **ArrayLiteralExpr**: resolve each element, check uniformity. For empty `[]`, require a type context (from `let` annotation, parameter type, field type, or fallback sibling).
- **FallbackExpr**: resolve both sides, check same type.
- **ErrorExpr**: return poison type.

**Task**: Create `resolve.go` with the `Resolve` function and expression/statement visitors.

## 5. Operator type compatibility

Define a compatibility table for binary and unary operators.
- `+`, `-`, `*`, `/`, `%`: `Int` × `Int` → `Int`
- `+`: also `String` × `String` → `String`
- `&&`, `||`: `Bool` × `Bool` → `Bool`
- `==`, `!=`: matching `Int`/`String`/`Bool` → `Bool`
- `<`, `>`, `<=`, `>=`: `Int` × `Int` → `Bool`; also `String` × `String` → `Bool`
- `!`: `Bool` → `Bool`
- `-` (unary): `Int` → `Int`

Mismatches produce a "type mismatch" diagnostic with the operator and the invalid operand types.

**Task**: Implement operator compatibility checking in the binary/unary expression resolution path.

## 6. Poison type propagation

- `ast.ErrorExpr` evaluates to `TypeIdError` (poison type).
- Poison is compatible with every expected type (suppresses cascading errors).
- A `let` binding initialized from a poison expression remains bound with poison type.
- Poison in a struct field or function parameter propagates through the containing declaration.
- A `TypedProgram` is still produced even when poison nodes exist.

**Task**: Extend the resolver to handle `ErrorExpr` nodes with poison semantics.

## 7. Diagnostic tags (new)

Extend `ResolverErrorTag` with:
- `ResolverErrTypeMismatch` — expression has wrong type for its context
- `ResolverErrUndefinedName` — identifier does not resolve to any symbol
- `ResolverErrInvalidOperator` — operator applied to incompatible types
- `ResolverErrWrongArgCount` — call has wrong number of arguments
- `ResolverErrInvalidField` — field access on non-struct or unknown field
- `ResolverErrInvalidIndex` — index on non-vector or wrong index type
- `ResolverErrBreakOutsideLoop` — `break` outside `for`
- `ResolverErrContinueOutsideLoop` — `continue` outside `for`
- `ResolverErrReturnOutsideFunction` — `return` outside `def`
- `ResolverErrReturnWithValue` — `return expr` in void function
- `ResolverErrReturnWithoutValue` — bare `return` in typed function
- `ResolverErrEmptyArrayNoContext` — empty `[]` without type context
- `ResolverErrMixedArrayElements` — array literal with mixed element types

Each tag gets a constructor function, tested `Title()`, and tested `Details()` output (diagnostic wording tested by tag, not by exact string).

**Task**: Extend `resolve_error.go` with new tags and constructors.

## 8. TypedProgram assembly

After the resolution pass, assemble the `TypedProgram`:
- Collect all typed statements, expressions, and declarations.
- Attach the `TypeRegistry` and `SymbolRegistry`.
- Collect all diagnostics (from both registries and the resolution pass).
- Return `(*TypedProgram, []Diag)`.

**Task**: Wire the `Resolve` entry point to produce `TypedProgram`.

## 9. Per-rule acceptance fixtures

For each static rule (both existing and new), create at least one positive fixture (valid program, no diagnostics, typed tree verified) and one negative fixture (invalid program, expected diagnostic tag + span).

Direct typed-tree assertions: acceptance tests inspect the `TypedProgram` wrappers to assert that a specific expression node has the expected `TypeId`, or that a specific identifier resolves to the expected `SymbolId`.

**Task**: Create fixture files and test functions in `internal/resolver/`.

## 10. Integration fixtures

Create multi-rule integration fixtures that exercise interactions:
- Shadowing + type inference + call resolution in a single program.
- Fallback with struct fields and array literals.
- Function with parameters, local variables, conditionals, and loops.
- Nested blocks with shadowing across multiple levels.

**Task**: Create integration fixture files and test functions.