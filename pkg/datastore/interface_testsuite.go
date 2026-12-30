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

package datastore

import (
	"testing"

	"github.com/cinode/go-core/public/datastore"
	"github.com/cinode/go-core/public/datastore/conformance"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// TestSuite is a testify-based wrapper around the datastore conformance
// test suite from github.com/cinode/go-core/public/datastore/conformance.
//
// Deprecated: use conformance.RunDatastoreTests directly. This type is kept
// only for backwards compatibility, note that it makes the datastore
// package (and thus all binaries) depend on testify.
type TestSuite struct {
	suite.Suite

	// CreateDS is a function that creates a new datastore for each test.
	CreateDS func() (DS, error)

	// DS is the most recently created datastore instance.
	DS DS
}

func (s *TestSuite) TestConformance() {
	conformance.RunDatastoreTests(s.T(), func(t *testing.T) *datastore.DS {
		ds, err := s.CreateDS()
		require.NoError(t, err)
		s.DS = ds
		return ToCore(ds)
	})
}
