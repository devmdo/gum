// gum/completions.go

package gum

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	bashCompletionTemplate = `#!/bin/bash
# bash completion for %s
_cli_bash_completion() {
    local cur opts base
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    opts=$( ${COMP_WORDS[0]} __complete "${COMP_WORDS[@]:1:$COMP_CWORD}" )
    COMPREPLY=( $(compgen -W "${opts}" -- ${cur}) )
    return 0
}
complete -F _cli_bash_completion %s
`

	zshCompletionTemplate = `#compdef %s
# zsh completion for %s
_cli_zsh_completion() {
    local -a opts
    local cur
    cur=${words[-1]}
    opts=("${(@f)$(%s __complete "${words[@]}")}")
    _describe 'values' opts
    return
}
_cli_zsh_completion
`
)

// provideCompletions is the internal engine for shell completion.
// It parses the arguments provided by the shell and prints possible completions.
// provideCompletions is the internal engine for shell completion.
func (c *Command) provideCompletions(args []string) {
	currentCmd := c
	// Traverse to the current command context, but don't consume the last arg.
	for i := 0; i < len(args)-1; i++ {
		if cmd, found := currentCmd.commands[args[i]]; found {
			currentCmd = cmd
		}
	}

	lastArg := ""
	if len(args) > 0 {
		lastArg = args[len(args)-1]
	}

	// Suggest subcommands if the last arg doesn't start with a dash.
	if !strings.HasPrefix(lastArg, "-") {
		for name := range currentCmd.commands {
			if strings.HasPrefix(name, lastArg) {
				fmt.Println(name)
			}
		}
	}

	// Suggest flags based on the prefix of the last argument.
	options := currentCmd.getAllOptions()
	for _, opt := range options {
		for _, name := range opt.Names {
			// This is the core fix: Match prefix correctly.
			if strings.HasPrefix(name, lastArg) {
				// Don't suggest single-dash options for a double-dash prefix and vice-versa.
				if strings.HasPrefix(lastArg, "--") && !strings.HasPrefix(name, "--") {
					continue
				}
				if strings.HasPrefix(lastArg, "-") && !strings.HasPrefix(lastArg, "--") && strings.HasPrefix(name, "--") {
					continue
				}
				fmt.Println(name)
			}
		}
	}
}

// GenCompletion generates and prints the shell completion script for the given shell.
func (c *Command) GenCompletion(shell string) (string, error) {
	var script string
	switch shell {
	case "bash":
		script = fmt.Sprintf(bashCompletionTemplate, c.Name, c.Name)
	case "zsh":
		script = fmt.Sprintf(zshCompletionTemplate, c.Name, c.Name, c.Name)
	default:
		return "", fmt.Errorf("unsupported shell for completion: %s (supported: bash, zsh)", shell)
	}
	return script, nil
}

// PrintCompletionScript generates and prints the completion script to stdout.
func (c *Command) PrintCompletionScript(shell string) {
	script, err := c.GenCompletion(shell)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	io.WriteString(os.Stdout, script)
}