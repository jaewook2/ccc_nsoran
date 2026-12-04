package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"nrtric/policy/internal/config"
	"nrtric/policy/internal/run"
	"nrtric/policy/internal/service"
	"nrtric/policy/internal/sink"
	"nrtric/policy/internal/source"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	svc, err := service.New(cfg.Service)
	if err != nil {
		log.Fatal(err)
	}
	out, err := sink.New(cfg.Sink, cfg.CccAddress)
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ric/v1/health/alive", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/ric/v1/health/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	server := &http.Server{Addr: cfg.HTTPPort, Handler: mux}
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		<-ch
		stop()
		server.Close()
	}()

	log.Printf("policy xApp service=%s sink=%s influx=%s bucket=%s", cfg.Service, cfg.Sink, cfg.InfluxURL, cfg.InfluxBucket)
	run.Loop{
		Source: source.Influx{
			URL:          cfg.InfluxURL,
			Org:          cfg.InfluxOrg,
			Bucket:       cfg.InfluxBucket,
			Token:        cfg.InfluxToken,
			Measurements: cfg.Measurements,
			Range:        cfg.Range,
		},
		Service:  svc,
		Sink:     out,
		Interval: cfg.Every(),
	}.Run(ctx)
}
