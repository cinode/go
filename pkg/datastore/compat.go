/*
Copyright © 2026 Bartłomiej Święcki (byo)

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package datastore

import (
	"bytes"
	"context"
	"io"

	"github.com/cinode/go-core/public/blob"
	coredatastore "github.com/cinode/go-core/public/datastore"
)

// ToCore returns a *github.com/cinode/go-core/public/datastore.DS for ds.
//
// If ds is already the core struct *coredatastore.DS (not just a legacy DS),
// it is returned directly.
// Otherwise, ds is adapted as a StorageBackend and wrapped in a core DS
// so callers always get full public-layer validation.
//
// Deprecated: pass *github.com/cinode/go-core/public/datastore.DS directly instead.
func ToCore(ds DS) *coredatastore.DS {
	if core, ok := ds.(*coredatastore.DS); ok {
		return core
	}
	return coredatastore.New(&dsBackendAdapter{ds: ds})
}

type dsBackendAdapter struct {
	ds DS
}

var _ coredatastore.StorageBackend = (*dsBackendAdapter)(nil)

func (a *dsBackendAdapter) Kind() string    { return a.ds.Kind() }
func (a *dsBackendAdapter) Address() string { return a.ds.Address() }

func (a *dsBackendAdapter) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	return a.ds.Open(ctx, name)
}

func (a *dsBackendAdapter) OpenWriteStream(
	ctx context.Context,
	name *blob.Name,
) (coredatastore.WriteCloseCanceller, error) {
	return &dsWriteAdapter{
		ctx:  ctx,
		ds:   a.ds,
		name: name,
	}, nil
}

func (a *dsBackendAdapter) Exists(ctx context.Context, name *blob.Name) (bool, error) {
	return a.ds.Exists(ctx, name)
}

func (a *dsBackendAdapter) Delete(ctx context.Context, name *blob.Name) error {
	return a.ds.Delete(ctx, name)
}

type dsWriteAdapter struct {
	ctx      context.Context
	ds       DS
	name     *blob.Name
	buf      bytes.Buffer
	finished bool
}

func (w *dsWriteAdapter) Write(p []byte) (int, error) {
	if w.finished {
		return 0, errStreamFinished
	}
	return w.buf.Write(p)
}

func (w *dsWriteAdapter) Close() error {
	if w.finished {
		return errStreamFinished
	}
	w.finished = true
	return w.ds.Update(w.ctx, w.name, bytes.NewReader(w.buf.Bytes()))
}

func (w *dsWriteAdapter) Cancel() {
	if w.finished {
		return
	}
	w.finished = true
	w.buf.Reset()
}
