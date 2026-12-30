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

//nolint:govet // calling deprecated go:fix inline forwards is the purpose of this test
package datastore

import (
	"testing"

	"github.com/cinode/go-core/public/datastore"
	"github.com/stretchr/testify/require"
)

// The datastore logic is tested in go-core, here we only ensure that
// deprecated forwards are usable and match go-core originals.

func TestDeprecatedForwards(t *testing.T) {
	ds := InMemory()
	require.Equal(t, datastore.InMemory().Kind(), ds.Kind())
	require.Equal(t, datastore.InMemory().Address(), ds.Address())
	require.ErrorIs(t, ErrNotFound, datastore.ErrNotFound)
	require.ErrorIs(t, ErrUploadInProgress, datastore.ErrUploadInProgress)
}
