package ai

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installFake(t *testing.T, name, script string) string {
	t.Helper()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, name), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+":/usr/bin:/bin")
	return folder
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

const saveCall = `folder=$(dirname "$0")
env > "$folder/env"
cat > "$folder/input"
printf '%s\n' "$@" > "$folder/args"
`

func setPaidKeys(t *testing.T) {
	t.Helper()
	for _, name := range []string{"ANTHROPIC_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY", "OPENAI_API_KEY", "CODEX_API_KEY", "CLAUDE_CODE_USE_BEDROCK", "AWS_SECRET_ACCESS_KEY"} {
		t.Setenv(name, "paid-key")
	}
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", "claude-login")
}

func TestAntigravityReadsTheStructuredAnswer(t *testing.T) {
	setPaidKeys(t)
	folder := installFake(t, "agy", saveCall+`echo '{"event":"init"}'
echo '{"event":"result","result":{"status":"SUCCESS","structured_output":{"ok":true},"usage":{"total_tokens":42}}}'
`)
	reply, err := Antigravity{Model: "neon"}.Ask(t.Context(), Request{Instructions: "Rules", Input: "Story", Schema: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if string(reply.Answer) != `{"ok":true}` || reply.Model != "neon" || reply.Tokens != 42 {
		t.Errorf("got %+v", reply)
	}
	environment := readFile(t, filepath.Join(folder, "env"))
	if strings.Contains(environment, "paid-key") || strings.Contains(environment, "claude-login") {
		t.Error("a key reached Antigravity")
	}
	if input := readFile(t, filepath.Join(folder, "input")); !strings.Contains(input, `Rules\n\nStory`) {
		t.Errorf("input: %s", input)
	}
	if args := readFile(t, filepath.Join(folder, "args")); !strings.Contains(args, `"useG1Credits": false`) {
		t.Errorf("arguments: %s", args)
	}
}

func TestAntigravityRefusesAnAnswerThatUsedATool(t *testing.T) {
	installFake(t, "agy", `echo '{"event":"step_update","step_update":{"step_type":"tool","tool_name":"search_web"}}'
echo '{"event":"result","result":{"status":"SUCCESS","structured_output":{"ok":true}}}'
`)
	_, err := Antigravity{Model: "neon"}.Ask(t.Context(), Request{})
	if err == nil || !strings.Contains(err.Error(), "search_web") {
		t.Errorf("got %v", err)
	}
}

func TestClaudeUsesTheSubscriptionWithoutTools(t *testing.T) {
	setPaidKeys(t)
	folder := installFake(t, "claude", saveCall+`echo '{"is_error":false,"structured_output":{"ok":true},"usage":{"input_tokens":10,"cache_read_input_tokens":5,"output_tokens":2}}'
`)
	reply, err := Claude{Model: "sonnet"}.Ask(t.Context(), Request{Instructions: "Rules", Input: "Story", Schema: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if string(reply.Answer) != `{"ok":true}` || reply.Tokens != 17 {
		t.Errorf("got %+v", reply)
	}
	environment := readFile(t, filepath.Join(folder, "env"))
	if strings.Contains(environment, "paid-key") || !strings.Contains(environment, "CLAUDE_CODE_OAUTH_TOKEN=claude-login") {
		t.Error("Claude must receive only the subscription login")
	}
	if args := readFile(t, filepath.Join(folder, "args")); !strings.Contains(args, "--tools\n\n") {
		t.Errorf("arguments: %s", args)
	}
}

func TestProgramsReportLoginLimitsAndMissingInstall(t *testing.T) {
	models := map[string]Model{"agy": Antigravity{Model: "neon"}, "claude": Claude{Model: "sonnet"}, "codex": Codex{Model: "sol"}}
	for name, model := range models {
		installFake(t, name, `echo "Not logged in" >&2; exit 1`)
		if _, err := model.Ask(t.Context(), Request{}); !errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), "Not logged in") {
			t.Errorf("%s without login: %v", name, err)
		}
		installFake(t, name, `echo "something broke" >&2; exit 1`)
		if _, err := model.Ask(t.Context(), Request{}); err == nil || errors.Is(err, ErrUnavailable) {
			t.Errorf("%s broken: %v", name, err)
		}
		t.Setenv("PATH", t.TempDir())
		if _, err := model.Ask(t.Context(), Request{}); !errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), "not installed") {
			t.Errorf("%s missing: %v", name, err)
		}
	}
}

func TestLongFailuresAreShortened(t *testing.T) {
	err := describeFailure(strings.Repeat("é", 1000) + " quota")
	if !errors.Is(err, ErrUnavailable) || len([]rune(err.Error())) > 250 {
		t.Errorf("got %d characters: %v", len([]rune(err.Error())), err)
	}
}

func TestResultsThatReportAnErrorAreRefused(t *testing.T) {
	_, _, err := readAntigravity([]byte(`{"event":"result","result":{"status":"ERROR","error":"Weekly quota exhausted"}}`))
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("Antigravity: %v", err)
	}
	_, _, err = readClaude([]byte(`{"is_error":true,"result":"You've hit your session limit"}`))
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("Claude: %v", err)
	}
	if _, _, err := readClaude([]byte(`{"is_error":false,"result":"text"}`)); err == nil {
		t.Error("an answer without the requested format was accepted")
	}
}
