package parser

import (
	"maki/internal/common"
	"maki/internal/parser/ast"
	"maki/internal/tokenizer"
)

func errorBlock(span common.Span) ast.BlockStatement {
	return ast.BlockStatement{
		Span:       span,
		Statements: []ast.Statement{&ast.ErrorStatement{Span: span}},
	}
}

// parseBlock parses a braced statement block. It owns the braces: recovery at
// the closing brace returns a normal block, while reaching EOF reports an
// unclosed delimiter and returns parseAbort with the boundary unconsumed.
func (p *parser) parseBlock() (ast.BlockStatement, error) {
	opener := p.advance() // consume "{"
	block := ast.BlockStatement{Span: opener.Span}

	for {
		if p.check(tokenizer.RBrace) {
			closeTok := p.advance()
			block.Span = cover(opener.Span, closeTok.Span)
			return block, nil
		}
		if p.isAtEnd() {
			p.report(unclosedDelimiter(p.peek().Span, opener.Span, "{", "}"))
			block.Span = cover(opener.Span, p.peek().Span)
			block.Statements = append(block.Statements, &ast.ErrorStatement{Span: p.peek().Span})
			return block, parseAbort
		}
		if p.check(tokenizer.Semi) {
			// A stray terminator inside a block carries no statement.
			p.advance()
			continue
		}

		stmt, err := p.parseStmt()
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		if err == nil {
			continue
		}

		if p.check(tokenizer.RBrace) || p.isAtEnd() {
			continue
		}
		if p.check(tokenizer.Semi) {
			p.advance()
			continue
		}
		if canStartStmt(p.peek().Tag) {
			// The statement stopped at the start of the next statement.
			continue
		}
		if p.check(tokenizer.DefKw) {
			// def is not allowed inside a block; consume the keyword so the
			// recovery loop always makes progress.
			p.advance()
		}
		if !p.syncTo(blockRecoverySync) {
			continue
		}
		if p.check(tokenizer.Semi) {
			p.advance()
		}
	}
}

func (p *parser) parseStmt() (ast.Statement, error) {
	switch p.peek().Tag {
	case tokenizer.LetKw:
		return p.parseLetStmt()
	case tokenizer.ReturnKw:
		return p.parseReturnStmt()
	case tokenizer.IfKw:
		return p.parseIfStmt()
	case tokenizer.ForKw:
		return p.parseForStmt()
	case tokenizer.BreakKw:
		return p.parseBreakStmt()
	case tokenizer.ContinueKw:
		return p.parseContinueStmt()
	case tokenizer.Ident,
		tokenizer.LitInt,
		tokenizer.LitString,
		tokenizer.TrueKw,
		tokenizer.FalseKw,
		tokenizer.LParen,
		tokenizer.LBracket:
		return p.parseAssignOrExprStmt()
	default:
		tok := p.peek()
		p.report(unexpectedToken(tok, p.src, "a statement"))
		if p.isAtEnd() || p.check(tokenizer.RBrace) {
			return &ast.ErrorStatement{Span: tok.Span}, parseAbort
		}
		p.advance()
		err := p.recoverStatement()
		return &ast.ErrorStatement{Span: cover(tok.Span, p.peek().Span)}, err
	}
}

func (p *parser) parseLetStmt() (ast.Statement, error) {
	letTok := p.advance()
	start := letTok.Span

	if !p.check(tokenizer.Ident) {
		p.report(unexpectedToken(p.peek(), p.src, "an identifier"))
		stmt := &ast.ErrorStatement{Span: cover(start, p.peek().Span)}
		err := p.recoverStatement()
		return stmt, err
	}
	name := p.advance()

	stmt := &ast.LetStatement{
		NameSpan: name.Span,
		Span:     cover(start, name.Span),
	}

	if !p.check(tokenizer.Assign) {
		if p.isAtEnd() || p.check(tokenizer.Semi) || p.check(tokenizer.RBrace) ||
			isOuterKeyword(p.peek().Tag) || p.check(tokenizer.ElseKw) {
			p.report(unexpectedToken(p.peek(), p.src, "'='"))
			stmt.Value = errorExpr(p.peek().Span)
			stmt.Span = cover(start, p.peek().Span)
			err := p.recoverStatement()
			return stmt, err
		}

		typ, err := p.parseTypeExpr()
		if typ == nil {
			typ = &ast.ErrorType{Span: p.peek().Span}
		}
		stmt.TypeAnn = typ
		if err != nil && !p.check(tokenizer.Assign) {
			stmt.Value = errorExpr(p.peek().Span)
			stmt.Span = cover(start, p.peek().Span)
			rerr := p.recoverStatement()
			return stmt, rerr
		}
	}

	if !p.check(tokenizer.Assign) {
		p.report(unexpectedToken(p.peek(), p.src, "'='"))
		stmt.Value = errorExpr(p.peek().Span)
		stmt.Span = cover(start, p.peek().Span)
		err := p.recoverStatement()
		return stmt, err
	}
	p.advance() // consume "="

	value, err := p.parseExpr()
	if value == nil {
		value = errorExpr(p.peek().Span)
	}
	stmt.Value = value
	stmt.Span = cover(start, value.GetSpan())
	if err != nil {
		stmt.Span = cover(start, p.peek().Span)
		rerr := p.recoverStatement()
		return stmt, rerr
	}

	return stmt, p.finishStatement()
}

func (p *parser) parseReturnStmt() (ast.Statement, error) {
	retTok := p.advance()
	stmt := &ast.ReturnStatement{Span: retTok.Span}

	if p.isAtEnd() || p.check(tokenizer.Semi) || p.check(tokenizer.RBrace) {
		return stmt, p.finishStatement()
	}

	value, err := p.parseExpr()
	if value == nil {
		value = errorExpr(p.peek().Span)
	}
	stmt.Value = value
	stmt.Span = cover(retTok.Span, value.GetSpan())
	if err != nil {
		stmt.Span = cover(retTok.Span, p.peek().Span)
		rerr := p.recoverStatement()
		return stmt, rerr
	}

	return stmt, p.finishStatement()
}

func (p *parser) parseBreakStmt() (ast.Statement, error) {
	tok := p.advance()
	stmt := &ast.BreakStatement{Span: tok.Span}
	return stmt, p.finishStatement()
}

func (p *parser) parseContinueStmt() (ast.Statement, error) {
	tok := p.advance()
	stmt := &ast.ContinueStatement{Span: tok.Span}
	return stmt, p.finishStatement()
}

func (p *parser) parseAssignOrExprStmt() (ast.Statement, error) {
	start := p.peek().Span

	target, err := p.parsePostfix()
	if target == nil {
		target = errorExpr(p.peek().Span)
	}
	if err != nil {
		stmt := &ast.ExprStatement{Span: cover(start, target.GetSpan()), Value: target}
		stmt.Span = cover(start, p.peek().Span)
		rerr := p.recoverStatement()
		return stmt, rerr
	}

	if !p.check(tokenizer.Assign) {
		stmt := &ast.ExprStatement{Span: cover(start, target.GetSpan()), Value: target}
		return stmt, p.finishStatement()
	}
	p.advance() // consume "="

	if !isAssignTarget(target) {
		p.report(invalidAssignTarget(target.GetSpan()))
		target = errorExpr(target.GetSpan())
	}

	value, verr := p.parseExpr()
	if value == nil {
		value = errorExpr(p.peek().Span)
	}
	stmt := &ast.AssignStatement{
		Span:   cover(start, value.GetSpan()),
		Target: target,
		Value:  value,
	}
	if verr != nil {
		stmt.Span = cover(start, p.peek().Span)
		rerr := p.recoverStatement()
		return stmt, rerr
	}

	return stmt, p.finishStatement()
}

func isAssignTarget(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.IdentifierExpr, *ast.FieldAccessExpr, *ast.IndexExpr, *ast.ErrorExpr:
		return true
	default:
		return false
	}
}

// parseHeaderBlock parses the body block of an if or for header. A missing or
// misplaced opening brace is reported and recovered as an aborted statement so
// the enclosing block or program loop can continue.
func (p *parser) parseHeaderBlock(header string) (ast.BlockStatement, error) {
	if p.check(tokenizer.LBrace) {
		return p.parseBlock()
	}
	if p.check(tokenizer.Semi) && p.peekNext().Tag == tokenizer.LBrace {
		brace := p.peekNext()
		p.report(openingBraceOnNewLine(brace.Span, header))
		p.advance() // consume the inserted semicolon
		return p.parseBlock()
	}

	tok := p.peek()
	p.report(unexpectedToken(tok, p.src, "'{'"))

	if p.isAtEnd() || p.check(tokenizer.RBrace) || canStartStmt(tok.Tag) || isOuterKeyword(tok.Tag) {
		return errorBlock(tok.Span), parseAbort
	}
	_ = p.recoverStatement()
	return errorBlock(cover(tok.Span, p.peek().Span)), parseAbort
}

// parseHeaderBodyAfterExpr handles the body after a header expression that
// already failed. When a brace is available it still parses the body so errors
// inside the body are reported independently.
func (p *parser) parseHeaderBodyAfterExpr(header string, exprFailed bool) (ast.BlockStatement, error) {
	if !exprFailed {
		return p.parseHeaderBlock(header)
	}
	if p.check(tokenizer.LBrace) {
		return p.parseBlock()
	}
	if p.check(tokenizer.Semi) && p.peekNext().Tag == tokenizer.LBrace {
		p.advance()
		return p.parseBlock()
	}

	tok := p.peek()
	_ = p.recoverStatement()
	return errorBlock(cover(tok.Span, p.peek().Span)), parseAbort
}

func (p *parser) parseIfStmt() (ast.Statement, error) {
	ifTok := p.advance()
	start := ifTok.Span
	stmt := &ast.IfStatement{Span: start}

	for {
		cond, condErr := p.parseExprInHeader("if")
		if cond == nil {
			cond = errorExpr(p.peek().Span)
		}

		body, bodyErr := p.parseHeaderBodyAfterExpr("if", condErr != nil)
		stmt.Branches = append(stmt.Branches, ast.IfBranch{Cond: cond, Body: body})
		stmt.Span = cover(start, body.Span)
		if bodyErr != nil {
			stmt.Span = cover(start, p.peek().Span)
			return stmt, bodyErr
		}

		if !p.check(tokenizer.ElseKw) {
			break
		}
		p.advance() // consume "else"

		if p.check(tokenizer.IfKw) {
			p.advance() // consume "if" and flatten into this IfStatement
			continue
		}

		if p.check(tokenizer.LBrace) {
			elseBody, elseErr := p.parseBlock()
			stmt.Else = &ast.ElseBranch{Body: elseBody}
			stmt.Span = cover(start, elseBody.Span)
			if elseErr != nil {
				stmt.Span = cover(start, p.peek().Span)
				return stmt, elseErr
			}
			break
		}

		p.report(unexpectedToken(p.peek(), p.src, "'{' or 'if'"))
		elseErr := p.recoverStatement()
		stmt.Else = &ast.ElseBranch{Body: errorBlock(p.peek().Span)}
		stmt.Span = cover(start, p.peek().Span)
		return stmt, elseErr
	}

	return stmt, p.finishStatement()
}

func (p *parser) parseForStmt() (ast.Statement, error) {
	forTok := p.advance()
	start := forTok.Span
	stmt := &ast.ForStatement{Span: start}

	if p.check(tokenizer.LBrace) {
		body, err := p.parseBlock()
		stmt.Body = body
		stmt.Span = cover(start, body.Span)
		if err != nil {
			stmt.Span = cover(start, p.peek().Span)
			return stmt, err
		}
		return stmt, p.finishStatement()
	}

	if p.check(tokenizer.Ident) && p.peekNext().Tag == tokenizer.InKw {
		nameTok := p.advance()
		span := nameTok.Span
		stmt.IterVar = &span
		p.advance() // consume "in"

		iterable, exprErr := p.parseExprInHeader("for")
		if iterable == nil {
			iterable = errorExpr(p.peek().Span)
		}
		stmt.Iterable = iterable

		body, bodyErr := p.parseHeaderBodyAfterExpr("for", exprErr != nil)
		stmt.Body = body
		stmt.Span = cover(start, body.Span)
		if bodyErr != nil {
			stmt.Span = cover(start, p.peek().Span)
			return stmt, bodyErr
		}
		return stmt, p.finishStatement()
	}

	cond, exprErr := p.parseExprInHeader("for")
	if cond == nil {
		cond = errorExpr(p.peek().Span)
	}
	stmt.Cond = cond

	body, bodyErr := p.parseHeaderBodyAfterExpr("for", exprErr != nil)
	stmt.Body = body
	stmt.Span = cover(start, body.Span)
	if bodyErr != nil {
		stmt.Span = cover(start, p.peek().Span)
		return stmt, bodyErr
	}
	return stmt, p.finishStatement()
}
