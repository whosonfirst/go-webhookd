package receiver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/whosonfirst/go-webhookd/v4"
)

func init() {
	MustRegisterReceiver(context.Background(), "insecure", NewInsecureReceiver)
}

// DefaultMaxBodyLength is the default maximum number of bytes accepted in a request body.
const DefaultMaxBodyLength int64 = 10 * 1024 * 1024

// InsecureReceiver implements the `webhookd.WebhookReceiver` interface for receiving webhook messages in an insecure fashion.
type InsecureReceiver struct {
	webhookd.WebhookReceiver
	// maxBodyLength is the maximum number of bytes accepted in a request body. Zero means no limit.
	maxBodyLength int64
}

// NewInsecureReceiver returns a new `InsecureReceiver` instance configured by 'uri' in the form of:
//
//	insecure://?max-body-length={BYTES}
//
// The optional `max-body-length` parameter is the maximum number of bytes accepted in a request body
// (default: 10485760). A value of 0 disables the limit.
func NewInsecureReceiver(ctx context.Context, uri string) (webhookd.WebhookReceiver, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	max_length := DefaultMaxBodyLength

	q_max := u.Query().Get("max-body-length")

	if q_max != "" {

		v, err := strconv.ParseInt(q_max, 10, 64)

		if err != nil || v < 0 {
			return nil, fmt.Errorf("Invalid max-body-length parameter '%s'", q_max)
		}

		max_length = v
	}

	wh := InsecureReceiver{
		maxBodyLength: max_length,
	}

	return wh, nil
}

// Receive returns the body of the message in 'req'. It does not check its provenance or validate the message body in any way. You should not use this in production.
func (wh InsecureReceiver) Receive(ctx context.Context, req *http.Request) ([]byte, *webhookd.WebhookError) {

	select {
	case <-ctx.Done():
		return nil, &webhookd.WebhookError{Code: http.StatusServiceUnavailable, Message: ctx.Err().Error()}
	default:
		// pass
	}

	if req.Method != "POST" {

		code := http.StatusMethodNotAllowed
		message := "Method not allowed"

		err := &webhookd.WebhookError{Code: code, Message: message}
		return nil, err
	}

	body_reader := req.Body

	if wh.maxBodyLength > 0 {
		body_reader = http.MaxBytesReader(nil, req.Body, wh.maxBodyLength)
	}

	body, err := io.ReadAll(body_reader)

	if err != nil {

		code := http.StatusBadRequest
		message := err.Error()

		var max_err *http.MaxBytesError

		if errors.As(err, &max_err) {
			code = http.StatusRequestEntityTooLarge
			message = "Request body too large"
		}
		err := &webhookd.WebhookError{Code: code, Message: message}
		return nil, err
	}

	return body, nil
}
