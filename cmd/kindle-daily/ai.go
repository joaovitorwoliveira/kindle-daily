package main

import (
	"fmt"
	"io"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
)

func listAI(choices []ai.Choice, out io.Writer) error {
	listed := map[string]bool{}
	for _, choice := range choices {
		if listed[choice.Use] {
			continue
		}
		listed[choice.Use] = true
		if _, err := fmt.Fprintln(out, choice.Use); err != nil {
			return err
		}
	}
	return nil
}
