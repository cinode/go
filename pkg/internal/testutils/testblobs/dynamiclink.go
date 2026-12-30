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

package testblobs

import (
	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/testvectors"
	"github.com/cinode/go/pkg/common"
	"github.com/cinode/go/pkg/utilities/golang"
)

// DynamicLink is a correct dynamic link taken from go-core test vectors
var DynamicLink = func() TestBlob {
	tc := testvectors.TestCasesByName["dynamic/correct/000_correct_link"]
	return TestBlob{
		UpdateDataset:    tc.UpdateDataset,
		BlobName:         golang.Must(blob.NameFromBytes(tc.BlobName)),
		EncryptionKey:    common.BlobKeyFromBytes(tc.EncryptionKey),
		DecryptedDataset: tc.DecryptedDataset,
	}
}()
