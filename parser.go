//gum/parser.go

package gum

import (
	"fmt"
	"strings"
)

// Parse analyzes the provided arguments and executes the matched command.
// This is the core logic of the library.
func (c *Command) Parse(osArgs []string) error {
	// Ensure the command is fully configured before parsing.
	if c.version != "" && c.findOption("--version") == nil {
		c.Option("--version", "Print version information and exit")
	}

	if c.findOption("--help") == nil {
		c.Option("--help, -h", "Print usage")
	}

	if c.commands["completion"] == nil {
		c.Command("completion").
			Description("Generate shell completion script").
			Arg("shell", "The shell to generate for (bash or zsh)").
			Action(func(args *Args) error {
				shell := args.Arg(0)
				c.PrintCompletionScript(shell)
				return nil
			})
	}

	// Handle the special shell completion call first.
	if len(osArgs) > 0 && osArgs[0] == "__complete" {
		if _, overridden := c.commands["__complete"]; !overridden {
			c.getRoot().specialCallDidRun = true
			c.provideCompletions(osArgs[1:])
			return nil // A nil error signals a successful special call.
		}
	}

	// The main parsing state machine.
	currentCmd := c
	parsedArgs := &Args{
		options:    make(map[string][]string),
		positional: make([]string, 0, len(osArgs)),
	}
	optionMap := currentCmd.getAvailableOptions()
	i := 0
	for i < len(osArgs) {
		arg := osArgs[i]
		if arg == "--" {
			raw := strings.Join(osArgs[i+1:], " ")
			parsedArgs.raw = &raw
			break
		}
		if subCmd, ok := currentCmd.commands[arg]; ok && !strings.HasPrefix(arg, "-") {
			currentCmd, optionMap = subCmd, subCmd.getAvailableOptions()
			i++
			continue
		}
		if strings.HasPrefix(arg, "-") {
			// Handle combined short options, e.g., -abc
			if len(arg) > 2 && arg[0] == '-' && arg[1] != '-' {
				for j := 1; j < len(arg); j++ {
					name := "-" + string(arg[j])
					opt := optionMap[name]
					if opt == nil {
						return &ErrUnknownFlag{Name: name}
					}
					parsedArgs.addOption(opt, "true")
				}
				i++
				continue
			}
			// Handle normal flags
			name, value := arg, ""
			if eqIdx := strings.IndexByte(name, '='); eqIdx != -1 {
				value = name[eqIdx+1:]
				name = name[:eqIdx]
			}
			opt := optionMap[name]
			if opt == nil {
				return &ErrUnknownFlag{Name: name}
			}
			if value == "" {
				if i+1 < len(osArgs) && !strings.HasPrefix(osArgs[i+1], "-") {
					value, i = osArgs[i+1], i+1
				} else {
					value = "true"
				}
			}
			parsedArgs.addOption(opt, value)
			i++
			continue
		}
		parsedArgs.positional = append(parsedArgs.positional, arg)
		i++
	}
	return c.execute(currentCmd, parsedArgs)
}

// execute runs the final command's logic after parsing is complete.
func (c *Command) execute(cmd *Command, args *Args) error {
	cmd.parsedArgs = args
	args.command = cmd
	root := cmd.getRoot()

	for _, opt := range cmd.getAllOptions() {
		if opt.DefaultValue != nil && !args.hasAnyName(opt.Names) {
			args.addOption(opt, *opt.DefaultValue)
		}
	}

	// Handle the default --version flag.
	if cmd.version != "" && args.Bool("version") {
		// If the user defined a custom action, let it run first.
		if cmd.action != nil {
			stop, err := cmd.action(args)
			if err != nil || stop { // If it errors or halts, it's not a special call.
				if stop {
					cmd.setRan()
				}
				return err
			}
		}
		// If no custom action handled it, perform the default behavior.
		root.specialCallDidRun = true
		fmt.Printf("%s version %s\n", root.Name, root.version)
		return nil
	}

	// Run the command's unified action.
	if cmd.action != nil {
		stop, err := cmd.action(args)
		if err != nil {
			return err
		}
		if stop {
			cmd.setRan()
			return nil
		}
	}

	// If no action ran and it's a parent command, print help by default.
	if !cmd.didActionRun && len(cmd.commands) > 0 {
		cmd.PrintUsage()
		root.specialCallDidRun = true
	}

	return nil
}
