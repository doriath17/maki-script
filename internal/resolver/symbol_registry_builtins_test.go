package resolver

import (
	"maki/internal/common"
	"testing"
)

// buildTypeRegistry creates a minimal TypeRegistry with the three primitives
// registered (Int, Bool, String). It is sufficient for RegisterBuiltins to
// resolve the types it needs.
func buildTypeRegistry(t *testing.T) *TypeRegistry {
	t.Helper()

	reg := TypeRegistry{
		names: make(map[string]TypeId),
	}
	reg.declareBuiltin(PrimitiveIntName, &PrimitiveType{Kind: PrimitiveInt})
	reg.declareBuiltin(PrimitiveBoolName, &PrimitiveType{Kind: PrimitiveBool})
	reg.declareBuiltin(PrimitiveStringName, &PrimitiveType{Kind: PrimitiveString})
	return &reg
}

// builtinParamType returns the type of the i-th parameter of a built-in
// function symbol.
func builtinParamType(t *testing.T, reg *SymbolRegistry, fn *FunctionSymbol, i int) TypeId {
	t.Helper()
	param, ok := reg.Get(fn.Params[i])
	if !ok {
		t.Fatalf("Get(param %d) = false", i)
	}
	local, ok := param.AsLocal()
	if !ok {
		t.Fatalf("param %d kind = %T, want *LocalVarSymbol", i, param.Kind)
	}
	return local.Type
}

func TestBuiltinsTopLevelFunctions(t *testing.T) {
	types := buildTypeRegistry(t)
	reg := &SymbolRegistry{}
	reg.RegisterBuiltins(types)

	vecString := types.vecOf(TypeIdString)

	tests := []struct {
		name       string
		paramTypes []TypeId
		returnType *TypeId // nil means void
	}{
		{"print", []TypeId{TypeIdString}, nil},
		{"cmd", []TypeId{TypeIdString}, typePtr(TypeIdString)},
		{"env", []TypeId{TypeIdString}, typePtr(TypeIdString)},
		{"set_env", []TypeId{TypeIdString, TypeIdString}, nil},
		{"args", nil, typePtr(vecString)},
		{"exit", []TypeId{TypeIdInt}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, ok := reg.LookupGlobal(tt.name)
			if !ok {
				t.Fatalf("LookupGlobal(%q) = false, want true", tt.name)
			}

			sym, ok := reg.Get(id)
			if !ok {
				t.Fatalf("Get(%q) = false", tt.name)
			}
			if sym.Name != tt.name {
				t.Errorf("symbol name = %q, want %q", sym.Name, tt.name)
			}

			fn, ok := sym.AsFunction()
			if !ok {
				t.Fatalf("symbol kind = %T, want *FunctionSymbol", sym.Kind)
			}

			if len(fn.Params) != len(tt.paramTypes) {
				t.Fatalf("params = %d, want %d", len(fn.Params), len(tt.paramTypes))
			}
			for i, wantType := range tt.paramTypes {
				if got := builtinParamType(t, reg, fn, i); got != wantType {
					t.Errorf("param %d type = %v, want %v", i, got, wantType)
				}
			}

			if tt.returnType == nil {
				if fn.ReturnType != nil {
					t.Errorf("return type = %v, want nil", *fn.ReturnType)
				}
			} else {
				if fn.ReturnType == nil {
					t.Fatal("return type = nil, want non-nil")
				}
				if *fn.ReturnType != *tt.returnType {
					t.Errorf("return type = %v, want %v", *fn.ReturnType, *tt.returnType)
				}
			}
		})
	}
}

func TestBuiltinsFSModule(t *testing.T) {
	types := buildTypeRegistry(t)
	reg := &SymbolRegistry{}
	reg.RegisterBuiltins(types)

	vecString := types.vecOf(TypeIdString)

	// The fs module symbol should be resolvable via LookupGlobal.
	fsID, ok := reg.LookupGlobal("fs")
	if !ok {
		t.Fatal("LookupGlobal(fs) = false, want true")
	}

	fsSym, ok := reg.Get(fsID)
	if !ok {
		t.Fatal("Get(fs) = false")
	}
	if fsSym.Name != "fs" {
		t.Errorf("symbol name = %q, want fs", fsSym.Name)
	}

	fsMod, ok := fsSym.AsModule()
	if !ok {
		t.Fatalf("fs kind = %T, want *ModuleSymbol", fsSym.Kind)
	}

	// Verify each sub-function inside the fs module.
	fsTests := []struct {
		name       string
		paramTypes []TypeId
		returnType *TypeId
	}{
		{"read", []TypeId{TypeIdString}, typePtr(TypeIdString)},
		{"write", []TypeId{TypeIdString, TypeIdString}, typePtr(TypeIdBool)},
		{"glob", []TypeId{TypeIdString}, typePtr(vecString)},
		{"exists", []TypeId{TypeIdString}, typePtr(TypeIdBool)},
	}

	if len(fsMod.Functions) != len(fsTests) {
		t.Fatalf("fs module functions = %d, want %d", len(fsMod.Functions), len(fsTests))
	}

	for _, tt := range fsTests {
		t.Run("fs."+tt.name, func(t *testing.T) {
			fnID, ok := fsMod.Functions[tt.name]
			if !ok {
				t.Fatalf("fs module function %q not found", tt.name)
			}

			fnSym, ok := reg.Get(fnID)
			if !ok {
				t.Fatalf("Get(fs.%s) = false", tt.name)
			}

			fn, ok := fnSym.AsFunction()
			if !ok {
				t.Fatalf("fs.%s kind = %T, want *FunctionSymbol", tt.name, fnSym.Kind)
			}

			if len(fn.Params) != len(tt.paramTypes) {
				t.Fatalf("fs.%s params = %d, want %d", tt.name, len(fn.Params), len(tt.paramTypes))
			}
			for i, wantType := range tt.paramTypes {
				if got := builtinParamType(t, reg, fn, i); got != wantType {
					t.Errorf("fs.%s param %d type = %v, want %v", tt.name, i, got, wantType)
				}
			}

			if tt.returnType == nil {
				if fn.ReturnType != nil {
					t.Errorf("fs.%s return type = %v, want nil", tt.name, *fn.ReturnType)
				}
			} else {
				if fn.ReturnType == nil {
					t.Fatalf("fs.%s return type = nil, want non-nil", tt.name)
				}
				if *fn.ReturnType != *tt.returnType {
					t.Errorf("fs.%s return type = %v, want %v", tt.name, *fn.ReturnType, *tt.returnType)
				}
			}
		})
	}
}

func TestBuiltinsIdempotent(t *testing.T) {
	types := buildTypeRegistry(t)
	reg := &SymbolRegistry{}

	// Calling RegisterBuiltins twice should not panic (it just overwrites).
	reg.RegisterBuiltins(types)

	// Snapshot symbol count after first registration.
	count := len(reg.Symbols())

	reg.RegisterBuiltins(types)

	if len(reg.Symbols()) != count*2 {
		t.Errorf("symbols after second registration = %d, want %d", len(reg.Symbols()), count*2)
	}

	// Built-ins should still be resolvable.
	for _, name := range []string{"print", "cmd", "env", "set_env", "args", "exit", "fs"} {
		if _, ok := reg.LookupGlobal(name); !ok {
			t.Errorf("LookupGlobal(%q) = false after re-registration", name)
		}
	}
}

func TestBuiltinsReservedNamesRejectedByDeclareGlobal(t *testing.T) {
	// Verify that DeclareGlobal still rejects reserved names (this is the
	// existing behavior, confirmed here for completeness).
	reg := &SymbolRegistry{}

	reserved := []string{"print", "cmd", "env", "set_env", "args", "exit", "fs"}
	for _, name := range reserved {
		span := common.Span{Line: 1, Col: 5, Pos: 4, Len: uint(len(name))}
		_, diags := reg.DeclareGlobal(name, span)
		if len(diags) != 1 {
			t.Errorf("DeclareGlobal(%q): got %d diags, want 1", name, len(diags))
			continue
		}
		kind, ok := diags[0].Kind.(ResolverError)
		if !ok || kind.Tag() != ResolverErrBuiltinGlobalName {
			t.Errorf("DeclareGlobal(%q): tag = %v, want ResolverErrBuiltinGlobalName", name, kind.Tag())
		}
	}
}
