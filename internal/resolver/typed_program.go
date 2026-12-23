package resolver

import (
	"maki/internal/common"
	"maki/internal/parser/ast"
)

// ===========================================
// TypedProgram
// == ========================================

// TypedProgram is the fully resolved output of semantic analysis. It holds
// typed statements, typed declarations (functions and types), the type and
// symbol registries, and all collected diagnostics. The interpreter consumes
// a TypedProgram directly with no further name or type resolution.
type TypedProgram struct {
	Statements   []TypedStmt
	Declarations []TypedDecl
	Types        *TypeRegistry
	Symbols      *SymbolRegistry
	Diagnostics  []common.Diag
}

// == ========================================
// Typed Expressions
// ==========================================

// TypedExpr wraps an AST expression with its resolved TypeId.
type TypedExpr interface {
	// Expr returns the original AST expression node.
	Expr() ast.Expr
	// Type returns the resolved TypeId of this expression.
	Type() TypeId
}

// TypedLiteralExpr wraps a literal expression with its resolved type.
type TypedLiteralExpr struct {
	*ast.LiteralExpr
	Typ TypeId
}

func (e *TypedLiteralExpr) Expr() ast.Expr { return e.LiteralExpr }
func (e *TypedLiteralExpr) Type() TypeId   { return e.Typ }

// TypedIdentifierExpr wraps an identifier expression with its resolved type and
// symbol reference.
type TypedIdentifierExpr struct {
	*ast.IdentifierExpr
	Typ TypeId
	Ref SymbolId
}

func (e *TypedIdentifierExpr) Expr() ast.Expr { return e.IdentifierExpr }
func (e *TypedIdentifierExpr) Type() TypeId   { return e.Typ }

// TypedCallExpr wraps a call expression with its resolved type, typed callee,
// and typed arguments.
type TypedCallExpr struct {
	*ast.CallExpr
	Typ    TypeId
	Callee TypedExpr
	Args   []TypedExpr
}

func (e *TypedCallExpr) Expr() ast.Expr { return e.CallExpr }
func (e *TypedCallExpr) Type() TypeId   { return e.Typ }

// TypedFieldAccessExpr wraps a field-access expression with its resolved type,
// typed target, and field index within the stuct type.
type TypedFieldAccessExpr struct {
	*ast.FieldAccessExpr
	Typ      TypeId
	Target   TypedExpr
	FieldIdx int
}

func (e *TypedFieldAccessExpr) Expr() ast.Expr { return e.FieldAccessExpr }
func (e *TypedFieldAccessExpr) Type() TypeId   { return e.Typ }

// TypedIndexExpr wraps an index expression with its resolved type, typed
// target, and typed index.
type TypedIndexExpr struct {
	*ast.IndexExpr
	Typ    TypeId
	Target TypedExpr
	Index  TypedExpr
}

func (e *TypedIndexExpr) Expr() ast.Expr { return e.IndexExpr }
func (e *TypedIndexExpr) Type() TypeId   { return e.Typ }

// TypedObjectLiteralExpr wraps a stuct literal expression with its resolved
// type and typed field initializers.
type TypedObjectLiteralExpr struct {
	*ast.ObjectLiteralExpr
	Typ    TypeId
	Fields []TypedFieldInit
}

func (e *TypedObjectLiteralExpr) Expr() ast.Expr { return e.ObjectLiteralExpr }
func (e *TypedObjectLiteralExpr) Type() TypeId   { return e.Typ }

// TypedFieldInit wraps a stuct field initializer with its typed value and
// field index.
type TypedFieldInit struct {
	*ast.FieldInit
	Value    TypedExpr
	FieldIdx int
}

// TypedFallbackExpr wraps a fallback (else) expression with its resolved type
// and typed sub-expressions.
type TypedFallbackExpr struct {
	*ast.FallbackExpr
	Typ      TypeId
	Value    TypedExpr
	Fallback TypedExpr
}

func (e *TypedFallbackExpr) Expr() ast.Expr { return e.FallbackExpr }
func (e *TypedFallbackExpr) Type() TypeId   { return e.Typ }

// TypedArrayLiteralExpr wraps an array literal expression with its resolved
// element type and typed elements.
type TypedArrayLiteralExpr struct {
	*ast.ArrayLiteralExpr
	Typ      TypeId
	Elements []TypedExpr
}

func (e *TypedArrayLiteralExpr) Expr() ast.Expr { return e.ArrayLiteralExpr }
func (e *TypedArrayLiteralExpr) Type() TypeId   { return e.Typ }

// TypedErrorExpr wraps a poisoned expression placeholder. Its type is always
// TypeIdError.
type TypedErrorExpr struct {
	*ast.ErrorExpr
	Typ TypeId
}

func (e *TypedErrorExpr) Expr() ast.Expr { return e.ErrorExpr }
func (e *TypedErrorExpr) Type() TypeId   { return e.Typ }

// TypedBinaryExpr wraps a binary expression with its resolved type and typed
// operands.
type TypedBinaryExpr struct {
	*ast.BinaryExpr
	Typ   TypeId
	Left  TypedExpr
	Right TypedExpr
}

func (e *TypedBinaryExpr) Expr() ast.Expr { return e.BinaryExpr }
func (e *TypedBinaryExpr) Type() TypeId   { return e.Typ }

// TypedUnaryExpr wraps a unary expression with its resolved type and typed
// operand.
type TypedUnaryExpr struct {
	*ast.UnaryExpr
	Typ     TypeId
	Operand TypedExpr
}

func (e *TypedUnaryExpr) Expr() ast.Expr { return e.UnaryExpr }
func (e *TypedUnaryExpr) Type() TypeId   { return e.Typ }

// ==========================================
// Typed Statements
// ==========================================

// TypedStmt wraps an AST statment with resolved scope and type info.
type TypedStmt interface {
	// Stmt retuns the original AST statement node.
	Stmt() ast.Statement
}

// TypedLetStmt wraps a let statement with the resolved symbol of the bound
// variable and the typed initializer.
type TypedLetStmt struct {
	*ast.LetStatement
	Symbol SymbolId
	Value  TypedExpr
}

func (s *TypedLetStmt) Stmt() ast.Statement { return s.LetStatement }

// TypedBlockStmt wraps a block statement with its typed sub-statments.
type TypedBlockStmt struct {
	*ast.BlockStatement
	Stmts []TypedStmt
}

func (s *TypedBlockStmt) Stmt() ast.Statement { return s.BlockStatement }

// TypedIfBranch wraps an if-branch condition and body.
type TypedIfBranch struct {
	Cond TypedExpr
	Body TypedBlockStmt
}

// TypedElseBranch wraps an else-branch body.
type TypedElseBranch struct {
	Body TypedBlockStmt
}

// TypedIfStmt wraps an if statement with typed branches.
type TypedIfStmt struct {
	*ast.IfStatement
	Branches []TypedIfBranch
	Else     *TypedElseBranch
}

func (s *TypedIfStmt) Stmt() ast.Statement { return s.IfStatement }

// TypedForStmt wraps a for loop with its typed body.
type TypedForStmt struct {
	*ast.ForStatement
	Body TypedBlockStmt
}

func (s *TypedForStmt) Stmt() ast.Statement { return s.ForStatement }

// TypedAssignStmt wraps an assignment statement with typed target and value.
type TypedAssignStmt struct {
	*ast.AssignStatement
	Target TypedExpr
	Value  TypedExpr
}

func (s *TypedAssignStmt) Stmt() ast.Statement { return s.AssignStatement }

// TypedExprStmt wraps an expression statment with its typed value.
type TypedExprStmt struct {
	*ast.ExprStatement
	Value TypedExpr
}

func (s *TypedExprStmt) Stmt() ast.Statement { return s.ExprStatement }

// TypedBreakStmt wraps a break statement.
type TypedBreakStmt struct {
	*ast.BreakStatement
}

func (s *TypedBreakStmt) Stmt() ast.Statement { return s.BreakStatement }

// TypedContinueStmt wraps a continue statement.
type TypedContinueStmt struct {
	*ast.ContinueStatement
}

func (s *TypedContinueStmt) Stmt() ast.Statement { return s.ContinueStatement }

// TypedReturnStmt wraps a return statement with its typed value (nil for bare
// returns).
type TypedReturnStmt struct {
	*ast.ReturnStatement
	Value TypedExpr
}

func (s *TypedReturnStmt) Stmt() ast.Statement { return s.ReturnStatement }

// TypedErrorStmt wraps a poisoned statement placeholder.
type TypedErrorStmt struct {
	*ast.ErrorStatement
}

func (s *TypedErrorStmt) Stmt() ast.Statement { return s.ErrorStatement }

// == ========================================
// Typed Declarations
// == ========================================

// TypedDecl wraps a static declaration with resolved type info.
type TypedDecl interface {
	isTypedDecl()
}

// TypedFunctionDecl wraps a function declaration with its resolved symbol and
// typed body.
type TypedFunctionDecl struct {
	*ast.FunctionDef
	Symbol SymbolId
	Body   TypedBlockStmt
}

func (*TypedFunctionDecl) isTypedDecl() {}

// TypedStructDecl wraps a stuct type declaration with its resolved TypeId.
type TypedStructDecl struct {
	*ast.StructTypeDef
	Typ TypeId
}

func (*TypedStructDecl) isTypedDecl() {}

// ==========================================
// Constructors
// ==========================================

// NewTypedLiteralExpr creates a typed literal expression.
func NewTypedLiteralExpr(expr *ast.LiteralExpr, typ TypeId) *TypedLiteralExpr {
	return &TypedLiteralExpr{LiteralExpr: expr, Typ: typ}
}

// NewTypedIdentifierExpr creates a typed identifier expression.
func NewTypedIdentifierExpr(expr *ast.IdentifierExpr, typ TypeId, ref SymbolId) *TypedIdentifierExpr {
	return &TypedIdentifierExpr{IdentifierExpr: expr, Typ: typ, Ref: ref}
}

// NewTypedCallExpr creates a typed call expression.
func NewTypedCallExpr(expr *ast.CallExpr, typ TypeId, callee TypedExpr, args []TypedExpr) *TypedCallExpr {
	return &TypedCallExpr{CallExpr: expr, Typ: typ, Callee: callee, Args: args}
}

// NewTypedFieldAccessExpr creates a typed field-access expression.
func NewTypedFieldAccessExpr(expr *ast.FieldAccessExpr, typ TypeId, target TypedExpr, fieldIdx int) *TypedFieldAccessExpr {
	return &TypedFieldAccessExpr{FieldAccessExpr: expr, Typ: typ, Target: target, FieldIdx: fieldIdx}
}

// NewTypedIndexExpr creates a typed index expression.
func NewTypedIndexExpr(expr *ast.IndexExpr, typ TypeId, target TypedExpr, index TypedExpr) *TypedIndexExpr {
	return &TypedIndexExpr{IndexExpr: expr, Typ: typ, Target: target, Index: index}
}

// NewTypedObjectLiteralExpr creates a typed stuct literal expression.
func NewTypedObjectLiteralExpr(expr *ast.ObjectLiteralExpr, typ TypeId, fields []TypedFieldInit) *TypedObjectLiteralExpr {
	return &TypedObjectLiteralExpr{ObjectLiteralExpr: expr, Typ: typ, Fields: fields}
}

// NewTypedFallbackExpr creates a typed fallback expression.
func NewTypedFallbackExpr(expr *ast.FallbackExpr, typ TypeId, value TypedExpr, fallback TypedExpr) *TypedFallbackExpr {
	return &TypedFallbackExpr{FallbackExpr: expr, Typ: typ, Value: value, Fallback: fallback}
}

// NewTypedArrayLiteralExpr creates a typed array literal expression.
func NewTypedArrayLiteralExpr(expr *ast.ArrayLiteralExpr, typ TypeId, elements []TypedExpr) *TypedArrayLiteralExpr {
	return &TypedArrayLiteralExpr{ArrayLiteralExpr: expr, Typ: typ, Elements: elements}
}

// NewTypedErrorExpr creates a typed poison expression.
func NewTypedErrorExpr(expr *ast.ErrorExpr) *TypedErrorExpr {
	return &TypedErrorExpr{ErrorExpr: expr, Typ: TypeIdError}
}

// NewTypedBinaryExpr creates a typed binary expression.
func NewTypedBinaryExpr(expr *ast.BinaryExpr, typ TypeId, left TypedExpr, right TypedExpr) *TypedBinaryExpr {
	return &TypedBinaryExpr{BinaryExpr: expr, Typ: typ, Left: left, Right: right}
}

// NewTypedUnaryExpr creates a typed unary expression.
func NewTypedUnaryExpr(expr *ast.UnaryExpr, typ TypeId, operand TypedExpr) *TypedUnaryExpr {
	return &TypedUnaryExpr{UnaryExpr: expr, Typ: typ, Operand: operand}
}

// NewTypedLetStmt creates a typed let statement.
func NewTypedLetStmt(stmt *ast.LetStatement, symbol SymbolId, value TypedExpr) *TypedLetStmt {
	return &TypedLetStmt{LetStatement: stmt, Symbol: symbol, Value: value}
}

// NewTypedBlockStmt creates a typed block statement.
func NewTypedBlockStmt(stmt *ast.BlockStatement, stmts []TypedStmt) *TypedBlockStmt {
	return &TypedBlockStmt{BlockStatement: stmt, Stmts: stmts}
}

// NewTypedIfStmt creates a typed if statement.
func NewTypedIfStmt(stmt *ast.IfStatement, branches []TypedIfBranch, elseBranch *TypedElseBranch) *TypedIfStmt {
	return &TypedIfStmt{IfStatement: stmt, Branches: branches, Else: elseBranch}
}

// NewTypedForStmt creates a typed for statement.
func NewTypedForStmt(stmt *ast.ForStatement, body TypedBlockStmt) *TypedForStmt {
	return &TypedForStmt{ForStatement: stmt, Body: body}
}

// NewTypedAssignStmt creates a typed assignment statement.
func NewTypedAssignStmt(stmt *ast.AssignStatement, target TypedExpr, value TypedExpr) *TypedAssignStmt {
	return &TypedAssignStmt{AssignStatement: stmt, Target: target, Value: value}
}

// NewTypedExprStmt creates a typed expression statement.
func NewTypedExprStmt(stmt *ast.ExprStatement, value TypedExpr) *TypedExprStmt {
	return &TypedExprStmt{ExprStatement: stmt, Value: value}
}

// NewTypedBreakStmt creates a typed break statement.
func NewTypedBreakStmt(stmt *ast.BreakStatement) *TypedBreakStmt {
	return &TypedBreakStmt{BreakStatement: stmt}
}

// NewTypedContinueStmt creates a typed continue statement.
func NewTypedContinueStmt(stmt *ast.ContinueStatement) *TypedContinueStmt {
	return &TypedContinueStmt{ContinueStatement: stmt}
}

// NewTypedReturnStmt creates a typed return statement.
func NewTypedReturnStmt(stmt *ast.ReturnStatement, value TypedExpr) *TypedReturnStmt {
	return &TypedReturnStmt{ReturnStatement: stmt, Value: value}
}

// NewTypedErrorStmt creates a typed error statement.
func NewTypedErrorStmt(stmt *ast.ErrorStatement) *TypedErrorStmt {
	return &TypedErrorStmt{ErrorStatement: stmt}
}

// NewTypedFunctionDecl creates a typed function declaration.
func NewTypedFunctionDecl(decl *ast.FunctionDef, symbol SymbolId, body TypedBlockStmt) *TypedFunctionDecl {
	return &TypedFunctionDecl{FunctionDef: decl, Symbol: symbol, Body: body}
}

// NewTypedStructDecl creates a typed stuct declaration.
func NewTypedStructDecl(decl *ast.StructTypeDef, typ TypeId) *TypedStructDecl {
	return &TypedStructDecl{StructTypeDef: decl, Typ: typ}
}
