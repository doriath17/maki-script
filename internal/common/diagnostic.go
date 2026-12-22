package common

import (
	"fmt"
	"strings"
)

// DiagDetails defines what each concrete error type must provide to be rendered.
type DiagDetails interface {
	Title() string
	Details(src string, diagSpan Span) string
}

// RelatedLocation describes another source location that helps explain a diagnostic.
type RelatedLocation struct {
	Span    Span
	Message string
}

// Diag is the payload carried by every compiler diagnostic.
type Diag struct {
	Kind    DiagDetails
	Span    Span
	Cause   string
	Related []RelatedLocation
	Hints   []string
}

func New(kind DiagDetails, span Span) Diag {
	return Diag{
		Kind: kind,
		Span: span,
	}
}

// Builder-style methods (opzionali in Go: spesso si usa la struct literal).
func (d Diag) WithCause(cause string) Diag {
	d.Cause = cause
	return d
}

func (d Diag) WithRelated(related ...RelatedLocation) Diag {
	d.Related = related
	return d
}

func (d Diag) WithHints(hints ...string) Diag {
	d.Hints = hints
	return d
}

// Render formats the diagnostic into a human-readable string.
func (d Diag) Render(src string) string {
	return renderDiagnostic(d, d.Kind.Title(), d.Kind.Details(src, d.Span))
}

func renderDiagnostic(d Diag, title, details string) string {
	var out strings.Builder

	fmt.Fprintf(&out, "error: %s\n", title)
	fmt.Fprintf(&out, "  --> %d:%d\n", d.Span.Line, d.Span.Col)
	out.WriteString("   |\n")
	fmt.Fprintf(&out, "   |  %s\n", details)

	if d.Cause != "" {
		fmt.Fprintf(&out, "   = cause: %s\n", d.Cause)
	}

	for _, rel := range d.Related {
		fmt.Fprintf(&out, "  ::: %d:%d\n", rel.Span.Line, rel.Span.Col)
		fmt.Fprintf(&out, "   |  %s\n", rel.Message)
	}

	for _, hint := range d.Hints {
		fmt.Fprintf(&out, "   = help: %s\n", hint)
	}

	return out.String()
}
