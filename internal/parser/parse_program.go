package parser

import (
	"maki/internal/common"
	"maki/internal/parser/ast"
	"maki/internal/tokenizer"
)

// Parse tokenizes src and parses it into a Program. Diagnostics from both the
// tokenizer and parser are returned together. The returned Program is non-nil
// even when diagnostics are present; failed constructs are represented by the
// AST poison nodes.
func Parse(src string) (ast.Program, []common.Diag) {
	out := tokenizer.Tokenize(src)
	p := &parser{src: src, tokens: out.Tokens}
	program := p.parseProgram()

	diagnostics := make([]common.Diag, 0, len(out.Diagnostics)+len(p.diagnostics))
	diagnostics = append(diagnostics, out.Diagnostics...)
	diagnostics = append(diagnostics, p.diagnostics...)
	return program, diagnostics
}

func (p *parser) parseProgram() ast.Program {
	var program ast.Program

	for !p.isAtEnd() {
		if p.check(tokenizer.Semi) {
			p.advance()
			continue
		}

		startPos := p.pos
		if p.check(tokenizer.DefKw) {
			p.parseTopDef(&program)
		} else {
			stmt, err := p.parseStmt()
			if stmt != nil {
				program.Statements = append(program.Statements, stmt)
			}
			if err != nil {
				p.recoverTopLevel()
			}
		}

		// Guarantee forward progress even if a construct stopped on a stray
		// token owned by no enclosing construct.
		if p.pos == startPos {
			p.advance()
		}
	}

	return program
}

func (p *parser) parseTopDef(program *ast.Program) {
	defTok := p.advance()

	if !p.check(tokenizer.Ident) {
		p.report(unexpectedToken(p.peek(), p.src, "an identifier"))
		program.Types = append(program.Types, &ast.ErrorTypeDef{
			NameSpan:        p.peek().Span,
			DeclarationSpan: cover(defTok.Span, p.peek().Span),
		})
		p.recoverTopDefLine(defTok)
		return
	}
	name := p.advance()

	if p.check(tokenizer.LBrace) {
		typeDef, err := p.parseStructDecl(defTok, name)
		program.Types = append(program.Types, typeDef)
		if err != nil {
			p.recoverTopDefLine(defTok)
		}
		return
	}

	if p.check(tokenizer.LParen) {
		fn, err := p.parseFnDecl(defTok, name)
		if fn != nil {
			program.Functions = append(program.Functions, *fn)
		}
		if err != nil {
			p.recoverTopDefLine(defTok)
		}
		return
	}

	if p.check(tokenizer.Semi) && p.peekNext().Tag == tokenizer.LBrace {
		brace := p.peekNext()
		p.report(openingBraceOnNewLine(brace.Span, "def"))
		p.advance() // consume the inserted semicolon
		typeDef, err := p.parseStructDecl(defTok, name)
		program.Types = append(program.Types, typeDef)
		if err != nil {
			p.recoverTopDefLine(defTok)
		}
		return
	}

	tok := p.peek()
	p.report(unexpectedToken(tok, p.src, "'(' or '{'"))
	program.Types = append(program.Types, &ast.ErrorTypeDef{
		NameSpan:        name.Span,
		DeclarationSpan: cover(defTok.Span, tok.Span),
	})
	p.recoverTopDefLine(defTok)
}

// recoverTopDefLine discard the remainder of a malformed declaration header on
// the same source line before falling back to normal top-level recovery. This
// keeps a stray token such as `def 123 {}` from being reinterpreted as a
// statement while preserving declarations on following lines.
func (p *parser) recoverTopDefLine(defTok tokenizer.Token) {
	for !p.isAtEnd() && p.peek().Span.Line == defTok.Span.Line {
		if p.check(tokenizer.Semi) {
			p.advance()
			return
		}
		p.advance()
	}
	p.recoverTopLevel()
}

func (p *parser) recoverTopLevel() {
	if p.isAtEnd() {
		return
	}
	if p.check(tokenizer.Semi) {
		p.advance()
		return
	}
	if p.check(tokenizer.RBrace) {
		p.advance()
		return
	}
	if canStartStmt(p.peek().Tag) || p.check(tokenizer.DefKw) {
		return
	}
	if !p.syncTo(topSync) {
		return
	}
	if p.check(tokenizer.Semi) || p.check(tokenizer.RBrace) {
		p.advance()
	}
}
