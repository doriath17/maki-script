// Package parser turns a token stream into a syntax tree.
//
// # Expression recovery
//
// Expression parsing distinguishes an invalid AST from a parser that is not
// synchronized. Every expression function returns a non-nil node. A failed
// expression is represented in the tree by ast.ErrorExpr, either directly or
// as a child of a surrounding node whose structure is still meaningful.
// parseAbort only signals that the current function did not reach a token
// boundary owned by itself; the caller must synchronize or pass ownership up.
//
// A construct that recovers at its own comma or closing delimiter returns its
// poisoned AST without an error. If synchronization reaches an outer boundary,
// it returns the poisoned node with parseAbort and leaves that boundary
// unconsumed. Precedence and unary functions do not synchronize. Only
// constructs that own a delimiter do.
//
// Diagnostics are reported where invalid syntax is detected. Synchronization
// and insertion of ErrorExpr never add diagnostics.
//
// Semantic analysis may receive an AST containing ErrorExpr. It must treat
// that node as poison: the expression has an unknown type compatible with
// every expected type, and checks that depend solely on the missing type are
// suppressed. A binding initialized from a poisoned expression remains
// resolvable and itself has poisoned type. Independent, unpoisoned siblings
// are still checked. An AST containing ErrorExpr is invalid and must never be
// executed.
//
// # Statement and declaration recovery
//
// Statements and declarations follow the same ownership rule as expressions.
// A block owns its braces, a parameter list owns its parentheses, and a
// struct body owns its braces. Reaching an outer statement boundary, an outer
// closing brace, or EOF returns parseAbort without consuming that boundary;
// the enclosing block or program loop regains recovery ownership.
//
// Simple statements own their inserted statement terminator. A recovered
// statement that reaches a semicolon consumes it and continues with the next
// statement; a closing brace or EOF is left for the enclosing construct.
// Statements and declarations that cannot be represented keep a poisoned
// node: ErrorStatement for malformed statements, ErrorType for missing or
// malformed annotations, and ErrorTypeDef for malformed struct declarations.
// Partial structure is retained where possible so later statements and
// declarations are analyzed independently. Diagnostics are still reported
// only at the syntax error that caused the failure.
package parser
