package discord_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sanlilab/laravel-go-channels/discord"
)

func problems(t *testing.T, message discord.Message) []string {
	t.Helper()
	err := message.Validate()
	if err == nil {
		return nil
	}
	var invalid *discord.InvalidMessageError
	if !errors.As(err, &invalid) || !invalid.Permanent() {
		t.Fatalf("err = %v, want a permanent InvalidMessageError", err)
	}

	return invalid.Problems
}

func TestValidateAcceptsContentAtTheLimitAndRejectsOneCharacterMore(t *testing.T) {
	if p := problems(t, discord.Message{Content: strings.Repeat("é", 2000)}); p != nil {
		t.Errorf("2,000 characters: %v", p)
	}
	want := "the message: content has 2001 characters; Discord allows 2000"
	if p := problems(t, discord.Message{Content: strings.Repeat("é", 2001)}); len(p) != 1 || p[0] != want {
		t.Errorf("2,001 characters: %v", p)
	}
}

func TestValidateRejectsAMessageWithNothingToShow(t *testing.T) {
	if p := problems(t, discord.Message{Content: "  "}); len(p) != 1 || p[0] != "the message: has no content and no embeds" {
		t.Errorf("problems = %v", p)
	}
	if p := problems(t, discord.Message{Embeds: []discord.Embed{{Title: "Only an embed"}}}); p != nil {
		t.Errorf("an embed alone: %v, want none", p)
	}
}

func TestValidateChecksEveryLimit(t *testing.T) {
	fields := make([]discord.Field, 26)
	for i := range fields {
		fields[i] = discord.Field{Name: "n", Value: "v"}
	}
	message := discord.Message{
		Content:  "Hi",
		Username: strings.Repeat("u", 81),
		Embeds: []discord.Embed{
			{Title: strings.Repeat("t", 257), Description: strings.Repeat("d", 4097), Author: strings.Repeat("a", 257), Footer: strings.Repeat("f", 2049)},
			{Fields: fields},
			{Fields: []discord.Field{{Name: "", Value: "v"}, {Name: strings.Repeat("n", 257), Value: strings.Repeat("v", 1025)}}},
		},
	}

	want := []string{
		"the message: username has 81 characters; Discord allows 1 to 80",
		"the message: embeds have 7995 characters in all; Discord allows 6000",
		"embed 1: title has 257 characters; Discord allows 256",
		"embed 1: description has 4097 characters; Discord allows 4096",
		"embed 1: author has 257 characters; Discord allows 256",
		"embed 1: footer has 2049 characters; Discord allows 2048",
		"embed 2: has 26 fields; Discord allows 25",
		"embed 3 field 1: needs a name and a value",
		"embed 3 field 2: name has 257 characters; Discord allows 256",
		"embed 3 field 2: value has 1025 characters; Discord allows 1024",
	}
	if got := problems(t, message); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("problems =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestValidateLimitsEmbedsAndTheirTotal(t *testing.T) {
	embeds := make([]discord.Embed, 11)
	for i := range embeds {
		embeds[i] = discord.Embed{Description: strings.Repeat("d", 600)}
	}

	want := []string{
		"the message: has 11 embeds; Discord allows 10",
		"the message: embeds have 6600 characters in all; Discord allows 6000",
	}
	if got := problems(t, discord.Message{Embeds: embeds}); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("problems = %v", got)
	}
}
