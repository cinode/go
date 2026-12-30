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

package blenc

import (
	"context"
	"crypto/rand"
	"io"
	"math"
	"sync/atomic"
	"time"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/blobtypes"
	"github.com/cinode/go/pkg/common"
	"github.com/cinode/go/pkg/datastore"
	"github.com/cinode/go/pkg/internal/utilities/securefifo"
)

// FromDatastore creates Blob Encoder using given datastore implementation as
// the storage layer
func FromDatastore(ds datastore.DS) BE { //nolint:staticcheck // compatibility layer accepts legacy DS
	return &beDatastore{
		ds:              ds,
		rand:            rand.Reader,
		generateVersion: monotonicVersionSource(time.Now),
		newSecureFifo:   securefifo.New,
	}
}

type versionSource func() uint64

// monotonicVersionSource generates versions from the current time. Every version is greater than the previous one,
// even if the clock did not advance in between, which happens on systems with a coarse clock such as Windows.
func monotonicVersionSource(now func() time.Time) versionSource {
	var last atomic.Uint64
	return func() uint64 {
		for {
			// nolint:gosec // UnixMicro should never return negative value
			version := uint64(now().UnixMicro() & math.MaxInt64)
			// Load the previous version right before the swap, reading the clock in between
			// would make it more likely that another goroutine swaps it first
			prev := last.Load()
			if version <= prev {
				version = prev + 1
			}
			if last.CompareAndSwap(prev, version) {
				return version
			}
		}
	}
}

type secureFifoGenerator func() (securefifo.Writer, error)

type beDatastore struct {
	ds              datastore.DS //nolint:staticcheck // compatibility layer accepts legacy DS
	rand            io.Reader
	generateVersion versionSource
	newSecureFifo   secureFifoGenerator
}

func (be *beDatastore) Open(ctx context.Context, name *blob.Name, key *common.BlobKey) (io.ReadCloser, error) {
	switch name.Type() {
	case blobtypes.Static:
		return be.openStatic(ctx, name, key)
	case blobtypes.Dynamic:
		return be.openDynamicLink(ctx, name, key)
	}
	return nil, blobtypes.ErrUnknownBlobType
}

func (be *beDatastore) Create(
	ctx context.Context,
	blobType blob.Type,
	r io.Reader,
) (
	*blob.Name,
	*common.BlobKey,
	*common.AuthInfo,
	error,
) {
	switch blobType {
	case blobtypes.Static:
		return be.createStatic(ctx, r)
	case blobtypes.Dynamic:
		return be.createDynamicLink(ctx, r)
	}
	return nil, nil, nil, blobtypes.ErrUnknownBlobType
}

func (be *beDatastore) Update(
	ctx context.Context,
	name *blob.Name,
	authInfo *common.AuthInfo,
	key *common.BlobKey,
	r io.Reader,
) error {
	switch name.Type() {
	case blobtypes.Static:
		return be.updateStatic(ctx, name, authInfo, key, r)
	case blobtypes.Dynamic:
		return be.updateDynamicLink(ctx, name, authInfo, key, r)
	}
	return blobtypes.ErrUnknownBlobType
}

func (be *beDatastore) Exists(ctx context.Context, name *blob.Name) (bool, error) {
	return be.ds.Exists(ctx, name)
}

func (be *beDatastore) Delete(ctx context.Context, name *blob.Name) error {
	return be.ds.Delete(ctx, name)
}
