package ai

import (
	"reflect"
	"strings"
	"testing"
)

func TestConnectKeepsTheOrderAndFillsTheDefaultModels(t *testing.T) {
	models := Connect([]Choice{{Use: "claude"}, {Use: "antigravity", Model: "gemini-custom"}, {Use: "codex"}})
	var got []Model
	for _, option := range models.options {
		got = append(got, option.model)
	}
	want := []Model{Claude{Model: "claude-sonnet-5-6"}, Antigravity{Model: "gemini-custom"}, Codex{Model: "gpt-6.2-sol"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestChoicesAreChecked(t *testing.T) {
	tests := map[string]struct {
		choice Choice
		want   string
	}{
		"default model":        {Choice{Use: "claude"}, ""},
		"other model":          {Choice{Use: "antigravity", Model: "gemini-custom"}, ""},
		"no name":              {Choice{}, "antigravity, claude, codex"},
		"unknown name":         {Choice{Use: "clod"}, "antigravity, claude, codex"},
		"model with a space":   {Choice{Use: "claude", Model: "sonnet 5"}, "not a model name"},
		"model like an option": {Choice{Use: "claude", Model: "--debug"}, "not a model name"},
	}
	for name, test := range tests {
		err := test.choice.Check()
		if test.want == "" && err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
			t.Errorf("%s: got %v, want %q", name, err, test.want)
		}
	}
}
