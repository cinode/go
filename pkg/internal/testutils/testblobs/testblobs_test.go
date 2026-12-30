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

package testblobs_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cinode/go-core/public/datastore"
	dsimpl "github.com/cinode/go/pkg/datastore"
	"github.com/cinode/go/pkg/internal/testutils/testblobs"
	"github.com/stretchr/testify/require"
)

func TestPutGet(t *testing.T) {
	var username, password string
	ds := dsimpl.WebInterface(datastore.InMemory())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, _ = r.BasicAuth()
		ds.ServeHTTP(w, r)
	}))
	defer server.Close()

	blob := testblobs.DynamicLink

	_, err := blob.Get(server.URL)
	require.ErrorContains(t, err, "404")

	require.NoError(t, blob.Put(server.URL))
	require.Empty(t, username)

	require.NoError(t, blob.PutWithAuth(server.URL, "user", "pass"))
	require.Equal(t, "user", username)
	require.Equal(t, "pass", password)

	data, err := blob.Get(server.URL)
	require.NoError(t, err)
	require.Equal(t, blob.UpdateDataset, data)

	blob.UpdateDataset = []byte("invalid")
	require.ErrorContains(t, blob.Put(server.URL), "VALIDATION_FAILED")
}

func TestConnectionErrors(t *testing.T) {
	truncated := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
	}))
	defer truncated.Close()

	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()

	for name, url := range map[string]string{
		"invalid url":        "://",
		"closed server":      closed.URL,
		"truncated response": truncated.URL,
	} {
		t.Run(name, func(t *testing.T) {
			require.Error(t, testblobs.DynamicLink.Put(url))
			_, err := testblobs.DynamicLink.Get(url)
			require.Error(t, err)
		})
	}
}

func TestEntrypoint(t *testing.T) {
	ep := testblobs.DynamicLink.Entrypoint()
	require.True(t, ep.IsLink())
	require.True(t, testblobs.DynamicLink.BlobName.Equal(ep.BlobName()))
}
