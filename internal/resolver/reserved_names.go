package resolver

// reservedGlobalKind identifies the built-in construct that owns a reserved
// global name.
type reservedGlobalKind uint8

const (
	reservedGlobalFunction reservedGlobalKind = iota
	reservedGlobalModule
)

// reservedGlobalNames is shared by type and value declaration registries so
// reserved built-in global names cannot be declared in either namespace.
var reservedGlobalNames = map[string]reservedGlobalKind{
	"print":   reservedGlobalFunction,
	"cmd":     reservedGlobalFunction,
	"env":     reservedGlobalFunction,
	"set_env": reservedGlobalFunction,
	"args":    reservedGlobalFunction,
	"exit":    reservedGlobalFunction,
	"fs":      reservedGlobalModule,
}

// isReservedGlobalName reports whether name is reserved for a built-in global
// function or module.
func isReservedGlobalName(name string) bool {
	_, ok := reservedGlobalNames[name]
	return ok
}

// reservedGlobalTarget describes the built-in construct that owns name. It is
// called only for names known to be reserved.
func reservedGlobalTarget(name string) string {
	if reservedGlobalNames[name] == reservedGlobalModule {
		return "the built-in fs module"
	}
	return "a built-in function"
}
