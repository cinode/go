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
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/datastore"
)

type rawFileSystem struct {
	path string
}

var _ datastore.StorageBackend = (*rawFileSystem)(nil)

func newStorageRawFilesystem(path string) (*rawFileSystem, error) {
	err := os.MkdirAll(path, 0o755)
	if err != nil {
		return nil, err
	}
	return &rawFileSystem{path: path}, nil
}

func (fs *rawFileSystem) Kind() string {
	return "RawFileSystem"
}

func (fs *rawFileSystem) Address() string {
	return rawFilePrefix + fs.path
}

func (fs *rawFileSystem) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	rc, err := openForReading(fs.path, name.String())
	if os.IsNotExist(err) {
		return nil, datastore.ErrNotFound
	}
	return rc, err
}

// rawTempFilePrefix is the prefix of temporary files of blobs being written
const rawTempFilePrefix = "tempfile_"

func (fs *rawFileSystem) OpenWriteStream(ctx context.Context, name *blob.Name) (datastore.WriteCloseCanceller, error) {
	return openTempFileWriter(
		fs.path,
		rawTempFilePrefix+name.String(),
		filepath.Join(fs.path, name.String()),
	)
}

func (fs *rawFileSystem) Exists(ctx context.Context, name *blob.Name) (bool, error) {
	_, err := os.Stat(filepath.Join(fs.path, name.String()))
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (fs *rawFileSystem) Delete(ctx context.Context, name *blob.Name) error {
	err := os.Remove(filepath.Join(fs.path, name.String()))
	if os.IsNotExist(err) {
		return datastore.ErrNotFound
	}
	return err
}
