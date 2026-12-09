package telegram

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

// Message is a Telegram text message, with an optional parse mode and rows
// of inline keyboard buttons:
//
//	telegram.Message{
//		Text:      fmt.Sprintf("<b>Deploy #%d</b> finished.", deploy.ID),
//		ParseMode: telegram.HTML,
//		Keyboard: [][]telegram.Button{
//			{{Text: "Open", URL: deployURL}},
//			{{Text: "Roll back", CallbackData: "rollback:42"}},
//		},
//		Silent: true,
//	}
//
// Laravel checks the message with [Message.Validate] before it sends or
// queues it.
type Message struct {
	// Text is the message, at most 4,096 characters, markup included.
	Text string `json:"text"`
	// ParseMode formats Text as [HTML] or [MarkdownV2]. Empty sends plain
	// text.
	ParseMode ParseMode `json:"parse_mode,omitzero"`
	// Keyboard holds rows of inline keyboard buttons under the message. A row
	// with no buttons is left out.
	Keyboard [][]Button `json:"keyboard,omitzero"`
	// Silent delivers the message without a notification sound.
	Silent bool `json:"silent,omitzero"`
	// Protected keeps the message from being forwarded or saved.
	Protected bool `json:"protected,omitzero"`
	// HideLinkPreview hides the preview of the first link in Text.
	HideLinkPreview bool `json:"hide_link_preview,omitzero"`
}

// ParseMode is how Telegram formats a message's text.
type ParseMode string

const (
	// HTML is Telegram's HTML subset, as in <b>bold</b>. Escape &, <, and >
	// in inserted values with html.EscapeString.
	HTML ParseMode = "HTML"
	// MarkdownV2 is Telegram's MarkdownV2, as in *bold*. Escape inserted
	// values with [EscapeMarkdownV2].
	MarkdownV2 ParseMode = "MarkdownV2"
)

// Button is an inline keyboard button. Set exactly one of URL and
// CallbackData.
type Button struct {
	// Text is the button's label.
	Text string `json:"text"`
	// URL opens an http, https, or tg:// link.
	URL string `json:"url,omitzero"`
	// CallbackData, 1 to 64 bytes, is sent back to the bot as a callback
	// query.
	CallbackData string `json:"callback_data,omitzero"`
}

const (
	textLimit         = 4096
	callbackDataLimit = 64
)

// Validate checks the message against Telegram's Bot API limits. The error
// lists every problem:
//
//	telegram: the message can't be sent: button 1 in row 2: the callback data has 70 bytes; Telegram allows 1 to 64
func (m Message) Validate() error {
	var problems []string
	if strings.TrimSpace(m.Text) == "" {
		problems = append(problems, "the text is empty")
	} else if n := utf8.RuneCountInString(m.Text); n > textLimit {
		problems = append(problems, fmt.Sprintf("the text has %d characters; Telegram allows %d", n, textLimit))
	}
	switch m.ParseMode {
	case "", HTML, MarkdownV2:
	default:
		problems = append(problems, fmt.Sprintf("the parse mode %q isn't HTML or MarkdownV2", string(m.ParseMode)))
	}
	for r, row := range m.rows() {
		for i, button := range row {
			if problem := button.problem(); problem != "" {
				problems = append(problems, fmt.Sprintf("button %d in row %d: %s", i+1, r+1, problem))
			}
		}
	}
	if len(problems) == 0 {
		return nil
	}

	return &InvalidMessageError{Problems: problems}
}

// rows returns the keyboard without its empty rows.
func (m Message) rows() [][]Button {
	var rows [][]Button
	for _, row := range m.Keyboard {
		if len(row) > 0 {
			rows = append(rows, row)
		}
	}

	return rows
}

func (b Button) problem() string {
	switch {
	case strings.TrimSpace(b.Text) == "":
		return "the label is empty"
	case b.URL != "" && b.CallbackData != "":
		return "the button has a URL and callback data; give it one"
	case b.URL == "" && b.CallbackData == "":
		return "the button has no URL or callback data"
	case b.URL != "":
		if u, err := url.Parse(b.URL); err != nil || u.Scheme == "" {
			return fmt.Sprintf("%q isn't a valid URL", b.URL)
		}
	case len(b.CallbackData) == 0 || len(b.CallbackData) > callbackDataLimit:
		return fmt.Sprintf("the callback data has %d bytes; Telegram allows 1 to %d", len(b.CallbackData), callbackDataLimit)
	}

	return ""
}

// EscapeMarkdownV2 escapes every character that MarkdownV2 reads as markup,
// so text inserted into a [MarkdownV2] message shows as written.
func EscapeMarkdownV2(text string) string {
	var b strings.Builder
	for _, r := range text {
		if strings.ContainsRune("_*[]()~`>#+-=|{}.!\\", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}

	return b.String()
}
