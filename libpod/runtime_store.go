//go:build !remote

package libpod

import (
	"go.podman.io/storage"
)

// Exposes the underlying containers/storage store.
func (r *Runtime) Store() storage.Store {
	return r.store
}
