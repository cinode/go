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
	"testing/synctest"
	"time"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/datastore"
	"github.com/cinode/go-core/public/datastore/conformance"
	"github.com/cinode/go/pkg/common"
	"github.com/cinode/go/pkg/internal/blobtypes/dynamiclink"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestInterface(t *testing.T) {
	conformance.RunStorageBackendTests(t, func(t *testing.T) datastore.StorageBackend {
		return newBackend(datastore.NewMemoryStorageBackend())
	})
	conformance.RunDatastoreTests(t, func(t *testing.T) *datastore.DS {
		return New(datastore.NewMemoryStorageBackend())
	})
}

type MultiSourceDatastoreTestSuite struct {
	suite.Suite
}

func TestMultiSourceDatastore(t *testing.T) {
	suite.Run(t, &MultiSourceDatastoreTestSuite{})
}

func (s *MultiSourceDatastoreTestSuite) addStaticBlob(ds *datastore.DS, c string) *blob.Name {
	t := s.T()

	hash := sha256.Sum256([]byte(c))
	name, err := blob.NameFromHashAndType(hash[:], blobtypes.Static)
	require.NoError(t, err)
	err = ds.Update(t.Context(), name, bytes.NewReader([]byte(c)))
	require.NoError(t, err)
	return name
}

func (s *MultiSourceDatastoreTestSuite) fetchBlob(ds *datastore.DS, n *blob.Name) string {
	t := s.T()

	rc, err := ds.Open(t.Context(), n)
	require.NoError(t, err)

	data, err := io.ReadAll(rc)
	require.NoError(t, err)

	err = rc.Close()
	require.NoError(t, err)

	return string(data)
}

func (s *MultiSourceDatastoreTestSuite) ensureNotFound(ds *datastore.DS, n *blob.Name) {
	t := s.T()

	_, err := ds.Open(t.Context(), n)
	require.ErrorIs(t, err, datastore.ErrNotFound)
}

func (s *MultiSourceDatastoreTestSuite) TestStaticBlobPropagation() {
	t := s.T()

	main := datastore.NewMemoryStorageBackend()
	add1 := datastore.InMemory()
	add2 := datastore.InMemory()

	backend := newBackend(
		main,
		WithDynamicDataRefreshTime(time.Hour),
		WithAdditionalDatastores(add1, add2),
	)
	ds := datastore.New(backend)

	bn1 := s.addStaticBlob(add1, "Hello world 1")
	bn2 := s.addStaticBlob(add2, "Hello world 2")

	require.EqualValues(t, "Hello world 1", s.fetchBlob(ds, bn1))
	require.EqualValues(t, "Hello world 2", s.fetchBlob(ds, bn2))

	// Blobs should already be in the cache
	backend.additional = nil

	require.EqualValues(t, "Hello world 1", s.fetchBlob(ds, bn1))
	require.EqualValues(t, "Hello world 2", s.fetchBlob(ds, bn2))
}

// runWithFakeClock runs the test in a synctest bubble: the time only advances
// while the test sleeps, results do not depend on the speed of the machine
func (s *MultiSourceDatastoreTestSuite) runWithFakeClock(test func()) {
	origT := s.T()
	defer s.SetT(origT)

	synctest.Test(origT, func(t *testing.T) {
		s.SetT(t)
		test()
	})
}

func (s *MultiSourceDatastoreTestSuite) TestNotFoundRecheck() {
	s.runWithFakeClock(s.testNotFoundRecheck)
}

func (s *MultiSourceDatastoreTestSuite) testNotFoundRecheck() {
	t := s.T()

	main := datastore.NewMemoryStorageBackend()
	add := datastore.InMemory()

	bn := s.addStaticBlob(datastore.InMemory(), "Hello world")

	ds := New(
		main,
		WithDynamicDataRefreshTime(time.Hour),
		WithNotFoundRecheckTime(time.Millisecond*10),
		WithAdditionalDatastores(add),
	)

	// Try to fetch the blob while it is not found in the additional datastore,
	s.ensureNotFound(ds, bn)

	// Add the blob to the additional datastore
	s.addStaticBlob(add, "Hello world")

	// The not found state should be cached until the recheck time passes
	s.ensureNotFound(ds, bn)
	time.Sleep(time.Millisecond * 10)
	s.ensureNotFound(ds, bn)

	time.Sleep(time.Nanosecond)

	// Should refresh by now
	require.EqualValues(t, "Hello world", s.fetchBlob(ds, bn))
}

func (s *MultiSourceDatastoreTestSuite) TestDynamicLinkRefresh() {
	s.runWithFakeClock(s.testDynamicLinkRefresh)
}

func (s *MultiSourceDatastoreTestSuite) testDynamicLinkRefresh() {
	t := s.T()

	main := datastore.NewMemoryStorageBackend()
	add := datastore.InMemory()

	ds := New(
		main,
		WithDynamicDataRefreshTime(time.Millisecond*100),
		WithNotFoundRecheckTime(time.Hour),
		WithAdditionalDatastores(add),
	)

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

	// Old link data should be cached until the refresh time passes
	require.EqualValues(t, "Hello world", s.fetchLink(ds, bn, key))
	time.Sleep(time.Millisecond * 100)
	require.EqualValues(t, "Hello world", s.fetchLink(ds, bn, key))

	time.Sleep(time.Nanosecond)

	// The updated data should be available in the main datastore by now
	require.EqualValues(t, "Hello world 2", s.fetchLink(ds, bn, key))
}

func (s *MultiSourceDatastoreTestSuite) updateLink(
	t *testing.T,
	dlp *dynamiclink.Publisher,
	version uint64,
	ds *datastore.DS,
	content string,
) *common.BlobKey {
	pr, key, err := dlp.UpdateLinkData(bytes.NewReader([]byte(content)), version)
	require.NoError(t, err)

	err = ds.Update(t.Context(), dlp.BlobName(), pr.GetPublicDataReader())
	require.NoError(t, err)

	return key
}

func (s *MultiSourceDatastoreTestSuite) fetchLink(
	ds *datastore.DS,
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

type testSyncReader struct {
	datastore.StorageBackend
	waitChan  chan struct{}
	openCount atomic.Int32
}

func (s *testSyncReader) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	s.openCount.Add(1)
	<-s.waitChan
	return s.StorageBackend.OpenReadStream(ctx, name)
}

func (s *MultiSourceDatastoreTestSuite) TestParallelDownloads() {
	t := s.T()

	main := datastore.NewMemoryStorageBackend()
	addBackend := datastore.NewMemoryStorageBackend()
	add := datastore.New(addBackend)
	addSync := &testSyncReader{StorageBackend: addBackend, waitChan: make(chan struct{})}

	ds := New(
		main,
		WithAdditionalDatastores(datastore.New(addSync)),
		WithDynamicDataRefreshTime(time.Hour),
	)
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

// failingWrites fails the given number of writes, then works normally
type failingWrites struct {
	datastore.StorageBackend
	failures atomic.Int32
}

func (f *failingWrites) OpenWriteStream(
	ctx context.Context,
	name *blob.Name,
) (datastore.WriteCloseCanceller, error) {
	if f.failures.Add(-1) >= 0 {
		return nil, datastore.ErrUploadInProgress
	}
	return f.StorageBackend.OpenWriteStream(ctx, name)
}

func (s *MultiSourceDatastoreTestSuite) TestFailedStoreIsFetchedAgain() {
	t := s.T()

	main := &failingWrites{StorageBackend: datastore.NewMemoryStorageBackend()}
	main.failures.Store(1)
	add := datastore.InMemory()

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

// corruptedStorage returns invalid data for every blob
type corruptedStorage struct {
	datastore.StorageBackend
	opens atomic.Int32
}

func (c *corruptedStorage) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	c.opens.Add(1)
	return io.NopCloser(strings.NewReader("corrupted")), nil
}

func (s *MultiSourceDatastoreTestSuite) TestInvalidDataIsNotFound() {
	t := s.T()

	corrupted := &corruptedStorage{StorageBackend: datastore.NewMemoryStorageBackend()}
	valid := datastore.InMemory()

	ds := New(
		datastore.NewMemoryStorageBackend(),
		WithDynamicDataRefreshTime(time.Hour),
		WithNotFoundRecheckTime(time.Hour),
		WithAdditionalDatastores(datastore.New(corrupted), valid),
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

// countingReads counts blobs opened for reading
type countingReads struct {
	datastore.StorageBackend
	opens atomic.Int32
}

func (c *countingReads) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	c.opens.Add(1)
	return c.StorageBackend.OpenReadStream(ctx, name)
}

// An update of a dynamic link is compared with the version in the main storage only,
// a newer version from other sources is fetched with the next read
func (s *MultiSourceDatastoreTestSuite) TestUpdateDoesNotFetch() {
	t := s.T()

	source := &countingReads{StorageBackend: datastore.NewMemoryStorageBackend()}
	main := datastore.NewMemoryStorageBackend()
	ds := New(
		main,
		WithDynamicDataRefreshTime(time.Hour),
		WithNotFoundRecheckTime(time.Hour),
		WithAdditionalDatastores(datastore.New(source)),
	)

	dlp, err := dynamiclink.Create(rand.Reader)
	require.NoError(t, err)
	bn := dlp.BlobName()

	key := s.updateLink(t, dlp, 3, datastore.New(source), "version 3")
	source.opens.Store(0)

	s.updateLink(t, dlp, 1, ds, "version 1")
	s.updateLink(t, dlp, 2, ds, "version 2")
	require.Zero(t, source.opens.Load())
	require.Equal(t, "version 2", s.fetchLink(datastore.New(main), bn, key))

	require.Equal(t, "version 3", s.fetchLink(ds, bn, key))
	require.EqualValues(t, 1, source.opens.Load())

	// An outdated update does not replace the fetched version
	s.updateLink(t, dlp, 2, ds, "version 2")
	require.Equal(t, "version 3", s.fetchLink(ds, bn, key))
}

// Fetching works again no matter how the write finished
func (s *MultiSourceDatastoreTestSuite) TestFetchAfterFinishedWrite() {
	for _, tc := range []struct {
		finish func(w datastore.WriteCloseCanceller)
		name   string
	}{
		{func(w datastore.WriteCloseCanceller) { w.Cancel() }, "cancel"},
		{func(w datastore.WriteCloseCanceller) { w.Cancel(); w.Cancel(); _ = w.Close() }, "repeated"},
	} {
		s.Run(tc.name, func() {
			add := datastore.InMemory()
			backend := newBackend(datastore.NewMemoryStorageBackend(), WithAdditionalDatastores(add))
			ds := datastore.New(backend)
			bn := s.addStaticBlob(add, "Hello world")

			w, err := backend.OpenWriteStream(s.T().Context(), bn)
			s.Require().NoError(err)
			s.ensureNotFound(ds, bn)

			// Rejected write does not affect the one in progress
			_, err = backend.OpenWriteStream(s.T().Context(), bn)
			s.Require().ErrorIs(err, datastore.ErrUploadInProgress)
			s.ensureNotFound(ds, bn)

			tc.finish(w)
			s.Require().Empty(backend.writes)
			s.Require().Equal("Hello world", s.fetchBlob(ds, bn))
		})
	}
}
