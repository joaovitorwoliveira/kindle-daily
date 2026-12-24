package main

import (
	"strings"
	"testing"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/config"
)

func TestAIListsEachChoiceOnce(t *testing.T) {
	newspaper := config.Newspaper{AI: []ai.Choice{{Use: "claude"}, {Use: "antigravity"}, {Use: "claude", Model: "other"}}}
	var out strings.Builder
	if err := run(t.Context(), []string{"ai"}, settings{newspaper: newspaper}, nil, &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "claude\nantigravity\n" {
		t.Errorf("got %q", out.String())
	}
}
