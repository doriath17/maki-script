package parser

import (
	"maki/internal/common"
	"maki/internal/tokenizer"
)

type parser struct {
	src    string
	tokens []tokenizer.Token

	// The current position of the parser within the token stream.
	//
	// `pos` points to the current token in the token stream and,
	// it stops on the `Eof` token:
	// `pos` is always pointing to a valid token within the stream, or the EOF token at the end.
	pos         int
	diagnostics []common.Diag

	// disallowStructLiterals is set while parsing an if or for header.
	// An unparenthesized IDENT "{" is otherwise ambiguous with the header's
	// opening brace. Grouping temporarily clears this flag.
	disallowStructLiterals bool

	// headerKind is "if" or "for" while parsing a header expression. It is
	// used only to select the context of ParseErrStructLiteralInHeader.
	headerKind string
}

func (p *parser) peek() tokenizer.Token {
	return p.tokens[p.pos]
}

func (p *parser) isAtEnd() bool {
	return p.peek().Tag == tokenizer.Eof
}

func (p *parser) peekNext() tokenizer.Token {
	if p.pos+1 >= len(p.tokens) {
		return p.tokens[len(p.tokens)-1]
	}
	return p.tokens[p.pos+1]
}

func (p *parser) check(expectedTag tokenizer.TokenTag) bool {
	return p.peek().Tag == expectedTag
}

// Advance `pos`.
// This function guarantees the following invariant:
// **`pos` must never move past the terminal EOF token**.
//
// Callers should ensure that, when this function is called, `pos` is not at the end.
// There are several ways to do that, for example by using `parser.peek`,
// `parser.check` or `parser.isAtEnd`.
//
// It is also worthy to point out that this function **always** increments `pos`.
func (p *parser) advance() tokenizer.Token {
	tok := p.peek()
	p.pos++
	return tok
}

func (p *parser) report(diag common.Diag) {
	p.diagnostics = append(p.diagnostics, diag)
}

// Expect that the current token tag is equal to the provided `expectedTag`.
// - in case of success it **consume the token**;
// - if not equal a `UnexpectedToken` is recorded before aborting the parse;
func (p *parser) expect(expectedTag tokenizer.TokenTag) (tokenizer.Token, error) {
	if p.peek().Tag == expectedTag {
		res := p.peek()
		if expectedTag != tokenizer.Eof {
			p.advance()
		}
		return res, nil
	}

	return tokenizer.Token{}, p.abort(unexpectedToken(p.peek(), p.src, expectedTag.String()))
}

func (p *parser) expectSoft(expectedTag tokenizer.TokenTag) (tokenizer.Token, bool) {
	if !p.check(expectedTag) {
		p.report(unexpectedToken(
			p.peek(),
			p.src,
			expectedTag.String(),
		))
		return tokenizer.Token{}, false
	}

	return p.advance(), true
}
