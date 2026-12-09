package fcm

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"go.laravel.com/httpclient"
)

func (p *Package) send(ctx context.Context, route Route, message Message) error {
	if err := message.Validate(); err != nil {
		return err
	}
	targets := 0
	for _, target := range []string{route.Token, route.Topic, route.Condition} {
		if target != "" {
			targets++
		}
	}
	if targets > 1 {
		return ErrInvalidRoute
	}
	token, project, err := p.auth.accessToken(ctx)
	if err != nil {
		return err
	}

	request := message.wire()
	request.Token, request.Topic, request.Condition = route.Token, route.Topic, route.Condition
	res, err := httpclient.Timeout(p.cfg.Timeout).
		Token(token).
		URLParameters("project", project).
		JSON(map[string]any{"message": request}).
		Post(ctx, p.cfg.APIURL+"/v1/projects/{project}/messages:send")
	if err != nil {
		return fmt.Errorf("fcm: couldn't send the message: %w", err)
	}
	if !res.Successful() {
		return rejected(res)
	}

	return nil
}

// laravelHTTP sends the token requests of Google's OAuth 2.0 client through
// the application's HTTP client, so they share its tracing, logging, and
// httpclienttest fakes. The OAuth 2.0 client's requests carry no context, so
// ctx names the application, and the client's timeout bounds each request.
type laravelHTTP struct {
	client *httpclient.Client
	ctx    context.Context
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
		client = client.Body(body, req.Header.Get("Content-Type"))
	}
	res, err := client.Send(h.ctx, req.Method, req.URL.String())
	if err != nil {
		return nil, err
	}

	return &http.Response{
		Status:     fmt.Sprintf("%d %s", res.Status, http.StatusText(res.Status)),
		StatusCode: res.Status,
		Header:     res.Header,
		Body:       io.NopCloser(bytes.NewReader(res.Body)),
		Request:    req,
	}, nil
}
