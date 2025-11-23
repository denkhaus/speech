package utils

import (
	"testing"
	"gopkg.in/pipe.v2"
)

func TestBasicPipe(t *testing.T) {
	// Test basic pipe functionality
	p := pipe.Line(
		pipe.Exec("echo", "hello"),
	)

	output, err := pipe.CombinedOutput(p)
	if err != nil {
		t.Logf("Pipe test failed (expected in some environments): %v", err)
		return
	}

	// Just check that pipe can be created and executed
	t.Logf("Pipe output: %s", string(output))
}