// Package daemon provides methods for implementing a long-running daemon to listen for and process webhooks.
package daemon

import (
	"context"
	"fmt"
	log_slog "log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aaronland/go-http/v5/server"
	"github.com/aaronland/go-http/v5/slog"
	"github.com/whosonfirst/go-webhookd/v4"
	"github.com/whosonfirst/go-webhookd/v4/config"
	"github.com/whosonfirst/go-webhookd/v4/dispatcher"
	"github.com/whosonfirst/go-webhookd/v4/receiver"
	"github.com/whosonfirst/go-webhookd/v4/transformation"
	"github.com/whosonfirst/go-webhookd/v4/webhook"
)

// type WebhookDaemon is a struct that implements a long-running daemon to listen for	and process webhooks.
type WebhookDaemon struct {
	// server is a `aaronland/go-http-server.Server` instance that handles HTTP requests and responses.
	server server.Server
	// webhooks is a dictionary of URIs and their corresponding `webhookd.WebhookHandler` instances.
	webhooks map[string]webhookd.WebhookHandler
	// AllowDebug is a boolean flag to enable debugging reporting in webhook responses.
	AllowDebug bool
}

// NewWebhookDaemonFromConfig() returns a new `WebhookDaemon` derived from configuration data in 'cfg'.
func NewWebhookDaemonFromConfig(ctx context.Context, cfg *config.WebhookConfig) (*WebhookDaemon, error) {

	d, err := NewWebhookDaemon(ctx, cfg.Daemon)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new webhookd daemon, %w", err)
	}

	err = d.AddWebhooksFromConfig(ctx, cfg)

	if err != nil {
		return nil, fmt.Errorf("Failed to add webhooks to daemon, %w", err)
	}

	return d, nil
}

// NewWebhookDaemon() returns a `WebhookDaemon` instance derived from 'uri' which is expected to take
// the form of any valid `aaronland/go-http-server.Server` URI with the following parameters:
// * `?allow_debug=` An optional boolean flag to enable debugging output in webhook responses.
func NewWebhookDaemon(ctx context.Context, uri string) (*WebhookDaemon, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse daemon URI, %w", err)
	}

	q := u.Query()

	str_debug := q.Get("allow_debug")

	allow_debug := false

	if str_debug != "" {

		v, err := strconv.ParseBool(str_debug)

		if err != nil {
			return nil, fmt.Errorf("Invalid ?allow_debug parameter, %w", err)
		}

		allow_debug = v
	}

	srv, err := server.NewServer(ctx, uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to create new server instance, %w", err)
	}

	webhooks := make(map[string]webhookd.WebhookHandler)

	d := WebhookDaemon{
		server:     srv,
		webhooks:   webhooks,
		AllowDebug: allow_debug,
	}

	return &d, nil
}

// AddWebhooksFromConfig() appends the webhooks defined in 'cfg' to 'd'.
func (d *WebhookDaemon) AddWebhooksFromConfig(ctx context.Context, cfg *config.WebhookConfig) error {

	if len(cfg.Webhooks) == 0 {
		return fmt.Errorf("No webhooks defined")
	}

	for i, hook := range cfg.Webhooks {

		if hook.Endpoint == "" {
			return fmt.Errorf("Missing endpoint at offset %d", i+1)
		}

		if hook.Receiver == "" {
			return fmt.Errorf("Missing receiver at offset %d", i+1)
		}

		if len(hook.Dispatchers) == 0 {
			return fmt.Errorf("Missing dispatchers at offset %d", i+1)
		}

		receiver_uri, err := cfg.GetReceiverConfigByName(hook.Receiver)

		if err != nil {
			return fmt.Errorf("Failed to get receiver config for '%s', %w", hook.Receiver, err)
		}

		receiver, err := receiver.NewReceiver(ctx, receiver_uri)

		if err != nil {
			return fmt.Errorf("Failed to add receiver '%s', %w", receiver_uri, err)
		}

		var steps []webhookd.WebhookTransformation

		for _, name := range hook.Transformations {

			if strings.HasPrefix(name, "#") {
				continue
			}

			transformation_uri, err := cfg.GetTransformationConfigByName(name)

			if err != nil {
				return fmt.Errorf("Failed to get transformation configuration for '%s', %w", name, err)
			}

			step, err := transformation.NewTransformation(ctx, transformation_uri)

			if err != nil {
				return fmt.Errorf("Failed to create new transformation for '%s', %w", transformation_uri, err)
			}

			steps = append(steps, step)
		}

		var sendto []webhookd.WebhookDispatcher

		for _, name := range hook.Dispatchers {

			if strings.HasPrefix(name, "#") {
				continue
			}

			dispatcher_uri, err := cfg.GetDispatcherConfigByName(name)

			if err != nil {
				return fmt.Errorf("Failed to get dispatcher configuration for '%s', %w", name, err)
			}

			dispatcher, err := dispatcher.NewDispatcher(ctx, dispatcher_uri)

			if err != nil {
				return fmt.Errorf("Failed to create dispatcher for '%s', %w", dispatcher_uri, err)
			}

			sendto = append(sendto, dispatcher)
		}

		if len(sendto) == 0 {
			return fmt.Errorf("No active dispatchers at offset %d", i+1)
		}

		wh, err := webhook.NewWebhook(ctx, hook.Endpoint, receiver, steps, sendto)

		if err != nil {
			return fmt.Errorf("Failed to create new webhook for '%s', %w", hook.Endpoint, err)
		}

		err = d.AddWebhook(ctx, wh)

		if err != nil {
			return fmt.Errorf("Failed to add new webhook for '%s', %w", hook.Endpoint, err)
		}

	}

	return nil
}

// AddWebhook() adds 'wh' to 'd'.
func (d *WebhookDaemon) AddWebhook(ctx context.Context, wh webhook.Webhook) error {

	endpoint := wh.Endpoint()
	_, ok := d.webhooks[endpoint]

	if ok {
		return fmt.Errorf("endpoint already configured")
	}

	d.webhooks[endpoint] = wh
	return nil
}

// webhookErrorStatus returns 'code' if it is a valid HTTP status code and 500 otherwise.
func webhookErrorStatus(code int) int {

	if code < 100 || code > 999 {
		return http.StatusInternalServerError
	}

	return code
}

// HandlerFunc() returns a `http.HandlerFunc` that handles HTTP (webhook) requests and response for 'd'.
func (d *WebhookDaemon) HandlerFunc() (http.HandlerFunc, error) {

	handler := func(rsp http.ResponseWriter, req *http.Request) {

		logger := slog.LoggerWithRequest(req, nil)

		ctx := req.Context()

		ctx, cancel := context.WithCancel(ctx)
		defer cancel()

		endpoint := req.URL.Path

		wh, ok := d.webhooks[endpoint]

		if !ok {
			logger.Warn("Endpoint not found", "endpoint", endpoint)
			http.Error(rsp, "404 Not found", http.StatusNotFound)
			return
		}

		t1 := time.Now()

		var ta time.Time
		var tb time.Duration

		var ttr time.Duration // time to receive
		var ttt time.Duration // time to transform
		var ttd time.Duration // time to dispatch

		ta = time.Now()

		rcvr := wh.Receiver()
		logger = logger.With("receiver", fmt.Sprintf("%T", rcvr))

		body, err := rcvr.Receive(ctx, req)

		// we use -1 to signal that this is an unhandled event but
		// not an error, for example when github sends a ping message
		// (20190212/thisisaaronland)

		if err != nil {

			switch err.Code {
			case webhookd.UnhandledEvent, webhookd.HaltEvent:
				logger.Info("Receiver step returned non-fatal error and exiting", "error", err)
				return
			default:
				logger.Error("Receiver step failed", "error", err)
				http.Error(rsp, http.StatusText(webhookErrorStatus(err.Code)), webhookErrorStatus(err.Code))
				return
			}
		}

		tb = time.Since(ta)

		ttr = tb

		ta = time.Now()

		for idx, step := range wh.Transformations() {

			body, err = step.Transform(ctx, body)

			if err != nil {

				switch err.Code {
				case webhookd.UnhandledEvent, webhookd.HaltEvent:
					logger.Info("Transformation step at returned non-fatal error and exiting", "step", fmt.Sprintf("%T", step), "offset", idx, "error", err)
					return
				default:
					logger.Error("Transformation step at failed", "step", fmt.Sprintf("%T", step), "offset", idx, "error", err)
					http.Error(rsp, http.StatusText(webhookErrorStatus(err.Code)), webhookErrorStatus(err.Code))
					return
				}
			}

			// check to see if there is anything left the transformation
			// https://github.com/whosonfirst/go-webhookd/v4/issues/7
		}

		tb = time.Since(ta)
		ttt = tb

		// check to see if there is anything to dispatch
		// https://github.com/whosonfirst/go-webhookd/v4/issues/7

		ta = time.Now()

		var wg sync.WaitGroup
		var mu sync.Mutex
		failed := false

		for idx, d := range wh.Dispatchers() {

			wg.Add(1)

			go func(idx int, dsp webhookd.WebhookDispatcher, body []byte) {

				defer wg.Done()

				err := d.Dispatch(ctx, body)

				if err != nil {

					switch err.Code {
					case webhookd.UnhandledEvent, webhookd.HaltEvent:
						logger.Info("Dispatch step returned non-fatal error and exiting", "step", fmt.Sprintf("%T", dsp), "offset", idx, "error", err)
					default:
						logger.Error("Dispatch step failed", "step", fmt.Sprintf("%T", dsp), "offset", idx, "error", err)

						mu.Lock()
						failed = true
						mu.Unlock()
					}
				}

			}(idx, d, body)
		}

		wg.Wait()

		if failed {
			http.Error(rsp, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		tb = time.Since(ta)
		ttd = tb

		t2 := time.Since(t1)

		logger.Debug("Time to receive", "time", ttr)
		logger.Debug("Time to transform", "time", ttt)
		logger.Debug("Time to dispatch", "time", ttd)
		logger.Debug("Time to process", "time", t2)

		rsp.Header().Set("X-Webhookd-Time-To-Receive", fmt.Sprintf("%v", ttr))
		rsp.Header().Set("X-Webhookd-Time-To-Transform", fmt.Sprintf("%v", ttt))
		rsp.Header().Set("X-Webhookd-Time-To-Dispatch", fmt.Sprintf("%v", ttd))
		rsp.Header().Set("X-Webhookd-Time-To-Process", fmt.Sprintf("%v", t2))

		if d.AllowDebug {

			query := req.URL.Query()
			debug := query.Get("debug")

			if debug != "" {
				rsp.Header().Set("Content-Type", "text/plain")
				rsp.Header().Set("X-Content-Type-Options", "nosniff")
				rsp.Write(body)
			}
		}

		return
	}

	return http.HandlerFunc(handler), nil
}

// Start() causes 'd' to listen for, and process, requests.
func (d *WebhookDaemon) Start(ctx context.Context) error {

	handler, err := d.HandlerFunc()

	if err != nil {
		return fmt.Errorf("Failed to create handler func, %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)

	svr := d.server

	log_slog.Info("webhookd listening for requests", "address", svr.Address())

	err = svr.ListenAndServe(ctx, mux)

	if err != nil {
		return fmt.Errorf("Failed to listen for requests, %w", err)
	}

	return nil
}
