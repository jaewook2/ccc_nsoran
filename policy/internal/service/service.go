package service

import (
	"fmt"

	"nrtric/policy/internal/model"
)

// Service turns the latest samples into policies. A specialization is a new
// implementation registered with Register. The core loop does not know which
// service is running.
type Service interface {
	Name() string
	Decide(samples []model.Sample) ([]model.Policy, error)
}

var builders = map[string]func() Service{}

func Register(name string, build func() Service) {
	builders[name] = build
}

func New(name string) (Service, error) {
	build, ok := builders[name]
	if !ok {
		return nil, fmt.Errorf("unknown service %q", name)
	}
	return build(), nil
}
