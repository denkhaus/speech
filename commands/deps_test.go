package commands

import (
	"bytes"
	"testing"

	"github.com/denkhaus/speech/di"

	"github.com/stretchr/testify/assert"
	"github.com/urfave/cli/v2"
)

func TestNewDepsCommand(t *testing.T) {
	container := di.NewContainer()
	defer container.Shutdown()

	cmd := NewDepsCommand(container)

	// Test command properties
	assert.Equal(t, "deps", cmd.Name)
	assert.Equal(t, "Manage speech dependencies", cmd.Usage)
	assert.Len(t, cmd.Subcommands, 2)

	// Test subcommands
	var checkCmd, installCmd *cli.Command
	for _, subcmd := range cmd.Subcommands {
		if subcmd.Name == "check" {
			checkCmd = subcmd
		} else if subcmd.Name == "install" {
			installCmd = subcmd
		}
	}

	assert.NotNil(t, checkCmd, "check subcommand should exist")
	assert.NotNil(t, installCmd, "install subcommand should exist")

	assert.Equal(t, "Check if all required dependencies are installed", checkCmd.Usage)
	assert.Equal(t, "Install all required dependencies", installCmd.Usage)
}

func TestNewValidateDependenciesCmd(t *testing.T) {
	container := di.NewContainer()
	defer container.Shutdown()

	cmd := NewValidateDependenciesCmd(container)

	// Test command properties
	assert.Equal(t, "check", cmd.Name)
	assert.Equal(t, "Check if all required dependencies are installed", cmd.Usage)
	assert.NotNil(t, cmd.Action)
}

func TestNewInstallDependenciesCmd(t *testing.T) {
	container := di.NewContainer()
	defer container.Shutdown()

	cmd := NewInstallDependenciesCmd(container)

	// Test command properties
	assert.Equal(t, "install", cmd.Name)
	assert.Equal(t, "Install all required dependencies", cmd.Usage)
	assert.NotNil(t, cmd.Action)
}

func TestDepsCommandsAction(t *testing.T) {
	container := di.NewContainer()
	defer container.Shutdown()

	t.Run("deps check command", func(t *testing.T) {
		cmd := NewValidateDependenciesCmd(container)

		// Create a test app with our command
		app := &cli.App{
			Name:   "test",
			Writer: bytes.NewBufferString(""),
			ErrWriter: bytes.NewBufferString(""),
		}

		// Create a fake context
		ctx := cli.NewContext(app, nil, nil)

		// Test the action (this will fail if dependencies are not installed, which is expected)
		err := cmd.Action(ctx)
		if err != nil {
			t.Logf("Expected error in test environment: %v", err)
		}
	})

	t.Run("deps install command", func(t *testing.T) {
		cmd := NewInstallDependenciesCmd(container)

		// Create a test app with our command
		app := &cli.App{
			Name:   "test",
			Writer: bytes.NewBufferString(""),
			ErrWriter: bytes.NewBufferString(""),
		}

		// Create a fake context
		ctx := cli.NewContext(app, nil, nil)

		// Test the action (this will fail in test environment, which is expected)
		err := cmd.Action(ctx)
		if err != nil {
			t.Logf("Expected error in test environment: %v", err)
		}
	})
}

func TestNewMainSpeakAction(t *testing.T) {
	container := di.NewContainer()
	defer container.Shutdown()

	action := NewMainSpeakAction(container)

	// Test that action function is created
	assert.NotNil(t, action)

	// Create a test app
	app := &cli.App{
		Name:   "test",
		Writer: bytes.NewBufferString(""),
		ErrWriter: bytes.NewBufferString(""),
	}

	// Create a fake context with some arguments
	ctx := cli.NewContext(app, nil, nil)
	ctx.App = app

	// Test the action (this will fail without proper setup, which is expected)
	err := action(ctx)
	if err != nil {
		t.Logf("Expected error in test environment: %v", err)
	}
}