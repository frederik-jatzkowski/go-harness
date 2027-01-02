package slicetreevalue

// Shape describes the declarations of a slice package.
type Shape struct {
	// Prefix starts the names of the rules.
	Prefix string
	// Type is the main type. Its lowercase name is the main file's name.
	Type string
	// OptionalType allows a slice without the main type.
	OptionalType bool
	// Result is the constructor's only result type, with its import path. If it is
	// empty, the constructor returns the main type and optionally an error.
	Result string
	// MainMethods lists the exported methods allowed in the main file.
	MainMethods []string
	// AnyMainMethod allows every exported method in the main file.
	AnyMainMethod bool
	// Steps is set if the other files are named after unexported methods instead
	// of containing one exported operation each.
	Steps bool
	// Embeds allows variables with a go:embed directive.
	Embeds bool
}
