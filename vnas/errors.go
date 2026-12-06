package vnas

import (
	"errors"

	"github.com/ryansavara/go-vatsim-data-parser/internal/httpclient"
)

type HTTPError = httpclient.StatusError

var (
	// ErrStatus is wrapped by every HTTPError.
	ErrStatus = httpclient.ErrStatus

	// ErrInvalidConfig wraps unusable client or watcher configuration, such as a
	// polling interval below MinWatchInterval.
	ErrInvalidConfig = errors.New("vnas: invalid configuration")
)

// IsStatus reports whether err is an HTTPError with one of the given status
// codes. With no codes it reports whether err is any HTTPError.
func IsStatus(err error, codes ...int) bool { return httpclient.IsStatus(err, codes...) }
