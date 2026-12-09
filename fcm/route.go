package fcm

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/notification"
)

// Route is where a recipient receives FCM messages: one app instance by its
// registration token, every instance subscribed to a topic, or the instances
// whose topics match a condition. Set exactly one field:
//
//	fcm.Route{Token: device.FCMToken}
//	fcm.Route{Topic: "deploys"}
//	fcm.Route{Condition: "'deploys' in topics && 'production' in topics"}
//
// The zero Route skips the FCM channel for that recipient. [Route.String]
// and %#v print a registration token as [redacted], since it identifies a
// person's device.
type Route struct {
	// Token is an app instance's registration token.
	Token string `json:"token,omitzero"`
	// Topic is a topic name, without the /topics/ prefix.
	Topic string `json:"topic,omitzero"`
	// Condition is a boolean expression of topics, such as
	// "'a' in topics && 'b' in topics".
	Condition string `json:"condition,omitzero"`
}

// String returns a log-safe description of r with a registration token
// redacted.
func (r Route) String() string {
	switch {
	case r.Token != "":
		return "token [redacted]"
	case r.Topic != "":
		return "topic " + r.Topic
	}

	return "condition " + r.Condition
}

// GoString returns the same log-safe description as [Route.String] for %#v.
func (r Route) GoString() string {
	return "fcm.Route{" + r.String() + "}"
}

// Notifiable receives FCM notifications at a [Route]. Returning the zero
// [Route] skips the FCM channel for that recipient.
type Notifiable interface {
	FCMRoute() Route
}

// Channel sends [Message] values to each recipient's [Notifiable.FCMRoute].
// [Package.Register] registers it.
var Channel = notification.NewChannel("fcm", Notifiable.FCMRoute, func(ctx context.Context, route Route, message Message) error {
	return laravel.ServicesOf[*Package](ctx).send(ctx, route, message)
})
