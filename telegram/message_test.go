package telegram_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sanlilab/laravel-go-channels/telegram"
)

func problems(t *testing.T, message telegram.Message) []string {
	t.Helper()
	err := message.Validate()
	if err == nil {
		return nil
	}
	var invalid *telegram.InvalidMessageError
	if !errors.As(err, &invalid) || !invalid.Permanent() {
		t.Fatalf("err = %v, want a permanent InvalidMessageError", err)
	}

	return invalid.Problems
}

func TestValidateAcceptsTextAtTheLimitAndRejectsOneCharacterMore(t *testing.T) {
	if p := problems(t, telegram.Message{Text: strings.Repeat("é", 4096)}); p != nil {
		t.Errorf("4,096 characters: %v, want none", p)
	}
	p := problems(t, telegram.Message{Text: strings.Repeat("é", 4097)})
	if len(p) != 1 || p[0] != "the text has 4097 characters; Telegram allows 4096" {
		t.Errorf("4,097 characters: %v", p)
	}
}

func TestValidateRejectsEmptyText(t *testing.T) {
	if p := problems(t, telegram.Message{Text: " \n"}); len(p) != 1 || p[0] != "the text is empty" {
		t.Errorf("problems = %v", p)
	}
}

func TestValidateRejectsAnUnknownParseMode(t *testing.T) {
	if p := problems(t, telegram.Message{Text: "Hi", ParseMode: "Markdown"}); len(p) != 1 {
		t.Errorf("problems = %v, want one", p)
	}
}

func TestValidateChecksEveryButton(t *testing.T) {
	message := telegram.Message{
		Text: "Hi",
		Keyboard: [][]telegram.Button{
			{},
			{{Text: "Ok", CallbackData: strings.Repeat("a", 64)}, {Text: " ", URL: "https://example.com"}},
			{{Text: "Data", CallbackData: strings.Repeat("a", 65)}},
			{{Text: "Link", URL: "not a url"}},
			{{Text: "Both", URL: "https://example.com", CallbackData: "x"}},
			{{Text: "Neither"}},
		},
	}

	want := []string{
		"button 2 in row 1: the label is empty",
		"button 1 in row 2: the callback data has 65 bytes; Telegram allows 1 to 64",
		`button 1 in row 3: "not a url" isn't a valid URL`,
		"button 1 in row 4: the button has a URL and callback data; give it one",
		"button 1 in row 5: the button has no URL or callback data",
	}
	got := problems(t, message)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("problems =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestValidateListsEveryProblemInTheError(t *testing.T) {
	err := telegram.Message{Keyboard: [][]telegram.Button{{{Text: "x"}}}}.Validate()
	want := "telegram: the message can't be sent: the text is empty; button 1 in row 1: the button has no URL or callback data"
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}

func TestEscapeMarkdownV2EscapesEveryMarkupCharacter(t *testing.T) {
	got := telegram.EscapeMarkdownV2(`forge-1.example.com (a_b*c) \`)
	want := `forge\-1\.example\.com \(a\_b\*c\) \\`
	if got != want {
		t.Errorf("EscapeMarkdownV2 = %q, want %q", got, want)
	}
}
