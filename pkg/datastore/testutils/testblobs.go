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

package testutils

import (
	"github.com/cinode/go-core/testvectors"
)

// TestBlobs is a set of valid static and dynamic link blobs.
//
// Deprecated: use github.com/cinode/go-core/testvectors.DatastoreBlobs instead.
var TestBlobs = testvectors.DatastoreBlobs

// DynamicLinkPropagationData contains consecutive versions of the same dynamic link.
//
// Deprecated: use github.com/cinode/go-core/testvectors.DynamicPropagation instead.
var DynamicLinkPropagationData = testvectors.DynamicPropagation
