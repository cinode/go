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

package cinodewebproxy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/datastore"
	"github.com/cinode/go-core/shared/base58"
	"github.com/cinode/go/pkg/blenc"
	"github.com/cinode/go/pkg/cinodefs"
	"github.com/cinode/go/pkg/cinodefs/uploader"
	dsimpl "github.com/cinode/go/pkg/datastore"
	"github.com/cinode/go/pkg/internal/testutils/testblobs"
	"github.com/cinode/go/pkg/internal/utilities/cipherfactory"
	"github.com/cinode/go/pkg/utilities/golang"
	"github.com/stretchr/testify/require"
)

func TestGetConfig(t *testing.T) {
	golang.UnsetTestEnvPrefix(t, "CINODE_")

	t.Run("default config", func(t *testing.T) {
		cfg, err := getConfig()
		require.ErrorContains(t, err, "ENTRYPOINT")
		require.Nil(t, cfg)
	})

	t.Run("default config with entrypoint", func(t *testing.T) {
		t.Setenv("CINODE_ENTRYPOINT", "12345")
		cfg, err := getConfig()
		require.NoError(t, err)
		require.Equal(t, "12345", cfg.entrypoint)
		require.Equal(t, "memory://", cfg.mainDSLocation)
		require.Empty(t, cfg.additionalDSLocations)
		require.Equal(t, 8080, cfg.port)
	})

	t.Run("entrypoint file", func(t *testing.T) {
		t.Run("valid", func(t *testing.T) {
			entrypointFile := filepath.Join(t.TempDir(), "ep.txt")
			err := os.WriteFile(entrypointFile, []byte("54321"), 0o666)
			require.NoError(t, err)

			t.Setenv("CINODE_ENTRYPOINT_FILE", entrypointFile)
			cfg, err := getConfig()
			require.NoError(t, err)
			require.Equal(t, "54321", cfg.entrypoint)
		})
		t.Run("invalid", func(t *testing.T) {
			entrypointFile := filepath.Join(t.TempDir(), "ep.txt")
			t.Setenv("CINODE_ENTRYPOINT_FILE", entrypointFile)
			cfg, err := getConfig()
			require.ErrorContains(t, err, "read")
			require.Nil(t, cfg)
		})
	})

	t.Setenv("CINODE_ENTRYPOINT", "000000")

	t.Run("set main datastore", func(t *testing.T) {
		t.Setenv("CINODE_MAIN_DATASTORE", "testdatastore")
		cfg, err := getConfig()
		require.NoError(t, err)
		require.Equal(t, cfg.mainDSLocation, "testdatastore")
	})

	t.Run("set additional datastores", func(t *testing.T) {
		t.Setenv("CINODE_ADDITIONAL_DATASTORE", "additional")
		t.Setenv("CINODE_ADDITIONAL_DATASTORE_3", "additional3")
		t.Setenv("CINODE_ADDITIONAL_DATASTORE_2", "additional2")
		t.Setenv("CINODE_ADDITIONAL_DATASTORE_1", "additional1")

		cfg, err := getConfig()
		require.NoError(t, err)
		require.Equal(t, cfg.additionalDSLocations, []string{
			"additional",
			"additional1",
			"additional2",
			"additional3",
		})
	})

	t.Run("set listen port", func(t *testing.T) {
		t.Setenv("CINODE_LISTEN_PORT", "12345")
		cfg, err := getConfig()
		require.NoError(t, err)
		require.Equal(t, 12345, cfg.port)
	})

	t.Run("invalid port - not a number", func(t *testing.T) {
		t.Setenv("CINODE_LISTEN_PORT", "123-45")
		_, err := getConfig()
		require.ErrorContains(t, err, "invalid listen port")
	})

	t.Run("invalid port - outside range", func(t *testing.T) {
		t.Setenv("CINODE_LISTEN_PORT", "-1")
		_, err := getConfig()
		require.ErrorContains(t, err, "invalid listen port")
	})
}

func TestWebProxyHandlerInvalidEntrypoint(t *testing.T) {
	n, err := blob.NameFromHashAndType(
		make([]byte, sha256.Size),
		blobtypes.Static,
	)
	require.NoError(t, err)

	key := cipherfactory.NewKeyGenerator(blobtypes.Static).Generate()

	handler := setupCinodeProxy(
		t.Context(),
		datastore.InMemory(),
		[]dsimpl.DS{}, //nolint:staticcheck // setupCinodeProxy takes legacy DS
		cinodefs.EntrypointFromBlobNameAndKey(n, key),
	)

	server := httptest.NewServer(handler)
	defer server.Close()

	t.Run("query invalid entrypoint", func(t *testing.T) {
		resp, err := http.Get(server.URL)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("invalid method", func(t *testing.T) {
		resp, err := http.Post(server.URL, "application/octet-stream", bytes.NewReader(nil))
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	})
}

func TestWebProxyHandlerSimplePage(t *testing.T) {
	ds := datastore.InMemory()
	be := blenc.FromDatastore(ds)

	ep := func() *cinodefs.Entrypoint {
		dir := t.TempDir()

		for name, content := range map[string]string{
			"index.html":     "index",
			"sub/index.html": "sub-index",
		} {
			err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
			require.NoError(t, err)

			err = os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
			require.NoError(t, err)
		}

		fs, err := cinodefs.New(t.Context(), be, cinodefs.NewRootDynamicLink())
		require.NoError(t, err)

		err = uploader.UploadStaticDirectory(
			t.Context(),
			os.DirFS(dir),
			fs,
		)
		require.NoError(t, err)

		err = fs.Flush(t.Context())
		require.NoError(t, err)

		ep, err := fs.RootEntrypoint()
		require.NoError(t, err)
		return ep
	}()

	handler := setupCinodeProxy(t.Context(), ds, []dsimpl.DS{}, ep) //nolint:staticcheck // legacy DS

	server := httptest.NewServer(handler)
	defer server.Close()

	t.Run("get index", func(t *testing.T) {
		resp, err := http.Get(server.URL)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, resp.StatusCode, http.StatusOK)
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, "index", string(data))
	})

	t.Run("get sub-index", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/sub")
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, resp.StatusCode, http.StatusOK)
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, "sub-index", string(data))
	})

	t.Run("get sub-index directly", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/sub/index.html")
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, resp.StatusCode, http.StatusOK)
		data, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.Equal(t, "sub-index", string(data))
	})
}

func TestExecuteWithConfig(t *testing.T) {
	t.Run("invalid main datastore", func(t *testing.T) {
		err := executeWithConfig(t.Context(), &config{
			mainDSLocation: "memory://invalid",
		})
		require.ErrorContains(t, err, "main datastore")
	})

	t.Run("invalid additional datastore", func(t *testing.T) {
		err := executeWithConfig(t.Context(), &config{
			mainDSLocation:        "memory://",
			additionalDSLocations: []string{"memory://", "memory://invalid"},
		})
		require.ErrorContains(t, err, "additional datastores")
	})

	t.Run("invalid entrypoint", func(t *testing.T) {
		err := executeWithConfig(t.Context(), &config{
			mainDSLocation: "memory://",
			entrypoint:     "!@#$",
		})
		require.ErrorContains(t, err, "could not parse")
	})

	t.Run("invalid entrypoint bytes", func(t *testing.T) {
		err := executeWithConfig(t.Context(), &config{
			mainDSLocation: "memory://",
			entrypoint:     base58.Encode([]byte("1234567890")),
		})
		require.ErrorContains(t, err, "could not parse")
	})

	t.Run("successful run", func(t *testing.T) {
		ep := testblobs.DynamicLink.Entrypoint()

		ctx, cancel := context.WithCancel(t.Context())
		go func() {
			time.Sleep(10 * time.Millisecond)
			cancel()
		}()

		err := executeWithConfig(ctx, &config{
			mainDSLocation: "memory://",
			entrypoint:     ep.String(),
		})
		require.NoError(t, err)
	})
}

func TestExecute(t *testing.T) {
	golang.UnsetTestEnvPrefix(t, "CINODE_")

	t.Run("valid configuration", func(t *testing.T) {
		ep := testblobs.DynamicLink.Entrypoint()

		t.Setenv("CINODE_ENTRYPOINT", ep.String())
		t.Setenv("CINODE_LISTEN_PORT", "0")
		ctx, cancel := context.WithCancel(t.Context())
		go func() {
			time.Sleep(10 * time.Millisecond)
			cancel()
		}()
		err := Execute(ctx)
		require.NoError(t, err)
	})

	t.Run("invalid configuration", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		go func() {
			time.Sleep(10 * time.Millisecond)
			cancel()
		}()
		err := Execute(ctx)
		require.ErrorContains(t, err, "CINODE_ENTRYPOINT")
	})
}
