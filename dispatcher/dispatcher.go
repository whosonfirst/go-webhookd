// Package dispatcher provides methods for relaying webhook messages after they have been transformed.
package dispatcher

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	"github.com/whosonfirst/go-webhookd/v4"
)

// registry maps URI schemes to Dispatcher initialization functions.
var registry = roster.NewRegistry[webhookd.WebhookDispatcher]()

// DispatcherInitializationFunc is a function used to create a Dispatcher from a URI.
type DispatcherInitializationFunc = roster.Factory[webhookd.WebhookDispatcher]

// MustRegisterDispatcher is like RegisterDispatcher but panics if registration fails.
func MustRegisterDispatcher(ctx context.Context, scheme string, fn DispatcherInitializationFunc) {

	err := RegisterDispatcher(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterDispatcher registers 'fn' as the function used to create Dispatcher instances for 'scheme'.
func RegisterDispatcher(ctx context.Context, scheme string, fn DispatcherInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewDispatcher returns a new Dispatcher for 'uri', using the initialization function registered for its scheme.
func NewDispatcher(ctx context.Context, uri string) (webhookd.WebhookDispatcher, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered dispatcher schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
