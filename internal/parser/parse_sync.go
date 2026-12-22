package parser

import (
	"errors"
	"maki/internal/common"
	"maki/internal/tokenizer"
)

// Represents an abort of the parsing process.
var parseAbort = errors.New("parse abort")

// Abort parsing with the given diagnostic.
func (p *parser) abort(diag common.Diag) error {
	p.report(diag)
	return parseAbort
}

var (
	// stmtSync includes every token that can delimit a malformed statement.
	// It includes DefKw so a top-level statement never swallows a following
	// declaration; block recovery handles a stray DefKw as its own error.
	stmtSync = tokenizer.NewTokenTagSet(
		tokenizer.Semi,
		tokenizer.RBrace,
		tokenizer.DefKw,
		tokenizer.LetKw,
		tokenizer.IfKw,
		tokenizer.ForKw,
		tokenizer.ReturnKw,
		tokenizer.BreakKw,
		tokenizer.ContinueKw,
	)

	// blockRecoverySync is used only by parseBlock after a statement aborted.
	// DefKw is intentionally absent: def is not a statement, so the block must
	// consume it as invalid input to guarantee progress.
	blockRecoverySync = tokenizer.NewTokenTagSet(
		tokenizer.Semi,
		tokenizer.RBrace,
		tokenizer.LetKw,
		tokenizer.IfKw,
		tokenizer.ForKw,
		tokenizer.ReturnKw,
		tokenizer.BreakKw,
		tokenizer.ContinueKw,
	)

	topSync = stmtSync

	typeSync = tokenizer.NewTokenTagSet(
		tokenizer.RParen,
		tokenizer.Assign,
		tokenizer.Comma,
		tokenizer.LBrace,
		tokenizer.Semi,
		tokenizer.RBrace,
		tokenizer.DefKw,
		tokenizer.LetKw,
		tokenizer.IfKw,
		tokenizer.ForKw,
		tokenizer.ReturnKw,
		tokenizer.BreakKw,
		tokenizer.ContinueKw,
	)

	structFieldSync = tokenizer.NewTokenTagSet(
		tokenizer.Semi,
		tokenizer.RBrace,
		tokenizer.DefKw,
		tokenizer.LetKw,
		tokenizer.IfKw,
		tokenizer.ForKw,
		tokenizer.ReturnKw,
		tokenizer.BreakKw,
		tokenizer.ContinueKw,
	)

	paramSync = tokenizer.NewTokenTagSet(
		tokenizer.Comma,
		tokenizer.RParen,
		tokenizer.LBrace,
		tokenizer.Semi,
		tokenizer.RBrace,
		tokenizer.DefKw,
		tokenizer.LetKw,
		tokenizer.IfKw,
		tokenizer.ForKw,
		tokenizer.ReturnKw,
		tokenizer.BreakKw,
		tokenizer.ContinueKw,
	)
)

// canStartStmt reports whether tag can begin a statement handled by parseStmt.
func canStartStmt(tag tokenizer.TokenTag) bool {
	switch tag {
	case tokenizer.LetKw,
		tokenizer.ReturnKw,
		tokenizer.IfKw,
		tokenizer.ForKw,
		tokenizer.BreakKw,
		tokenizer.ContinueKw,
		tokenizer.Ident,
		tokenizer.LitInt,
		tokenizer.LitString,
		tokenizer.TrueKw,
		tokenizer.FalseKw,
		tokenizer.LParen,
		tokenizer.LBracket:
		return true
	default:
		return false
	}
}

// isOuterKeyword reports whether tag starts a new statement or declaration
// keyword at a synchronization boundary.
func isOuterKeyword(tag tokenizer.TokenTag) bool {
	switch tag {
	case tokenizer.DefKw,
		tokenizer.LetKw,
		tokenizer.IfKw,
		tokenizer.ForKw,
		tokenizer.ReturnKw,
		tokenizer.BreakKw,
		tokenizer.ContinueKw:
		return true
	default:
		return false
	}
}

// Sync to one of the `boundaries` without consuming it.
//
// This function keeps iterating trying to find one of the boundaries.
// If it finds one, then it returns `true` without consuming the
// boundary itself (so the caller can do it).
//
// Otherwise, if it can't find any of these boundaries, it reaches the end of file
// and returns `false`.
func (p *parser) syncTo(boundaries tokenizer.TokenTagSet) bool {
	for !p.isAtEnd() {
		if boundaries.Contains(p.peek().Tag) {
			return true
		}
		p.advance()
	}
	return false
}

// recoverStatement synchronizes after a statement-level syntax error. It
// consumes a statement terminator when present and leaves statement starters,
// declaration starters, or an outer closing brace for the caller.
func (p *parser) recoverStatement() error {
	if p.isAtEnd() {
		return parseAbort
	}
	if p.check(tokenizer.Semi) {
		p.advance()
		return nil
	}
	if p.check(tokenizer.RBrace) {
		return parseAbort
	}
	if !p.syncTo(stmtSync) {
		return parseAbort
	}
	if p.check(tokenizer.Semi) {
		p.advance()
		return nil
	}
	if p.check(tokenizer.RBrace) {
		return parseAbort
	}
	// Stopped at a statement/declaration starter. Leave it for the enclosing
	// block or program loop.
	return nil
}

// finishStatement consumes a statement terminator after a complete statement.
// An outer closing brace or EOF acts as an implicit terminator and is left
// unconsumed.
func (p *parser) finishStatement() error {
	if p.check(tokenizer.Semi) {
		p.advance()
		return nil
	}
	if p.check(tokenizer.RBrace) || p.isAtEnd() {
		return nil
	}

	p.report(missingStatementTerminator(p.peek(), p.src))
	return p.recoverStatement()
}
