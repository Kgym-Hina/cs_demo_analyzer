package parser

import (
	"fmt"
	"time"
)

const (
	DefaultWindowSeconds         = 10
	DefaultSampleIntervalSeconds = 1
	MinWindowSeconds             = 5
	MaxWindowSeconds             = 30
	MinSampleIntervalSeconds     = 1
	MaxSampleIntervalSeconds     = 5
)

// Options controls how the demo timeline is sampled and grouped.
type Options struct {
	WindowSeconds         int `json:"window_seconds"`
	SampleIntervalSeconds int `json:"sample_interval_seconds"`
}

// DefaultOptions returns the CLI defaults used by the MVP.
func DefaultOptions() Options {
	return Options{
		WindowSeconds:         DefaultWindowSeconds,
		SampleIntervalSeconds: DefaultSampleIntervalSeconds,
	}
}

func (o Options) Validate() error {
	if o.WindowSeconds < MinWindowSeconds || o.WindowSeconds > MaxWindowSeconds {
		return fmt.Errorf("window seconds must be between %d and %d", MinWindowSeconds, MaxWindowSeconds)
	}
	if o.SampleIntervalSeconds < MinSampleIntervalSeconds || o.SampleIntervalSeconds > MaxSampleIntervalSeconds {
		return fmt.Errorf("sample interval seconds must be between %d and %d", MinSampleIntervalSeconds, MaxSampleIntervalSeconds)
	}
	return nil
}

func (o Options) sampleInterval() time.Duration {
	return time.Duration(o.SampleIntervalSeconds) * time.Second
}
