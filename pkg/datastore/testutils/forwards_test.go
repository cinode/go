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
	"testing"

	"github.com/cinode/go-core/testvectors"
	"github.com/stretchr/testify/require"
)

// Test vectors are maintained in go-core, here we only ensure that
// deprecated forwards match go-core originals.

func TestDeprecatedForwards(t *testing.T) {
	require.Equal(t, testvectors.DatastoreBlobs, TestBlobs)
	require.Equal(t, testvectors.DynamicPropagation, DynamicLinkPropagationData)
}
