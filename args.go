// gum/args.go

package gum

import "strconv"

// Args holds the parsed values passed to a command's action. It provides safe
// and convenient access to positional arguments and option values.
type Args struct {
	command    *Command
	positional []string
	options    map[string][]string // A map of all names for an option to its values
	raw        *string
}

func (a *Args) Len() int {
	return len(a.positional)
}

// Arg returns the positional argument at the given index.
// It returns an empty string if the index is out of bounds.
func (a *Args) Arg(index int) string {
	if index < 0 || index >= len(a.positional) {
		return ""
	}
	return a.positional[index]
}

// String returns the value of an option as a string.
// If the option was provided multiple times, it returns the *last* value.
func (a *Args) String(name string) string {
	// First, try a direct hit on the name provided (e.g., `--branch`).
	if vals, ok := a.options[name]; ok && len(vals) > 0 {
		return vals[len(vals)-1]
	}
	// If that fails, find the option by its conceptual name (e.g., `branch`)
	// and check all its aliases. This is for DX.
	opt := a.command.findOptionByName(name)
	if opt != nil {
		for _, optName := range opt.Names {
			if vals, ok := a.options[optName]; ok && len(vals) > 0 {
				return vals[len(vals)-1]
			}
		}
	}
	return ""
}

// Slice returns all values for a given option, perfect for repeated flags.
func (a *Args) Slice(name string) []string {
	if vals, ok := a.options[name]; ok {
		return vals
	}
	opt := a.command.findOptionByName(name)
	if opt != nil {
		for _, optName := range opt.Names {
			if vals, ok := a.options[optName]; ok {
				return vals
			}
		}
	}
	return nil
}

// Has returns true if an option was provided on the command line.
// This is the idiomatic way to check for boolean flags.
func (a *Args) Has(name string) bool {
	if _, ok := a.options[name]; ok {
		return true
	}
	opt := a.command.findOptionByName(name)
	if opt != nil {
		for _, optName := range opt.Names {
			if _, ok := a.options[optName]; ok {
				return true
			}
		}
	}
	return false
}

// Bool is a convenient alias for Has(), improving readability for boolean flags.
func (a *Args) Bool(name string) bool {
	return a.Has(name)
}

// Int returns the option's value as an int, or an error if it fails.
func (a *Args) Int(name string) (int, error) {
	valStr := a.String(name)
	if valStr == "" {
		return 0, &ErrMissingValue{Name: name}
	}
	return strconv.Atoi(valStr)
}

// Float64 returns the option's value as a float64, or an error if it fails.
func (a *Args) Float64(name string) (float64, error) {
	valStr := a.String(name)
	if valStr == "" {
		return 0, &ErrMissingValue{Name: name}
	}
	return strconv.ParseFloat(valStr, 64)
}

// Raw returns the arguments that appeared after the `--` separator, if any.
func (a *Args) Raw() *string {
	return a.raw
}

// addOption is an internal helper to store a parsed value for an option.
// It intelligently stores the value under all of the option's aliases for fast lookups.
func (a *Args) addOption(opt *Option, value string) {
	for _, name := range opt.Names {
		a.options[name] = append(a.options[name], value)
	}
}

// hasAnyName checks if any of an option's aliases were provided.
func (a *Args) hasAnyName(names []string) bool {
	for _, name := range names {
		if _, ok := a.options[name]; ok {
			return true
		}
	}
	return false
}
