package run

import (
	"context"
	"log"
	"time"

	"nrtric/policy/internal/service"
	"nrtric/policy/internal/sink"
	"nrtric/policy/internal/source"
)

type Loop struct {
	Source   source.Influx
	Service  service.Service
	Sink     sink.Sink
	Interval time.Duration
}

func (l Loop) Run(ctx context.Context) {
	tick := time.NewTicker(l.Interval)
	defer tick.Stop()
	l.once(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			l.once(ctx)
		}
	}
}

func (l Loop) once(ctx context.Context) {
	samples, err := l.Source.Read(ctx)
	if err != nil {
		log.Printf("influx read: %s", err)
		return
	}
	policies, err := l.Service.Decide(samples)
	if err != nil {
		log.Printf("service %s: %s", l.Service.Name(), err)
		return
	}
	log.Printf("service %s samples=%d policies=%d", l.Service.Name(), len(samples), len(policies))
	for _, policy := range policies {
		if policy.Service == "" {
			policy.Service = l.Service.Name()
		}
		if err := l.Sink.Apply(ctx, policy); err != nil {
			log.Printf("sink policy cell=%s action=%s: %s", policy.CellID, policy.Action, err)
		}
	}
}
