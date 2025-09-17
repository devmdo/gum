// _examples/docker-lite/main.go
package main

import (
	"fmt"
	"os"

	"github.com/devmdo/gum" // <-- Replace with your actual module path
)

// This example simulates a simplified version of the Docker CLI, a tool
// developers use every day. It showcases:
// - Nested subcommands (e.g., `docker container ls`)
// - Command aliases (`ls` and `ps`)
// - Global flags (`--verbose`)
// - Type-safe argument access (`args.Bool()`)
// - Default values for options

func main() {
	app := gum.NewApp("docker-lite").
		Description("A simplified simulation of the Docker CLI.").
		Version("0.1.0")

	// A global flag available to all commands.
	app.Option("-v, --verbose", "Enable verbose output for all commands.")

	// --- `container` command ---
	containerCmd := app.Command("container").
		Description("Manage containers")

	// `container ls` command with an alias `ps`
	containerCmd.Command("ls, ps").
		Description("List containers").
		Option("-a, --all", "Show all containers (default shows just running)").
		Action(func(args *gum.Args) error {
			fmt.Println("--- Running 'container ls' ---")
			if args.Bool("all") {
				fmt.Println("Showing all containers (including stopped)...")
			} else {
				fmt.Println("Showing running containers...")
			}
			if args.Bool("verbose") {
				fmt.Println("Verbose mode enabled!")
			}
			return nil
		})

	// --- `image` command ---
	imageCmd := app.Command("image").
		Description("Manage images")

	// `image pull` command
	imageCmd.Command("pull").
		Description("Pull an image from a registry").
		Arg("image_name", "The name of the image to pull (e.g., 'ubuntu:latest')").
		Action(func(args *gum.Args) error {
			image := args.Arg(0)
			if image == "" {
				// In a real app, you'd return an error.
				fmt.Println("Error: Image name is required.")
				os.Exit(1)
			}
			fmt.Printf("--- Pulling image: %s ---\n", image)
			// Simulate a download...
			fmt.Println("Pull complete.")
			return nil
		})

	// The .Run() method handles parsing os.Args, error printing, and os.Exit.
	// It's the simplest way to run your app.
	app.Run()
}

/*
--- BATTLE-TEST USAGE ---
$ go run . -v container ls -a
$ go run . container ps
$ go run . image pull redis:alpine
*/