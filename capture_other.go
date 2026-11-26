//go:build !linux && !darwin && !windows && !plan9 && !freebsd && !openbsd && !netbsd

package gocam

import (
	"context"
	"errors"
)

// ErrNoCamera: gocam has no camera backend on this system (FreeBSD, the
// other BSDs, illumos): the program goes on without video.
var ErrNoCamera = errors.New("gocam: no camera support on this system")

// StartStream fails here: there is no backend for this system yet.
func StartStream(ctx context.Context) (<-chan Frame, error) {
	return nil, ErrNoCamera
}
