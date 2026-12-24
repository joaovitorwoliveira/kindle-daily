package ai

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

const codexAnswer = `echo '{"type":"item.completed","item":{"type":"error","message":"a warning"}}'
echo '{"type":"error","message":"Reconnecting"}'
echo '{"type":"item.completed","item":{"type":"agent_message","text":"{\"ok\":true}"}}'
echo '{"type":"turn.completed","usage":{"input_tokens":10,"cached_input_tokens":4,"output_tokens":5}}'
`

func TestCodexUsesTheSubscriptionWithoutTools(t *testing.T) {
	setPaidKeys(t)
	folder := installFake(t, "codex", saveCall+`cp instructions.md schema.json "$folder"
`+codexAnswer)
	reply, err := Codex{Model: "sol"}.Ask(t.Context(), Request{Instructions: "Rules", Input: "Story", Schema: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if string(reply.Answer) != `{"ok":true}` || reply.Model != "sol" || reply.Tokens != 15 {
		t.Errorf("got %+v", reply)
	}
	environment := readFile(t, filepath.Join(folder, "env"))
	if strings.Contains(environment, "paid-key") || strings.Contains(environment, "claude-login") {
		t.Error("a key reached Codex")
	}
	for name, want := range map[string]string{"input": "Story", "instructions.md": "Rules", "schema.json": "{}"} {
		if got := readFile(t, filepath.Join(folder, name)); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	args := readFile(t, filepath.Join(folder, "args"))
	for _, want := range []string{"--sandbox\nread-only\n", "--web-search\ndisabled\n", "--disable\nshell_tool\n", "--ephemeral\n"} {
		if !strings.Contains(args, want) {
			t.Errorf("missing %q in %s", want, args)
		}
	}
}

func TestCodexRefusesAnAnswerThatUsedATool(t *testing.T) {
	installFake(t, "codex", `echo '{"type":"item.started","item":{"type":"command_execution"}}'
`+codexAnswer)
	_, err := Codex{Model: "sol"}.Ask(t.Context(), Request{})
	if err == nil || !strings.Contains(err.Error(), "command_execution") {
		t.Errorf("got %v", err)
	}
}

func TestCodexFailuresAreExplained(t *testing.T) {
	tests := map[string]struct {
		output      string
		want        string
		unavailable bool
	}{
		"usage limit": {`{"type":"turn.failed","error":{"message":"You've hit your usage limit."}}`, "usage limit", true},
		"other error": {`{"type":"turn.failed","error":{"message":"The model is not supported"}}`, "not supported", false},
		"interrupted": {`{"type":"error","message":"stream disconnected"}`, "stream disconnected", false},
		"no answer":   {`{"type":"turn.completed"}`, "no structured answer", false},
	}
	for name, test := range tests {
		_, _, err := readCodex([]byte(test.output))
		if err == nil || !strings.Contains(err.Error(), test.want) || errors.Is(err, ErrUnavailable) != test.unavailable {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
