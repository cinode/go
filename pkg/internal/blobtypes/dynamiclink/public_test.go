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

package dynamiclink

// Note: tests of the public layer (format, signatures, forward progress)
// live in github.com/cinode/go-core/public/blobtypes/dynamicpublic. Tests below
// cover the private layer and the glue code.

import (
	"bytes"
	"crypto/rand"
	"io"
	"testing"

	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/blobtypes/dynamicpublic"
	"github.com/cinode/go/pkg/common"
	"github.com/cinode/go/pkg/internal/utilities/cipherfactory"
	"github.com/stretchr/testify/require"
)

func TestFromPublicDataRoundTrip(t *testing.T) {
	dl, err := Create(rand.Reader)
	require.NoError(t, err)

	pr, key, err := dl.UpdateLinkData(bytes.NewReader([]byte("Hello world")), 7)
	require.NoError(t, err)

	data, err := io.ReadAll(pr.GetPublicDataReader())
	require.NoError(t, err)

	pr2, err := dynamicpublic.FromPublicData(dl.BlobName(), bytes.NewReader(data))
	require.NoError(t, err)
	require.Equal(t, dl.PublicKey(), pr2.PublicKey())
	require.EqualValues(t, 7, pr2.ContentVersion())

	r, err := GetLinkDataReader(pr2, key)
	require.NoError(t, err)
	plain, err := io.ReadAll(r)
	require.NoError(t, err)
	require.Equal(t, []byte("Hello world"), plain)
}

func TestReadLinkData(t *testing.T) {
	dl, err := Create(rand.Reader)
	require.NoError(t, err)

	pr, key, err := dl.UpdateLinkData(bytes.NewReader([]byte("Hello world")), 3)
	require.NoError(t, err)

	data, err := io.ReadAll(pr.GetPublicDataReader())
	require.NoError(t, err)

	t.Run("valid link", func(t *testing.T) {
		r, err := ReadLinkData(dl.BlobName(), bytes.NewReader(data), key)
		require.NoError(t, err)
		plain, err := io.ReadAll(r)
		require.NoError(t, err)
		require.Equal(t, []byte("Hello world"), plain)
	})

	t.Run("invalid public data", func(t *testing.T) {
		_, err := ReadLinkData(dl.BlobName(), bytes.NewReader(data[:10]), key)
		require.ErrorIs(t, err, dynamicpublic.ErrInvalidDynamicData)
	})
}

func TestGetLinkDataReader(t *testing.T) {
	t.Run("Successful encryption and decryption", func(t *testing.T) {
		link, err := Create(rand.Reader)
		require.NoError(t, err)

		pr, key, err := link.UpdateLinkData(bytes.NewReader([]byte("Hello world")), 0)
		require.NoError(t, err)

		rdr2, err := GetLinkDataReader(pr, key)
		require.NoError(t, err)

		readBack, err := io.ReadAll(rdr2)
		require.NoError(t, err)

		require.Equal(t, []byte("Hello world"), readBack)
	})

	t.Run("IV failure", func(t *testing.T) {
		link, err := Create(rand.Reader)
		require.NoError(t, err)

		pr, key, err := link.UpdateLinkData(bytes.NewReader([]byte("Hello world")), 0)
		require.NoError(t, err)

		// Re-sign the same encrypted data with a corrupted IV - signature
		// is valid, but the private layer must detect the IV mismatch
		ivBytes := pr.IV()
		ivBytes[len(ivBytes)/2] ^= 0x80
		elink, err := io.ReadAll(pr.GetEncryptedBlobDataReader())
		require.NoError(t, err)

		pr2, err := dynamicpublic.NewSigned(link.privKey, link.Nonce(), pr.ContentVersion(), ivBytes, elink)
		require.NoError(t, err)

		// Because the IV is incorrect, key validation block that is encrypted will be invalid
		// thus the method will complain about key, not the IV that will fail first
		_, err = GetLinkDataReader(pr2, key)
		require.ErrorIs(t, err, blobtypes.ErrValidationFailed)
	})

	t.Run("nil key", func(t *testing.T) {
		link, err := Create(rand.Reader)
		require.NoError(t, err)

		pr, _, err := link.UpdateLinkData(bytes.NewReader([]byte("Hello world")), 0)
		require.NoError(t, err)

		_, err = GetLinkDataReader(pr, &common.BlobKey{})
		require.ErrorIs(t, err, cipherfactory.ErrInvalidEncryptionConfigKeyType)
	})
}
