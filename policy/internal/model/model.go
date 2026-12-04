package model

import "time"

// Sample is one measurement at one timestamp. Field values stay strings
// because KPIMON writes whatever keys the E2 indication contained.
type Sample struct {
	Measurement string
	Time        time.Time
	CellID      string
	Fields      map[string]string
}

// Policy is the decision a service asks a sink to deliver.
// The core does not interpret Action or Params. A service specialization does.
type Policy struct {
	Service string
	CellID  string
	Action  string
	Params  map[string]string
}
