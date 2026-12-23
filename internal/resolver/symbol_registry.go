package resolver

import (
	"maki/internal/common"
	"maki/internal/parser/ast"
	"math"
)

// SymbolRegistry manages and stores resolved symbols. It is the only place
// where valid SymbolIds are generated.
type SymbolRegistry struct {
	symbols     []Symbol
	globals     map[string]SymbolId
	diagnostics []common.Diag
}

// ==========================================
// Symbol Registry Methods
// ==========================================

// ResolveFunctions registers all top-level function signatures and their
// parameter symbols. Functions are registered before bodies and statements are
// analyzed, so declarations are visible regardless of source order.
//
// types must be the resolved type registry for the same program. Signature
// type annotations are resolved through it, sharing its diagnostics and Vec
// interning.
func ResolveFunctions(program *ast.Program, src string, types *TypeRegistry) SymbolRegistry {
	reg := SymbolRegistry{
		globals: make(map[string]SymbolId),
	}

	for i := range program.Functions {
		reg.registerFunction(&program.Functions[i], src, types)
	}

	return reg
}

// registerFunction resolves and registers one function declaration and its
// parameters. It returns SymbolIdError without registering the function when
// its name is reserved or already declared.
func (r *SymbolRegistry) registerFunction(fn *ast.FunctionDef, src string, types *TypeRegistry) SymbolId {
	name := fn.NameSpan.Text(src)

	if isReservedGlobalName(name) {
		r.diagnostics = append(r.diagnostics, builtinGlobalName(fn.NameSpan, name))
		return SymbolIdError
	}

	if existingID, ok := r.globals[name]; ok {
		var firstSpan common.Span
		if existing, ok := r.Get(existingID); ok {
			firstSpan = existing.NameSpan
		}
		r.diagnostics = append(r.diagnostics, duplicateFunction(
			fn.NameSpan,
			firstSpan,
			name,
		))
		return SymbolIdError
	}

	seen := make(map[string]common.Span, len(fn.Params))
	paramIDs := make([]SymbolId, 0, len(fn.Params))

	for _, param := range fn.Params {
		paramName := param.NameSpan.Text(src)

		firstSpan, duplicate := seen[paramName]
		if duplicate {
			r.diagnostics = append(r.diagnostics, duplicateParameter(
				param.NameSpan,
				firstSpan,
				name,
				paramName,
			))
		} else {
			seen[paramName] = param.NameSpan
		}

		typeID := types.resolveTypeExpr(param.TypeAnn, src)
		if duplicate {
			continue
		}

		id := r.register(Symbol{
			Name:     paramName,
			NameSpan: param.NameSpan,
			Kind: &LocalVarSymbol{
				Type: typeID,
			},
		})
		paramIDs = append(paramIDs, id)
	}

	var returnType *TypeId
	if fn.ReturnType != nil {
		typeID := types.resolveTypeExpr(fn.ReturnType, src)
		returnType = &typeID
	}

	id := r.register(Symbol{
		Name:     name,
		NameSpan: fn.NameSpan,
		Kind: &FunctionSymbol{
			Params:     paramIDs,
			ReturnType: returnType,
		},
	})
	r.ensureGlobals()
	r.globals[name] = id
	return id
}

// register adds a symbol to the registry and returns its corresponding
// SymbolId. All valid IDs originate here.
func (r *SymbolRegistry) register(sym Symbol) SymbolId {
	id := SymbolId(len(r.symbols))
	r.symbols = append(r.symbols, sym)
	return id
}

// Get retrieves an existing Symbol by its SymbolId. It returns false for
// SymbolIdError and out-of-range IDs.
func (r *SymbolRegistry) Get(id SymbolId) (Symbol, bool) {
	if id == SymbolIdError || id < 0 || int(id) >= len(r.symbols) {
		return Symbol{}, false
	}
	return r.symbols[id], true
}

// LookupGlobal retrieves the top-level value binding for name.
func (r *SymbolRegistry) LookupGlobal(name string) (SymbolId, bool) {
	if r.globals == nil {
		return SymbolIdError, false
	}
	id, ok := r.globals[name]
	return id, ok
}

func (r *SymbolRegistry) ensureGlobals() {
	if r.globals == nil {
		r.globals = make(map[string]SymbolId)
	}
}

func (r *SymbolRegistry) Symbols() []Symbol {
	return r.symbols
}

func (r *SymbolRegistry) Globals() map[string]SymbolId {
	return r.globals
}

func (r *SymbolRegistry) Diagnostics() []common.Diag {
	return r.diagnostics
}

// NewLocalVar creates a new LocalVarSymbol and returns its SymbolId. The
// caller is responsible for binding the returned id in a Scope so that
// identifier resolution can find it.
func (r *SymbolRegistry) NewLocalVar(name string, nameSpan common.Span, typ TypeId) SymbolId {
	return r.register(Symbol{
		Name:     name,
		NameSpan: nameSpan,
		Kind:     &LocalVarSymbol{Type: typ},
	})
}

// DeclareGlobal reserves a name in the global value namespace. It returns
// SymbolIdError with diagnostics when the name is reserved or already
// declared (whether as a function or a top-level let). On success the caller
// receives a new SymbolId that is already registered in Globals().
//
// The returned symbol initially has a nil Kind. The caller must call
// FinalizeGlobal once the symbol's kind is known (e.g. after type inference).
func (r *SymbolRegistry) DeclareGlobal(name string, nameSpan common.Span) (SymbolId, []common.Diag) {
	if isReservedGlobalName(name) {
		return SymbolIdError, []common.Diag{builtinGlobalName(nameSpan, name)}
	}
	r.ensureGlobals()
	if existingID, ok := r.globals[name]; ok {
		var firstSpan common.Span
		if existing, ok := r.Get(existingID); ok {
			firstSpan = existing.NameSpan
		}
		return SymbolIdError, []common.Diag{duplicateFunction(nameSpan, firstSpan, name)}
	}
	// Reserve the name with a placeholder symbol.
	id := r.register(Symbol{Name: name, NameSpan: nameSpan})
	r.globals[name] = id
	return id, nil
}

// FinalizeGlobal sets the symbol kind for a previously declared global
// symbol. It is a no-op when id is invalid or out of range.
func (r *SymbolRegistry) FinalizeGlobal(id SymbolId, kind SymbolKind) {
	if id == SymbolIdError || id < 0 || int(id) >= len(r.symbols) {
		return
	}
	r.symbols[id].Kind = kind
}

// ==========================================
// Built-in Symbol Registration
// ==========================================

// RegisterBuiltins registers all built-in global function symbols and the fs
// module symbol. It must be called once after ResolveFunctions and before
// expression/statement resolution so that identifier lookup can resolve
// built-in names.
func (r *SymbolRegistry) RegisterBuiltins(types *TypeRegistry) {
	r.ensureGlobals()

	// -- Top-level built-in functions --

	// print(String)
	r.registerBuiltin("print", types, []TypeId{TypeIdString}, nil)

	// cmd(String) String
	r.registerBuiltin("cmd", types, []TypeId{TypeIdString}, typePtr(TypeIdString))

	// env(String) String
	r.registerBuiltin("env", types, []TypeId{TypeIdString}, typePtr(TypeIdString))

	// set_env(String, String)
	r.registerBuiltin("set_env", types, []TypeId{TypeIdString, TypeIdString}, nil)

	// args() Vec(String)
	vecString := types.vecOf(TypeIdString)
	r.registerBuiltin("args", types, nil, typePtr(vecString))

	// exit(Int)
	r.registerBuiltin("exit", types, []TypeId{TypeIdInt}, nil)

	// -- fs module --
	r.registerFSModule(types)
}

// registerBuiltin creates a single built-in function symbol with the given
// parameter types and return type, then adds it to the global namespace.
func (r *SymbolRegistry) registerBuiltin(name string, types *TypeRegistry, paramTypes []TypeId, returnType *TypeId) SymbolId {
	paramIDs := make([]SymbolId, 0, len(paramTypes))
	for _, pt := range paramTypes {
		pid := r.register(Symbol{
			Name: name + "_param",
			Kind: &LocalVarSymbol{Type: pt},
		})
		paramIDs = append(paramIDs, pid)
	}

	id := r.register(Symbol{
		Name: name,
		Kind: &FunctionSymbol{
			Params:     paramIDs,
			ReturnType: returnType,
		},
	})
	r.globals[name] = id
	return id
}

// registerFSModule registers the fs built-in module with its four functions.
func (r *SymbolRegistry) registerFSModule(types *TypeRegistry) {
	vecString := types.vecOf(TypeIdString)

	funcs := map[string]SymbolId{
		"read":   r.registerBuiltinFSFunc("fs.read", types, []TypeId{TypeIdString}, typePtr(TypeIdString)),
		"write":  r.registerBuiltinFSFunc("fs.write", types, []TypeId{TypeIdString, TypeIdString}, typePtr(TypeIdBool)),
		"glob":   r.registerBuiltinFSFunc("fs.glob", types, []TypeId{TypeIdString}, typePtr(vecString)),
		"exists": r.registerBuiltinFSFunc("fs.exists", types, []TypeId{TypeIdString}, typePtr(TypeIdBool)),
	}

	id := r.register(Symbol{
		Name: "fs",
		Kind: &ModuleSymbol{Functions: funcs},
	})
	r.globals["fs"] = id
}

// registerBuiltinFSFunc creates a single built-in function symbol without
// adding it to the global namespace (it belongs inside the fs module).
func (r *SymbolRegistry) registerBuiltinFSFunc(name string, types *TypeRegistry, paramTypes []TypeId, returnType *TypeId) SymbolId {
	paramIDs := make([]SymbolId, 0, len(paramTypes))
	for _, pt := range paramTypes {
		pid := r.register(Symbol{
			Name: name + "_param",
			Kind: &LocalVarSymbol{Type: pt},
		})
		paramIDs = append(paramIDs, pid)
	}

	return r.register(Symbol{
		Name: name,
		Kind: &FunctionSymbol{
			Params:     paramIDs,
			ReturnType: returnType,
		},
	})
}

// typePtr returns a pointer to t, for use in ReturnType fields.
func typePtr(t TypeId) *TypeId {
	return &t
}

// ==========================================
// SymbolId & Symbol
// ==========================================

type SymbolId int

const SymbolIdError SymbolId = math.MaxInt

// Symbol is the compiler-internal representation of a named declaration such
// as a local variable, a function parameter, or a top-level function.
type Symbol struct {
	Name     string
	NameSpan common.Span
	Kind     SymbolKind
}

// AsLocal returns the local-variable symbol when this symbol is a local
// variable or parameter.
func (s Symbol) AsLocal() (*LocalVarSymbol, bool) {
	local, ok := s.Kind.(*LocalVarSymbol)
	return local, ok
}

// AsFunction returns the function symbol when this symbol is a function.
func (s Symbol) AsFunction() (*FunctionSymbol, bool) {
	function, ok := s.Kind.(*FunctionSymbol)
	return function, ok
}

// AsModule returns the module symbol when this symbol is a built-in module.
func (s Symbol) AsModule() (*ModuleSymbol, bool) {
	module, ok := s.Kind.(*ModuleSymbol)
	return module, ok
}

// ==========================================
// SymbolKind
// ==========================================

// SymbolKind identifies the resolved properties of a symbol's declaration.
type SymbolKind interface {
	isSymbolKind()
}

// ==========================================
// Local Variables
// ==========================================

// LocalVarSymbol describes a local variable or function parameter.
//
// V1 let bindings always have an initializer and are freely reassignable, so
// locals do not track initialization or mutability.
type LocalVarSymbol struct {
	Type TypeId
}

func (*LocalVarSymbol) isSymbolKind() {}

// ==========================================
// Functions
// ==========================================

// FunctionSymbol describes a user-defined function signature. Each parameter
// is registered as a LocalVarSymbol whose SymbolId is stored in Params.
type FunctionSymbol struct {
	Params []SymbolId

	// ReturnType is nil when the function declares no return value. Otherwise
	// it holds the resolved return TypeId; TypeIdError marks a poisoned or
	// unknown annotation.
	ReturnType *TypeId
}

func (*FunctionSymbol) isSymbolKind() {}

// ==========================================
// Module Symbol (fs built-in)
// ==========================================

// ModuleSymbol describes a built-in module that groups related functions. Each
// function is stored as a SymbolId pointing to a FunctionSymbol entry.
type ModuleSymbol struct {
	Functions map[string]SymbolId
}

func (*ModuleSymbol) isSymbolKind() {}
