package telegram_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/telegram"
)

func TestTheFrameworksHTTPFakeAnswersTheBotAPI(t *testing.T) {
	client := newApp(t, map[string]string{"TELEGRAM_BOT_TOKEN": token})
	http := httpclienttest.New(client).
		PreventStrayRequests().
		Respond("api.telegram.org/*", httpclienttest.Text(accepted))

	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Deploy #42 finished."}}, user{telegram.Route{ChatID: 42}})
	if err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/sendMessage") && req.Data()["chat_id"] == "42" && req.Data()["text"] == "Deploy #42 finished."
	})
}

func TestAFakedRefusalIsRejected(t *testing.T) {
	client := newApp(t, map[string]string{"TELEGRAM_BOT_TOKEN": token})
	httpclienttest.New(client).Respond("api.telegram.org/*",
		httpclienttest.Text(`{"ok":false,"error_code":403,"description":"Forbidden: bot was blocked by the user"}`).WithStatus(403))

	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Hi"}}, user{telegram.Route{ChatID: 42}})

	var rejected *telegram.RejectedError
	if !errors.As(err, &rejected) || rejected.Status != 403 {
		t.Fatalf("err = %v, want a 403 RejectedError", err)
	}
}

type importFinished struct{}

func (importFinished) Messages(context.Context, notification.Routes) (notification.Messages, error) {
	return notification.Messages{Channels: []any{telegram.Message{Text: "Imported."}}}, nil
}

func TestOnDemandRoutesReachTheChat(t *testing.T) {
	client := newApp(t, map[string]string{"TELEGRAM_BOT_TOKEN": token})
	http := httpclienttest.New(client).PreventStrayRequests().Respond("api.telegram.org/*", httpclienttest.Text(accepted))

	ops := notification.Routes{"telegram": telegram.Route{Username: "@acme_ops"}}
	if err := notification.Send(client.Context(), importFinished{}, ops); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool { return req.Data()["chat_id"] == "@acme_ops" })
}
