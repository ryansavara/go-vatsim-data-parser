package vatsim

import (
	"errors"

	"github.com/ryansavara/go-vatsim-data-parser/internal/httpclient"
)

type HTTPError = httpclient.StatusError

// ErrStatus is wrapped by every HTTPError.
var ErrStatus = httpclient.ErrStatus

var (
	// ErrUserNotFound means the slurper returned an empty body: the user has no
	// connections on the network.
	ErrUserNotFound = errors.New("vatsim: slurper user not found")

	// ErrMalformedConnection wraps slurper responses that cannot be read as
	// CSV rows of the documented shape.
	ErrMalformedConnection = errors.New("vatsim: malformed slurper connection")

	// ErrInvalidValue wraps fields that parsed but carry an impossible value,
	// such as a negative CID or a coordinate off the planet.
	ErrInvalidValue = errors.New("vatsim: invalid value")

	// ErrInvalidConfig wraps unusable client or watcher configuration, such as a
	// polling interval below MinWatchInterval.
	ErrInvalidConfig = errors.New("vatsim: invalid configuration")
)

// IsStatus reports whether err is an HTTPError with one of the given status
// codes. With no codes it reports whether err is any HTTPError.
func IsStatus(err error, codes ...int) bool { return httpclient.IsStatus(err, codes...) }
