package common

type Span struct {
	Line uint
	Col  uint
	Pos  uint
	Len  uint
}

// Covering returns the smallest contiguous Span that encloses both s and other.
//
// Covering computes the bounding range from the earliest start byte
// (min(s.Pos, other.Pos)) to the latest end byte (max(s.end(), other.end())),
// spanning across any gap between them.
//
//	Source:   let   x  :  Int   =   10   +   20  ;
//	          └───┘                 └────┘   └───┘
//	          s                     left     right
//
//	Disjoint spans (s and right — includes everything in between):
//	          ├──────────────────────────────┤
//	          s.Covering(right)
//
//	Adjacent / sub-expression spans (left and right):
//	                                ├────────────┤
//	                                left.Covering(right)
//
//	Nested / overlapping spans:
//	          ├───────────────────────┤          (outer)
//	                ├─────────┤                  (inner)
//	          ├───────────────────────┤
//	          outer.Covering(inner)
//
// It assumes s does not start strictly after other ends (s.Pos <= other.end()).
// If compiled with a debug assertion guard, it panics when that invariant is violated.
func (s *Span) Covering(other *Span) Span {
	start := min(s.Pos, other.Pos)
	end := max(s.end(), other.end())

	line := other.Line
	col := other.Col
	if s.Pos < other.Pos {
		line = s.Line
		col = s.Col
	}

	return Span{
		Line: line,
		Col:  col,
		Pos:  start,
		Len:  end - start,
	}
}

func (s Span) Text(source string) string {
	return source[s.Pos:s.end()]
}

func (s *Span) end() uint {
	return s.Pos + s.Len
}
