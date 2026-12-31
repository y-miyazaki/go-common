// Package command provides helper functions to execute shell commands.
package command

import (
	"context"
	"log"
	"os/exec"
	"strings"
)

// CombinedOutput execute exec.CommandContext and output command.
// When output is true, the command and all of its options are logged as is: do not pass secrets as options.
func CombinedOutput(command string, output bool, options ...string) (string, error) { // nolint:revive // output is a valid flag parameter
	ctx := context.Background()
	out, err := exec.CommandContext(ctx, command, options...).CombinedOutput() //nolint:gosec // G204: intentional - this function is designed to execute arbitrary commands // nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	if output {
		// print outputs in a controlled way using standard log
		log.Println(strings.Join(append([]string{command}, options...), " "))
		log.Println(string(out))
	}
	return string(out), err
}

// CombinedOutputStr execute exec.CommandContext and output command.
// command is run by "sh -c": do not build it from untrusted input.
// When output is true, the command and its output are logged as is: do not pass secrets.
func CombinedOutputStr(command string, output bool) (string, error) { // nolint:revive // output is a valid flag parameter
	ctx := context.Background()
	out, err := exec.CommandContext(ctx, "sh", "-c", command).CombinedOutput() //nolint:gosec // G204: intentional - this function is designed to execute arbitrary shell commands // nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	if output {
		log.Println(command)
		log.Println(string(out))
	}
	return string(out), err
}
