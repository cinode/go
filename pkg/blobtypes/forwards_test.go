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
package blobtypes

import (
	"testing"

	"github.com/cinode/go-core/public/blobtypes"
	"github.com/stretchr/testify/require"
)

// The logic of the blob type registry is tested in go-core, here we only ensure
// that deprecated forwards are usable and match go-core originals.

func TestDeprecatedForwards(t *testing.T) {
	require.Equal(t, blobtypes.Invalid, Invalid)
	require.Equal(t, blobtypes.Static, Static)
	require.Equal(t, blobtypes.Dynamic, DynamicLink)
	require.Equal(t, blobtypes.All, All)
	require.Equal(t, blobtypes.ToName(Static), ToName(Static))
	require.ErrorIs(t, ErrUnknownBlobType, blobtypes.ErrUnknownBlobType)
	require.ErrorIs(t, ErrValidationFailed, blobtypes.ErrValidationFailed)
}
