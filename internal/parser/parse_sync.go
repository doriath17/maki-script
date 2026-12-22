package parser

import (
	"maki/internal/common"
	"maki/internal/tokenizer"
)

// Represents an abort of the parsing process.
type parseAbort struct{}

// Abort parsing with the given diagnostic.
func (p *parser) abort(diag common.Diag) {
	p.report(diag)
	panic(parseAbort{})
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

