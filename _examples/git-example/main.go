package main

import (
	"fmt"

	"github.com/devmdo/gum"
)

func main() {
	app := gum.NewApp("git").
		Description("A simple git-like example app").
		Version("1.0.0").
		Option("-v, --verbose", "Enable verbose output") // Global flag

	// Define the 'clone' command
	app.Command("clone, c").
		Description("Clone a repository into a new directory").
		Arg("repository", "The repository to clone").
		Option("-b, --branch", "Branch to checkout", "main").
		Action(func(args *gum.Args) error {
			repo := args.Arg(0)
			branch := args.String("branch")

			fmt.Printf("Cloning repository '%s' on branch '%s'...\n", repo, branch)
			if args.Bool("verbose") {
				fmt.Println("Verbose mode enabled.")
			}
			return nil
		})

	// Run the application
	app.Run()
}