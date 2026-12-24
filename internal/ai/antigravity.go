package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

const antigravitySettings = `{
	"useG1Credits": false,
	"permissions": {"deny": [
		"command(*)", "read_file(*)", "write_file(*)", "read_url(*)", "execute_url(*)", "mcp(*)"
	]}
}`

type Antigravity struct{ Model string }

type antigravityEvent struct {
	Event      string `json:"event"`
	StepUpdate struct {
		StepType string `json:"step_type"`
		ToolName string `json:"tool_name"`
	} `json:"step_update"`
	Result struct {
		Status           string          `json:"status"`
		Error            string          `json:"error"`
		StructuredOutput json.RawMessage `json:"structured_output"`
		Usage            struct {
			TotalTokens int `json:"total_tokens"`
		} `json:"usage"`
	} `json:"result"`
}

func (a Antigravity) Ask(ctx context.Context, request Request) (Reply, error) {
	message := map[string]any{
		"event":   "user",
		"message": map[string]string{"content": request.Instructions + "\n\n" + request.Input},
	}
	input, err := json.Marshal(message)
	if err != nil {
		return Reply{}, err
	}
	output, err := program{name: "agy", args: []string{
		"-p=", "--input-format", "stream-json", "--output-format", "stream-json",
		"--model", a.Model, "--json-schema", request.Schema, "--settings", antigravitySettings,
		"--no-server", "--disable-slash-commands",
	}, input: string(input) + "\n", privateVariable: claudeLogin}.run(ctx)
	if err != nil {
		return Reply{}, fmt.Errorf("%s: %w", a.Model, err)
	}
	answer, tokens, err := readAntigravity(output)
	if err != nil {
		return Reply{}, fmt.Errorf("%s: %w", a.Model, err)
	}
	return Reply{Answer: answer, Model: a.Model, Tokens: tokens}, nil
}

func readAntigravity(output []byte) ([]byte, int, error) {
	for line := range bytes.Lines(output) {
		var event antigravityEvent
		if json.Unmarshal(line, &event) != nil {
			continue
		}
		if event.StepUpdate.StepType == "tool" {
			return nil, 0, fmt.Errorf("answer refused: the model used the tool %q", event.StepUpdate.ToolName)
		}
		if event.Event != "result" {
			continue
		}
		result := event.Result
		if result.Status != "SUCCESS" {
			return nil, 0, describeFailure(result.Status + " " + result.Error)
		}
		if !hasContent(result.StructuredOutput) {
			return nil, 0, errors.New("no structured answer")
		}
		return result.StructuredOutput, result.Usage.TotalTokens, nil
	}
	return nil, 0, errors.New("no result")
}

func hasContent(value json.RawMessage) bool {
	return len(value) > 0 && string(value) != "null"
}
