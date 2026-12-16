package opts

import "super-sub/internal/profile"

// ProduceOptions configures how a Producer renders the output.
type ProduceOptions struct {
	ListOnly bool
	Profile  *profile.ResolvedProfile
}
