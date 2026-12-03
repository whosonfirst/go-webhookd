package transformation

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/aaronland/go-chicken"
	"github.com/whosonfirst/go-webhookd/v4"
)

func init() {
	MustRegisterTransformation(context.Background(), "chicken", NewChickenTransformation)
}

// ChickenTransformation implements the `webhookd.WebhookTransformation` interface for transforming messages using the `aaronland/go-chicken` package.
// the output of the `Transform` method is the message translated in to chicken.
type ChickenTransformation struct {
	webhookd.WebhookTransformation
	chicken *chicken.Chicken
}

// NewChickenTransformation returns a new `ChickenTransformation` instance configured by 'uri' in the form of:
//
//	chicken://{LANGUAGE_TAG}?{PARAMETERS}
//
// Where {LANGUAGE_TAG} is any valid language tag supported by the `aaronland/go-chicken` package. Valid {PARAMETERS} are:
// * `clucking={BOOLEAN}` A boolean flag to indicate whether messages should be transformed in the form of chicken noises.
func NewChickenTransformation(ctx context.Context, uri string) (webhookd.WebhookTransformation, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	lang := u.Host
	str_clucking := q.Get("clucking")

	clucking := false

	if str_clucking != "" {

		v, err := strconv.ParseBool(str_clucking)

		if err != nil {
			return nil, fmt.Errorf("Failed to parse ?clucking= parameter, %w", err)
		}

		clucking = v
	}

	ch, err := chicken.GetChickenForLanguageTag(lang, clucking)

	if err != nil {
		return nil, fmt.Errorf("Failed to get chicken for language tag '%s', %w", lang, err)
	}

	tr := ChickenTransformation{
		chicken: ch,
	}

	return &tr, nil
}

// Transform returns 'body' translated in to "chicken".
func (tr *ChickenTransformation) Transform(ctx context.Context, body []byte) ([]byte, *webhookd.WebhookError) {

	select {
	case <-ctx.Done():
		return nil, &webhookd.WebhookError{Code: http.StatusServiceUnavailable, Message: ctx.Err().Error()}
	default:
		// pass
	}

	txt := tr.chicken.TextToChicken(string(body))
	return []byte(txt), nil
}
