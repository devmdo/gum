//gum/types.go

// Package gum provides a blazingly fast, elegant, and dependency-free
// library for building command-line interfaces in Go.
package gum

// Option represents a command-line flag, like --verbose or -f.
// It holds all the information needed to parse and document a flag.
type Option struct {
	// Names contains all valid names for this option, e.g., ["--branch", "-b"].
	// The first name is considered the primary name.
	Names []string

	// Description is the help text shown to the user.
	Description string

	// DefaultValue, if not nil, is the value used if the flag is not provided.
	DefaultValue *string

	// TakesValue is true if the option requires an argument (e.g., --file <path>).
	// If false, it's a simple boolean flag (e.g., --verbose).
	TakesValue bool
}

// ArgDef defines a positional argument for documentation in the help text.
// Gum uses this only for generating the USAGE string.
type ArgDef struct {
	Name        string
	Description string
}

// UnsureActionFunc is the single, unified function type for all command actions.
// It allows an action to either halt further processing (like a normal command)
// or to continue processing (like a middleware).
//
// It returns two values:
//   - bool: `true` if execution should stop, `false` to continue.
//   - error: An error if the action failed.
//
// The public `.Action()` method is a convenient wrapper around this type.
type UnsureActionFunc func(args *Args) (stop bool, err error)