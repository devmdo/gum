// _examples/sys-stats/main.go
package main

import (
	"fmt"

	"github.com/devmdo/gum" // <-- Replace with your actual module path
)

// This example builds a system statistics tool and showcases a critical feature
// for any serious CLI: automatic shell completion.
//
// It demonstrates:
// - A hidden command (`completion`) to generate the necessary shell scripts.
// - How users can easily install the completions for `bash` or `zsh`.
// - This turns a good CLI into a great one, making it feel native to the user's shell.

func main() {
	app := gum.NewApp("sys-stats").
		Description("A tool for displaying system statistics.").
		Version("2.0.0")

	// The primary command for generating and installing shell completion.
	// We make this a first-class command so it's discoverable via `sys-stats --help`.
	completionCmd := app.Command("completion").
		Description("Generate shell completion scripts (e.g., for bash or zsh).").
		Arg("shell", "The shell to generate the script for (bash or zsh).")
	completionCmd.Action(func(args *gum.Args) error {
		shell := args.Arg(0)
		if shell == "" {
			return fmt.Errorf("you must specify a shell (bash or zsh)")
		}
		// The PrintCompletionScript helper does all the work.
		app.PrintCompletionScript(shell)
		return nil
	})

	// --- `cpu` command ---
	app.Command("cpu").
		Description("Display CPU usage statistics.").
		Option("-p, --per-core", "Show usage for each individual core.").
		Action(func(args *gum.Args) error {
			fmt.Println("--- CPU Stats ---")
			if args.Bool("per-core") {
				fmt.Println("Core 1: 15%, Core 2: 30%, ...")
			} else {
				fmt.Println("Total Usage: 22.5%")
			}
			return nil
		})

	// --- `mem` command ---
	app.Command("mem").
		Description("Display memory usage statistics.").
		Option("-h, --human-readable", "Print sizes in human-readable format (e.g., 1K 234M 2G).").
		Action(func(args *gum.Args) error {
			fmt.Println("--- Memory Stats ---")
			if args.Bool("human-readable") {
				fmt.Println("Used: 4.2GiB, Free: 11.8GiB")
			} else {
				fmt.Println("Used: 4509715660, Free: 12670214144")
			}
			return nil
		})

	app.Run()
}

/*
--- BATTLE-TEST USAGE & INSTALLATION ---

1. Build the binary:
$ go build -o sys-stats .

2. Generate the completion script and load it into your shell (for bash):
$ source <(./sys-stats completion bash)

3. Now, use the TAB key to autocomplete!
$ ./sys-stats [TAB][TAB]
  completion   cpu   mem

$ ./sys-stats cpu -[TAB][TAB]
  -p   --per-core

$ ./sys-stats mem --[TAB][TAB]
  --human-readable

4. Run the commands:
$ ./sys-stats cpu -p
$ ./sys-stats mem -h
*/