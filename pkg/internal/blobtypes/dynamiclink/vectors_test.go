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

import (
	"bytes"
	"io"
	"testing"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes/dynamicpublic"
	"github.com/cinode/go-core/testvectors"
	"github.com/cinode/go/pkg/common"
	"github.com/stretchr/testify/require"
)

// Test vectors are hosted in go-core, which validates the public scope.
// Here the private layer is validated: link data decryption, key validation
// block and IV checks. Public-layer failures surface through the wrapper too.
func TestVectors(t *testing.T) {
	require.NotEmpty(t, testvectors.TestCases)

	for _, testCase := range testvectors.TestCases {
		det := testCase.Details

		t.Run(testCase.Name, func(t *testing.T) {
			t.Run("validate private scope", func(t *testing.T) {
				err := func() error {
					bn, err := blob.NameFromBytes(testCase.BlobName)
					if err != nil {
						return err
					}

					pr, err := dynamicpublic.FromPublicData(
						bn,
						bytes.NewReader(testCase.UpdateDataset),
					)
					if err != nil {
						return err
					}

					dr, err := GetLinkDataReader(
						pr,
						common.BlobKeyFromBytes(testCase.EncryptionKey),
					)
					if err != nil {
						return err
					}

					data, err := io.ReadAll(dr)
					if err != nil {
						return err
					}

					// If we've got here - validation passed, the dataset must be correct.
					// If it is not it may indicate failure to detect attack
					require.Equal(t, testCase.DecryptedDataset, data)
					return nil
				}()

				if testCase.ValidPrivately {
					require.NoError(t, err, det)
				} else {
					require.ErrorContains(t, err, testCase.GoErrorContains, det)
				}
			})
		})
	}
}
