package engine

// InterventionEvent defines a deterministic time- or threshold-triggered
// parameter change applied inside Step without heap allocation.
type InterventionEvent struct {
	TimeS        float64 `json:"time_s"`
	EndTimeS     float64 `json:"end_time_s,omitempty"`
	TriggerATPLt float64 `json:"trigger_atp_lt,omitempty"`
	Mode         string  `json:"mode"` // "step", "ramp", "pulse"
	PeriodS      float64 `json:"period_s,omitempty"`
	DutyCycle    float64 `json:"duty_cycle,omitempty"`
	TargetKey    string  `json:"target_key"`
	Value        float64 `json:"value"`
	OffValue     float64 `json:"off_value,omitempty"`
	Label        string  `json:"label,omitempty"`
}

// EventMarker records a perturbation or scheduled intervention on the timeline.
type EventMarker struct {
	Time  float64 `json:"time"`
	Step  int64   `json:"step"`
	Label string  `json:"label"`
	Kind  string  `json:"kind"` // "laser", "tetanus", "dose", "schedule"
}
