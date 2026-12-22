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
package parser
