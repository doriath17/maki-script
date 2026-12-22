package parser

import (
	"maki/internal/common"
	"maki/internal/parser/ast"
	"maki/internal/tokenizer"
)

// parseStructDecl parses the body of a struct declaration. The caller has
// consumed "def", the name, and confirmed that the current token is "{".
func (p *parser) parseStructDecl(start, name tokenizer.Token) (ast.TypeDef, error) {
	opener := p.advance() // consume "{"
	decl := &ast.StructTypeDef{
		NameSpan:        name.Span,
		DeclarationSpan: cover(start.Span, opener.Span),
	}
	validShape := true

	poison := func(endSpan common.Span) ast.TypeDef {
		return &ast.ErrorTypeDef{
			NameSpan:        name.Span,
			DeclarationSpan: cover(start.Span, endSpan),
		}
	}

	for {
		if p.check(tokenizer.RBrace) {
			closeTok := p.advance()
			decl.DeclarationSpan = cover(start.Span, closeTok.Span)
			if !validShape {
				return poison(closeTok.Span), nil
			}
			return decl, nil
		}
		if p.isAtEnd() {
			p.report(unclosedDelimiter(p.peek().Span, opener.Span, "{", "}"))
			return poison(p.peek().Span), parseAbort
		}
		if p.check(tokenizer.Semi) {
			p.advance()
			continue
		}

		if !p.check(tokenizer.Ident) {
			tok := p.peek()
			if isOuterKeyword(tok.Tag) || tok.Tag == tokenizer.ElseKw {
				p.report(unexpectedToken(tok, p.src, "'}'"))
				return poison(tok.Span), parseAbort
			}
			p.report(unexpectedToken(tok, p.src, "an identifier"))
			validShape = false
			if err := p.recoverStructField(); err != nil {
				return poison(p.peek().Span), err
			}
			continue
		}

		fieldName := p.advance()
		field := ast.StructField{NameSpan: fieldName.Span}
		typ, err := p.parseTypeExpr()
		if typ == nil {
			typ = &ast.ErrorType{Span: p.peek().Span}
		}
		field.TypeAnn = typ
		decl.Fields = append(decl.Fields, field)

		if err != nil {
			if rerr := p.recoverStructField(); rerr != nil {
				return poison(p.peek().Span), rerr
			}
			continue
		}

		if p.check(tokenizer.Semi) {
			p.advance()
			continue
		}
		if p.check(tokenizer.RBrace) || p.isAtEnd() {
			continue
		}

		tok := p.peek()
		if tok.Tag == tokenizer.Ident {
			// Two fields on one line: report the missing newline and keep
			// parsing the next field as an independent declaration.
			p.report(missingStatementTerminator(tok, p.src))
			continue
		}
		if isOuterKeyword(tok.Tag) || tok.Tag == tokenizer.ElseKw {
			p.report(unexpectedToken(tok, p.src, "'}'"))
			return poison(tok.Span), parseAbort
		}

		p.report(missingStatementTerminator(tok, p.src))
		validShape = false
		if rerr := p.recoverStructField(); rerr != nil {
			return poison(p.peek().Span), rerr
		}
	}
}

func (p *parser) recoverStructField() error {
	if p.isAtEnd() {
		return parseAbort
	}
	if p.check(tokenizer.Semi) {
		p.advance()
		return nil
	}
	if p.check(tokenizer.RBrace) {
		return nil
	}
	if isOuterKeyword(p.peek().Tag) || p.check(tokenizer.ElseKw) {
		return parseAbort
	}
	if p.check(tokenizer.Ident) {
		return nil
	}
	if !p.syncTo(structFieldSync) {
		return parseAbort
	}
	if p.check(tokenizer.Semi) {
		p.advance()
		return nil
	}
	if p.check(tokenizer.RBrace) {
		return nil
	}
	return parseAbort
}

// parseFnDecl parses a function declaration after "def" and its name. The
// current token is "(".
func (p *parser) parseFnDecl(start, name tokenizer.Token) (*ast.FunctionDef, error) {
	fn := &ast.FunctionDef{
		NameSpan: name.Span,
		Span:     cover(start.Span, name.Span),
	}

	opener := p.advance() // consume "("
	params, closed, _, endTok := p.parseParamList(opener)
	fn.Params = params
	if !closed {
		fn.Body = errorBlock(p.peek().Span)
		fn.Span = cover(start.Span, p.peek().Span)
		return fn, parseAbort
	}
	fn.Span = cover(start.Span, endTok.Span)

	// Optional return type. A brace (or a semicolon inserted before a brace)
	// directly after the parameter list means no return annotation.
	if p.check(tokenizer.Ident) {
		retType, retErr := p.parseTypeExpr()
		if retType == nil {
			retType = &ast.ErrorType{Span: p.peek().Span}
		}
		fn.ReturnType = retType
		if retErr != nil &&
			!p.check(tokenizer.LBrace) &&
			!(p.check(tokenizer.Semi) && p.peekNext().Tag == tokenizer.LBrace) {
			_ = p.recoverStatement()
			fn.Body = errorBlock(p.peek().Span)
			fn.Span = cover(start.Span, p.peek().Span)
			return fn, parseAbort
		}
	}

	body, err := p.parseHeaderBlock("def")
	fn.Body = body
	fn.Span = cover(start.Span, body.Span)
	if err != nil {
		fn.Span = cover(start.Span, p.peek().Span)
		return fn, err
	}
	return fn, nil
}

// parseParamList parses the comma-separated parameter list after "(". It owns
// the closing ")" and returns closed=false when recovery reaches an outer
// boundary or EOF instead.
func (p *parser) parseParamList(opener tokenizer.Token) (params []ast.Param, closed bool, validShape bool, end tokenizer.Token) {
	validShape = true

	for {
		if p.check(tokenizer.RParen) {
			end = p.advance()
			return params, true, validShape, end
		}
		if p.atEndOfInput() {
			p.report(unclosedDelimiter(p.peek().Span, opener.Span, "(", ")"))
			return params, false, validShape, end
		}

		if p.check(tokenizer.Comma) {
			p.report(unexpectedToken(p.peek(), p.src, "a parameter"))
			validShape = false
			p.advance()
			continue
		}
		if !p.check(tokenizer.Ident) {
			p.report(unexpectedToken(p.peek(), p.src, "an identifier"))
			validShape = false
			if !p.recoverParamList() {
				return params, false, validShape, end
			}
			if p.check(tokenizer.Comma) {
				p.advance()
				continue
			}
			if p.check(tokenizer.RParen) {
				end = p.advance()
				return params, true, validShape, end
			}
		}

		name := p.advance()
		param := ast.Param{NameSpan: name.Span}
		typ, err := p.parseTypeExpr()
		if typ == nil {
			typ = &ast.ErrorType{Span: p.peek().Span}
		}
		param.TypeAnn = typ
		params = append(params, param)

		if err != nil {
			if p.atEndOfInput() {
				return params, false, validShape, end
			}
			if p.check(tokenizer.Comma) {
				p.advance()
				continue
			}
			if p.check(tokenizer.RParen) {
				end = p.advance()
				return params, true, validShape, end
			}
			if !p.recoverParamList() {
				return params, false, validShape, end
			}
			if p.check(tokenizer.Comma) {
				p.advance()
				continue
			}
			if p.check(tokenizer.RParen) {
				end = p.advance()
				return params, true, validShape, end
			}
		}

		if p.check(tokenizer.Comma) {
			p.advance()
			continue
		}
		if p.check(tokenizer.RParen) {
			end = p.advance()
			return params, true, validShape, end
		}
		if p.atEndOfInput() {
			continue
		}

		p.report(unexpectedToken(p.peek(), p.src, "',' or ')'"))
		validShape = false
		if !p.recoverParamList() {
			return params, false, validShape, end
		}
		if p.check(tokenizer.Comma) {
			p.advance()
			continue
		}
		if p.check(tokenizer.RParen) {
			end = p.advance()
			return params, true, validShape, end
		}
	}
}

func (p *parser) recoverParamList() bool {
	if !p.syncTo(paramSync) {
		return false
	}
	return p.check(tokenizer.Comma) || p.check(tokenizer.RParen)
}
