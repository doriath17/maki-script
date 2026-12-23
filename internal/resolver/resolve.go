package resolver

import (
	"fmt"
	"maki/internal/common"
	"maki/internal/parser/ast"
)

// Resolve performs semantic analysis: scope resolution, type inference, and
// type checking for an entire program. It consumes the parsed AST and the
// pre-resolved type and symbol registries, and produces a fully typed
// TypedProgram.
//
// The caller must have already run ResolveTypes and ResolveFunctions. Resolve
// walks top-level statements and function bodies in source order, performing
// scope management and expression type-checking in a single interleaved pass.
func Resolve(program *ast.Program, src string, types *TypeRegistry, symbols *SymbolRegistry) (*TypedProgram, []common.Diag) {
	rc := &resolveContext{
		src:     src,
		types:   types,
		symbols: symbols,
	}

	// Register built-in symbols so they are available during resolution.
	symbols.RegisterBuiltins(types)

	// Module-level scope for top-level statements.
	rc.scope = NewScope(nil)

	// Resolve top-level statements.
	var typedStmts []TypedStmt
	for _, stmt := range program.Statements {
		typed := rc.resolveStmt(stmt)
		typedStmts = append(typedStmts, typed)
	}

	// Resolve function bodies.
	var typedDecls []TypedDecl
	for i := range program.Functions {
		fn := &program.Functions[i]
		name := fn.NameSpan.Text(src)
		symID, ok := symbols.LookupGlobal(name)
		if !ok {
			continue // function was not registered (reserved / duplicate)
		}
		decl := rc.resolveFunctionBody(fn, symID)
		typedDecls = append(typedDecls, decl)
	}

	// Collect type declarations for TypedProgram.
	for i := range program.Types {
		td := program.Types[i]
		if st, ok := td.(*ast.StructTypeDef); ok {
			name := st.NameSpan.Text(src)
			if typeID, ok := types.Names()[name]; ok {
				typedDecls = append(typedDecls, NewTypedStructDecl(st, typeID))
			}
		}
	}

	// Collect all diagnostics.
	allDiags := append([]common.Diag{}, types.Diagnostics()...)
	allDiags = append(allDiags, symbols.Diagnostics()...)
	allDiags = append(allDiags, rc.diags...)

	return &TypedProgram{
		Statements:   typedStmts,
		Declarations: typedDecls,
		Types:        types,
		Symbols:      symbols,
		Diagnostics:  allDiags,
	}, allDiags
}

// ==========================================
// resolveContext
// ==========================================

// resolveContext holds the mutable state for a single Resolve invocation.
type resolveContext struct {
	src     string
	types   *TypeRegistry
	symbols *SymbolRegistry
	scope   *Scope
	diags   []common.Diag

	// inFunction is the current enclosing function (nil at module level).
	inFunction *FunctionSymbol
	// inLoop counts the nesting depth of for loops (0 outside loops).
	inLoop int
}

// typeName returns a human-readable name for a TypeId.
func (rc *resolveContext) typeName(id TypeId) string {
	if id == TypeIdError {
		return "?"
	}
	entries := rc.types.Entries()
	if int(id) >= 0 && int(id) < len(entries) {
		return entries[id].Name
	}
	return "?"
}

// pushScope creates a child scope and sets it as current.
func (rc *resolveContext) pushScope() *Scope {
	rc.scope = NewScope(rc.scope)
	return rc.scope
}

// popScope restores the parent scope.
func (rc *resolveContext) popScope() {
	if rc.scope != nil {
		rc.scope = rc.scope.Parent()
	}
}

// ==========================================
// Statement Resolution
// ==========================================

func (rc *resolveContext) resolveStmt(stmt ast.Statement) TypedStmt {
	switch s := stmt.(type) {
	case *ast.LetStatement:
		return rc.resolveLetStmt(s)
	case *ast.BlockStatement:
		return rc.resolveBlockStmt(s)
	case *ast.IfStatement:
		return rc.resolveIfStmt(s)
	case *ast.ForStatement:
		return rc.resolveForStmt(s)
	case *ast.AssignStatement:
		return rc.resolveAssignStmt(s)
	case *ast.ExprStatement:
		return rc.resolveExprStmt(s)
	case *ast.BreakStatement:
		return rc.resolveBreakStmt(s)
	case *ast.ContinueStatement:
		return rc.resolveContinueStmt(s)
	case *ast.ReturnStatement:
		return rc.resolveReturnStmt(s)
	case *ast.ErrorStatement:
		return NewTypedErrorStmt(s)
	default:
		// Unknown statement types become error stmts.
		return NewTypedErrorStmt(&ast.ErrorStatement{Span: stmt.GetSpan()})
	}
}

// resolveLetStmt resolves a let binding: infer or check the type, then bind
// the variable in the current scope.
func (rc *resolveContext) resolveLetStmt(s *ast.LetStatement) TypedStmt {
	name := s.NameSpan.Text(rc.src)

	// Resolve the initializer. When an annotation is present, pass it as
	// type hint (useful for empty array literals).
	var expectedType *TypeId
	if s.TypeAnn != nil {
		tid := rc.types.resolveTypeExpr(s.TypeAnn, rc.src)
		expectedType = &tid
	}
	value := rc.resolveExpr(s.Value, expectedType)

	// Determine the variable's type.
	var varType TypeId
	if expectedType != nil && *expectedType != TypeIdError {
		// Annotation present: check compatibility.
		varType = *expectedType
		if value.Type() != TypeIdError && value.Type() != varType {
			rc.diags = append(rc.diags, typeMismatchDiag(
				s.Value.GetSpan(),
				rc.typeName(varType),
				rc.typeName(value.Type()),
			))
		}
	} else {
		// No annotation: infer from initializer.
		varType = value.Type()
	}

	// Bind in current scope (or global for top-level).
	var symID SymbolId
	if rc.scope != nil && rc.scope.Parent() == nil {
		// Module-level scope: use DeclareGlobal / FinalizeGlobal.
		id, diags := rc.symbols.DeclareGlobal(name, s.NameSpan)
		if len(diags) > 0 {
			rc.diags = append(rc.diags, diags...)
			if id == SymbolIdError {
				return NewTypedLetStmt(s, SymbolIdError, value)
			}
		}
		rc.symbols.FinalizeGlobal(id, &LocalVarSymbol{Type: varType})
		// Also bind in module scope for identifier resolution.
		rc.scope.Bind(name, id)
		symID = id
	} else {
		symID = rc.symbols.NewLocalVar(name, s.NameSpan, varType)
		rc.scope.Bind(name, symID)
	}

	return NewTypedLetStmt(s, symID, value)
}

// resolveBlockStmt resolves a block by pushing a new scope and resolving each
// statement within it.
func (rc *resolveContext) resolveBlockStmt(s *ast.BlockStatement) TypedStmt {
	rc.pushScope()
	defer rc.popScope()

	stmts := make([]TypedStmt, 0, len(s.Statements))
	for _, stmt := range s.Statements {
		stmts = append(stmts, rc.resolveStmt(stmt))
	}
	return NewTypedBlockStmt(s, stmts)
}

// resolveIfStmt resolves an if statement: each branch gets its own scope, and
// each condition must be Bool.
func (rc *resolveContext) resolveIfStmt(s *ast.IfStatement) TypedStmt {
	branches := make([]TypedIfBranch, 0, len(s.Branches))
	for _, br := range s.Branches {
		cond := rc.resolveExpr(br.Cond, nil)
		if cond.Type() != TypeIdError && cond.Type() != TypeIdBool {
			rc.diags = append(rc.diags, typeMismatchDiag(
				br.Cond.GetSpan(),
				"Bool",
				rc.typeName(cond.Type()),
			))
		}

		rc.pushScope()
		body := rc.resolveBlockStmtInPlace(&br.Body)
		rc.popScope()

		branches = append(branches, TypedIfBranch{
			Cond: cond,
			Body: *body,
		})
	}

	var elseBranch *TypedElseBranch
	if s.Else != nil {
		rc.pushScope()
		elseBody := rc.resolveBlockStmtInPlace(&s.Else.Body)
		rc.popScope()
		elseBranch = &TypedElseBranch{Body: *elseBody}
	}

	return NewTypedIfStmt(s, branches, elseBranch)
}

// resolveBlockStmtInPlace resolves a block and returns a *TypedBlockStmt.
func (rc *resolveContext) resolveBlockStmtInPlace(s *ast.BlockStatement) *TypedBlockStmt {
	typed := rc.resolveBlockStmt(s)
	return typed.(*TypedBlockStmt)
}

// resolveForStmt resolves a for loop. It supports three forms:
//
//	for cond { ... }      — condition loop
//	for x in xs { ... }   — iteration loop
//	for { ... }           — infinite loop
func (rc *resolveContext) resolveForStmt(s *ast.ForStatement) TypedStmt {
	rc.pushScope()
	rc.inLoop++
	defer func() {
		rc.inLoop--
		rc.popScope()
	}()

	if s.Iterable != nil {
		// for x in xs — iteration form.
		iterable := rc.resolveExpr(s.Iterable, nil)
		elemType := TypeIdError

		if iterable.Type() != TypeIdError {
			// Check that the iterable is Vec(T) and extract T.
			if vec, ok := rc.lookupVecType(iterable.Type()); ok {
				elemType = vec
			} else {
				rc.diags = append(rc.diags, invalidIndexDiag(
					s.Iterable.GetSpan(),
					rc.typeName(iterable.Type()),
				))
			}
		}

		// Bind the iteration variable.
		if s.IterVar != nil {
			varName := s.IterVar.Text(rc.src)
			symID := rc.symbols.NewLocalVar(varName, *s.IterVar, elemType)
			rc.scope.Bind(varName, symID)
		}

		body := rc.resolveBlockStmtInPlace(&s.Body)
		return NewTypedForStmt(s, *body)
	}

	if s.Cond != nil {
		// for cond — condition form.
		cond := rc.resolveExpr(s.Cond, nil)
		if cond.Type() != TypeIdError && cond.Type() != TypeIdBool {
			rc.diags = append(rc.diags, typeMismatchDiag(
				s.Cond.GetSpan(),
				"Bool",
				rc.typeName(cond.Type()),
			))
		}
	}

	// for { ... } — infinite loop (or condition loop body).
	body := rc.resolveBlockStmtInPlace(&s.Body)
	return NewTypedForStmt(s, *body)
}

// lookupVecType returns the element type if id is Vec(T), or false.
func (rc *resolveContext) lookupVecType(id TypeId) (TypeId, bool) {
	entries := rc.types.Entries()
	if int(id) < 0 || int(id) >= len(entries) {
		return TypeIdError, false
	}
	entry := entries[id]
	if vec, ok := entry.Value.(*VecType); ok {
		return vec.Type, true
	}
	return TypeIdError, false
}

// resolveAssignStmt resolves an assignment: the target must be an existing
// l-value, and the value must match the target's type.
func (rc *resolveContext) resolveAssignStmt(s *ast.AssignStatement) TypedStmt {
	target := rc.resolveExpr(s.Target, nil)
	value := rc.resolveExpr(s.Value, nil)

	// Type check: value must match target's type.
	if target.Type() != TypeIdError && value.Type() != TypeIdError {
		if target.Type() != value.Type() {
			rc.diags = append(rc.diags, typeMismatchDiag(
				s.Value.GetSpan(),
				rc.typeName(target.Type()),
				rc.typeName(value.Type()),
			))
		}
	}

	return NewTypedAssignStmt(s, target, value)
}

// resolveExprStmt resolves an expression statement.
func (rc *resolveContext) resolveExprStmt(s *ast.ExprStatement) TypedStmt {
	value := rc.resolveExpr(s.Value, nil)
	return NewTypedExprStmt(s, value)
}

// resolveBreakStmt resolves a break statement.
func (rc *resolveContext) resolveBreakStmt(s *ast.BreakStatement) TypedStmt {
	if rc.inLoop == 0 {
		rc.diags = append(rc.diags, breakOutsideLoopDiag(s.Span))
	}
	return NewTypedBreakStmt(s)
}

// resolveContinueStmt resolves a continue statement.
func (rc *resolveContext) resolveContinueStmt(s *ast.ContinueStatement) TypedStmt {
	if rc.inLoop == 0 {
		rc.diags = append(rc.diags, continueOutsideLoopDiag(s.Span))
	}
	return NewTypedContinueStmt(s)
}

// resolveReturnStmt resolves a return statement.
func (rc *resolveContext) resolveReturnStmt(s *ast.ReturnStatement) TypedStmt {
	if rc.inFunction == nil {
		rc.diags = append(rc.diags, returnOutsideFunctionDiag(s.Span))
		return NewTypedReturnStmt(s, nil)
	}

	if s.Value != nil {
		// return expr
		if rc.inFunction.ReturnType == nil {
			rc.diags = append(rc.diags, returnWithValueDiag(s.Span))
			return NewTypedReturnStmt(s, nil)
		}
		expectedType := *rc.inFunction.ReturnType
		value := rc.resolveExpr(s.Value, &expectedType)
		if value.Type() != TypeIdError && value.Type() != expectedType {
			rc.diags = append(rc.diags, typeMismatchDiag(
				s.Value.GetSpan(),
				rc.typeName(expectedType),
				rc.typeName(value.Type()),
			))
		}
		return NewTypedReturnStmt(s, value)
	}

	// Bare return
	if rc.inFunction.ReturnType != nil {
		rc.diags = append(rc.diags, returnWithoutValueDiag(
			s.Span,
			rc.typeName(*rc.inFunction.ReturnType),
		))
	}
	return NewTypedReturnStmt(s, nil)
}

// ==========================================
// Expression Resolution
// ==========================================

// resolveExpr resolves an expression. expectedType is an optional type hint
// for empty arrays; most expression kinds ignore it.
func (rc *resolveContext) resolveExpr(expr ast.Expr, expectedType *TypeId) TypedExpr {
	switch e := expr.(type) {
	case *ast.LiteralExpr:
		return rc.resolveLiteral(e)
	case *ast.IdentifierExpr:
		return rc.resolveIdentifier(e)
	case *ast.BinaryExpr:
		return rc.resolveBinary(e)
	case *ast.UnaryExpr:
		return rc.resolveUnary(e)
	case *ast.CallExpr:
		return rc.resolveCall(e)
	case *ast.FieldAccessExpr:
		return rc.resolveFieldAccess(e)
	case *ast.IndexExpr:
		return rc.resolveIndex(e)
	case *ast.ObjectLiteralExpr:
		return rc.resolveObjectLiteral(e)
	case *ast.ArrayLiteralExpr:
		return rc.resolveArrayLiteral(e, expectedType)
	case *ast.FallbackExpr:
		return rc.resolveFallback(e, expectedType)
	case *ast.ErrorExpr:
		return NewTypedErrorExpr(e)
	default:
		return NewTypedErrorExpr(&ast.ErrorExpr{Span: expr.GetSpan()})
	}
}

// resolveLiteral resolves a literal expression.
func (rc *resolveContext) resolveLiteral(e *ast.LiteralExpr) TypedExpr {
	var typ TypeId
	switch e.Kind {
	case ast.LitInt:
		typ = TypeIdInt
	case ast.LitBool:
		typ = TypeIdBool
	case ast.LitString:
		typ = TypeIdString
	default:
		typ = TypeIdError
	}
	return NewTypedLiteralExpr(e, typ)
}

// resolveIdentifier resolves an identifier by walking the scope chain and
// falling through to the global symbol registry.
func (rc *resolveContext) resolveIdentifier(e *ast.IdentifierExpr) TypedExpr {
	name := e.Span.Text(rc.src)

	// Try local scope chain first.
	if rc.scope != nil {
		if id, ok := rc.scope.Resolve(name); ok {
			sym, found := rc.symbols.Get(id)
			if !found {
				return NewTypedErrorExpr(&ast.ErrorExpr{Span: e.Span})
			}
			local, ok := sym.AsLocal()
			if !ok {
				// The symbol is not a local (e.g., a function symbol bound in
				// scope won't normally happen, but handle defensively).
				return NewTypedIdentifierExpr(e, TypeIdError, id)
			}
			return NewTypedIdentifierExpr(e, local.Type, id)
		}
	}

	// Fall through to global symbols.
	if id, ok := rc.symbols.LookupGlobal(name); ok {
		sym, found := rc.symbols.Get(id)
		if !found {
			return NewTypedErrorExpr(&ast.ErrorExpr{Span: e.Span})
		}

		// Could be a function (resolve to its return type, or TypeIdError for void)
		// or a module or a local variable (top-level let).
		if fn, ok := sym.AsFunction(); ok {
			typ := TypeIdError
			if fn.ReturnType != nil {
				typ = *fn.ReturnType
			}
			return NewTypedIdentifierExpr(e, typ, id)
		}
		if mod, ok := sym.AsModule(); ok {
			// Module references are valid; type is error since modules aren't
			// callable/usable as values directly.
			_ = mod
			return NewTypedIdentifierExpr(e, TypeIdError, id)
		}
		if local, ok := sym.AsLocal(); ok {
			return NewTypedIdentifierExpr(e, local.Type, id)
		}
		// Placeholder symbol (not yet finalized).
		return NewTypedIdentifierExpr(e, TypeIdError, id)
	}

	// Unresolved identifier.
	rc.diags = append(rc.diags, undefinedNameDiag(e.Span, name))
	return NewTypedIdentifierExpr(e, TypeIdError, SymbolIdError)
}

// resolveBinary resolves a binary expression with operator type checking.
func (rc *resolveContext) resolveBinary(e *ast.BinaryExpr) TypedExpr {
	left := rc.resolveExpr(e.Left, nil)
	right := rc.resolveExpr(e.Right, nil)

	leftType := left.Type()
	rightType := right.Type()

	resultType, ok := binaryOpType(e.Op, leftType, rightType)
	if !ok {
		if leftType != TypeIdError && rightType != TypeIdError {
			rc.diags = append(rc.diags, invalidOperatorDiag(
				e.Span,
				binaryOpLexeme(e.Op),
				rc.typeName(leftType),
				rc.typeName(rightType),
			))
		}
		resultType = TypeIdError
	}

	return NewTypedBinaryExpr(e, resultType, left, right)
}

// resolveUnary resolves a unary expression with operator type checking.
func (rc *resolveContext) resolveUnary(e *ast.UnaryExpr) TypedExpr {
	operand := rc.resolveExpr(e.Expr, nil)
	operandType := operand.Type()

	resultType, ok := unaryOpType(e.Op, operandType)
	if !ok {
		if operandType != TypeIdError {
			rc.diags = append(rc.diags, invalidOperatorDiag(
				e.Span,
				unaryOpLexeme(e.Op),
				rc.typeName(operandType),
				"",
			))
		}
		resultType = TypeIdError
	}

	return NewTypedUnaryExpr(e, resultType, operand)
}

// resolveCall resolves a function call with argument checking.
func (rc *resolveContext) resolveCall(e *ast.CallExpr) TypedExpr {
	callee := rc.resolveExpr(e.Callee, nil)

	// Determine the callee's function symbol.
	var fnSym *FunctionSymbol
	switch c := callee.(type) {
	case *TypedIdentifierExpr:
		if c.Ref != SymbolIdError {
			sym, ok := rc.symbols.Get(c.Ref)
			if ok {
				fnSym, _ = sym.AsFunction()
			}
		}
	case *TypedFieldAccessExpr:
		// Field access on a module (e.g., fs.read).
		// The FieldAccessExpr's type gives us the function's return type,
		// but we need the function symbol for argument checking.
		// For now, look up the module function via the target.
		if ident, ok := c.Target.(*TypedIdentifierExpr); ok {
			sym, ok := rc.symbols.Get(ident.Ref)
			if ok {
				if mod, ok := sym.AsModule(); ok {
					fieldName := c.FieldAccessExpr.FieldNameSpan.Text(rc.src)
					if fnID, ok := mod.Functions[fieldName]; ok {
						if fnS, ok := rc.symbols.Get(fnID); ok {
							fnSym, _ = fnS.AsFunction()
						}
					}
				}
			}
		}
	}

	// Resolve arguments, passing parameter types as hints when the callee
	// is a known function. This lets empty array literals ([]) infer their
	// type from the parameter type (e.g., f([]) where f takes Vec(String)).
	args := make([]TypedExpr, 0, len(e.Args))
	for i, arg := range e.Args {
		var hint *TypeId
		if fnSym != nil && i < len(fnSym.Params) {
			if paramSym, ok := rc.symbols.Get(fnSym.Params[i]); ok {
				if paramLocal, ok := paramSym.AsLocal(); ok && paramLocal.Type != TypeIdError {
					hint = &paramLocal.Type
				}
			}
		}
		args = append(args, rc.resolveExpr(arg, hint))
	}

	if fnSym == nil {
		// Callee is not a function — return error type.
		return NewTypedCallExpr(e, TypeIdError, callee, args)
	}

	// Check argument count.
	if len(args) != len(fnSym.Params) {
		rc.diags = append(rc.diags, wrongArgCountDiag(
			e.Span,
			calleeName(e, rc.src),
			fmt.Sprintf("%d", len(fnSym.Params)),
			fmt.Sprintf("%d", len(args)),
		))
	}

	// Check each argument type against the parameter type.
	minArgs := len(args)
	if len(fnSym.Params) < minArgs {
		minArgs = len(fnSym.Params)
	}
	for i := 0; i < minArgs; i++ {
		paramSym, ok := rc.symbols.Get(fnSym.Params[i])
		if !ok {
			continue
		}
		paramLocal, ok := paramSym.AsLocal()
		if !ok {
			continue
		}
		argType := args[i].Type()
		paramType := paramLocal.Type
		if argType != TypeIdError && paramType != TypeIdError && argType != paramType {
			rc.diags = append(rc.diags, typeMismatchDiag(
				e.Args[i].GetSpan(),
				rc.typeName(paramType),
				rc.typeName(argType),
			))
		}
	}

	returnType := TypeIdError
	if fnSym.ReturnType != nil {
		returnType = *fnSym.ReturnType
	}

	return NewTypedCallExpr(e, returnType, callee, args)
}

// calleeName extracts a display name from a typed callee expression using the
// given source text.
func calleeName(e *ast.CallExpr, src string) string {
	switch c := e.Callee.(type) {
	case *ast.IdentifierExpr:
		return c.Span.Text(src)
	case *ast.FieldAccessExpr:
		return c.FieldNameSpan.Text(src)
	default:
		return "function"
	}
}

// resolveFieldAccess resolves a field access expression. The target can be a
// struct value (accessing a field) or the fs module (accessing a function).
func (rc *resolveContext) resolveFieldAccess(e *ast.FieldAccessExpr) TypedExpr {
	target := rc.resolveExpr(e.Target, nil)
	fieldName := e.FieldNameSpan.Text(rc.src)

	targetType := target.Type()

	// Check if target is the fs module.
	if ident, ok := target.(*TypedIdentifierExpr); ok {
		sym, found := rc.symbols.Get(ident.Ref)
		if found {
			if mod, ok := sym.AsModule(); ok {
				if fnID, ok := mod.Functions[fieldName]; ok {
					fnSym, found := rc.symbols.Get(fnID)
					if found {
						if fn, ok := fnSym.AsFunction(); ok {
							typ := TypeIdError
							if fn.ReturnType != nil {
								typ = *fn.ReturnType
							}
							return NewTypedFieldAccessExpr(e, typ, target, 0)
						}
					}
				}
				// Field not found in module.
				rc.diags = append(rc.diags, invalidFieldDiag(
					e.FieldNameSpan,
					"fs",
					fieldName,
				))
				return NewTypedFieldAccessExpr(e, TypeIdError, target, 0)
			}
		}
	}

	// Check if target is a struct type.
	if targetType == TypeIdError {
		return NewTypedFieldAccessExpr(e, TypeIdError, target, 0)
	}

	entries := rc.types.Entries()
	if int(targetType) < 0 || int(targetType) >= len(entries) {
		rc.diags = append(rc.diags, invalidFieldDiag(
			e.FieldNameSpan,
			rc.typeName(targetType),
			fieldName,
		))
		return NewTypedFieldAccessExpr(e, TypeIdError, target, 0)
	}

	entry := entries[targetType]
	st, ok := entry.Value.(*StructType)
	if !ok {
		rc.diags = append(rc.diags, invalidFieldDiag(
			e.FieldNameSpan,
			rc.typeName(targetType),
			fieldName,
		))
		return NewTypedFieldAccessExpr(e, TypeIdError, target, 0)
	}

	// Find the field by name.
	for idx, field := range st.Fields {
		if field.Name == fieldName {
			return NewTypedFieldAccessExpr(e, field.Type, target, idx)
		}
	}

	rc.diags = append(rc.diags, invalidFieldDiag(
		e.FieldNameSpan,
		entry.Name,
		fieldName,
	))
	return NewTypedFieldAccessExpr(e, TypeIdError, target, 0)
}

// resolveIndex resolves an index expression. Target must be Vec(T), index
// must be Int.
func (rc *resolveContext) resolveIndex(e *ast.IndexExpr) TypedExpr {
	target := rc.resolveExpr(e.Target, nil)
	index := rc.resolveExpr(e.Index, nil)

	targetType := target.Type()
	elemType, ok := rc.lookupVecType(targetType)
	if !ok {
		if targetType != TypeIdError {
			rc.diags = append(rc.diags, invalidIndexDiag(
				e.Span,
				rc.typeName(targetType),
			))
		}
		elemType = TypeIdError
	}

	// Index must be Int.
	if index.Type() != TypeIdError && index.Type() != TypeIdInt {
		rc.diags = append(rc.diags, typeMismatchDiag(
			e.Index.GetSpan(),
			"Int",
			rc.typeName(index.Type()),
		))
	}

	return NewTypedIndexExpr(e, elemType, target, index)
}

// resolveObjectLiteral resolves a struct literal expression.
func (rc *resolveContext) resolveObjectLiteral(e *ast.ObjectLiteralExpr) TypedExpr {
	typeName := e.TypeNameSpan.Text(rc.src)
	typeID, ok := rc.types.Names()[typeName]
	if !ok {
		// Unknown type — report via existing diagnostic.
		// The type resolution already emitted this in ResolveTypes.
		return NewTypedObjectLiteralExpr(e, TypeIdError, nil)
	}

	entries := rc.types.Entries()
	if int(typeID) < 0 || int(typeID) >= len(entries) {
		return NewTypedObjectLiteralExpr(e, TypeIdError, nil)
	}

	st, ok := entries[typeID].Value.(*StructType)
	if !ok {
		// Type exists but is not a struct (primitive, Vec, etc.).
		rc.diags = append(rc.diags, invalidFieldDiag(
			e.TypeNameSpan,
			typeName,
			"",
		))
		return NewTypedObjectLiteralExpr(e, TypeIdError, nil)
	}

	// Build a name→field index map.
	fieldIndex := make(map[string]int, len(st.Fields))
	for i, f := range st.Fields {
		fieldIndex[f.Name] = i
	}

	// Resolve each field initializer.
	typedFields := make([]TypedFieldInit, 0, len(e.Fields))
	seen := make(map[string]bool, len(e.Fields))
	for _, fi := range e.Fields {
		fieldName := fi.NameSpan.Text(rc.src)

		// Check for duplicate field in literal.
		if seen[fieldName] {
			// Duplicate field in literal is an error, but keep going.
			rc.diags = append(rc.diags, invalidFieldDiag(
				fi.NameSpan,
				typeName,
				fieldName,
			))
			continue
		}
		seen[fieldName] = true

		// Check field exists on struct.
		fIdx, ok := fieldIndex[fieldName]
		if !ok {
			rc.diags = append(rc.diags, invalidFieldDiag(
				fi.NameSpan,
				typeName,
				fieldName,
			))
			continue
		}

		// Resolve the value with the field's type as hint.
		expectedFieldType := st.Fields[fIdx].Type
		value := rc.resolveExpr(fi.Value, &expectedFieldType)

		if value.Type() != TypeIdError && value.Type() != expectedFieldType {
			rc.diags = append(rc.diags, typeMismatchDiag(
				fi.Value.GetSpan(),
				rc.typeName(expectedFieldType),
				rc.typeName(value.Type()),
			))
		}

		typedFields = append(typedFields, TypedFieldInit{
			FieldInit: &fi,
			Value:     value,
			FieldIdx:  fIdx,
		})
	}

	// Check for missing fields.
	if len(typedFields) != len(st.Fields) {
		for _, f := range st.Fields {
			if !seen[f.Name] {
				rc.diags = append(rc.diags, invalidFieldDiag(
					e.TypeNameSpan,
					typeName,
					f.Name,
				))
			}
		}
	}

	return NewTypedObjectLiteralExpr(e, typeID, typedFields)
}

// resolveArrayLiteral resolves an array literal. All elements must have the
// same type. An empty array requires a type context.
func (rc *resolveContext) resolveArrayLiteral(e *ast.ArrayLiteralExpr, expectedType *TypeId) TypedExpr {
	if len(e.Elements) == 0 {
		// Empty array: must have a type context.
		if expectedType != nil && *expectedType != TypeIdError {
			elemType, ok := rc.lookupVecType(*expectedType)
			if ok {
				return NewTypedArrayLiteralExpr(e, *expectedType, nil)
			}
			_ = elemType
		}
		rc.diags = append(rc.diags, emptyArrayNoContextDiag(e.Span))
		return NewTypedArrayLiteralExpr(e, TypeIdError, nil)
	}

	// Non-empty array: resolve each element and check uniformity.
	elements := make([]TypedExpr, 0, len(e.Elements))
	var elemType TypeId = TypeIdError
	firstSet := false

	for _, elem := range e.Elements {
		typed := rc.resolveExpr(elem, nil)
		elements = append(elements, typed)

		if typed.Type() == TypeIdError {
			continue
		}

		if !firstSet {
			elemType = typed.Type()
			firstSet = true
			continue
		}

		if typed.Type() != elemType {
			rc.diags = append(rc.diags, mixedArrayElementsDiag(
				elem.GetSpan(),
				rc.typeName(elemType),
				rc.typeName(typed.Type()),
			))
		}
	}

	// Construct Vec(T) type.
	var arrayType TypeId = TypeIdError
	if elemType != TypeIdError {
		arrayType = rc.types.vecOf(elemType)
	}

	return NewTypedArrayLiteralExpr(e, arrayType, elements)
}

// resolveFallback resolves a fallback (else) expression. Both sides must have
// the same type.
func (rc *resolveContext) resolveFallback(e *ast.FallbackExpr, expectedType *TypeId) TypedExpr {
	value := rc.resolveExpr(e.Value, expectedType)
	fallback := rc.resolveExpr(e.Fallback, expectedType)

	resultType := value.Type()
	if value.Type() != TypeIdError && fallback.Type() != TypeIdError {
		if value.Type() != fallback.Type() {
			rc.diags = append(rc.diags, typeMismatchDiag(
				e.Fallback.GetSpan(),
				rc.typeName(value.Type()),
				rc.typeName(fallback.Type()),
			))
			resultType = TypeIdError
		}
	} else if resultType == TypeIdError && fallback.Type() != TypeIdError {
		resultType = fallback.Type()
	}

	return NewTypedFallbackExpr(e, resultType, value, fallback)
}

// ==========================================
// Function Body Resolution
// ==========================================

// resolveFunctionBody resolves a function declaration body. It binds
// parameters in a new scope and resolves the body statements.
func (rc *resolveContext) resolveFunctionBody(fn *ast.FunctionDef, symID SymbolId) *TypedFunctionDecl {
	sym, ok := rc.symbols.Get(symID)
	if !ok {
		return NewTypedFunctionDecl(fn, SymbolIdError, TypedBlockStmt{})
	}
	funcSym, ok := sym.AsFunction()
	if !ok {
		return NewTypedFunctionDecl(fn, symID, TypedBlockStmt{})
	}

	// Save and restore enclosing function context.
	prevFunc := rc.inFunction
	rc.inFunction = funcSym
	defer func() { rc.inFunction = prevFunc }()

	// Push function scope and bind parameters.
	rc.pushScope()
	defer rc.popScope()

	for _, paramID := range funcSym.Params {
		paramSym, ok := rc.symbols.Get(paramID)
		if !ok {
			continue
		}
		rc.scope.Bind(paramSym.Name, paramID)
	}

	// Resolve body.
	body := rc.resolveBlockStmtInPlace(&fn.Body)

	return NewTypedFunctionDecl(fn, symID, *body)
}

// ==========================================
// Operator Type Compatibility
// ==========================================

// binaryOpType returns the result type for a binary operator applied to left
// and right operand types. It returns TypeIdError, false on mismatch.
func binaryOpType(op ast.BinaryOp, left, right TypeId) (TypeId, bool) {
	// Poison propagates: if either operand is poisoned, suppress errors.
	if left == TypeIdError || right == TypeIdError {
		return TypeIdError, true
	}

	switch op {
	case ast.OpAdd:
		if left == TypeIdInt && right == TypeIdInt {
			return TypeIdInt, true
		}
		if left == TypeIdString && right == TypeIdString {
			return TypeIdString, true
		}
	case ast.OpSub, ast.OpMul, ast.OpDiv, ast.OpMod:
		if left == TypeIdInt && right == TypeIdInt {
			return TypeIdInt, true
		}
	case ast.OpAnd, ast.OpOr:
		if left == TypeIdBool && right == TypeIdBool {
			return TypeIdBool, true
		}
	case ast.OpEq, ast.OpNe:
		if left == right {
			switch left {
			case TypeIdInt, TypeIdBool, TypeIdString:
				return TypeIdBool, true
			}
		}
	case ast.OpLt, ast.OpLe, ast.OpGt, ast.OpGe:
		if left == TypeIdInt && right == TypeIdInt {
			return TypeIdBool, true
		}
		if left == TypeIdString && right == TypeIdString {
			return TypeIdBool, true
		}
	}

	return TypeIdError, false
}

// unaryOpType returns the result type for a unary operator applied to an
// operand type. It returns TypeIdError, false on mismatch.
func unaryOpType(op ast.UnaryOp, operand TypeId) (TypeId, bool) {
	if operand == TypeIdError {
		return TypeIdError, true
	}

	switch op {
	case ast.OpNeg:
		if operand == TypeIdInt {
			return TypeIdInt, true
		}
	case ast.OpNot:
		if operand == TypeIdBool {
			return TypeIdBool, true
		}
	}

	return TypeIdError, false
}

// binaryOpLexeme returns the source-level lexeme for a binary operator.
func binaryOpLexeme(op ast.BinaryOp) string {
	switch op {
	case ast.OpAdd:
		return "+"
	case ast.OpSub:
		return "-"
	case ast.OpMul:
		return "*"
	case ast.OpDiv:
		return "/"
	case ast.OpMod:
		return "%"
	case ast.OpAnd:
		return "&&"
	case ast.OpOr:
		return "||"
	case ast.OpEq:
		return "=="
	case ast.OpNe:
		return "!="
	case ast.OpLt:
		return "<"
	case ast.OpLe:
		return "<="
	case ast.OpGt:
		return ">"
	case ast.OpGe:
		return ">="
	default:
		return "?"
	}
}

// unaryOpLexeme returns the source-level lexeme for a unary operator.
func unaryOpLexeme(op ast.UnaryOp) string {
	switch op {
	case ast.OpNeg:
		return "-"
	case ast.OpNot:
		return "!"
	default:
		return "?"
	}
}
