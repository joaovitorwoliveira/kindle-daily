package feed

import (
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

const excerptWords = 60

func Excerpt(text string, kind TextKind) []string {
	plain := strings.Join(strings.Fields(plainText(text)), " ")
	switch kind {
	case TextEmpty:
		return nil
	case TextHeadline:
		return []string{plain}
	}
	paragraphs := findParagraphs(text)
	if len(paragraphs) == 0 {
		paragraphs = []string{plain}
	}
	return firstWords(paragraphs, excerptWords)
}

func findParagraphs(text string) []string {
	body := &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body}
	nodes, err := html.ParseFragment(strings.NewReader(text), body)
	if err != nil {
		return nil
	}
	var paragraphs []string
	for _, node := range nodes {
		body.AppendChild(node)
	}
	for node := range body.Descendants() {
		if node.DataAtom != atom.P {
			continue
		}
		if paragraph := nodeText(node); paragraph != "" {
			paragraphs = append(paragraphs, paragraph)
		}
	}
	return paragraphs
}

func nodeText(node *html.Node) string {
	var text strings.Builder
	for child := range node.Descendants() {
		switch {
		case child.Type == html.TextNode:
			text.WriteString(child.Data)
		case child.DataAtom == atom.Br:
			text.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(text.String()), " ")
}

func firstWords(paragraphs []string, limit int) []string {
	var first []string
	for _, paragraph := range paragraphs {
		words := strings.Fields(paragraph)
		if len(words) > limit {
			if limit > 0 {
				first = append(first, strings.Join(words[:limit], " ")+"…")
			}
			break
		}
		first = append(first, paragraph)
		limit -= len(words)
	}
	return first
}
