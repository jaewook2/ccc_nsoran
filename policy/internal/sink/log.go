package sink

import (
	"context"
	"log"

	"nrtric/policy/internal/model"
)

type logSink struct{}

func (logSink) Apply(ctx context.Context, policy model.Policy) error {
	log.Printf("policy service=%s cell=%s action=%s params=%v", policy.Service, policy.CellID, policy.Action, policy.Params)
	return nil
}

func init() {
	Register("log", func(string) (Sink, error) { return logSink{}, nil })
}
