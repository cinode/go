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
package common

import (
	"testing"

	"github.com/cinode/go-core/public/blob"
	"github.com/stretchr/testify/require"
)

// The logic of those types is tested in go-core, here we only ensure that
// deprecated forwards are callable and behave the same as go-core originals.

func TestDeprecatedForwards(t *testing.T) {
	data := []byte{1, 2, 3, 4}

	t.Run("BlobType", func(t *testing.T) {
		require.Equal(t, blob.NewType(7), NewBlobType(7))
	})

	t.Run("BlobName", func(t *testing.T) {
		bt := NewBlobType(7)

		n, err := BlobNameFromHashAndType(data, bt)
		require.NoError(t, err)
		exp, err := blob.NameFromHashAndType(data, bt)
		require.NoError(t, err)
		require.True(t, exp.Equal(n))

		n2, err := BlobNameFromString(exp.String())
		require.NoError(t, err)
		require.True(t, exp.Equal(n2))

		n3, err := BlobNameFromBytes(exp.Bytes())
		require.NoError(t, err)
		require.True(t, exp.Equal(n3))

		_, err = BlobNameFromString("")
		require.ErrorIs(t, err, ErrInvalidBlobName)
		require.ErrorIs(t, err, blob.ErrInvalidBlobName)
	})
}
