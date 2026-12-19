package store

// Updates is what this device remembers about updates.
type Updates struct {
	// Skipped is the release a person left for an older one. qfiles does not offer it again by itself, only a newer one.
	Skipped string `yaml:"skipped_release,omitempty"`
}

var updatesFormat = format[Updates]{defaults: func() Updates { return Updates{} }}
