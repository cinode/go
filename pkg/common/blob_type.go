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

import "github.com/cinode/go-core/public/blob"

// BlobType identifies the type of a blob
//
// Deprecated: use github.com/cinode/go-core/public/blob.Type instead.
//
//go:fix inline
type BlobType = blob.Type

// NewBlobType creates blob type from its id byte
//
// Deprecated: use github.com/cinode/go-core/public/blob.NewType instead.
//
//go:fix inline
func NewBlobType(t byte) blob.Type { return blob.NewType(t) }
