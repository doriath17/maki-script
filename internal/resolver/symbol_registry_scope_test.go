package resolver

import (
	"maki/internal/common"
	"testing"
)

func TestNewLocalVar(t *testing.T) {
	reg := SymbolRegistry{}

	span := common.Span{Line: 1, Col: 5, Pos: 4, Len: 2}
	id := reg.NewLocalVar("x", span, TypeIdInt)

	sym, ok := reg.Get(id)
	if !ok {
		t.Fatal("Get returned false for valid id")
	}
	if sym.Name != "x" {
		t.Errorf("name = %q, want x", sym.Name)
	}
	if sym.NameSpan != span {
		t.Errorf("nameSpan = %+v, want %+v", sym.NameSpan, span)
	}

	local, ok := sym.AsLocal()
	if !ok {
		t.Fatalf("symbol kind = %T, want *LocalVarSymbol", sym.Kind)
	}
	if local.Type != TypeIdInt {
		t.Errorf("local type = %v, want TypeIdInt", local.Type)
	}
}

func TestDeclareGlobal(t *testing.T) {
	reg := SymbolRegistry{}

	span := common.Span{Line: 1, Col: 5, Pos: 4, Len: 2}
	id, diags := reg.DeclareGlobal("x", span)

	if len(diags) != 0 {
		t.Fatalf("diags = %+v, want none", diags)
	}
	if id == SymbolIdError {
		t.Fatal("DeclareGlobal returned SymbolIdError")
	}
	if got := reg.Globals()["x"]; got != id {
		t.Errorf("globals[x] = %v, want %v", got, id)
	}

	// Symbol has nil Kind until finalized.
	sym, _ := reg.Get(id)
	if sym.Kind != nil {
		t.Errorf("kind before finalize = %T, want nil", sym.Kind)
	}

	// Finalize sets the kind.
	reg.FinalizeGlobal(id, &LocalVarSymbol{Type: TypeIdString})
	sym, _ = reg.Get(id)
	local, ok := sym.AsLocal()
	if !ok {
		t.Fatalf("kind after finalize = %T, want *LocalVarSymbol", sym.Kind)
	}
	if local.Type != TypeIdString {
		t.Errorf("local type = %v, want TypeIdString", local.Type)
	}
}

func TestDeclareGlobalDuplicate(t *testing.T) {
	reg := SymbolRegistry{}

	span := common.Span{Line: 1, Col: 5, Pos: 4, Len: 2}
	_, diags := reg.DeclareGlobal("x", span)
	if len(diags) != 0 {
		t.Fatalf("first declare: got diags %+v, want none", diags)
	}

	// Second declaration of the same name should fail.
	span2 := common.Span{Line: 3, Col: 5, Pos: 20, Len: 2}
	_, diags = reg.DeclareGlobal("x", span2)
	if len(diags) != 1 {
		t.Fatalf("second declare: got %d diags, want 1", len(diags))
	}

	kind, ok := diags[0].Kind.(ResolverError)
	if !ok {
		t.Fatalf("kind = %T, want ResolverError", diags[0].Kind)
	}
	if kind.Tag() != ResolverErrDuplicateFunction {
		t.Errorf("tag = %v, want ResolverErrDuplicateFunction", kind.Tag())
	}
}

func TestDeclareGlobalReservedName(t *testing.T) {
	reg := SymbolRegistry{}

	span := common.Span{Line: 1, Col: 5, Pos: 4, Len: 5}
	_, diags := reg.DeclareGlobal("print", span)

	if len(diags) != 1 {
		t.Fatalf("got %d diags, want 1", len(diags))
	}

	kind, ok := diags[0].Kind.(ResolverError)
	if !ok {
		t.Fatalf("kind = %T, want ResolverError", diags[0].Kind)
	}
	if kind.Tag() != ResolverErrBuiltinGlobalName {
		t.Errorf("tag = %v, want ResolverErrBuiltinGlobalName", kind.Tag())
	}
}

func TestFinalizeGlobalNoOp(t *testing.T) {
	reg := SymbolRegistry{}

	// FinalizeGlobal on invalid IDs should not panic.
	reg.FinalizeGlobal(SymbolIdError, &LocalVarSymbol{Type: TypeIdInt})
	reg.FinalizeGlobal(SymbolId(999), &LocalVarSymbol{Type: TypeIdInt})
	reg.FinalizeGlobal(SymbolId(-1), &LocalVarSymbol{Type: TypeIdInt})
}
