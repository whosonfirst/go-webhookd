// webhookd is a command line tool to start a go-webhookd daemon and serve requests over HTTP.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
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
		log.Fatalf("Failed to load config %s, %v", config_uri, err)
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
