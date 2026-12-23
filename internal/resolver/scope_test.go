package resolver

import (
	"testing"
)

func TestScopeResolution(t *testing.T) {
	// Root scope with a single binding.
	root := NewScope(nil)
	root.Bind("x", SymbolId(1))

	id, ok := root.Resolve("x")
	if !ok || id != SymbolId(1) {
		t.Fatalf("Resolve(x) = %v, %v, want 1, true", id, ok)
	}

	// Unresolved name.
	if _, ok := root.Resolve("y"); ok {
		t.Fatal("Resolve(y) = true, want false")
	}
}

func TestScopeShadowing(t *testing.T) {
	// Root scope: x → 1
	root := NewScope(nil)
	root.Bind("x", SymbolId(1))

	// Child scope shadows x → 2
	child := NewScope(root)
	child.Bind("x", SymbolId(2))

	id, ok := child.Resolve("x")
	if !ok || id != SymbolId(2) {
		t.Fatalf("child.Resolve(x) = %v, %v, want 2, true", id, ok)
	}

	// Root scope still has original binding.
	id, ok = root.Resolve("x")
	if !ok || id != SymbolId(1) {
		t.Fatalf("root.Resolve(x) = %v, %v, want 1, true", id, ok)
	}
}

func TestScopeChainWalk(t *testing.T) {
	// Three-level chain: root → mid → leaf
	// root: a → 1
	// mid:  b → 2
	// leaf: c → 3
	root := NewScope(nil)
	root.Bind("a", SymbolId(1))

	mid := NewScope(root)
	mid.Bind("b", SymbolId(2))

	leaf := NewScope(mid)
	leaf.Bind("c", SymbolId(3))

	// Leaf resolves its own binding.
	id, ok := leaf.Resolve("c")
	if !ok || id != SymbolId(3) {
		t.Fatalf("leaf.Resolve(c) = %v, %v, want 3, true", id, ok)
	}

	// Leaf resolves mid binding through chain.
	id, ok = leaf.Resolve("b")
	if !ok || id != SymbolId(2) {
		t.Fatalf("leaf.Resolve(b) = %v, %v, want 2, true", id, ok)
	}

	// Leaf resolves root binding through chain.
	id, ok = leaf.Resolve("a")
	if !ok || id != SymbolId(1) {
		t.Fatalf("leaf.Resolve(a) = %v, %v, want 1, true", id, ok)
	}

	// Leaf cannot resolve unknown.
	if _, ok := leaf.Resolve("z"); ok {
		t.Fatal("leaf.Resolve(z) = true, want false")
	}
}

func TestScopeParent(t *testing.T) {
	root := NewScope(nil)
	child := NewScope(root)

	if child.Parent() != root {
		t.Fatal("child.Parent() != root")
	}
	if root.Parent() != nil {
		t.Fatal("root.Parent() != nil")
	}
}
