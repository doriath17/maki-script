package resolver

// Scope represents a lexical scope in the resolution chain. Each scope holds
// name-to-SymbolId bindings for local variables and parameters declared within
// it. Scopes form a chain via the parent pointer; resolution walks upward
// through the chain until the name is found or the chain is exhausted.
type Scope struct {
	parent   *Scope
	bindings map[string]SymbolId
}

// NewScope creates a new scope with an optional parent. Pass nil to create a
// root scope (e.g. for a module-level scope that sits above function bodies).
func NewScope(parent *Scope) *Scope {
	return &Scope{
		parent:   parent,
		bindings: make(map[string]SymbolId),
	}
}

// Bind associates name with id in the current scope. It overwrites any
// existing binding for name within this scope; shadowing of outer scopes is
// intentional and produces no diagnostic.
func (s *Scope) Bind(name string, id SymbolId) {
	s.bindings[name] = id
}

// Resolve walks the scope chain upward looking for name. It returns
// SymbolIdError, false when the name is not found in any scope. The caller
// must fall through to SymbolRegistry.LookupGlobal for global names.
func (s *Scope) Resolve(name string) (SymbolId, bool) {
	for cur := s; cur != nil; cur = cur.parent {
		if id, ok := cur.bindings[name]; ok {
			return id, true
		}
	}
	return SymbolIdError, false
}

// Parent returns the enclosing scope, or nil for a root scope.
func (s *Scope) Parent() *Scope { return s.parent }
