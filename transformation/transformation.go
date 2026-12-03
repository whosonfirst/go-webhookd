// Package transformation provides an interface to altering (transforming) webhook messages.
package transformation

import (
	"context"

	"github.com/aaronland/go-roster/v2"
	"github.com/whosonfirst/go-webhookd/v4"
)

// registry maps URI schemes to Transformation initialization functions.
var registry = roster.NewRegistry[webhookd.WebhookTransformation]()

// TransformationInitializationFunc is a function used to create a Transformation from a URI.
type TransformationInitializationFunc = roster.Factory[webhookd.WebhookTransformation]

// MustRegisterTransformation is like RegisterTransformation but panics if registration fails.
func MustRegisterTransformation(ctx context.Context, scheme string, fn TransformationInitializationFunc) {

	err := RegisterTransformation(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterTransformation registers 'fn' as the function used to create Transformation instances for 'scheme'.
func RegisterTransformation(ctx context.Context, scheme string, fn TransformationInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewTransformation returns a new Transformation for 'uri', using the initialization function registered for its scheme.
func NewTransformation(ctx context.Context, uri string) (webhookd.WebhookTransformation, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered transformation schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
