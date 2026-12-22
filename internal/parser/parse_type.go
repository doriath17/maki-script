package parser

import (
	"maki/internal/parser/ast"
	"maki/internal/tokenizer"
)

// parseTypeExpr parses a type annotation. It always returns a non-nil node;
// a malformed annotation is represented by ast.ErrorType.
//
// Only Vec(...) owns a delimiter. When a malformed Vec(...) reaches an outer
// boundary instead of ')', parseTypeExpr returns ErrorType with parseAbort and
// leaves that boundary unconsumed. When it synchronizes to its own ')', it
// consumes the closer and returns a poisoned node without an error so the
// caller can continue.
func (p *parser) parseTypeExpr() (ast.TypeExpr, error) {
	tok := p.peek()
	if tok.Tag != tokenizer.Ident {
		return &ast.ErrorType{Span: tok.Span}, p.abort(
			unexpectedToken(tok, p.src, "a type name"),
		)
	}

	typeName := tok.Span.Text(p.src)
	if typeName != "Vec" {
		p.advance()
		return &ast.NamedType{NameSpan: tok.Span}, nil
	}

	p.advance() // consume "Vec"
	if !p.check(tokenizer.LParen) {
		return &ast.ErrorType{Span: tok.Span}, p.abort(
			unexpectedToken(p.peek(), p.src, "'('"),
		)
	}
	opener := p.advance() // consume "("

	elem, err := p.parseTypeExpr()
	if elem == nil {
		elem = &ast.ErrorType{Span: p.peek().Span}
	}
	if err != nil {
		if p.syncTo(typeSync) && p.check(tokenizer.RParen) {
			closeTok := p.advance()
			return &ast.VecType{
				Span: cover(tok.Span, closeTok.Span),
				Elem: elem,
			}, nil
		}
		return &ast.ErrorType{Span: cover(tok.Span, p.peek().Span)}, parseAbort
	}

	if p.check(tokenizer.RParen) {
		closeTok := p.advance()
		return &ast.VecType{
			Span: cover(tok.Span, closeTok.Span),
			Elem: elem,
		}, nil
	}

	if p.atEndOfInput() {
		p.report(unclosedDelimiter(p.peek().Span, opener.Span, "(", ")"))
		return &ast.ErrorType{Span: cover(tok.Span, p.peek().Span)}, parseAbort
	}

	p.report(unexpectedToken(p.peek(), p.src, "')'"))
	if p.syncTo(typeSync) && p.check(tokenizer.RParen) {
		closeTok := p.advance()
		return &ast.ErrorType{Span: cover(tok.Span, closeTok.Span)}, nil
	}
	return &ast.ErrorType{Span: cover(tok.Span, p.peek().Span)}, parseAbort
}
