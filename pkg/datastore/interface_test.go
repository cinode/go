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
	"net/http/httptest"
	"testing"

	"github.com/cinode/go-core/public/datastore"
	"github.com/cinode/go-core/public/datastore/conformance"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestDatastoreConformance(t *testing.T) {
	t.Run("InFileSystem", func(t *testing.T) {
		conformance.RunDatastoreTests(t, func(t *testing.T) *datastore.DS {
			ds, err := InFileSystem(t.TempDir())
			require.NoError(t, err)
			return ToCore(ds)
		})
	})

	t.Run("InRawFileSystem", func(t *testing.T) {
		conformance.RunDatastoreTests(t, func(t *testing.T) *datastore.DS {
			ds, err := InRawFileSystem(t.TempDir())
			require.NoError(t, err)
			return ToCore(ds)
		})
	})

	t.Run("FromWeb", func(t *testing.T) {
		conformance.RunDatastoreTests(t, func(t *testing.T) *datastore.DS {
			server := httptest.NewServer(WebInterface(datastore.InMemory()))
			t.Cleanup(func() { server.Close() })

			ds, err := FromWeb(server.URL + "/")
			require.NoError(t, err)
			return ToCore(ds)
		})
	})
}

// Ensure the deprecated testify-based wrapper still works
func TestDeprecatedTestSuite(t *testing.T) {
	suite.Run(t, &TestSuite{
		CreateDS: func() (DS, error) { return datastore.InMemory(), nil },
	})
}
