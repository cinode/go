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

package testutils_test

import (
	"bytes"
	"crypto/sha256"
	"io"
	"testing"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/blobtypes/dynamicpublic"
	"github.com/cinode/go-core/testvectors"
	dlimpl "github.com/cinode/go/pkg/internal/blobtypes/dynamiclink"
	"github.com/stretchr/testify/require"
)

// The datastore blobs are generated in go-core (testvectors/generator) with
// an independent implementation. Those tests ensure that the private layer
// of this repository (publisher) produces exactly the same data.

func staticBlob(t *testing.T, data string) testvectors.DatastoreBlob {
	hash := sha256.Sum256([]byte(data))
	n, err := blob.NameFromHashAndType(hash[:], blobtypes.Static)
	require.NoError(t, err)
	return testvectors.DatastoreBlob{Name: n, Data: []byte(data), Expected: []byte(data)}
}

func dynamicLinkBlob(t *testing.T, data string, version uint64, seed int) testvectors.DatastoreBlob {
	baseSeed := []byte{
		byte((seed >> 8) & 0xff), byte(seed & 0xff),
		0x7b, 0x7c, 0x99, 0x35, 0x7f, 0xed, 0x93, 0xd3,
	}

	pseudoRandBuffer := []byte{}
	for i := range byte(5) {
		h := sha256.Sum256(append([]byte{i}, baseSeed...))
		pseudoRandBuffer = append(pseudoRandBuffer, h[:]...)
	}

	dl, err := dlimpl.Create(bytes.NewReader(pseudoRandBuffer))
	require.NoError(t, err)

	pr, _, err := dl.UpdateLinkData(bytes.NewBufferString(data), version)
	require.NoError(t, err)

	buf, err := io.ReadAll(pr.GetPublicDataReader())
	require.NoError(t, err)

	pr, err = dynamicpublic.FromPublicData(dl.BlobName(), bytes.NewReader(buf))
	require.NoError(t, err)

	elink, err := io.ReadAll(pr.GetEncryptedBlobDataReader())
	require.NoError(t, err)

	return testvectors.DatastoreBlob{Name: dl.BlobName(), Data: buf, Expected: elink}
}

func TestPublisherMatchesCoreDatastoreBlobs(t *testing.T) {
	check := func(t *testing.T, generated, core []testvectors.DatastoreBlob) {
		require.Len(t, generated, len(core))
		for i := range generated {
			require.Equal(t, core[i].Name.String(), generated[i].Name.String())
			require.Equal(t, core[i].Data, generated[i].Data)
			require.Equal(t, core[i].Expected, generated[i].Expected)
		}
	}

	check(t, []testvectors.DatastoreBlob{
		staticBlob(t, "Test"),
		staticBlob(t, "Test1"),
		staticBlob(t, ""),
		dynamicLinkBlob(t, "Test", 0, 0),
		dynamicLinkBlob(t, "Test1", 1, 1),
		dynamicLinkBlob(t, "", 2, 2),
	}, testvectors.DatastoreBlobs)

	check(t, []testvectors.DatastoreBlob{
		dynamicLinkBlob(t, "Test1", 10000, 999),
		dynamicLinkBlob(t, "Test2", 20000, 999),
		dynamicLinkBlob(t, "Test3", 20000, 999),
	}, testvectors.DynamicPropagation)
}
