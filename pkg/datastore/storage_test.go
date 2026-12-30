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
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes/staticpublic"
	"github.com/cinode/go-core/public/datastore"
	"github.com/cinode/go-core/public/datastore/conformance"
	"github.com/cinode/go/pkg/datastore/testutils"
	"github.com/stretchr/testify/require"
)

func newTestRawFS(t *testing.T) *rawFileSystem {
	st, err := newStorageRawFilesystem(t.TempDir())
	require.NoError(t, err)
	return st
}

func TestStorageBackends(t *testing.T) {
	for _, tc := range []struct {
		newStorage func(t *testing.T) datastore.StorageBackend
		// tempFile returns the temporary file of a blob being written
		tempFile func(st datastore.StorageBackend, name *blob.Name) string
		name     string
	}{
		{
			newStorage: func(t *testing.T) datastore.StorageBackend { return temporaryFS(t) },
			tempFile: func(st datastore.StorageBackend, name *blob.Name) string {
				return st.(*fileSystem).getFileName(name, fsSuffixUpload)
			},
			name: "FileSystem",
		},
		{
			newStorage: func(t *testing.T) datastore.StorageBackend { return newTestRawFS(t) },
			tempFile: func(st datastore.StorageBackend, name *blob.Name) string {
				return filepath.Join(st.(*rawFileSystem).path, rawTempFilePrefix+name.String())
			},
			name: "RawFileSystem",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conformance.RunStorageBackendTests(t, tc.newStorage)
		})

		// Close failures are caused by removing the temporary file of the
		// write in progress, that depends on the backend internals thus
		// those tests are not a part of the conformance suite
		t.Run(tc.name+"/CloseFailure", func(t *testing.T) {
			testFailedClose(t, tc.newStorage, tc.tempFile)
		})
	}
}

func TestRawFileSystemExistsFailure(t *testing.T) {
	st := newTestRawFS(t)

	// Null byte is not allowed in paths on any system
	st.path += "\x00"

	_, err := st.Exists(t.Context(), testutils.EmptyBlobNameStatic)
	require.Error(t, err)
}

func TestRawFileSystemOpenWriteStreamFailure(t *testing.T) {
	st := newTestRawFS(t)

	// The storage directory is gone
	require.NoError(t, os.Remove(st.path))

	w, err := st.OpenWriteStream(t.Context(), testutils.EmptyBlobNameStatic)
	require.Error(t, err)
	require.NotErrorIs(t, err, datastore.ErrUploadInProgress)
	require.Nil(t, w)
}

func sbRead(t *testing.T, st datastore.StorageBackend, name *blob.Name) []byte {
	t.Helper()
	r, err := st.OpenReadStream(t.Context(), name)
	require.NoError(t, err)
	data, err := io.ReadAll(r)
	require.NoError(t, err)
	require.NoError(t, r.Close())
	return data
}

func sbWrite(t *testing.T, st datastore.StorageBackend, name *blob.Name, data string) {
	t.Helper()
	w, err := st.OpenWriteStream(t.Context(), name)
	require.NoError(t, err)
	_, err = w.Write([]byte(data))
	require.NoError(t, err)
	require.NoError(t, w.Close())
}

// requireNotFound ensures that the blob does not exist
func requireNotFound(t *testing.T, st datastore.StorageBackend, name *blob.Name) {
	t.Helper()
	exists, err := st.Exists(t.Context(), name)
	require.NoError(t, err)
	require.False(t, exists)
	r, err := st.OpenReadStream(t.Context(), name)
	require.ErrorIs(t, err, datastore.ErrNotFound)
	require.Nil(t, r)
}

// testFailedClose checks rules 2 and 3 of the write stream contract for
// a failed Close: the content is never inconsistent and the failed Close
// alone finishes the stream. Close fails because the temporary file of the
// write was removed (e.g. by someone else) before the commit.
func testFailedClose(
	t *testing.T,
	newStorage func(t *testing.T) datastore.StorageBackend,
	tempFile func(st datastore.StorageBackend, name *blob.Name) string,
) {
	t.Run("new blob", func(t *testing.T) {
		st := newStorage(t)
		name := staticpublic.NameFromData([]byte("failed close"))

		w1, err := st.OpenWriteStream(t.Context(), name)
		require.NoError(t, err)
		_, err = w1.Write([]byte("data"))
		require.NoError(t, err)

		require.NoError(t, os.Remove(tempFile(st, name)))
		require.Error(t, w1.Close())
		requireNotFound(t, st, name)

		// The failed Close alone must finish the stream - no Cancel call needed
		w2, err := st.OpenWriteStream(t.Context(), name)
		require.NoError(t, err)
		_, err = w2.Write([]byte("data2"))
		require.NoError(t, err)

		// Late Cancel of the failed stream must not affect the newer one
		w1.Cancel()
		requireNotFound(t, st, name)
		w3, err := st.OpenWriteStream(t.Context(), name)
		require.ErrorIs(t, err, datastore.ErrUploadInProgress)
		require.Nil(t, w3)

		require.NoError(t, w2.Close())
		require.Equal(t, []byte("data2"), sbRead(t, st, name))
	})

	t.Run("existing blob", func(t *testing.T) {
		st := newStorage(t)
		name := staticpublic.NameFromData([]byte("failed close previous content"))
		sbWrite(t, st, name, "old")

		w, err := st.OpenWriteStream(t.Context(), name)
		require.NoError(t, err)
		_, err = w.Write([]byte("new"))
		require.NoError(t, err)

		require.NoError(t, os.Remove(tempFile(st, name)))
		require.Error(t, w.Close())

		// The old content is kept
		content := sbRead(t, st, name)
		require.Equal(t, []byte("old"), content)

		// Late Cancel does not change the outcome
		w.Cancel()
		require.Equal(t, content, sbRead(t, st, name))
	})
}
