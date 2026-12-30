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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/datastore"
	"github.com/cinode/go-core/public/datastore/conformance"
	"github.com/cinode/go-core/testvectors"
	"github.com/cinode/go/pkg/datastore/testutils"
	"github.com/stretchr/testify/require"
)

func TestWebConnectorInvalidUrl(t *testing.T) {
	_, err := FromWeb("://bad.url")
	require.IsType(t, &url.Error{}, err)

	c, err := FromWeb("httpz://bad.url")
	require.NoError(t, err)

	_, err = c.Open(t.Context(), testutils.EmptyBlobNameStatic)
	require.IsType(t, &url.Error{}, err)

	_, err = c.Exists(t.Context(), testutils.EmptyBlobNameStatic)
	require.IsType(t, &url.Error{}, err)

	err = c.Delete(t.Context(), testutils.EmptyBlobNameStatic)
	require.IsType(t, &url.Error{}, err)

	err = c.Update(t.Context(), testutils.EmptyBlobNameStatic, bytes.NewBuffer(nil))
	require.IsType(t, &url.Error{}, err)
}

func TestWebConnectorInvalidContext(t *testing.T) {
	var nilCtx context.Context

	c, err := FromWeb("http://datastore.local")
	require.NoError(t, err)

	for _, b := range testvectors.DatastoreBlobs {
		t.Run(b.Name.String(), func(t *testing.T) {
			name := b.Name

			_, err = c.Open(nilCtx, name)
			require.ErrorContains(t, err, "nil Context")

			err = c.Update(nilCtx, name, bytes.NewReader(b.Data))
			require.ErrorContains(t, err, "nil Context")

			_, err = c.Exists(nilCtx, name)
			require.ErrorContains(t, err, "nil Context")

			err = c.Delete(nilCtx, name)
			require.ErrorContains(t, err, "nil Context")
		})
	}
}

func TestWebConnectorServerSideError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Error", http.StatusInternalServerError)
	}))
	defer server.Close()

	c, err := FromWeb(server.URL + "/")
	require.NoError(t, err)

	for _, b := range testvectors.DatastoreBlobs {
		t.Run(b.Name.String(), func(t *testing.T) {
			name := b.Name

			_, err = c.Open(t.Context(), name)
			require.ErrorIs(t, err, ErrWebConnectionError)

			_, err = c.Exists(t.Context(), name)
			require.ErrorIs(t, err, ErrWebConnectionError)

			err = c.Delete(t.Context(), name)
			require.ErrorIs(t, err, ErrWebConnectionError)

			err = c.Update(t.Context(), name, bytes.NewReader(b.Data))
			require.ErrorIs(t, err, ErrWebConnectionError)
		})
	}
}

func TestWebConnectorDetectInvalidBlobRead(t *testing.T) {
	// Test web interface and web connector
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, I should not be here!"))
	}))
	defer server.Close()

	ds2, err := FromWeb(server.URL + "/")
	require.NoError(t, err)

	for _, name := range testutils.EmptyBlobNamesOfAllTypes {
		t.Run(fmt.Sprint(name.Type()), func(t *testing.T) {
			rc, err := ds2.Open(t.Context(), name)
			if err != nil {
				// Either Open or Read could return an error
				require.ErrorIs(t, err, blobtypes.ErrValidationFailed)
				return
			}

			_, err = io.ReadAll(rc)
			require.ErrorIs(t, err, blobtypes.ErrValidationFailed)

			err = rc.Close()
			require.NoError(t, err)
		})
	}
}

func TestWebConnectorInvalidErrorCode(t *testing.T) {
	// Test web interface and web connector
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&webErrResponse{
			Code: "SOME_UNKNOWN_CODE",
		})
	}))
	defer server.Close()

	ds2, err := FromWeb(server.URL + "/")
	require.NoError(t, err)

	for _, name := range testutils.EmptyBlobNamesOfAllTypes {
		t.Run(fmt.Sprint(name.Type()), func(t *testing.T) {
			_, err = ds2.Open(t.Context(), testutils.EmptyBlobNameStatic)
			require.ErrorIs(t, err, ErrWebConnectionError)
		})
	}
}

func TestWebConnectorOptions(t *testing.T) {
	t.Run("http client", func(t *testing.T) {
		cl := &http.Client{}
		st, err := newStorageWeb("http://test.local/", WebOptionHTTPClient(cl))
		require.NoError(t, err)
		require.Equal(t, cl, st.client)
	})

	t.Run("customize request", func(t *testing.T) {
		testErr := errors.New("test error")
		f := func(r *http.Request) error { return testErr }
		ds, err := FromWeb("http://test.local/", WebOptionCustomizeRequest(f))
		require.NoError(t, err)
		for _, b := range testvectors.DatastoreBlobs {
			err = ds.Update(t.Context(), b.Name, bytes.NewReader(b.Data))
			require.ErrorIs(t, err, testErr)
		}
	})
}

// rawWebServer exposes a storage backend without validating the data. The storage backend
// suite writes data that does not match blob names, WebInterface would reject it.
func rawWebServer(t *testing.T) string {
	st := datastore.NewMemoryStorageBackend()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sendErr := func(err error) {
			if errors.Is(err, datastore.ErrNotFound) {
				http.NotFound(w, r)
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(&webErrResponse{Code: webErrToCode(err), Message: err.Error()})
		}

		name, err := blob.NameFromString(r.URL.Path[1:])
		if err != nil {
			sendErr(err)
			return
		}

		switch r.Method {
		case http.MethodGet:
			rc, err := st.OpenReadStream(r.Context(), name)
			if err != nil {
				sendErr(err)
				return
			}
			defer rc.Close()
			io.Copy(w, rc)

		case http.MethodPut:
			ws, err := st.OpenWriteStream(r.Context(), name)
			if err != nil {
				sendErr(err)
				return
			}
			if _, err := io.Copy(ws, r.Body); err != nil {
				ws.Cancel()
				sendErr(err)
				return
			}
			if err := ws.Close(); err != nil {
				sendErr(err)
			}

		case http.MethodHead:
			exists, err := st.Exists(r.Context(), name)
			if err != nil || !exists {
				sendErr(datastore.ErrNotFound)
			}

		case http.MethodDelete:
			if err := st.Delete(r.Context(), name); err != nil {
				sendErr(err)
			}
		}
	}))
	t.Cleanup(server.Close)
	return server.URL + "/"
}

func TestWebConnectorStorageBackend(t *testing.T) {
	conformance.RunStorageBackendTests(t, func(t *testing.T) datastore.StorageBackend {
		st, err := newStorageWeb(rawWebServer(t))
		require.NoError(t, err)
		return st
	})
}

// Invalid data is rejected by the client before it is sent, use the backend
// directly to ensure that errors detected by the server are recognized
func TestWebConnectorServerErrorCodes(t *testing.T) {
	server := httptest.NewServer(WebInterface(datastore.InMemory()))
	defer server.Close()

	st, err := newStorageWeb(server.URL + "/")
	require.NoError(t, err)

	unknownType, err := blob.NameFromHashAndType(make([]byte, 32), blob.NewType(0xFF))
	require.NoError(t, err)

	upload := func(name *blob.Name) error {
		w, err := st.OpenWriteStream(t.Context(), name)
		require.NoError(t, err)
		_, err = w.Write([]byte("invalid"))
		require.NoError(t, err)
		return w.Close()
	}

	for _, name := range testutils.EmptyBlobNamesOfAllTypes {
		require.ErrorIs(t, upload(name), blobtypes.ErrValidationFailed)
	}
	require.ErrorIs(t, upload(unknownType), blobtypes.ErrUnknownBlobType)

	_, err = st.OpenReadStream(t.Context(), unknownType)
	require.ErrorIs(t, err, blobtypes.ErrUnknownBlobType)
}

func TestWebConnectorUploadInProgress(t *testing.T) {
	backend := datastore.NewMemoryStorageBackend()
	server := httptest.NewServer(WebInterface(datastore.New(backend)))
	defer server.Close()

	ds, err := FromWeb(server.URL + "/")
	require.NoError(t, err)

	for _, b := range testvectors.DatastoreBlobs {
		w, err := backend.OpenWriteStream(t.Context(), b.Name)
		require.NoError(t, err)

		err = ds.Update(t.Context(), b.Name, bytes.NewReader(b.Data))
		require.ErrorIs(t, err, datastore.ErrUploadInProgress)

		w.Cancel()
		require.NoError(t, ds.Update(t.Context(), b.Name, bytes.NewReader(b.Data)))
	}
}

// Invalid data must be rejected locally, without sending it to the server
func TestWebConnectorInvalidDataNotSent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			t.Error("unexpected upload")
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	ds, err := FromWeb(server.URL + "/")
	require.NoError(t, err)

	for _, b := range testvectors.DatastoreBlobs {
		data := append(bytes.Clone(b.Data), 0x01)
		err = ds.Update(t.Context(), b.Name, bytes.NewReader(data))
		require.ErrorIs(t, err, blobtypes.ErrValidationFailed)
	}
}
