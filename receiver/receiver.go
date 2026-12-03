// Package receiver provides an interface for the receipt of webhook messages.
package receiver

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	"github.com/whosonfirst/go-webhookd/v4"
)

// registry maps URI schemes to Receiver initialization functions.
var registry = roster.NewRegistry[webhookd.WebhookReceiver]()

// ReceiverInitializationFunc is a function used to create a Receiver from a URI.
type ReceiverInitializationFunc = roster.Factory[webhookd.WebhookReceiver]

// MustRegisterReceiver is like RegisterReceiver but panics if registration fails.
func MustRegisterReceiver(ctx context.Context, scheme string, fn ReceiverInitializationFunc) {

	err := RegisterReceiver(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterReceiver registers 'fn' as the function used to create Receiver instances for 'scheme'.
func RegisterReceiver(ctx context.Context, scheme string, fn ReceiverInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewReceiver returns a new Receiver for 'uri', using the initialization function registered for its scheme.
func NewReceiver(ctx context.Context, uri string) (webhookd.WebhookReceiver, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered receiver schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
