package parser

import (
	"maki/internal/common"
	"maki/internal/parser/ast"
	"maki/internal/tokenizer"
	"strconv"
	"strings"
)

// Expression parsing conventions
//
// Every expression function returns a non-nil node. A construct that cannot be
// completed returns a node containing ast.ErrorExpr (or an ErrorExpr itself)
// together with parseAbort. parseAbort means the current function did not
// consume a token boundary owned by its caller; it does not mean the AST was
// discarded.
//
// Only constructs that own a delimiter synchronize. When one recovers at its
// own comma or closing delimiter it returns the poisoned AST without an error,
// so its parent can continue parsing. When synchronization reaches an outer
// boundary, the construct returns without consuming that boundary and reports
// parseAbort to hand recovery ownership to its caller.
//
// Diagnostics are reported only at the point where invalid syntax is detected.
// Synchronization and insertion of ErrorExpr never add diagnostics.

// Recovery boundaries. Identifiers, literals, and prefix operators are
// deliberately excluded: they can start an expression and would make recovery
// stop without making progress.
var (
	exprOuterSync = tokenizer.NewTokenTagSet(
		tokenizer.Semi,
		tokenizer.RBrace,
		tokenizer.RParen,
		tokenizer.RBracket,
		tokenizer.Comma,
		tokenizer.DefKw,
		tokenizer.LetKw,
		tokenizer.IfKw,
		tokenizer.ForKw,
		tokenizer.ReturnKw,
		tokenizer.BreakKw,
		tokenizer.ContinueKw,
	)

	arraySync = tokenizer.NewTokenTagSet(
		tokenizer.Comma, tokenizer.RBracket,
	).Union(exprOuterSync)

	callSync = tokenizer.NewTokenTagSet(
		tokenizer.Comma, tokenizer.RParen,
	).Union(exprOuterSync)

	objectSync = tokenizer.NewTokenTagSet(
		tokenizer.Comma, tokenizer.RBrace,
	).Union(exprOuterSync)

	groupSync = tokenizer.NewTokenTagSet(
		tokenizer.RParen,
	).Union(exprOuterSync)

	indexSync = tokenizer.NewTokenTagSet(
		tokenizer.RBracket,
	).Union(exprOuterSync)
)

func errorExpr(span common.Span) ast.Expr {
	return &ast.ErrorExpr{Span: span}
}

// cover returns a span from start through end.
func cover(start, end common.Span) common.Span {
	return start.Covering(&end)
}

// atEndOfInput reports whether the parser has reached EOF. The tokenizer emits
// an ASI semicolon immediately before EOF after a token such as an identifier;
// inside a delimiter that semicolon is part of the unterminated construct, not
// a statement boundary.
func (p *parser) atEndOfInput() bool {
	return p.isAtEnd() || (p.check(tokenizer.Semi) && p.peekNext().Tag == tokenizer.Eof)
}

func (p *parser) parseExpr() (ast.Expr, error) {
	return p.parseLogicOr()
}

// parseExprWithoutStructLiterals parses an expression in an if or for header.
// Parenthesized expressions temporarily re-enable struct literals.
func (p *parser) parseExprWithoutStructLiterals() (ast.Expr, error) {
	return p.parseExprInHeader("")
}

func (p *parser) parseExprInHeader(header string) (ast.Expr, error) {
	previous := p.disallowStructLiterals
	previousKind := p.headerKind
	p.disallowStructLiterals = true
	p.headerKind = header
	defer func() {
		p.disallowStructLiterals = previous
		p.headerKind = previousKind
	}()

	return p.parseExpr()
}

type parseExprFunc func() (ast.Expr, error)

func (p *parser) parseBinary(next parseExprFunc, operators map[tokenizer.TokenTag]ast.BinaryOp) (ast.Expr, error) {
	start := p.peek().Span

	lhs, err := next()
	if err != nil {
		return lhs, err
	}

	for {
		op, ok := operators[p.peek().Tag]
		if !ok {
			return lhs, nil
		}
		p.advance()

		rhs, err := next()
		if rhs == nil {
			rhs = errorExpr(p.peek().Span)
		}

		lhs = &ast.BinaryExpr{
			Span:  cover(start, rhs.GetSpan()),
			Op:    op,
			Left:  lhs,
			Right: rhs,
		}
		if err != nil {
			return lhs, err
		}
	}
}

func (p *parser) parseLogicOr() (ast.Expr, error) {
	return p.parseBinary(p.parseLogicAnd, map[tokenizer.TokenTag]ast.BinaryOp{
		tokenizer.OrOr: ast.OpOr,
	})
}

func (p *parser) parseLogicAnd() (ast.Expr, error) {
	return p.parseBinary(p.parseEquality, map[tokenizer.TokenTag]ast.BinaryOp{
		tokenizer.AndAnd: ast.OpAnd,
	})
}

func (p *parser) parseEquality() (ast.Expr, error) {
	return p.parseBinary(p.parseComparison, map[tokenizer.TokenTag]ast.BinaryOp{
		tokenizer.Eq: ast.OpEq,
		tokenizer.Ne: ast.OpNe,
	})
}

func (p *parser) parseComparison() (ast.Expr, error) {
	return p.parseBinary(p.parseElseFallback, map[tokenizer.TokenTag]ast.BinaryOp{
		tokenizer.Lt: ast.OpLt,
		tokenizer.Le: ast.OpLe,
		tokenizer.Gt: ast.OpGt,
		tokenizer.Ge: ast.OpGe,
	})
}

func (p *parser) parseElseFallback() (ast.Expr, error) {
	start := p.peek().Span

	value, err := p.parseTerm()
	if err != nil {
		return value, err
	}

	for p.check(tokenizer.ElseKw) {
		p.advance()

		fallback, err := p.parseTerm()
		if fallback == nil {
			fallback = errorExpr(p.peek().Span)
		}

		value = &ast.FallbackExpr{
			Span:     cover(start, fallback.GetSpan()),
			Value:    value,
			Fallback: fallback,
		}
		if err != nil {
			return value, err
		}
	}

	return value, nil
}

func (p *parser) parseTerm() (ast.Expr, error) {
	return p.parseBinary(p.parseFactor, map[tokenizer.TokenTag]ast.BinaryOp{
		tokenizer.Plus:  ast.OpAdd,
		tokenizer.Minus: ast.OpSub,
	})
}

func (p *parser) parseFactor() (ast.Expr, error) {
	return p.parseBinary(p.parseUnary, map[tokenizer.TokenTag]ast.BinaryOp{
		tokenizer.Asterisk: ast.OpMul,
		tokenizer.Slash:    ast.OpDiv,
		tokenizer.Percent:  ast.OpMod,
	})
}

func (p *parser) parseUnary() (ast.Expr, error) {
	tok := p.peek()
	var op ast.UnaryOp
	switch tok.Tag {
	case tokenizer.Minus:
		op = ast.OpNeg
	case tokenizer.Bang:
		op = ast.OpNot
	default:
		return p.parsePostfix()
	}
	p.advance()

	operand, err := p.parseUnary()
	if operand == nil {
		operand = errorExpr(p.peek().Span)
	}

	return &ast.UnaryExpr{
		Span: cover(tok.Span, operand.GetSpan()),
		Op:   op,
		Expr: operand,
	}, err
}

func (p *parser) parsePostfix() (ast.Expr, error) {
	start := p.peek().Span

	expr, err := p.parsePrimary()
	if err != nil {
		return expr, err
	}

	for {
		switch p.peek().Tag {
		case tokenizer.LParen:
			expr, err = p.parseCallSuffix(expr, start)
		case tokenizer.LBracket:
			expr, err = p.parseIndexSuffix(expr, start)
		case tokenizer.Dot:
			expr, err = p.parseFieldSuffix(expr, start)
		default:
			return expr, nil
		}
		if err != nil {
			return expr, err
		}
	}
}

func (p *parser) parseCallSuffix(callee ast.Expr, start common.Span) (ast.Expr, error) {
	opener := p.advance() // consume "("

	result := p.parseExprList(opener, tokenizer.RParen, ")")
	if !result.closed {
		return errorExpr(cover(start, p.peek().Span)), parseAbort
	}
	if !result.validShape {
		return errorExpr(cover(start, result.end.Span)), nil
	}

	return &ast.CallExpr{
		Span:   cover(start, result.end.Span),
		Callee: callee,
		Args:   result.items,
	}, nil
}

func (p *parser) parseIndexSuffix(target ast.Expr, start common.Span) (ast.Expr, error) {
	opener := p.advance() // consume "["

	index, err := p.parseExpr()
	if err != nil {
		if index == nil {
			index = errorExpr(p.peek().Span)
		}
		if !p.syncTo(indexSync) || !p.check(tokenizer.RBracket) {
			return errorExpr(cover(start, p.peek().Span)), parseAbort
		}
		close := p.advance()
		return &ast.IndexExpr{
			Span:   cover(start, close.Span),
			Target: target,
			Index:  index,
		}, nil
	}

	if p.check(tokenizer.RBracket) {
		close := p.advance()
		return &ast.IndexExpr{
			Span:   cover(start, close.Span),
			Target: target,
			Index:  index,
		}, nil
	}

	if p.atEndOfInput() {
		err := p.abort(unclosedDelimiter(p.peek().Span, opener.Span, "[", "]"))
		return errorExpr(cover(start, p.peek().Span)), err
	}

	err = p.abort(unexpectedToken(p.peek(), p.src, "']'"))
	if p.syncTo(indexSync) && p.check(tokenizer.RBracket) {
		close := p.advance()
		return errorExpr(cover(start, close.Span)), nil
	}
	return errorExpr(cover(start, p.peek().Span)), err
}

func (p *parser) parseFieldSuffix(target ast.Expr, start common.Span) (ast.Expr, error) {
	p.advance() // consume "."

	if !p.check(tokenizer.Ident) {
		err := p.abort(unexpectedToken(p.peek(), p.src, "an identifier"))
		return errorExpr(cover(start, p.peek().Span)), err
	}
	field := p.advance()

	return &ast.FieldAccessExpr{
		Span:          cover(start, field.Span),
		Target:        target,
		FieldNameSpan: field.Span,
	}, nil
}

// exprListResult is the result of parsing a delimited expression list.
// validShape is false when the list structure itself is malformed (for
// example, a missing comma). Item-level errors still have a valid list shape
// because the failed item is represented by a poisoned expression.
type exprListResult struct {
	items      []ast.Expr
	closed     bool
	validShape bool
	end        tokenizer.Token
}

func (p *parser) parseExprList(
	opener tokenizer.Token,
	closer tokenizer.TokenTag,
	closerText string,
) exprListResult {
	sync := arraySync
	if closer == tokenizer.RParen {
		sync = callSync
	}

	result := exprListResult{validShape: true}

	for {
		if p.check(closer) {
			result.end = p.advance()
			result.closed = true
			return result
		}
		if p.atEndOfInput() {
			p.report(unclosedDelimiter(
				p.peek().Span,
				opener.Span,
				opener.Tag.String(),
				closerText,
			))
			return result
		}

		item, err := p.parseExpr()
		if item == nil {
			item = errorExpr(p.peek().Span)
		}
		result.items = append(result.items, item)

		if err != nil {
			if !p.recoverExprList(sync, closer) {
				return result
			}
			if p.check(closer) {
				result.end = p.advance()
				result.closed = true
				return result
			}
			// Recovery stopped at a comma owned by this list.
			p.advance()
			continue
		}

		if p.check(tokenizer.Comma) {
			p.advance()
			continue
		}
		if p.check(closer) {
			result.end = p.advance()
			result.closed = true
			return result
		}
		if p.atEndOfInput() {
			p.report(unclosedDelimiter(
				p.peek().Span,
				opener.Span,
				opener.Tag.String(),
				closerText,
			))
			return result
		}

		if p.disallowStructLiterals && p.check(tokenizer.LBrace) {
			p.report(structLiteralInHeader(p.peek().Span, p.headerKind))
			result.validShape = false
			if p.skipBalancedBraces() {
				if p.check(tokenizer.Comma) {
					p.advance()
				}
				continue
			}
			return result
		}

		expected := "',' or '" + closerText + "'"
		p.report(unexpectedToken(p.peek(), p.src, expected))
		result.validShape = false

		if !p.recoverExprList(sync, closer) {
			return result
		}
		if p.check(closer) {
			result.end = p.advance()
			result.closed = true
			return result
		}
		// Recovery stopped at a comma. Keep scanning the list to report later
		// problems, but the structural failure still poisons the construct.
		p.advance()
	}
}

// skipBalancedBraces consumes a brace-delimited block starting at the current
// LBrace, including nested braces. It is used to step over a misplaced struct
// literal in an if/for header without misinterpreting the inner '}' as the
// enclosing block's closer.
func (p *parser) skipBalancedBraces() bool {
	if !p.check(tokenizer.LBrace) {
		return false
	}
	depth := 0
	for !p.isAtEnd() {
		switch p.peek().Tag {
		case tokenizer.LBrace:
			depth++
			p.advance()
		case tokenizer.RBrace:
			depth--
			p.advance()
			if depth == 0 {
				return true
			}
		default:
			p.advance()
		}
	}
	return false
}

// recoverExprList synchronizes to one of sync's boundaries. It reports
// whether the current token is owned by the list (a comma or its closer).
func (p *parser) recoverExprList(sync tokenizer.TokenTagSet, closer tokenizer.TokenTag) bool {
	if !p.syncTo(sync) {
		return false
	}
	return p.check(tokenizer.Comma) || p.check(closer)
}

func (p *parser) parsePrimary() (ast.Expr, error) {
	switch p.peek().Tag {
	case tokenizer.LitInt:
		return p.parseLitInt()
	case tokenizer.LitString:
		return p.parseLitString()
	case tokenizer.TrueKw:
		return p.parseTrue()
	case tokenizer.FalseKw:
		return p.parseFalse()
	case tokenizer.Ident:
		return p.parseIdentOrLitStruct()
	case tokenizer.LParen:
		return p.parseGrouping()
	case tokenizer.LBracket:
		return p.parseLitArray()
	default:
		tok := p.peek()
		return errorExpr(tok.Span), p.abort(
			unexpectedToken(tok, p.src, "a primary expression"),
		)
	}
}

func (p *parser) parseIdentOrLitStruct() (ast.Expr, error) {
	ident := p.advance()

	if p.check(tokenizer.LBrace) && !p.disallowStructLiterals {
		return p.parseObjectLiteral(ident)
	}

	return &ast.IdentifierExpr{Span: ident.Span}, nil
}

func (p *parser) parseObjectLiteral(typeName tokenizer.Token) (ast.Expr, error) {
	opener := p.advance() // consume "{"

	var fields []ast.FieldInit
	validShape := true

	finish := func(close tokenizer.Token) (ast.Expr, error) {
		span := cover(typeName.Span, close.Span)
		if !validShape {
			return errorExpr(span), nil
		}
		return &ast.ObjectLiteralExpr{
			TypeNameSpan: typeName.Span,
			Span:         span,
			Fields:       fields,
		}, nil
	}

	for {
		if p.check(tokenizer.RBrace) {
			return finish(p.advance())
		}
		if p.atEndOfInput() {
			err := p.abort(unclosedDelimiter(
				p.peek().Span,
				opener.Span,
				"{",
				"}",
			))
			return errorExpr(cover(typeName.Span, p.peek().Span)), err
		}

		if !p.check(tokenizer.Ident) {
			p.report(unexpectedToken(p.peek(), p.src, "an identifier"))
			validShape = false
			state, close := p.recoverObjectField()
			switch state {
			case objectRecoverComma:
				continue
			case objectRecoverClose:
				return finish(close)
			default:
				return errorExpr(cover(typeName.Span, p.peek().Span)), parseAbort
			}
		}
		name := p.advance()

		if !p.check(tokenizer.Assign) {
			p.report(unexpectedToken(p.peek(), p.src, "'='"))
			validShape = false
			state, close := p.recoverObjectField()
			switch state {
			case objectRecoverComma:
				continue
			case objectRecoverClose:
				return finish(close)
			default:
				return errorExpr(cover(typeName.Span, p.peek().Span)), parseAbort
			}
		}
		p.advance()

		value, err := p.parseExpr()
		if value == nil {
			value = errorExpr(p.peek().Span)
		}
		fields = append(fields, ast.FieldInit{
			NameSpan: name.Span,
			Value:    value,
		})

		if err != nil {
			state, close := p.recoverObjectField()
			switch state {
			case objectRecoverComma:
				continue
			case objectRecoverClose:
				return finish(close)
			default:
				return errorExpr(cover(typeName.Span, p.peek().Span)), parseAbort
			}
		}

		if p.check(tokenizer.Comma) {
			p.advance()
			continue
		}
		if p.check(tokenizer.RBrace) {
			return finish(p.advance())
		}
		if p.atEndOfInput() {
			err := p.abort(unclosedDelimiter(
				p.peek().Span,
				opener.Span,
				"{",
				"}",
			))
			return errorExpr(cover(typeName.Span, p.peek().Span)), err
		}

		p.report(unexpectedToken(p.peek(), p.src, "',' or '}'"))
		validShape = false
		state, close := p.recoverObjectField()
		switch state {
		case objectRecoverComma:
			continue
		case objectRecoverClose:
			return finish(close)
		default:
			return errorExpr(cover(typeName.Span, p.peek().Span)), parseAbort
		}
	}
}

type objectRecoverState uint8

const (
	objectRecoverAbort objectRecoverState = iota
	objectRecoverComma
	objectRecoverClose
)

func (p *parser) recoverObjectField() (objectRecoverState, tokenizer.Token) {
	if !p.syncTo(objectSync) {
		return objectRecoverAbort, tokenizer.Token{}
	}
	if p.check(tokenizer.Comma) {
		p.advance()
		return objectRecoverComma, tokenizer.Token{}
	}
	if p.check(tokenizer.RBrace) {
		return objectRecoverClose, p.advance()
	}
	return objectRecoverAbort, tokenizer.Token{}
}

func (p *parser) parseGrouping() (ast.Expr, error) {
	opener := p.advance() // consume "("
	start := opener.Span

	if p.check(tokenizer.RParen) {
		close := p.advance()
		p.report(unexpectedToken(close, p.src, "an expression"))
		return errorExpr(cover(start, close.Span)), nil
	}

	previous := p.disallowStructLiterals
	p.disallowStructLiterals = false
	inner, err := p.parseExpr()
	p.disallowStructLiterals = previous

	if err != nil {
		if inner == nil {
			inner = errorExpr(p.peek().Span)
		}
		if p.syncTo(groupSync) && p.check(tokenizer.RParen) {
			p.advance()
			return inner, nil
		}
		return errorExpr(cover(start, p.peek().Span)), parseAbort
	}

	if p.check(tokenizer.RParen) {
		p.advance()
		return inner, nil
	}

	if p.atEndOfInput() {
		err := p.abort(unclosedDelimiter(p.peek().Span, opener.Span, "(", ")"))
		return errorExpr(cover(start, p.peek().Span)), err
	}

	err = p.abort(unexpectedToken(p.peek(), p.src, "')'"))
	if p.syncTo(groupSync) && p.check(tokenizer.RParen) {
		close := p.advance()
		return errorExpr(cover(start, close.Span)), nil
	}
	return errorExpr(cover(start, p.peek().Span)), err
}

func (p *parser) parseLitArray() (ast.Expr, error) {
	opener := p.advance() // consume "["

	result := p.parseExprList(opener, tokenizer.RBracket, "]")
	if !result.closed {
		return errorExpr(cover(opener.Span, p.peek().Span)), parseAbort
	}
	if !result.validShape {
		return errorExpr(cover(opener.Span, result.end.Span)), nil
	}

	return &ast.ArrayLiteralExpr{
		Span:     cover(opener.Span, result.end.Span),
		Elements: result.items,
	}, nil
}

func (p *parser) parseFalse() (ast.Expr, error) {
	tok := p.advance()
	return &ast.LiteralExpr{
		Span: tok.Span,
		Kind: ast.LitBool,
		Bool: false,
	}, nil
}

func (p *parser) parseTrue() (ast.Expr, error) {
	tok := p.advance()
	return &ast.LiteralExpr{
		Span: tok.Span,
		Kind: ast.LitBool,
		Bool: true,
	}, nil
}

func (p *parser) parseLitString() (ast.Expr, error) {
	tok := p.advance()
	text := tok.Span.Text(p.src)

	if len(text) < 2 || text[0] != '"' || text[len(text)-1] != '"' {
		return errorExpr(tok.Span), p.abort(invalidLiteral(tok.Span, "string"))
	}

	value, err := decodeString(text[1 : len(text)-1])
	if err != nil {
		return errorExpr(tok.Span), p.abort(invalidLiteral(tok.Span, "string"))
	}

	return &ast.LiteralExpr{
		Span:   tok.Span,
		Kind:   ast.LitString,
		String: value,
	}, nil
}

func decodeString(inner string) (string, error) {
	var out strings.Builder
	out.Grow(len(inner))

	for i := 0; i < len(inner); i++ {
		if inner[i] != '\\' {
			out.WriteByte(inner[i])
			continue
		}

		i++
		if i >= len(inner) {
			return "", strconv.ErrSyntax
		}
		switch inner[i] {
		case '\\':
			out.WriteByte('\\')
		case '"':
			out.WriteByte('"')
		case '\'':
			out.WriteByte('\'')
		case 'n':
			out.WriteByte('\n')
		case 'r':
			out.WriteByte('\r')
		case 't':
			out.WriteByte('\t')
		case '0':
			out.WriteByte(0)
		default:
			return "", strconv.ErrSyntax
		}
	}

	return out.String(), nil
}

func (p *parser) parseLitInt() (ast.Expr, error) {
	tok := p.advance()
	text := strings.ReplaceAll(tok.Span.Text(p.src), "_", "")

	value, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return errorExpr(tok.Span), p.abort(invalidLiteral(tok.Span, "integer"))
	}

	return &ast.LiteralExpr{
		Span: tok.Span,
		Kind: ast.LitInt,
		Int:  value,
	}, nil
}
