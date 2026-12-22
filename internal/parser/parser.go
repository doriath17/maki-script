package parser

import (
	"maki/internal/common"
	"maki/internal/tokenizer"
)

type parser struct {
	src string
	tokens []tokenizer.Token

	// The current position of the parser within the token stream.
    //
    // `pos` points to the current token in the token stream and,
    // it stops on the `Eof` token:
    // `pos` is always pointing to a valid token within the stream, or the EOF token at the end.
	pos int
	diagnostics []common.Diag
}

func (p *parser) peek() tokenizer.Token {
	return p.tokens[p.pos]
}

func (p *parser) isAtEnd() bool {
	return p.peek().Tag == tokenizer.Eof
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
	p.diagnostics = append(p.diagnostics, )
}