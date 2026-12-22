package resolver

import (
	"maki/internal/common"
	"maki/internal/parser/ast"
	"math"
)

type TypeRegistry struct {
	names       map[string]TypeId
	entries     []TypeEntry
	diagnostics []common.Diag
	vecTypes    map[TypeId]TypeId
}

// ==========================================
// Type Registry Methods
// ==========================================

func ResolveTypes(program *ast.Program, src string) TypeRegistry {
	reg := TypeRegistry{
		names: make(map[string]TypeId),
	}

	// Declare and define primitives in the order of the TypeId constants.
	reg.declareBuiltin(PrimitiveIntName, &PrimitiveType{Kind: PrimitiveInt})
	reg.declareBuiltin(PrimitiveBoolName, &PrimitiveType{Kind: PrimitiveBool})
	reg.declareBuiltin(PrimitiveStringName, &PrimitiveType{Kind: PrimitiveString})

	declaredIDs := make([]TypeId, len(program.Types))

	// Pass 1: declare types.
	for i, typeDef := range program.Types {
		name := typeDef.GetName().Text(src)
		if _, ok := typeDef.(*ast.ErrorTypeDef); ok {
			declaredIDs[i] = reg.declarePoison(name, typeDef.GetName(), typeDef.GetDeclaration())
			continue
		}
		declaredIDs[i] = reg.declare(name, typeDef.GetName(), typeDef.GetDeclaration())
	}

	// Pass 2: define declared types.
	for i, typeDef := range program.Types {
		id := declaredIDs[i]
		if id == TypeIdError {
			continue
		}

		switch t := typeDef.(type) {
		case *ast.StructTypeDef:
			fields, ok := reg.resolveStructFields(t, src)
			if !ok {
				reg.define(id, &ErrorType{})
				continue
			}
			reg.define(id, &StructType{Fields: fields})
		case *ast.ErrorTypeDef:
			// The name was reserved as a poisoned type in pass 1.
		}
	}

	return reg
}

func (r *TypeRegistry) declareBuiltin(name string, value TypeValue) TypeId {
	r.ensureNames()
	id := TypeId(len(r.entries))
	r.entries = append(r.entries, TypeEntry{
		Name:    name,
		Value:   nil,
		builtin: true,
	})
	r.names[name] = id
	r.define(id, value)
	return id
}

func (r *TypeRegistry) declarePoison(name string, nameSpan, declSpan common.Span) TypeId {
	r.ensureNames()
	if name == "Vec" {
		return TypeIdError
	}
	if _, exists := r.names[name]; exists {
		return TypeIdError
	}

	id := TypeId(len(r.entries))
	r.entries = append(r.entries, TypeEntry{
		Name:        name,
		NameSpan:    nameSpan,
		Declaration: declSpan,
		Value:       &ErrorType{},
	})
	r.names[name] = id
	return id
}

// declare registers a new user type name and returns its identity. It reports a
// diagnostic and returns TypeIdError when the name is reserved or already
// declared.
func (r *TypeRegistry) declare(name string, nameSpan, declSpan common.Span) TypeId {
	r.ensureNames()

	if name == "Vec" {
		r.diagnostics = append(r.diagnostics, builtinTypeName(nameSpan, name))
		return TypeIdError
	}

	if isReservedGlobalName(name) {
		r.diagnostics = append(r.diagnostics, builtinTypeName(nameSpan, name))
		return TypeIdError
	}

	if existing, ok := r.names[name]; ok {
		if r.entries[existing].builtin {
			r.diagnostics = append(r.diagnostics, builtinTypeName(nameSpan, name))
		} else {
			r.diagnostics = append(r.diagnostics, duplicateType(
				nameSpan,
				r.entries[existing].NameSpan,
				name,
			))
		}
		return TypeIdError
	}

	id := TypeId(len(r.entries))
	r.entries = append(r.entries, TypeEntry{
		Name:        name,
		NameSpan:    nameSpan,
		Declaration: declSpan,
	})
	r.names[name] = id
	return id
}

// define attaches a resolved value to a declared type. It reports false without
// modifying the registry when the id is invalid or already defined.
func (r *TypeRegistry) define(id TypeId, value TypeValue) bool {
	if id == TypeIdError || id < 0 || int(id) >= len(r.entries) || value == nil {
		return false
	}
	if r.entries[id].Value != nil {
		return false
	}
	r.entries[id].Value = value
	return true
}

func (r *TypeRegistry) ensureNames() {
	if r.names == nil {
		r.names = make(map[string]TypeId)
	}
}

func (r *TypeRegistry) resolveStructFields(t *ast.StructTypeDef, src string) ([]StructField, bool) {
	owner := t.GetName().Text(src)
	seen := make(map[string]common.Span, len(t.Fields))
	fields := make([]StructField, 0, len(t.Fields))
	ok := true

	for _, field := range t.Fields {
		name := field.NameSpan.Text(src)

		firstSpan, duplicate := seen[name]
		if duplicate {
			r.diagnostics = append(r.diagnostics, duplicateField(
				field.NameSpan,
				firstSpan,
				owner,
				name,
			))
			ok = false
		} else {
			seen[name] = field.NameSpan
		}

		typeID := r.resolveTypeExpr(field.TypeAnn, src)
		if typeID == TypeIdError {
			ok = false
			continue
		}
		if duplicate {
			continue
		}

		fields = append(fields, StructField{Name: name, Type: typeID})
	}

	return fields, ok
}

func (r *TypeRegistry) resolveTypeExpr(expr ast.TypeExpr, src string) TypeId {
	switch t := expr.(type) {
	case *ast.NamedType:
		name := t.NameSpan.Text(src)
		if id, ok := r.names[name]; ok {
			if _, poisoned := r.entries[id].Value.(*ErrorType); poisoned {
				return TypeIdError
			}
			return id
		}
		r.diagnostics = append(r.diagnostics, unknownType(t.NameSpan, name))
		return TypeIdError
	case *ast.VecType:
		elemID := r.resolveTypeExpr(t.Elem, src)
		if elemID == TypeIdError {
			return TypeIdError
		}
		return r.vecOf(elemID)
	case *ast.ErrorType:
		// Parser poison: suppress consequences of the syntax error.
		return TypeIdError
	default:
		return TypeIdError
	}
}

func (r *TypeRegistry) vecOf(elem TypeId) TypeId {
	if elem == TypeIdError {
		return TypeIdError
	}
	if r.vecTypes == nil {
		r.vecTypes = make(map[TypeId]TypeId)
	}
	if id, ok := r.vecTypes[elem]; ok {
		return id
	}

	name := "Vec(" + r.entries[elem].Name + ")"
	id := TypeId(len(r.entries))
	r.entries = append(r.entries, TypeEntry{
		Name:    name,
		Value:   &VecType{Type: elem},
		builtin: true,
	})
	r.vecTypes[elem] = id
	return id
}

func (r *TypeRegistry) Names() map[string]TypeId {
	return r.names
}

func (r *TypeRegistry) Entries() []TypeEntry {
	return r.entries
}

func (r *TypeRegistry) Diagnostics() []common.Diag {
	return r.diagnostics
}

// ==========================================
// TypeId & TypeEntry
// ==========================================

type TypeEntry struct {
	Name string

	// precise name span for diagnostics.
	NameSpan common.Span

	// full declaration for diagnostics.
	Declaration common.Span

	Value TypeValue

	// builtin marks compiler-provided types that user declarations may not
	// shadow.
	builtin bool
}

type TypeId int

const TypeIdError TypeId = math.MaxInt

const (
	TypeIdInt TypeId = iota
	TypeIdBool
	TypeIdString
)

// ==========================================
// TypeValue
// ==========================================

type TypeValue interface {
	isTypeValue()
}

// ==========================================
// Primitive Types
// ==========================================

type PrimitiveKind uint8

const (
	PrimitiveInt PrimitiveKind = iota
	PrimitiveBool
	PrimitiveString
)

type PrimitiveType struct {
	Kind PrimitiveKind
}

func (*PrimitiveType) isTypeValue() {}

const (
	PrimitiveIntName    = "Int"
	PrimitiveBoolName   = "Bool"
	PrimitiveStringName = "String"
)

// ==========================================
// Struct Types
// ==========================================

type StructType struct {
	Fields []StructField
}

type StructField struct {
	Name string
	Type TypeId
}

func (s *StructType) isTypeValue() {}

// ==========================================
// Vec(T) Types
// ==========================================

type VecType struct {
	Type TypeId
}

func (v *VecType) isTypeValue() {}

// ==========================================
// Error Types
// ==========================================

type ErrorType struct{}

func (e *ErrorType) isTypeValue() {}
