package answer

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"go-docs-rag/internal/retrieve"
)

const Refusal = "I couldn't find this in the Go docs."

const instructions = `You answer questions about Go using only the documentation excerpts below.

Rules:
- Cite sources inline as [1], [2] matching the excerpt numbers.
- If the excerpts don't contain the answer, reply with exactly "` + Refusal + `" and nothing else. Don't describe or cite what the excerpts cover instead.
- If they answer only part of the question, answer that part and say what is missing.
- Don't use outside knowledge.`

func Prompt(question string, excerpts []retrieve.Result) string {
	var b strings.Builder
	b.WriteString(instructions)
	b.WriteString("\n\nExcerpts:\n")
	for i, e := range excerpts {
		// Content already starts with "Page title > heading path".
		fmt.Fprintf(&b, "[%d] %s\n%s\n\n", i+1, e.URL, e.Content)
	}
	b.WriteString("Question: " + question)
	return b.String()
}

// Ask sends the prompt to Claude. The client reads ANTHROPIC_BASE_URL and
// ANTHROPIC_API_KEY from the environment, so requests go through the proxy.
func Ask(ctx context.Context, model, question string, excerpts []retrieve.Result) (string, error) {
	client := anthropic.NewClient()
	msg, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: 4096,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(Prompt(question, excerpts))),
		},
	})
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, block := range msg.Content {
		if block.Type == "text" {
			b.WriteString(block.Text)
		}
	}
	return Grounded(b.String(), len(excerpts)), nil
}

// Grounded replaces an answer that cites no excerpt with the refusal: without a source the
// reader can check, it may come from the model's memory rather than from the docs.
func Grounded(answer string, excerpts int) string {
	if len(Cited(answer, excerpts)) == 0 {
		return Refusal
	}
	return answer
}

// Refused reports a refusal. An answer that covers part of the question, cites it and uses the
// refusal sentence for the rest is not one.
func Refused(answer string, excerpts int) bool {
	return len(Cited(answer, excerpts)) == 0
}

var marker = regexp.MustCompile(`\[(\d+)\]`)

// Cited returns the excerpt numbers the answer cites, in first-cited order.
// Markers that point at no excerpt are dropped, so every cited number is real.
func Cited(answer string, excerpts int) []int {
	var out []int
	seen := map[int]bool{}
	for _, m := range marker.FindAllStringSubmatch(answer, -1) {
		n, _ := strconv.Atoi(m[1])
		if n < 1 || n > excerpts || seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out
}

// Sources lists "[n] URL" for every cited excerpt.
func Sources(answer string, excerpts []retrieve.Result) []string {
	var out []string
	for _, n := range Cited(answer, len(excerpts)) {
		out = append(out, fmt.Sprintf("[%d] %s", n, excerpts[n-1].URL))
	}
	return out
}
