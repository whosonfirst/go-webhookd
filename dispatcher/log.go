package dispatcher

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strconv"

	"github.com/whosonfirst/go-webhookd/v4"
)

func init() {
	MustRegisterDispatcher(context.Background(), "log", NewLogDispatcher)
}

// DefaultMaxLogBodyLength is the default maximum number of bytes of a message body written to the log.
const DefaultMaxLogBodyLength = 4096

// LogDispatcher implements the `webhookd.WebhookDispatcher` interface for dispatching messages to a `log.Logger` instance.
type LogDispatcher struct {
	webhookd.WebhookDispatcher
	// logger is the `log.Logger` instance associated with the dispatcher.
	logger *log.Logger
	// maxBodyLength is the maximum number of bytes of a message body to log. Zero means no limit.
	maxBodyLength int
}

// NewLogDispatcher returns a new `LogDispatcher` instance configured by 'uri' in the form of:
//
//	log://?max-body-length={BYTES}
//
// The optional `max-body-length` parameter is the maximum number of bytes of a message body to log
// (default: 4096). A value of 0 disables truncation.
//
// Messasges are dispatched to the default `log.Default()` instance.
func NewLogDispatcher(ctx context.Context, uri string) (webhookd.WebhookDispatcher, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	max_length := DefaultMaxLogBodyLength

	q_max := u.Query().Get("max-body-length")

	if q_max != "" {

		v, err := strconv.Atoi(q_max)

		if err != nil || v < 0 {
			return nil, fmt.Errorf("Invalid max-body-length parameter '%s'", q_max)
		}

		max_length = v
	}

	logger := log.Default()
	return newLogDispatcher(logger, max_length), nil
}

// NewLogDispatcher returns a new `LogDispatcher` instance that dispatches messages to 'logger'.
func NewLogDispatcherWithLogger(ctx context.Context, logger *log.Logger) (webhookd.WebhookDispatcher, error) {

	return newLogDispatcher(logger, DefaultMaxLogBodyLength), nil
}

func newLogDispatcher(logger *log.Logger, max_length int) *LogDispatcher {

	return &LogDispatcher{
		logger:        logger,
		maxBodyLength: max_length,
	}
}

// Dispatch sends 'body' to the `log.Logger` that 'd' has been instantiated with.
func (d *LogDispatcher) Dispatch(ctx context.Context, body []byte) *webhookd.WebhookError {

	body_str := string(body)

	if d.maxBodyLength > 0 && len(body_str) > d.maxBodyLength {
		body_str = body_str[:d.maxBodyLength]
		d.logger.Printf("%q (truncated, %d bytes total)", body_str, len(body))
		return nil
	}

	// %q escapes newlines and control characters to prevent log injection
	d.logger.Printf("%q", body_str)
	return nil
}
