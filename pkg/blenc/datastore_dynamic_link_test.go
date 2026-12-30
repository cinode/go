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

package blenc

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/datastore"
	"github.com/stretchr/testify/require"
)

// storageWrapper allows injecting failures below the validating datastore
type storageWrapper struct {
	datastore.StorageBackend
	openFn  func(ctx context.Context, name *blob.Name) (io.ReadCloser, error)
	writeFn func(ctx context.Context, name *blob.Name) (datastore.WriteCloseCanceller, error)
}

func (w *storageWrapper) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	if w.openFn != nil {
		return w.openFn(ctx, name)
	}
	return w.StorageBackend.OpenReadStream(ctx, name)
}

func (w *storageWrapper) OpenWriteStream(
	ctx context.Context,
	name *blob.Name,
) (datastore.WriteCloseCanceller, error) {
	if w.writeFn != nil {
		return w.writeFn(ctx, name)
	}
	return w.StorageBackend.OpenWriteStream(ctx, name)
}

type closeFunc struct {
	io.Reader
	closeFn func() error
}

func (c *closeFunc) Close() error { return c.closeFn() }

func TestDynamicLinkErrors(t *testing.T) {
	stw := storageWrapper{StorageBackend: datastore.NewMemoryStorageBackend()}
	be := FromDatastore(datastore.New(&stw))

	bn, key, _, err := be.Create(
		t.Context(),
		blobtypes.Dynamic,
		strings.NewReader("Hello world!"),
	)
	require.NoError(t, err)

	t.Run("handle error while opening blob", func(t *testing.T) {
		injectedErr := errors.New("test")
		stw.openFn = func(ctx context.Context, name *blob.Name) (io.ReadCloser, error) { return nil, injectedErr }

		rc, err := be.Open(t.Context(), bn, key)
		require.ErrorIs(t, err, injectedErr)
		require.Nil(t, rc)
	})

	t.Run("handle blob read errors", func(t *testing.T) {
		injectedErr := errors.New("test")

		for i := 0; ; i++ {
			closed := false
			dataLen := 0

			t.Run(fmt.Sprintf("error at byte %d", i), func(t *testing.T) {
				stw.openFn = func(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
					origRC, err := stw.StorageBackend.OpenReadStream(ctx, name)
					require.NoError(t, err)

					data, err := io.ReadAll(origRC)
					require.NoError(t, err)

					dataLen = len(data) // store to figure out when to break

					err = origRC.Close()
					require.NoError(t, err)

					return &closeFunc{
						Reader:  io.MultiReader(bytes.NewReader(data[:i]), iotest.ErrReader(injectedErr)),
						closeFn: func() error { closed = true; return nil },
					}, nil
				}

				rc, err := be.Open(t.Context(), bn, key)
				require.ErrorIs(t, err, injectedErr)
				require.Nil(t, rc)
				require.True(t, closed)
			})

			if i >= dataLen {
				break
			}
		}

		stw.openFn = nil
	})

	t.Run("fail to create dynamic link key pair", func(t *testing.T) {
		injectedErr := errors.New("test")

		be.(*beDatastore).rand = iotest.ErrReader(injectedErr)

		bn, key, ai, err := be.Create(
			t.Context(),
			blobtypes.Dynamic,
			bytes.NewReader(nil),
		)
		require.ErrorIs(t, err, injectedErr)
		require.Empty(t, bn)
		require.Empty(t, key)
		require.Empty(t, ai)

		be.(*beDatastore).rand = rand.Reader
	})

	t.Run("fail to store new dynamic link blob", func(t *testing.T) {
		injectedErr := errors.New("test")

		stw.writeFn = func(ctx context.Context, name *blob.Name) (datastore.WriteCloseCanceller, error) {
			return nil, injectedErr
		}

		bn, key, ai, err := be.Create(
			t.Context(),
			blobtypes.Dynamic,
			bytes.NewReader(nil),
		)
		require.ErrorIs(t, err, injectedErr)
		require.Empty(t, bn)
		require.Empty(t, key)
		require.Empty(t, ai)

		stw.writeFn = nil
	})

	t.Run("fail to update new dynamic link blob", func(t *testing.T) {
		injectedErr := errors.New("test")

		bn, key, ai, err := be.Create(
			t.Context(),
			blobtypes.Dynamic,
			bytes.NewReader(nil),
		)
		require.NoError(t, err)

		stw.writeFn = func(ctx context.Context, name *blob.Name) (datastore.WriteCloseCanceller, error) {
			return nil, injectedErr
		}

		err = be.Update(
			t.Context(),
			bn,
			ai,
			key,
			bytes.NewReader(nil),
		)
		require.ErrorIs(t, err, injectedErr)

		stw.writeFn = nil
	})
}
