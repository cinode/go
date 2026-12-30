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

//nolint:staticcheck // testing multisource with legacy datastore.DS
package multisource

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	coredatastore "github.com/cinode/go-core/public/datastore"
	"github.com/cinode/go-core/public/datastore/conformance"
	"github.com/cinode/go/pkg/common"
	"github.com/cinode/go/pkg/datastore"
	"github.com/cinode/go/pkg/internal/blobtypes/dynamiclink"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestInterface(t *testing.T) {
	conformance.RunDatastoreTests(t, func(t *testing.T) *coredatastore.DS {
		return datastore.ToCore(New(coredatastore.InMemory()))
	})
}

type MultiSourceDatastoreTestSuite struct {
	suite.Suite
}

func TestMultiSourceDatastore(t *testing.T) {
	suite.Run(t, &MultiSourceDatastoreTestSuite{})
}

func (s *MultiSourceDatastoreTestSuite) addStaticBlob(ds datastore.DS, c string) *blob.Name {
	t := s.T()

	hash := sha256.Sum256([]byte(c))
	name, err := blob.NameFromHashAndType(hash[:], blobtypes.Static)
	require.NoError(t, err)
	err = ds.Update(t.Context(), name, bytes.NewReader([]byte(c)))
	require.NoError(t, err)
	return name
}

func (s *MultiSourceDatastoreTestSuite) fetchBlob(ds datastore.DS, n *blob.Name) string {
	t := s.T()

	rc, err := ds.Open(t.Context(), n)
	require.NoError(t, err)

	data, err := io.ReadAll(rc)
	require.NoError(t, err)

	err = rc.Close()
	require.NoError(t, err)

	return string(data)
}

func (s *MultiSourceDatastoreTestSuite) ensureNotFound(ds datastore.DS, n *blob.Name) {
	t := s.T()

	_, err := ds.Open(t.Context(), n)
	require.ErrorIs(t, err, coredatastore.ErrNotFound)
}

func (s *MultiSourceDatastoreTestSuite) TestStaticBlobPropagation() {
	t := s.T()

	main := coredatastore.InMemory()
	add1 := coredatastore.InMemory()
	add2 := coredatastore.InMemory()

	ds := New(
		main,
		WithDynamicDataRefreshTime(time.Hour),
		WithAdditionalDatastores(add1, add2),
	).(*multiSourceDatastore)

	bn1 := s.addStaticBlob(add1, "Hello world 1")
	bn2 := s.addStaticBlob(add2, "Hello world 2")

	require.EqualValues(t, "Hello world 1", s.fetchBlob(ds, bn1))
	require.EqualValues(t, "Hello world 2", s.fetchBlob(ds, bn2))

	// Blobs should already be in the cache
	ds.additional = []datastore.DS{}

	require.EqualValues(t, "Hello world 1", s.fetchBlob(ds, bn1))
	require.EqualValues(t, "Hello world 2", s.fetchBlob(ds, bn2))
}

func (s *MultiSourceDatastoreTestSuite) TestNotFoundRecheck() {
	t := s.T()

	main := coredatastore.InMemory()
	add := coredatastore.InMemory()

	bn := s.addStaticBlob(coredatastore.InMemory(), "Hello world")

	ds := New(
		main,
		WithDynamicDataRefreshTime(time.Hour),
		WithNotFoundRecheckTime(time.Millisecond*10),
		WithAdditionalDatastores(add),
	).(*multiSourceDatastore)

	// Try to fetch the blob while it is not found in the additional datastore,
	s.ensureNotFound(ds, bn)

	// Add the blob to the additional datastore
	s.addStaticBlob(add, "Hello world")

	// The not found state should be cached for a while
	for range 10 {
		// Result still cached
		s.ensureNotFound(ds, bn)
	}

	time.Sleep(time.Millisecond * 20)

	// Should refresh by now
	require.EqualValues(t, "Hello world", s.fetchBlob(ds, bn))
}

func (s *MultiSourceDatastoreTestSuite) TestDynamicLinkRefresh() {
	t := s.T()

	main := coredatastore.InMemory()
	add := coredatastore.InMemory()

	ds := New(
		main,
		WithDynamicDataRefreshTime(time.Millisecond*100),
		WithNotFoundRecheckTime(time.Hour),
		WithAdditionalDatastores(add),
	).(*multiSourceDatastore)

	// Create a new dynamic link
	dlp, err := dynamiclink.Create(rand.Reader)
	require.NoError(t, err)

	bn := dlp.BlobName()

	// Upload the data to the additional datastore
	key := s.updateLink(t, dlp, 1, add, "Hello world")

	// The data should be available in the main datastore
	require.EqualValues(t, "Hello world", s.fetchLink(ds, bn, key))

	// Update the data in the additional datastore
	s.updateLink(t, dlp, 2, add, "Hello world 2")

	// Old link data should be cached
	for range 10 {
		require.EqualValues(t, "Hello world", s.fetchLink(ds, bn, key))
	}

	time.Sleep(time.Millisecond * 200)

	// The updated data should be available in the main datastore by now
	require.EqualValues(t, "Hello world 2", s.fetchLink(ds, bn, key))
}

func (s *MultiSourceDatastoreTestSuite) updateLink(
	t *testing.T,
	dlp *dynamiclink.Publisher,
	version uint64,
	ds datastore.DS,
	content string,
) *common.BlobKey {
	pr, key, err := dlp.UpdateLinkData(bytes.NewReader([]byte(content)), version)
	require.NoError(t, err)

	err = ds.Update(t.Context(), dlp.BlobName(), pr.GetPublicDataReader())
	require.NoError(t, err)

	return key
}

func (s *MultiSourceDatastoreTestSuite) fetchLink(
	ds datastore.DS,
	bn *blob.Name,
	key *common.BlobKey,
) string {
	t := s.T()

	rdr, err := ds.Open(t.Context(), bn)
	require.NoError(t, err)

	defer rdr.Close()

	lrdr, err := dynamiclink.ReadLinkData(bn, rdr, key)
	require.NoError(t, err)

	data, err := io.ReadAll(lrdr)
	require.NoError(t, err)

	return string(data)
}

type testSyncReaderDS struct {
	datastore.DS
	waitChan  chan struct{}
	openCount atomic.Int32
}

func (s *testSyncReaderDS) Open(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	s.openCount.Add(1)
	<-s.waitChan
	return s.DS.Open(ctx, name)
}

func (s *MultiSourceDatastoreTestSuite) TestParallelDownloads() {
	t := s.T()

	main := coredatastore.InMemory()
	add := coredatastore.InMemory()
	addSync := &testSyncReaderDS{DS: add, waitChan: make(chan struct{})}

	ds := New(
		main,
		WithAdditionalDatastores(addSync),
		WithDynamicDataRefreshTime(time.Hour),
	).(*multiSourceDatastore)
	bn := s.addStaticBlob(add, "Hello world")

	startWg := sync.WaitGroup{}
	finishWg := sync.WaitGroup{}
	goroutinesDone := atomic.Int32{}

	for range 5 {
		startWg.Add(1)

		finishWg.Go(func() {
			defer goroutinesDone.Add(1)

			startWg.Done()
			rc, err := ds.Open(t.Context(), bn)
			require.NoError(t, err)
			err = rc.Close()
			require.NoError(t, err)
		})
	}

	startWg.Wait()

	require.Eventually(t,
		func() bool { return addSync.openCount.Load() == 1 },
		time.Second, time.Millisecond,
		"must start downloading the blob from additional datastore",
	)

	require.Zero(t, goroutinesDone.Load())

	close(addSync.waitChan)

	finishWg.Wait()

	require.EqualValues(t,
		1, addSync.openCount.Load(),
		"download should be started once for all goroutinesS",
	)
}

// failingUpdateDS fails the given number of Update calls, then works normally
type failingUpdateDS struct {
	datastore.DS
	failures atomic.Int32
}

func (f *failingUpdateDS) Update(ctx context.Context, name *blob.Name, r io.Reader) error {
	if f.failures.Add(-1) >= 0 {
		return coredatastore.ErrUploadInProgress
	}
	return f.DS.Update(ctx, name, r)
}

func (s *MultiSourceDatastoreTestSuite) TestFailedStoreIsFetchedAgain() {
	t := s.T()

	main := &failingUpdateDS{DS: coredatastore.InMemory()}
	main.failures.Store(1)
	add := coredatastore.InMemory()

	ds := New(
		main,
		WithDynamicDataRefreshTime(time.Hour),
		WithNotFoundRecheckTime(time.Hour),
		WithAdditionalDatastores(add),
	)

	bn := s.addStaticBlob(add, "Hello world")

	// Storing the fetched blob fails, it is not available yet
	s.ensureNotFound(ds, bn)

	// The failure is not cached, the next request fetches the blob again
	require.EqualValues(t, "Hello world", s.fetchBlob(ds, bn))
}

// corruptedDS returns invalid data for every blob
type corruptedDS struct {
	datastore.DS
	opens atomic.Int32
}

func (c *corruptedDS) Open(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	c.opens.Add(1)
	return io.NopCloser(strings.NewReader("corrupted")), nil
}

func (s *MultiSourceDatastoreTestSuite) TestInvalidDataIsNotFound() {
	t := s.T()

	corrupted := &corruptedDS{DS: datastore.InMemory()}
	valid := datastore.InMemory()

	ds := New(
		datastore.InMemory(),
		WithDynamicDataRefreshTime(time.Hour),
		WithNotFoundRecheckTime(time.Hour),
		WithAdditionalDatastores(corrupted, valid),
	)

	// Invalid data does not prevent fetching the blob from other sources
	s.Require().Equal("Hello world", s.fetchBlob(ds, s.addStaticBlob(valid, "Hello world")))
	require.EqualValues(t, 1, corrupted.opens.Load())

	// Not found result is cached, invalid data is not downloaded with every request
	missing := s.addStaticBlob(datastore.InMemory(), "missing")
	for range 10 {
		s.ensureNotFound(ds, missing)
	}
	require.EqualValues(t, 2, corrupted.opens.Load())
}
