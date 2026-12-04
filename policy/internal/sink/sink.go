package sink

import (
	"context"
	"fmt"

	"nrtric/policy/internal/model"
)

// Sink delivers one policy. The CCC client is one sink. A service does not
// open that connection itself.
type Sink interface {
	Apply(ctx context.Context, policy model.Policy) error
}

type Builder func(target string) (Sink, error)

var builders = map[string]Builder{}

func Register(name string, build Builder) {
	builders[name] = build
}

func New(name, target string) (Sink, error) {
	build, ok := builders[name]
	if !ok {
		return nil, fmt.Errorf("unknown sink %q", name)
	}
	return build(target)
}
