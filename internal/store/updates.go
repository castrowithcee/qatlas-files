package store

// Updates is what this device remembers about updates.
type Updates struct {
	// Skipped is the release a person left for an older one. qfiles does not offer it again by itself, only a newer one.
	Skipped string `yaml:"skipped_release,omitempty"`
	// Channel says which releases qfiles looks for. It is a plain string so that an unknown value means stable
	// instead of making the whole file unreadable.
	Channel string `yaml:"update_channel,omitempty"`
}

// The values of Updates.Channel. Anything else, also nothing, is ChannelStable.
const (
	ChannelStable           = "stable"
	ChannelReleaseCandidate = "release-candidate"
)

// ReleaseCandidates reports whether qfiles looks for release candidates besides the stable releases.
func (u Updates) ReleaseCandidates() bool { return u.Channel == ChannelReleaseCandidate }

var updatesFormat = format[Updates]{defaults: func() Updates { return Updates{} }}
