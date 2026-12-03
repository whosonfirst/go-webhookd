// webhookd is a command line tool to start a go-webhookd daemon and serve requests over HTTP.
package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/sfomuseum/go-flags/flagset"
	"github.com/whosonfirst/go-webhookd/v4/config"
	"github.com/whosonfirst/go-webhookd/v4/daemon"
)

func main() {

	var config_uri string

	fs := flagset.NewFlagSet("webhooks")

	fs.StringVar(&config_uri, "config-uri", "", "A valid Go Cloud runtimevar URI representing your webhookd config.")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "webhookd is a command line tool to start a go-webhookd daemon and serve requests over HTTP.\n")
		fmt.Fprintf(os.Stderr, "Usage:\n\t %s [options]\n", os.Args[0])
		fs.PrintDefaults()
	}

	flagset.Parse(fs)

	err := flagset.SetFlagsFromEnvVarsWithFeedback(fs, "WEBHOOKD", false)

	if err != nil {
		log.Fatalf("Failed to set flags from env vars, %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if config_uri == "" {
		log.Fatalf("Missing -config-uri flag")
	}

	cfg, err := config.NewConfigFromURI(ctx, config_uri)

	if err != nil {
		log.Fatalf("Failed to load config %s, %s", redactURI(config_uri), strings.ReplaceAll(err.Error(), config_uri, redactURI(config_uri)))
	}

	wh_daemon, err := daemon.NewWebhookDaemonFromConfig(ctx, cfg)

	if err != nil {
		log.Fatalf("Failed to create webhook daemon, %v", err)
	}

	err = wh_daemon.Start(ctx)

	if err != nil {
		log.Fatalf("Failed to start webhook daemon, %v", err)
	}
}

// redactURI returns 'uri' without its credentials or query parameters (which may contain secrets).
// If 'uri' can not be parsed only its scheme (if any) is returned.
func redactURI(uri string) string {

	u, err := url.Parse(uri)

	if err != nil {
		scheme, _, _ := strings.Cut(uri, ":")
		return scheme + ":<redacted>"
	}

	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""

	return u.String()
}
