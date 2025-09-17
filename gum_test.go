// gum/gum_test.go
package gum

import (
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

// --- Test Setup ---
// A comprehensive app setup used by all tests.
func setupTestApp() *App {
	app := NewApp("test-cli").Version("1.0.0")
	app.Description("A test CLI application.")
	app.Option("--config", "Path to a custom config file", "default.json")
	app.Option("-v", "Enable verbose output") // Boolean flag
	app.Option("-R", "Recursive")             // For combined flag test

	// A command with a standard action.
	clone := app.Command("clone, c").Description("Clone a repository.")
	clone.Arg("repo", "The repository URL.")
	clone.Option("--branch, -b", "The branch to checkout", "main")
	clone.Example("test-cli clone my-repo --branch dev")
	clone.Action(func(args *Args) error { return nil })

	// A command with a middleware-like action.
	app.Command("log").Description("Show logs.").UnsureAction(func(args *Args) (bool, error) {
		return false, nil // false = continue execution
	})

	// A parent command with subcommands.
	remote := app.Command("remote").Description("Manage remotes.")
	remote.Command("add").Description("Add a new remote.")
	remote.ExtraUsage("Use 'remote add' to track a new repository.")

	return app
}

// Helper to capture stdout for testing text-based output.
func captureOutput(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	f()
	w.Close()
	out, _ := io.ReadAll(r)
	os.Stdout = old
	return string(out)
}

// --- Test Suite ---

func TestParsing_SuccessPaths(t *testing.T) {
	t.Run("Command with Args and Flags", func(t *testing.T) {
		app := setupTestApp()
		var actionDidRun bool
		// Override the action for fine-grained testing.
		app.commands["clone"].action = func(args *Args) (bool, error) {
			actionDidRun = true
			if args.Arg(0) != "my-repo" {
				t.Errorf("expected arg 'my-repo', got '%s'", args.Arg(0))
			}
			if args.String("branch") != "dev" {
				t.Errorf("expected branch 'dev', got '%s'", args.String("branch"))
			}
			if !args.Bool("v") {
				t.Error("expected global verbose flag to be set")
			}
			return true, nil
		}

		err := app.Parse([]string{"-v", "clone", "my-repo", "-b", "dev"})
		if err != nil {
			t.Fatalf("Parse failed unexpectedly: %v", err)
		}
		if !actionDidRun {
			t.Fatal("Expected the clone action to run")
		}
	})

	t.Run("Combined Short Flags", func(t *testing.T) {
		app := setupTestApp()
		var actionDidRun bool
		app.action = func(args *Args) (bool, error) {
			actionDidRun = true
			if !args.Bool("v") || !args.Bool("R") {
				t.Error("Expected combined flags -v and -R to be set")
			}
			return true, nil
		}
		err := app.Parse([]string{"-vR"})
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if !actionDidRun {
			t.Fatal("Action should have run for combined flags")
		}
	})
}

func TestParsing_ErrorConditions(t *testing.T) {
	testCases := []struct {
		name      string
		args      []string
		wantError error // The interface type is fine here.
	}{
		{"Unknown Flag", []string{"clone", "repo", "--unknown"}, &ErrUnknownFlag{}},
		{"Missing Value for Flag", []string{"clone", "repo", "--branch"}, &ErrMissingValue{}},
		// This test is now correct: it provides the `clone` context for `-b`.
		{"Combined Flag with Value Needed", []string{"clone", "repo", "-vb"}, &ErrMissingValue{}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			app := setupTestApp()
			err := app.Parse(tc.args)

			if err == nil {
				t.Fatalf("Expected an error but got nil")
			}
			// FIX: This is the correct, idiomatic way to use errors.As.
			// We declare a nil pointer of the concrete type we are checking for.
			switch tc.wantError.(type) {
			case *ErrUnknownFlag:
				var target *ErrUnknownFlag
				if !errors.As(err, &target) {
					t.Errorf("expected error to be of type *ErrUnknownFlag, but it was not")
				}
			case *ErrMissingValue:
				var target *ErrMissingValue
				if !errors.As(err, &target) {
					t.Errorf("expected error to be of type *ErrMissingValue, but it was not")
				}
			}
		})
	}
}

func TestSpecialCalls_And_DX(t *testing.T) {
	t.Run("Default Version is a Special Call", func(t *testing.T) {
		app := setupTestApp()
		err := app.Parse([]string{"--version"})
		if err != nil {
			t.Fatalf("Parse for version failed: %v", err)
		}
		if !app.SpecialCall() {
			t.Error("Expected default version print to be a special call")
		}
	})

	t.Run("Overridden Version is Not a Special Call", func(t *testing.T) {
		app := setupTestApp()
		app.Action(func(args *Args) error {
			if args.Bool("version") {
				// User handles it.
			}
			return nil
		})
		err := app.Parse([]string{"--version"})
		if err != nil {
			t.Fatalf("Parse for overridden version failed: %v", err)
		}
		if app.SpecialCall() {
			t.Error("Expected an overridden version print to NOT be a special call")
		}
	})

	t.Run("Default Help for Parent Command is a Special Call", func(t *testing.T) {
		app := setupTestApp()
		_ = captureOutput(func() {
			err := app.Parse([]string{"remote"})
			if err != nil {
				t.Fatalf("Parse for help failed: %v", err)
			}
		})
		if !app.SpecialCall() {
			t.Error("Expected default help print to be a special call")
		}
	})
}

func TestCompletion_And_Generation(t *testing.T) {
	t.Run("Shell Completion is a Special Call", func(t *testing.T) {
		app := setupTestApp()
		err := app.Parse([]string{"__complete"})
		if err != nil {
			t.Fatalf("Parse for completion failed: %v", err)
		}
		if !app.SpecialCall() {
			t.Error("Expected shell completion to be a special call")
		}
	})

	t.Run("Completion Logic is Correct", func(t *testing.T) {
		app := setupTestApp()
		output := captureOutput(func() {
			app.provideCompletions([]string{"clone", "-"})
		})
		if !strings.Contains(output, "-b") {
			t.Errorf("Expected completion for '-b', got: %s", output)
		}
		if strings.Contains(output, "--branch") {
			t.Errorf("Should not complete '--branch' for single-dash prefix, got: %s", output)
		}
	})

	t.Run("Completion Script Generation", func(t *testing.T) {
		app := setupTestApp()
		script, err := app.GenCompletion("zsh")
		if err != nil {
			t.Fatalf("GenCompletion failed for zsh: %v", err)
		}
		if !strings.Contains(script, "#compdef test-cli") {
			t.Error("Generated zsh script seems incorrect")
		}
		_, err = app.GenCompletion("fish")
		if err == nil {
			t.Error("Expected error for unsupported shell 'fish'")
		}
	})
}

func TestCoverage_AllPaths(t *testing.T) {
	t.Run("Usage Includes Example and ExtraUsage", func(t *testing.T) {
		app := setupTestApp()
		usage := app.commands["remote"].Usage()
		if !strings.Contains(usage, "Use 'remote add' to track a new repository.") {
			t.Error("Usage missing ExtraUsage text")
		}
		cloneUsage := app.commands["clone"].Usage()
		if !strings.Contains(cloneUsage, "EXAMPLE:\n  test-cli clone my-repo --branch dev") {
			t.Error("Usage missing Example text")
		}
	})

	t.Run("Args Type Conversions on Defaults", func(t *testing.T) {
		app := NewApp("types-test")
		app.Option("--port", "port num", "8080")
		app.Action(func(args *Args) error { return nil })
		err := app.Parse([]string{})
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		if app.Args() == nil {
			t.Fatal("Args should not be nil")
		}
		port, err := app.Args().Int("port")
		if err != nil || port != 8080 {
			t.Errorf("Expected default port 8080, got %d, err: %v", port, err)
		}
	})

	t.Run("Args Type Conversion Errors", func(t *testing.T) {
		app := NewApp("types-test")
		app.Option("--port", "port num", "not-a-number")
		app.Action(func(args *Args) error { return nil })
		err := app.Parse([]string{})
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}
		_, err = app.Args().Int("port")
		if _, ok := err.(*strconv.NumError); !ok {
			t.Errorf("Expected a strconv.NumError, got %T", err)
		}
	})
}

// --- Benchmarks ---

func BenchmarkParseSimple(b *testing.B) {
	app := setupTestApp()
	args := []string{"clone", "repo", "-v"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = app.Parse(args)
	}
}

func BenchmarkParseComplex(b *testing.B) {
	app := setupTestApp()
	args := []string{"-v", "remote", "add", "origin", "url", "--config=a.json"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = app.Parse(args)
	}
}

func BenchmarkUsageGeneration(b *testing.B) {
	app := setupTestApp()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = app.Usage()
	}
}