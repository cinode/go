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
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go-core/public/datastore"
)

const (
	defaultDynamicDataRefreshTime = time.Minute
	defaultNotFoundRecheckTime    = time.Minute
)

type multiSourceDatastoreBlobState struct {
	downloadingFinishedCChan chan struct{}
	lastUpdateTime           time.Time
	downloading              bool
	notFound                 bool
}

type multiSourceBackend struct {
	// Logger output
	log *slog.Logger

	// Main storage, used directly since the data is validated by the datastore
	// built on top of this backend
	main datastore.StorageBackend

	// Datastore on top of the main storage, validates and stores blobs
	// fetched from additional sources
	store *datastore.DS

	// Number of writes in progress for blobs being written
	writes map[string]int

	// Last update time for blobs, either for dynamic content or last result of not found for
	// static ones
	blobStates map[string]multiSourceDatastoreBlobState

	// Additional sources that will be queried whenever the main source
	// does not contain the data or contains outdated content
	additional []*datastore.DS

	// Average time between dynamic content refreshes
	dynamicDataRefreshTime time.Duration

	// Time between re-checking blob existence in additional datastores
	notFoundRecheckTime time.Duration

	// Guard additional sources and update time map
	m sync.Mutex
}

// New creates a datastore on top of the main storage that fetches missing or outdated blobs
// from additional datastores.
func New(main datastore.StorageBackend, options ...Option) *datastore.DS {
	return datastore.New(newBackend(main, options...))
}

func newBackend(main datastore.StorageBackend, options ...Option) *multiSourceBackend {
	m := &multiSourceBackend{
		main:                   main,
		store:                  datastore.New(main),
		writes:                 map[string]int{},
		blobStates:             map[string]multiSourceDatastoreBlobState{},
		additional:             nil,
		dynamicDataRefreshTime: defaultDynamicDataRefreshTime,
		notFoundRecheckTime:    defaultNotFoundRecheckTime,
		log:                    slog.Default(),
	}

	for _, option := range options {
		option(m)
	}

	return m
}

var _ datastore.StorageBackend = (*multiSourceBackend)(nil)

func (m *multiSourceBackend) Kind() string {
	return "MultiSource"
}

func (m *multiSourceBackend) Address() string {
	return "multi-source://"
}

func (m *multiSourceBackend) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	m.fetch(ctx, name)
	return m.main.OpenReadStream(ctx, name)
}

func (m *multiSourceBackend) OpenWriteStream(
	ctx context.Context,
	name *blob.Name,
) (datastore.WriteCloseCanceller, error) {
	m.writeStarted(name)

	w, err := m.main.OpenWriteStream(ctx, name)
	if err != nil {
		m.writeFinished(name)
		return nil, err
	}

	return &writeStream{
		WriteCloseCanceller: w,
		finished:            sync.OnceFunc(func() { m.writeFinished(name) }),
	}, nil
}

// writeStream reports when the write is finished
type writeStream struct {
	datastore.WriteCloseCanceller
	finished func()
}

func (w *writeStream) Close() error {
	defer w.finished()
	return w.WriteCloseCanceller.Close()
}

func (w *writeStream) Cancel() {
	defer w.finished()
	w.WriteCloseCanceller.Cancel()
}

func (m *multiSourceBackend) writeStarted(name *blob.Name) {
	m.m.Lock()
	defer m.m.Unlock()

	m.writes[name.String()]++
}

func (m *multiSourceBackend) writeFinished(name *blob.Name) {
	m.m.Lock()
	defer m.m.Unlock()

	m.writes[name.String()]--
	if m.writes[name.String()] == 0 {
		delete(m.writes, name.String())
	}
}

func (m *multiSourceBackend) Exists(ctx context.Context, name *blob.Name) (bool, error) {
	m.fetch(ctx, name)
	return m.main.Exists(ctx, name)
}

func (m *multiSourceBackend) Delete(ctx context.Context, name *blob.Name) error {
	return m.main.Delete(ctx, name)
}

func (m *multiSourceBackend) fetch(ctx context.Context, name *blob.Name) {
	// TODO:
	// if not found locally, go over all additional sources and check if exists,
	// for dynamic content, perform merge operation if found in more than one,
	// initially in the background
	// also if dynamic content is queried and it was not updated in enough time,
	// do an update process

	waitChan, startDownload := m.determineBlobState(name)

	switch {
	case startDownload:
		// Start the download routine
		m.startBlobDownload(ctx, name, waitChan)

	case waitChan != nil:
		// Wait for the current in-progress download, its result is used
		// even if it failed, the next request will try again
		<-waitChan
	}
}

func (m *multiSourceBackend) determineBlobState(name *blob.Name) (
	finishedDownloadingChannel chan struct{},
	needsDownload bool,
) {
	m.m.Lock()
	defer m.m.Unlock()

	state, found := m.blobStates[name.String()]

	switch {
	case m.writes[name.String()] > 0:
		// The blob is being written. The fetched data could not be stored since the write may hold
		// the upload lock, also the datastore reads the current content of a dynamic link
		// during its update.
		return nil, false

	case !found:
		// Seen for the first time
		needsDownload = true

	case state.downloading:
		// Blob currently being downloaded
		return state.downloadingFinishedCChan, false

	case m.needsDownload(state, name, time.Now()):
		// We should update the blob
		needsDownload = true
	}

	if !needsDownload {
		return nil, false
	}

	// State not found, request new download
	ch := make(chan struct{})
	m.blobStates[name.String()] = multiSourceDatastoreBlobState{
		downloading:              true,
		downloadingFinishedCChan: ch,
	}

	return ch, true
}

// needsDownload checks if the blob needs to be downloaded based on the state and the current time.
func (m *multiSourceBackend) needsDownload(
	state multiSourceDatastoreBlobState,
	name *blob.Name,
	now time.Time,
) bool {
	switch {
	case state.notFound:
		return now.After(state.lastUpdateTime.Add(m.notFoundRecheckTime))

	case name.Type() == blobtypes.Static:
		return false

	default:
		return now.After(state.lastUpdateTime.Add(m.dynamicDataRefreshTime))
	}
}

func (m *multiSourceBackend) startBlobDownload(
	ctx context.Context,
	name *blob.Name,
	waitChan chan struct{},
) {
	m.log.Info("Starting download",
		"blob", name.String(),
	)

	wasFound := false
	storeFailed := false

	for i, ds := range m.additional {
		r, err := ds.Open(ctx, name)
		if err != nil {
			m.log.Debug("Failed to fetch blob from additional datastore",
				"blob", name.String(),
				"datastore", ds.Address(),
				"err", err,
			)
			continue
		}

		m.log.Info("Blob found in additional datastore",
			"blob", name.String(),
			"datastore-num", i+1,
		)
		err = m.store.Update(ctx, name, r)
		r.Close()
		if errors.Is(err, blobtypes.ErrValidationFailed) {
			// The source is at fault, treat the blob as not found there. Contrary to
			// a failed store this is cached, otherwise each request would download
			// the invalid data again.
			m.log.Warn("Ignoring invalid blob data from additional datastore",
				"blob", name.String(),
				"datastore", ds.Address(),
				"datastore-num", i+1,
				"err", err,
			)
			continue
		}
		if err != nil {
			m.log.Error("Failed to store blob in local datastore",
				slog.Any("err", err),
				slog.String("blob", name.String()),
			)
			storeFailed = true
			continue
		}
		wasFound = true
	}
	if !wasFound && !storeFailed {
		m.log.Warn("Did not find blob in any datastore",
			"blob", name.String(),
		)
	}
	defer close(waitChan)

	m.m.Lock()
	defer m.m.Unlock()

	if storeFailed && !wasFound {
		// Do not cache a failure as a success, the next request will
		// try to fetch the blob again
		delete(m.blobStates, name.String())
		return
	}

	m.blobStates[name.String()] = multiSourceDatastoreBlobState{
		lastUpdateTime: time.Now(),
		notFound:       !wasFound,
	}
}
