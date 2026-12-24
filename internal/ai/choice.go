package ai

import (
	"fmt"
	"strings"
)

type Choice struct {
	Use   string `toml:"use"`
	Model string `toml:"model"`
}

type provider struct {
	name         string
	defaultModel string
	connect      func(model string) Model
}

var providers = []provider{
	{"antigravity", "gemini-4-neon-medium", func(model string) Model { return Antigravity{Model: model} }},
	{"claude", "claude-sonnet-5-6", func(model string) Model { return Claude{Model: model} }},
	{"codex", "gpt-6.2-sol", func(model string) Model { return Codex{Model: model} }},
}

func (c Choice) Check() error {
	if _, known := findProvider(c.Use); !known {
		var names []string
		for _, provider := range providers {
			names = append(names, provider.name)
		}
		return fmt.Errorf("use must be one of: %s", strings.Join(names, ", "))
	}
	if strings.HasPrefix(c.Model, "-") || strings.ContainsFunc(c.Model, isNotModelCharacter) {
		return fmt.Errorf("%q is not a model name", c.Model)
	}
	return nil
}

func (c Choice) WithDefaultModel() Choice {
	if provider, known := findProvider(c.Use); known && c.Model == "" {
		c.Model = provider.defaultModel
	}
	return c
}

func Connect(choices []Choice) *Fallback {
	var models []Model
	for _, choice := range choices {
		if provider, known := findProvider(choice.Use); known {
			models = append(models, provider.connect(choice.WithDefaultModel().Model))
		}
	}
	return NewFallback(models...)
}

func findProvider(name string) (provider, bool) {
	for _, provider := range providers {
		if provider.name == name {
			return provider, true
		}
	}
	return provider{}, false
}

func isNotModelCharacter(r rune) bool {
	return r <= ' ' || r > '~'
}
