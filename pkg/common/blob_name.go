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

package common

import (
	"github.com/cinode/go-core/public/blob"
)

// ErrInvalidBlobName is returned when blob name is invalid
//
// Deprecated: use github.com/cinode/go-core/public/blob.ErrInvalidBlobName instead.
var ErrInvalidBlobName = blob.ErrInvalidBlobName

// BlobName is used to identify blobs.
//
// Deprecated: use github.com/cinode/go-core/public/blob.Name instead.
//
//go:fix inline
type BlobName = blob.Name

// BlobNameFromHashAndType generates the name of a blob from some hash (e.g. sha256 of blob's content)
// and given blob type
//
// Deprecated: use github.com/cinode/go-core/public/blob.NameFromHashAndType instead.
//
//go:fix inline
func BlobNameFromHashAndType(hash []byte, t blob.Type) (*blob.Name, error) {
	return blob.NameFromHashAndType(hash, t)
}

// BlobNameFromString decodes base58-encoded string into blob name
//
// Deprecated: use github.com/cinode/go-core/public/blob.NameFromString instead.
//
//go:fix inline
func BlobNameFromString(s string) (*blob.Name, error) {
	return blob.NameFromString(s)
}

// BlobNameFromBytes creates blob name from its binary representation
//
// Deprecated: use github.com/cinode/go-core/public/blob.NameFromBytes instead.
//
//go:fix inline
func BlobNameFromBytes(n []byte) (*blob.Name, error) {
	return blob.NameFromBytes(n)
}
