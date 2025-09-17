// gum/gum.go

// Package gum provides a blazingly fast, elegant, and dependency-free
// library for building command-line interfaces in Go.
package gum

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// App is the entry point for a CLI application. It's an alias for Command
// to provide a more intuitive starting point: `app := gum.NewApp(...)`.
type App = Command

// Command represents a command or subcommand in the CLI application.
// Its methods are chainable, creating a fluent API for defining the CLI structure.
type Command struct {
	Name        string
	Aliases     []string
	description string
	version     string
	example     string
	extraUsage  string

	// The single, unified action for the command.
	action UnsureActionFunc

	args     []*ArgDef
	options  []*Option
	commands map[string]*Command
	parent   *Command

	// State after parsing
	parsedArgs        *Args
	didActionRun      bool
	specialCallDidRun bool
}

// NewApp creates the root command of your CLI application.
func NewApp(name string) *App {
	return &Command{
		Name:     name,
		commands: make(map[string]*Command),
	}
}

// Action sets the primary function to be executed when the command is invoked.
// This is a convenient wrapper around UnsureAction that tells the parser to
// always stop after this action is complete, which is the most common use case.
func (c *Command) Action(fn func(args *Args) error) *Command {
	c.action = func(args *Args) (bool, error) {
		// The `true` here signals to the parser: "stop all further execution".
		return true, fn(args)
	}
	return c
}

// UnsureAction sets a function that can conditionally halt execution.
// This is powerful for middleware, logging, or custom flag handling
// that shouldn't stop the flow to subcommands.
func (c *Command) UnsureAction(fn UnsureActionFunc) *Command {
	c.action = fn
	return c
}

// Description sets the description for the command, shown in the help text.
func (c *Command) Description(desc string) *Command {
	c.description = desc
	return c
}

// Version sets the version for the app. If set, a default --version flag
// is automatically handled.
func (c *Command) Version(version string) *Command {
	c.version = version
	return c
}

// Example sets an example usage string for the command.
func (c *Command) Example(example string) *Command {
	c.example = example
	return c
}

// ExtraUsage adds a free-form text block to the end of the help message.
func (c *Command) ExtraUsage(extra string) *Command {
	c.extraUsage = extra
	return c
}

// Arg defines a positional argument for documentation in the help text.
func (c *Command) Arg(name, description string) *Command {
	c.args = append(c.args, &ArgDef{name, description})
	return c
}

// Command defines a new subcommand. Aliases can be provided in a comma-separated list.
func (c *Command) Command(nameAndAliases string) *Command {
	parts := strings.Split(nameAndAliases, ",")
	name := strings.TrimSpace(parts[0])

	subCmd := &Command{
		Name:     name,
		parent:   c,
		commands: make(map[string]*Command),
	}

	for _, part := range parts {
		alias := strings.TrimSpace(part)
		if len(alias) > 0 {
			if c.commands == nil {
				c.commands = make(map[string]*Command)
			}
			// Point all names (the primary one and aliases) to the same command instance.
			c.commands[alias] = subCmd
			if alias != name {
				subCmd.Aliases = append(subCmd.Aliases, alias)
			}
		}
	}
	sort.Strings(subCmd.Aliases)
	return subCmd
}

// Option defines a flag for the command.
func (c *Command) Option(names, description string, defaultValue ...string) *Command {
	parts := strings.Split(names, ",")
	nameSlice := make([]string, 0, len(parts))
	for _, p := range parts {
		nameSlice = append(nameSlice, strings.TrimSpace(p))
	}

	opt := &Option{
		Names:       nameSlice,
		Description: description,
		// An option takes a value if a default value is provided (even an empty string).
		// Otherwise, it's a boolean flag.
		TakesValue: len(defaultValue) > 0,
	}

	if len(defaultValue) > 0 {
		opt.DefaultValue = &defaultValue[0]
	}

	c.options = append(c.options, opt)
	return c
}

// --- Execution & State ---

// SpecialCall returns true if a built-in action was triggered (like default
// help, version, or shell completion). This helps developers avoid unnecessary
// initializations in their main() function for simple calls.
func (c *Command) SpecialCall() bool {
	// The flag is always set on the root command to ensure it's accessible globally.
	return c.getRoot().specialCallDidRun
}

// Run is the standard entry point. It parses `os.Args` and handles all errors,
// providing the simplest possible start for a CLI application.
func (c *Command) Run() {
	if err := c.Parse(os.Args[1:]); err != nil {
		// Don't print an error for successful "special calls" like completion,
		// which return a nil error but don't represent a program failure.
		if !c.SpecialCall() {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}

// setRan marks a command and all its parents as having had an action run.
func (c *Command) setRan() {
	curr := c
	for curr != nil {
		curr.didActionRun = true
		curr = curr.parent
	}
}

// DidActionRun returns true if an action was executed for this command or any of its subcommands.
func (c *Command) DidActionRun() bool {
	return c.didActionRun
}

// Args returns the parsed arguments for the command, useful for post-execution inspection.
func (c *Command) Args() *Args {
	return c.parsedArgs
}

// --- Internal Helpers ---

// getRoot finds the top-level App/Command by walking up the parent chain.
// This is crucial for accessing and setting global state like `specialCallDidRun`.
func (c *Command) getRoot() *Command {
	curr := c
	for curr.parent != nil {
		curr = curr.parent
	}
	return curr
}

// findOption finds an option by its exact name (e.g., "--branch") in the
// current command's scope (including parents).
func (c *Command) findOption(name string) *Option {
	curr := c
	for curr != nil {
		for _, opt := range curr.options {
			for _, optName := range opt.Names {
				if optName == name {
					return opt
				}
			}
		}
		curr = curr.parent
	}
	return nil
}

// findOptionByName finds an option by its conceptual name (e.g., "branch")
// for better DX in the `Args` accessors.
func (c *Command) findOptionByName(name string) *Option {
	strippedName := strings.TrimLeft(name, "-")
	curr := c
	for curr != nil {
		for _, opt := range curr.options {
			for _, optName := range opt.Names {
				if strings.TrimLeft(optName, "-") == strippedName {
					return opt
				}
			}
		}
		curr = curr.parent
	}
	return nil
}

// getAvailableOptions creates a map of all options available in the current
// command's context (including parents) for O(1) lookup during parsing.
// This is a key performance optimization.
func (c *Command) getAvailableOptions() map[string]*Option {
	opts := make(map[string]*Option)
	curr := c
	for curr != nil {
		for _, opt := range curr.options {
			for _, name := range opt.Names {
				// We only add the option if the name hasn't been seen. This respects
				// the hierarchy: a subcommand's option can shadow a parent's.
				if _, exists := opts[name]; !exists {
					opts[name] = opt
				}
			}
		}
		curr = curr.parent
	}
	return opts
}