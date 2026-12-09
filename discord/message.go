package discord

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Message is a Discord message: content, embeds, or both.
//
//	discord.Message{
//		Content:  fmt.Sprintf("Invoice #%d is paid.", invoice.ID),
//		Username: "Billing",
//		Embeds: []discord.Embed{{
//			Title:  "Invoice paid",
//			URL:    invoiceURL,
//			Color:  0x2ECC71,
//			Fields: []discord.Field{{Name: "Amount", Value: "$1,200.00", Inline: true}},
//		}},
//	}
//
// Laravel checks the message with [Message.Validate] before it sends or
// queues it.
type Message struct {
	// Content is the message's text, at most 2,000 characters. Discord reads
	// its markdown and turns mentions in it into pings.
	Content string `json:"content,omitzero"`
	// Embeds holds up to 10 rich embeds under the content.
	Embeds []Embed `json:"embeds,omitzero"`
	// Username replaces the webhook's name, 1 to 80 characters. Bot routes
	// ignore it.
	Username string `json:"username,omitzero"`
	// AvatarURL replaces the webhook's avatar. Bot routes ignore it.
	AvatarURL string `json:"avatar_url,omitzero"`
	// TTS reads the message aloud to members who have the channel open.
	TTS bool `json:"tts,omitzero"`
}

// Embed is a rich embed under a message.
type Embed struct {
	// Title is at most 256 characters.
	Title string `json:"title,omitzero"`
	// Description is at most 4,096 characters, with Discord's markdown.
	Description string `json:"description,omitzero"`
	// URL turns the title into a link.
	URL string `json:"url,omitzero"`
	// Color is the stripe on the embed's left edge, as 0xRRGGBB. Zero
	// leaves Discord's default.
	Color int `json:"color,omitzero"`
	// Author is the name above the title, at most 256 characters.
	Author string `json:"author,omitzero"`
	// Fields holds up to 25 name and value pairs.
	Fields []Field `json:"fields,omitzero"`
	// ImageURL is a large image under the fields.
	ImageURL string `json:"image_url,omitzero"`
	// ThumbnailURL is a small image in the top right.
	ThumbnailURL string `json:"thumbnail_url,omitzero"`
	// Footer is the small text at the bottom, at most 2,048 characters.
	Footer string `json:"footer,omitzero"`
}

// Field is a name over a value in an [Embed]. Discord lays out consecutive
// inline fields side by side, up to three on a line.
type Field struct {
	// Name is at most 256 characters.
	Name string `json:"name"`
	// Value is at most 1,024 characters, with Discord's markdown.
	Value string `json:"value"`
	// Inline places the field beside the inline fields next to it.
	Inline bool `json:"inline,omitzero"`
}

const (
	contentLimit    = 2000
	embedsLimit     = 10
	embedTotalLimit = 6000
	fieldsLimit     = 25
)

// Validate checks the message against Discord's documented message and embed
// limits. The error lists every problem:
//
//	discord: the message can't be sent: embed 1 field 2: value has 1,100 characters; Discord allows 1,024
func (m Message) Validate() error {
	c := &check{}
	if strings.TrimSpace(m.Content) == "" && len(m.Embeds) == 0 {
		c.fail("the message", "has no content and no embeds")
	}
	c.length("the message", "content", m.Content, contentLimit)
	if n := utf8.RuneCountInString(m.Username); m.Username != "" && n > 80 {
		c.fail("the message", fmt.Sprintf("username has %d characters; Discord allows 1 to 80", n))
	}
	if len(m.Embeds) > embedsLimit {
		c.fail("the message", fmt.Sprintf("has %d embeds; Discord allows %d", len(m.Embeds), embedsLimit))
	}
	total := 0
	for _, embed := range m.Embeds {
		total += embed.characters()
	}
	if total > embedTotalLimit {
		c.fail("the message", fmt.Sprintf("embeds have %d characters in all; Discord allows %d", total, embedTotalLimit))
	}
	for i, embed := range m.Embeds {
		c.embed(fmt.Sprintf("embed %d", i+1), embed)
	}
	if len(c.problems) == 0 {
		return nil
	}

	return &InvalidMessageError{Problems: c.problems}
}

// characters counts what Discord's limit across a message's embeds counts.
func (e Embed) characters() int {
	n := 0
	for _, text := range []string{e.Title, e.Description, e.Author, e.Footer} {
		n += utf8.RuneCountInString(text)
	}
	for _, field := range e.Fields {
		n += utf8.RuneCountInString(field.Name) + utf8.RuneCountInString(field.Value)
	}

	return n
}

type check struct {
	problems []string
}

func (c *check) embed(place string, e Embed) {
	c.length(place, "title", e.Title, 256)
	c.length(place, "description", e.Description, 4096)
	c.length(place, "author", e.Author, 256)
	c.length(place, "footer", e.Footer, 2048)
	if len(e.Fields) > fieldsLimit {
		c.fail(place, fmt.Sprintf("has %d fields; Discord allows %d", len(e.Fields), fieldsLimit))
	}
	for i, field := range e.Fields {
		place := fmt.Sprintf("%s field %d", place, i+1)
		if strings.TrimSpace(field.Name) == "" || strings.TrimSpace(field.Value) == "" {
			c.fail(place, "needs a name and a value")
		}
		c.length(place, "name", field.Name, 256)
		c.length(place, "value", field.Value, 1024)
	}
}

func (c *check) length(place, what, text string, most int) {
	if n := utf8.RuneCountInString(text); n > most {
		c.fail(place, fmt.Sprintf("%s has %d characters; Discord allows %d", what, n, most))
	}
}

func (c *check) fail(place, problem string) {
	c.problems = append(c.problems, place+": "+problem)
}
