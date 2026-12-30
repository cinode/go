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
	"net/http/httptest"
	"testing"

	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/blobtypes/staticpublic"
	"github.com/cinode/go-core/public/datastore"
	"github.com/stretchr/testify/require"
)

// requireValidatingDatastore ensures the datastore rejects a blob that
// does not match its name and does not store it
func requireValidatingDatastore(t *testing.T, ds *datastore.DS) {
	t.Helper()
	data := []byte("Hello world")
	name := staticpublic.NameFromData(data)
	err := ds.Update(t.Context(), name, bytes.NewReader([]byte("Hello world!")))
	require.ErrorIs(t, err, blobtypes.ErrValidationFailed)

	exists, err := ds.Exists(t.Context(), name)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestDatastoreAddress(t *testing.T) {
	server := httptest.NewServer(WebInterface(datastore.InMemory()))
	t.Cleanup(server.Close)

	for _, d := range []struct {
		create func(t *testing.T) (*datastore.DS, error)
		name   string
	}{
		{func(t *testing.T) (*datastore.DS, error) { return InFileSystem(t.TempDir()) }, "InFileSystem"},
		{func(t *testing.T) (*datastore.DS, error) { return InRawFileSystem(t.TempDir()) }, "InRawFileSystem"},
		{func(t *testing.T) (*datastore.DS, error) { return datastore.InMemory(), nil }, "InMemory"},
		{func(t *testing.T) (*datastore.DS, error) { return FromWeb(server.URL + "/") }, "FromWeb"},
	} {
		t.Run(d.name, func(t *testing.T) {
			ds, err := d.create(t)
			require.NoError(t, err)

			// The address format is checked by the conformance suites,
			// the address can be used to open the same datastore again
			ds2, err := FromLocation(ds.Address())
			require.NoError(t, err)
			require.Equal(t, ds.Kind(), ds2.Kind())
			require.Equal(t, ds.Address(), ds2.Address())
		})
	}
}

func TestNewFromLocation(t *testing.T) {
	for _, d := range []struct {
		expectedKind string
		location     string
		remote       bool
	}{
		{location: "file://" + t.TempDir(), expectedKind: "FileSystem"},
		{location: "file-raw://" + t.TempDir(), expectedKind: "RawFileSystem"},
		{location: "memory://", expectedKind: "Memory"},
		{location: "http://some.domain.com", expectedKind: "Web", remote: true},
		{location: "https://some.domain.com", expectedKind: "Web", remote: true},
		{location: t.TempDir(), expectedKind: "FileSystem"},
	} {
		t.Run(d.location, func(t *testing.T) {
			ds, err := FromLocation(d.location)
			require.NoError(t, err)
			if !d.remote {
				requireValidatingDatastore(t, ds)
			}
			require.Equal(t, d.expectedKind, ds.Kind())

			backend, err := BackendFromLocation(d.location)
			require.NoError(t, err)
			require.Equal(t, d.expectedKind, backend.Kind())
		})
	}

	t.Run("invalid memory location", func(t *testing.T) {
		ds, err := FromLocation("memory://some-invalid-parameter")
		require.ErrorIs(t, err, ErrInvalidMemoryLocation)
		require.Nil(t, ds)
	})

	t.Run("invalid locations", func(t *testing.T) {
		for _, location := range []string{
			"file://\x00",
			"file-raw://\x00",
			"http://bad host",
			"\x00",
		} {
			ds, err := FromLocation(location)
			require.Error(t, err)
			require.Nil(t, ds)

			backend, err := BackendFromLocation(location)
			require.Error(t, err)
			require.Nil(t, backend)
		}
	})
}
