package ai

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const maxFailureLength = 200

var paidServicePrefixes = []string{
	"ANTHROPIC_", "AWS_", "CLAUDE_CODE_USE_", "GEMINI_", "GOOGLE_", "AGY_ADC_",
	"OPENAI_", "CODEX_API_KEY",
}

type program struct {
	name            string
	args            []string
	input           string
	files           map[string]string
	privateVariable string
}

func (p program) run(ctx context.Context) ([]byte, error) {
	folder, err := os.MkdirTemp("", "kindle-daily-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(folder)
	for name, content := range p.files {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			return nil, err
		}
	}
	var output, problems bytes.Buffer
	command := exec.CommandContext(ctx, p.name, p.args...)
	command.Dir = folder
	command.Env = subscriptionEnvironment(os.Environ(), p.privateVariable)
	command.Stdin = strings.NewReader(p.input)
	command.Stdout = &output
	command.Stderr = &problems
	command.WaitDelay = 5 * time.Second
	err = command.Run()
	if errors.Is(err, exec.ErrNotFound) {
		return nil, fmt.Errorf("the %s command is %w: it is not installed", p.name, ErrUnavailable)
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil && output.Len() == 0 {
		return nil, describeFailure(problems.String() + " " + err.Error())
	}
	return output.Bytes(), nil
}

func subscriptionEnvironment(environment []string, privateVariable string) []string {
	var kept []string
	for _, variable := range environment {
		name, _, _ := strings.Cut(variable, "=")
		if name != privateVariable && !hasPaidServicePrefix(name) {
			kept = append(kept, variable)
		}
	}
	return kept
}

func hasPaidServicePrefix(name string) bool {
	for _, prefix := range paidServicePrefixes {
		if strings.HasPrefix(strings.ToUpper(name), prefix) {
			return true
		}
	}
	return false
}

func describeFailure(message string) error {
	message = strings.Join(strings.Fields(message), " ")
	lower := strings.ToLower(message)
	if runes := []rune(message); len(runes) > maxFailureLength {
		message = string(runes[:maxFailureLength]) + "..."
	}
	for _, sign := range []string{"authentic", "log in", "logged in", "login", "sign in", "unauthorized", "credential", "limit", "quota", "exhausted"} {
		if strings.Contains(lower, sign) {
			return fmt.Errorf("%w: %s", ErrUnavailable, message)
		}
	}
	return errors.New(message)
}
