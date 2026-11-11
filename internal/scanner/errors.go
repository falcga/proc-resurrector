// Package scanner reads process information from /proc (or a compatible tree).
package scanner

import "errors"

var (
	ErrProcessGone  = errors.New("process gone")
	ErrPermission   = errors.New("permission denied")
	ErrRaceClosedFD = errors.New("fd closed during scan")

	// Заглушка для фаз 3,5,6,7 (sockets/mapfiles/rotation/s3/reload).
	errNotImplemented = errors.New("not implemented")
)
