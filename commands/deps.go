package commands

import (
	"fmt"
	"os"

	"github.com/denkhaus/speech/dependencies"
	"github.com/denkhaus/speech/di"

	"github.com/samber/do/v2"
	"github.com/urfave/cli/v2"
)

// NewValidateDependenciesCmd creates a command to validate dependencies
func NewValidateDependenciesCmd(container di.Container) *cli.Command {
	return &cli.Command{
		Name:  "check",
		Usage: "Check if all required dependencies are installed",
		Action: func(cCtx *cli.Context) error {
			injector := container.Bootstrap(cCtx)

			depService := do.MustInvoke[dependencies.Service](injector)
			err := depService.ValidateDependencies()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Dependencies check failed: %v\n", err)
				return err
			}
			fmt.Println("All dependencies are installed and working correctly!")
			return nil
		},
	}
}

// NewInstallDependenciesCmd creates a command to install dependencies
func NewInstallDependenciesCmd(container di.Container) *cli.Command {
	return &cli.Command{
		Name:  "install",
		Usage: "Install all required dependencies",
		Action: func(cCtx *cli.Context) error {
			injector := container.Bootstrap(cCtx)

			depService := do.MustInvoke[dependencies.Service](injector)
			err := depService.EnsureDependencies()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Dependencies installation failed: %v\n", err)
				return err
			}
			fmt.Println("All dependencies installed successfully!")
			return nil
		},
	}
}

// NewDepsCommand creates the main dependencies command with subcommands
func NewDepsCommand(container di.Container) *cli.Command {
	return &cli.Command{
		Name:  "deps",
		Usage: "Manage speech dependencies",
		Subcommands: []*cli.Command{
			NewValidateDependenciesCmd(container),
			NewInstallDependenciesCmd(container),
		},
	}
}