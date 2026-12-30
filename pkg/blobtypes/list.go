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

package blobtypes

import (
	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
)

// Invalid is the blob type of invalid blobs
//
// Deprecated: use github.com/cinode/go-core/public/blobtypes.Invalid instead.
var Invalid = blobtypes.Invalid

// Static is the blob type of static blobs
//
// Deprecated: use github.com/cinode/go-core/public/blobtypes.Static instead.
var Static = blobtypes.Static

// DynamicLink is the blob type of dynamic links
//
// Deprecated: use github.com/cinode/go-core/public/blobtypes.Dynamic instead.
var DynamicLink = blobtypes.Dynamic

// All is the list of all known blob types
//
// Deprecated: use github.com/cinode/go-core/public/blobtypes.All instead.
var All = blobtypes.All

// ToName returns a human-readable name of the blob type
//
// Deprecated: use github.com/cinode/go-core/public/blobtypes.ToName instead.
//
//go:fix inline
func ToName(t blob.Type) string { return blobtypes.ToName(t) }
