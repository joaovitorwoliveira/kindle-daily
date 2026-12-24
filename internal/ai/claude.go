package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

const claudeLogin = "CLAUDE_CODE_OAUTH_TOKEN"

type Claude struct{ Model string }

type claudeResult struct {
	IsError          bool            `json:"is_error"`
	APIError         string          `json:"api_error"`
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
	Usage            struct {
		Input         int `json:"input_tokens"`
		CacheCreation int `json:"cache_creation_input_tokens"`
		CacheRead     int `json:"cache_read_input_tokens"`
		Output        int `json:"output_tokens"`
	} `json:"usage"`
}

func (c Claude) Ask(ctx context.Context, request Request) (Reply, error) {
	output, err := program{name: "claude", args: []string{
		"-p", "--model", c.Model, "--effort", "medium", "--tools", "", "--strict-mcp-config",
		"--setting-sources", "", "--disable-slash-commands", "--no-session-persistence",
		"--system-prompt", request.Instructions, "--output-format", "json", "--json-schema", request.Schema,
	}, input: request.Input}.run(ctx)
	if err != nil {
		return Reply{}, fmt.Errorf("%s: %w", c.Model, err)
	}
	answer, tokens, err := readClaude(output)
	if err != nil {
		return Reply{}, fmt.Errorf("%s: %w", c.Model, err)
	}
	return Reply{Answer: answer, Model: c.Model, Tokens: tokens}, nil
}

func readClaude(output []byte) ([]byte, int, error) {
	var result claudeResult
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, 0, fmt.Errorf("read result: %w", err)
	}
	if result.IsError {
		return nil, 0, describeFailure(result.APIError + " " + result.Result)
	}
	if !hasContent(result.StructuredOutput) {
		return nil, 0, errors.New("no structured answer")
	}
	usage := result.Usage
	return result.StructuredOutput, usage.Input + usage.CacheCreation + usage.CacheRead + usage.Output, nil
}
