package utils

import (
	"os"

	"gopkg.in/pipe.v2"
)

// RunPipeVerbose runs a pipe.Pipe with verbose output.
//
// The function takes a pipe.Pipe as a parameter and returns an error. It creates a new pipe.State
// with os.Stdout and os.Stderr as the output and error streams. It then calls the pipe function
// with the state and checks if there is an error. If there is no error, it calls the RunTasks
// method of the state. Finally, it returns the error.
func RunPipeVerbose(p pipe.Pipe) error {
	s := pipe.NewState(os.Stdout, os.Stderr)
	err := p(s)
	if err == nil {
		err = s.RunTasks()
	}

	return err
}
