package command

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCombinedOutput(t *testing.T) {
	// Test with a simple command that should work on most systems
	out, err := CombinedOutput("echo", false, "hello")
	assert.NoError(t, err)
	assert.Contains(t, strings.TrimSpace(out), "hello")
}

func TestCombinedOutput_WithOutput(t *testing.T) {
	// Test with output enabled (will print to log)
	out, err := CombinedOutput("echo", true, "test")
	assert.NoError(t, err)
	assert.Contains(t, strings.TrimSpace(out), "test")
}

func TestCombinedOutput_LogsFullCommand(t *testing.T) {
	tests := []struct {
		name    string
		options []string
		want    string
	}{
		{name: "multiple options", options: []string{"first", "second"}, want: "echo first second\n"},
		{name: "no options", options: nil, want: "echo\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			originalWriter, originalFlags := log.Writer(), log.Flags()
			log.SetOutput(&buf)
			log.SetFlags(0)
			t.Cleanup(func() {
				log.SetOutput(originalWriter)
				log.SetFlags(originalFlags)
			})

			_, err := CombinedOutput("echo", true, tt.options...)
			assert.NoError(t, err)
			assert.True(t, strings.HasPrefix(buf.String(), tt.want), "log output: %q", buf.String())
		})
	}
}

func TestCombinedOutput_InvalidCommand(t *testing.T) {
	// Test with invalid command
	_, err := CombinedOutput("nonexistentcommand", false)
	assert.Error(t, err)
}

func TestCombinedOutputStr(t *testing.T) {
	// Test with a simple shell command
	out, err := CombinedOutputStr("echo hello", false)
	assert.NoError(t, err)
	assert.Contains(t, strings.TrimSpace(out), "hello")
}

func TestCombinedOutputStr_WithOutput(t *testing.T) {
	// Test with output enabled
	out, err := CombinedOutputStr("echo test", true)
	assert.NoError(t, err)
	assert.Contains(t, strings.TrimSpace(out), "test")
}

func TestCombinedOutputStr_InvalidCommand(t *testing.T) {
	// Test with invalid shell command
	_, err := CombinedOutputStr("nonexistentcommand", false)
	assert.Error(t, err)
}
