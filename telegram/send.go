package telegram

import (
	"bytes"
	"context"
	"io"
	"net/http"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"go.laravel.com/httpclient"
)

func send(ctx context.Context, cfg Config, route Route, message Message) error {
	if err := message.Validate(); err != nil {
		return err
	}
	if route.ChatID != 0 && route.Username != "" {
		return permanent("telegram: the route has a chat ID and a username: give it one")
	}
	token := route.Token
	if token == "" {
		token = cfg.BotToken
	}
	if token == "" {
		return ErrMissingToken
	}

	client, err := bot.New(token,
		bot.WithSkipGetMe(),
		bot.WithServerURL(cfg.APIURL),
		bot.WithHTTPClient(cfg.Timeout, laravelHTTP{httpclient.Timeout(cfg.Timeout).RedactURL()}),
	)
	if err != nil {
		return err
	}
	if _, err := client.SendMessage(ctx, params(route, message)); err != nil {
		return failed(err)
	}

	return nil
}

func params(route Route, message Message) *bot.SendMessageParams {
	p := &bot.SendMessageParams{
		ChatID:              route.ChatID,
		Text:                message.Text,
		ParseMode:           models.ParseMode(message.ParseMode),
		DisableNotification: message.Silent,
		ProtectContent:      message.Protected,
	}
	if route.Username != "" {
		p.ChatID = route.Username
	}
	if message.HideLinkPreview {
		disabled := true
		p.LinkPreviewOptions = &models.LinkPreviewOptions{IsDisabled: &disabled}
	}
	if rows := message.rows(); len(rows) > 0 {
		keyboard := make([][]models.InlineKeyboardButton, len(rows))
		for i, row := range rows {
			for _, button := range row {
				keyboard[i] = append(keyboard[i], models.InlineKeyboardButton{Text: button.Text, URL: button.URL, CallbackData: button.CallbackData})
			}
		}
		p.ReplyMarkup = &models.InlineKeyboardMarkup{InlineKeyboard: keyboard}
	}

	return p
}

// laravelHTTP sends the Bot API client's requests through the application's
// HTTP client, so they share its tracing, logging, and httpclienttest fakes.
// The bot token is in the URL's path, which RedactURL keeps out of errors and
// logs.
type laravelHTTP struct {
	client *httpclient.Client
}

func (h laravelHTTP) Do(req *http.Request) (*http.Response, error) {
	client := h.client
	if req.Body != nil && req.Body != http.NoBody {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		client = client.Body(body, req.Header.Get("Content-Type"))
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
