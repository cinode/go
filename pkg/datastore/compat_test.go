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

//nolint:govet // testing deprecated ToCore compatibility adapter
package datastore

import (
	"bytes"
	"testing"

	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/blobtypes/staticpublic"
	coredatastore "github.com/cinode/go-core/public/datastore"
	"github.com/stretchr/testify/require"
)

type customDS struct {
	*coredatastore.DS
}

func TestToCore(t *testing.T) {
	t.Run("core datastore fast path", func(t *testing.T) {
		core := coredatastore.InMemory()
		require.Same(t, core, ToCore(core))
	})

	t.Run("legacy DS adapter", func(t *testing.T) {
		wrapped := ToCore(&customDS{DS: coredatastore.InMemory()})
		data := []byte("hello adapter")
		name := staticpublic.NameFromData(data)

		require.NoError(t, wrapped.Update(t.Context(), name, bytes.NewReader(data)))

		exists, err := wrapped.Exists(t.Context(), name)
		require.NoError(t, err)
		require.True(t, exists)

		// Validation enforced on invalid write
		require.ErrorIs(t, wrapped.Update(t.Context(), name, bytes.NewReader([]byte("wrong"))), blobtypes.ErrValidationFailed)

		require.NoError(t, wrapped.Delete(t.Context(), name))
	})
}
