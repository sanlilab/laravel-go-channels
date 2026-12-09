package discord

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"
	"go.laravel.com/httpclient"
)

func (p *Package) send(ctx context.Context, route Route, message Message) error {
	if err := message.Validate(); err != nil {
		return err
	}
	destinations := 0
	for _, set := range []bool{route.Webhook != "", route.ChannelID != 0, route.UserID != 0, route.Configured} {
		if set {
			destinations++
		}
	}
	if destinations > 1 {
		return ErrInvalidRoute
	}

	switch {
	case route.ChannelID != 0:
		return p.postAsBot(ctx, snowflake.ID(route.ChannelID), message)
	case route.UserID != 0:
		if p.cfg.BotToken == "" {
			return ErrMissingBotToken
		}
		dm, err := p.rest.CreateDMChannel(snowflake.ID(route.UserID), rest.WithCtx(ctx))
		if err != nil {
			return failed(err)
		}

		return p.postAsBot(ctx, dm.ID(), message)
	case route.Configured:
		if p.cfg.WebhookURL == "" {
			return ErrMissingWebhookURL
		}

		return p.execute(ctx, p.cfg.WebhookURL, message)
	default:
		return p.execute(ctx, route.Webhook, message)
	}
}

func (p *Package) postAsBot(ctx context.Context, channel snowflake.ID, message Message) error {
	if p.cfg.BotToken == "" {
		return ErrMissingBotToken
	}
	_, err := p.rest.CreateMessage(channel, discord.MessageCreate{
		Content: message.Content,
		TTS:     message.TTS,
		Embeds:  embeds(message.Embeds),
	}, rest.WithCtx(ctx))
	if err != nil {
		return failed(err)
	}

	return nil
}

func (p *Package) execute(ctx context.Context, webhook string, message Message) error {
	id, token, ok := webhookParts(webhook)
	if !ok {
		return ErrInvalidWebhookURL
	}
	_, err := p.rest.CreateWebhookMessage(snowflake.ID(id), token, discord.WebhookMessageCreate{
		Content:   message.Content,
		Username:  message.Username,
		AvatarURL: message.AvatarURL,
		TTS:       message.TTS,
		Embeds:    embeds(message.Embeds),
	}, rest.CreateWebhookMessageParams{}, rest.WithCtx(ctx))
	if err != nil {
		return failed(err)
	}

	return nil
}

func embeds(from []Embed) []discord.Embed {
	var to []discord.Embed
	for _, e := range from {
		embed := discord.Embed{
			Type:        discord.EmbedTypeRich,
			Title:       e.Title,
			Description: e.Description,
			URL:         e.URL,
			Color:       e.Color,
		}
		if e.Author != "" {
			embed.Author = &discord.EmbedAuthor{Name: e.Author}
		}
		if e.Footer != "" {
			embed.Footer = &discord.EmbedFooter{Text: e.Footer}
		}
		if e.ImageURL != "" {
			embed.Image = &discord.EmbedResource{URL: e.ImageURL}
		}
		if e.ThumbnailURL != "" {
			embed.Thumbnail = &discord.EmbedResource{URL: e.ThumbnailURL}
		}
		for _, field := range e.Fields {
			embed.Fields = append(embed.Fields, discord.EmbedField{Name: field.Name, Value: field.Value, Inline: &field.Inline})
		}
		to = append(to, embed)
	}

	return to
}

// laravelHTTP sends the Discord client's requests through the application's
// HTTP client, so they share its tracing, logging, and httpclienttest fakes.
// A webhook's token is in the URL's path, which RedactURL keeps out of errors
// and logs.
type laravelHTTP struct {
	client *httpclient.Client
}

func (h laravelHTTP) RoundTrip(req *http.Request) (*http.Response, error) {
	client := h.client
	for name, values := range req.Header {
		if name != "Content-Type" && len(values) > 0 {
			client = client.Header(name, values[0])
		}
	}
	if req.Body != nil && req.Body != http.NoBody {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		if len(body) > 0 {
			client = client.Body(body, req.Header.Get("Content-Type"))
		}
	}
	res, err := client.Send(req.Context(), req.Method, req.URL.String())
	if err != nil {
		return nil, err
	}

	return &http.Response{
		Status:     http.StatusText(res.Status),
		StatusCode: res.Status,
		Header:     res.Header,
		Body:       io.NopCloser(bytes.NewReader(res.Body)),
		Request:    req,
	}, nil
}
