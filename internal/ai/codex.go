package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

const (
	codexInstructionsFile = "instructions.md"
	codexSchemaFile       = "schema.json"
)

var codexSettings = []string{
	`approval_policy="never"`,
	`model_instructions_file="` + codexInstructionsFile + `"`,
	"skills.bundled.enabled=false",
	"skills.include_instructions=false",
	"include_permissions_instructions=false",
	"include_environment_context=false",
}

var codexDisabledFeatures = []string{
	"shell_tool", "unified_exec", "code_mode_host", "apps", "plugins", "hooks",
	"view_image", "image_generation", "goals", "sleep_tool", "tool_suggest", "workspace_dependencies",
}

type Codex struct{ Model string }

type codexEvent struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Item    struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"item"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
	Usage struct {
		Input  int `json:"input_tokens"`
		Output int `json:"output_tokens"`
	} `json:"usage"`
}

func (c Codex) Ask(ctx context.Context, request Request) (Reply, error) {
	output, err := program{
		name:  "codex",
		args:  c.arguments(),
		input: request.Input,
		files: map[string]string{
			codexInstructionsFile: request.Instructions,
			codexSchemaFile:       request.Schema,
		},
		privateVariable: claudeLogin,
	}.run(ctx)
	if err != nil {
		return Reply{}, fmt.Errorf("%s: %w", c.Model, err)
	}
	answer, tokens, err := readCodex(output)
	if err != nil {
		return Reply{}, fmt.Errorf("%s: %w", c.Model, err)
	}
	return Reply{Answer: answer, Model: c.Model, Tokens: tokens}, nil
}

func (c Codex) arguments() []string {
	args := []string{
		"exec", "--json", "--ephemeral", "--skip-git-repo-check", "--ignore-user-config", "--ignore-rules",
		"--sandbox", "read-only", "--web-search", "disabled", "--no-subagents",
		"--model", c.Model, "--effort", "medium", "--verbosity", "medium", "--output-schema", codexSchemaFile,
	}
	for _, setting := range codexSettings {
		args = append(args, "--config", setting)
	}
	for _, feature := range codexDisabledFeatures {
		args = append(args, "--disable", feature)
	}
	return append(args, "-")
}

func readCodex(output []byte) ([]byte, int, error) {
	var answer, problem string
	for line := range bytes.Lines(output) {
		var event codexEvent
		if json.Unmarshal(line, &event) != nil {
			continue
		}
		switch event.Type {
		case "item.started", "item.completed":
			switch event.Item.Type {
			case "agent_message":
				answer = event.Item.Text
			case "reasoning", "error":
			default:
				return nil, 0, fmt.Errorf("answer refused: the model used the tool %q", event.Item.Type)
			}
		case "error":
			problem = event.Message
		case "turn.failed":
			return nil, 0, describeFailure(event.Error.Message)
		case "turn.completed":
			if answer == "" {
				return nil, 0, errors.New("no structured answer")
			}
			return []byte(answer), event.Usage.Input + event.Usage.Output, nil
		}
	}
	return nil, 0, describeFailure("no result " + problem)
}
