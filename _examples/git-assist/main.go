// _examples/git-assist/main.go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/devmdo/gum" // <-- Replace with your actual module path
)

// This example builds a "Git Assistant" and demonstrates a powerful, advanced
// use case: an interactive shell mode. This is a huge UX win for tools that

// are used repeatedly in a single session.
//
// It showcases:
// - A global flag `-i` to enter a REPL (Read-Eval-Print Loop).
// - Manually calling `app.Parse()` with custom arguments from user input.
// - The `app.SpecialCall()` to prevent quitting the loop for help/version calls.

func main() {
	app := gum.NewApp("git-assist").
		Version("1.1.0").
		Description("A tool to simplify common git tasks.")

	// The magic flag for interactive mode.
	app.Option("-i, --interactive", "Run in interactive shell mode.")

	// --- `commit` command ---
	app.Command("commit, ci").
		Description("Commit staged changes with a conventional message.").
		Option("-m", "The commit message.", ""). // Takes a value
		Action(func(args *gum.Args) error {
			msg := args.String("m")
			if msg == "" {
				return fmt.Errorf("commit message cannot be empty")
			}
			fmt.Printf(">> Executing: git commit -m \"%s\"\n", msg)
			return nil
		})

	// --- `push` command ---
	app.Command("push").
		Description("Push changes to the remote repository.").
		Option("--force", "Force the push.").
		Action(func(args *gum.Args) error {
			if args.Bool("force") {
				fmt.Println(">> Executing: git push --force")
			} else {
				fmt.Println(">> Executing: git push")
			}
			return nil
		})

	// --- Execution Logic ---
	// We need to check for the interactive flag *before* running the app,
	// because it changes the entire execution flow.
	isInteractive := false
	for _, arg := range os.Args[1:] {
		if arg == "-i" || arg == "--interactive" {
			isInteractive = true
			break
		}
	}

	if isInteractive {
		runInteractiveShell(app)
	} else {
		// Standard, one-shot execution.
		app.Run()
	}
}

func runInteractiveShell(app *gum.App) {
	fmt.Printf("Welcome to git-assist interactive mode (v%s). Type 'exit' to quit.\n")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("git-assist> ")
		if !scanner.Scan() {
			break
		}

		line := scanner.Text()
		if line == "exit" || line == "quit" {
			break
		}

		// Split the user's input into arguments, just like the shell would.
		args := strings.Fields(line)
		if len(args) == 0 {
			continue
		}

		// Manually parse the user-provided arguments.
		err := app.Parse(args)

		// app.SpecialCall() is crucial here. It tells us if gum handled the call
		// internally (like with help or version). If so, we don't treat it as an error.
		if err != nil && !app.SpecialCall() {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
	}

	fmt.Println("Exiting interactive mode.")
}


/*
--- BATTLE-TEST USAGE ---
$ go run . -i
Welcome to git-assist interactive mode (v1.1.0). Type 'exit' to quit.
git-assist> commit -m "feat: add interactive mode"
>> Executing: git commit -m "feat: add interactive mode"
git-assist> push
>> Executing: git push
git-assist> --version
test-cli version 1.1.0
git-assist> exit
Exiting interactive mode.
*/