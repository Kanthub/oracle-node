package types

import "errors"

var (
	errNotEnoughSignNode = errors.New("not enough available nodes to sign")
	errNotEnoughSignal   = errors.New("not enough available nodes to signal")
)
