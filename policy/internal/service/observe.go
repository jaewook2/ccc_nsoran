package service

import "nrtric/policy/internal/model"

// observe is the unspecialized service. It keeps the samples available to the
// loop and emits no policy.
type observe struct{}

func (observe) Name() string { return "observe" }

func (observe) Decide(samples []model.Sample) ([]model.Policy, error) {
	return nil, nil
}

func init() {
	Register("observe", func() Service { return observe{} })
}
