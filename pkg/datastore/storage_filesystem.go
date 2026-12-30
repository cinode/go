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

const (
	fsSuffixCurrent = ".c"
	fsSuffixUpload  = ".u"
)

type fileSystem struct {
	path string
}

var _ datastore.StorageBackend = (*fileSystem)(nil)

func newStorageFilesystem(path string) (*fileSystem, error) {
	err := os.MkdirAll(path, 0o755)
	if err != nil {
		return nil, err
	}
	return &fileSystem{path: path}, nil
}

func (fs *fileSystem) Kind() string {
	return "FileSystem"
}

func (fs *fileSystem) Address() string {
	return filePrefix + fs.path
}

func (fs *fileSystem) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	rc, err := openForReading(fs.path, fs.getRelativeFileName(name, fsSuffixCurrent))
	if os.IsNotExist(err) {
		return nil, datastore.ErrNotFound
	}
	return rc, err
}

func (fs *fileSystem) OpenWriteStream(ctx context.Context, name *blob.Name) (datastore.WriteCloseCanceller, error) {
	tempName := fs.getFileName(name, fsSuffixUpload)

	// Ensure dir exists
	err := os.MkdirAll(filepath.Dir(tempName), 0o755)
	if err != nil {
		return nil, err
	}

	return openTempFileWriter(
		fs.path,
		fs.getRelativeFileName(name, fsSuffixUpload),
		fs.getFileName(name, fsSuffixCurrent),
	)
}

func (fs *fileSystem) Exists(ctx context.Context, name *blob.Name) (bool, error) {
	_, err := os.Stat(fs.getFileName(name, fsSuffixCurrent))
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (fs *fileSystem) Delete(ctx context.Context, name *blob.Name) error {
	err := os.Remove(fs.getFileName(name, fsSuffixCurrent))
	if os.IsNotExist(err) {
		return datastore.ErrNotFound
	}
	return err
}

func (fs *fileSystem) getFileName(name *blob.Name, suffix string) string {
	return filepath.Join(fs.path, fs.getRelativeFileName(name, suffix))
}

func (fs *fileSystem) getRelativeFileName(name *blob.Name, suffix string) string {
	fNameParts := []string{}

	nameStr := name.String()
	for range 3 {
		if len(nameStr) > 3 {
			fNameParts = append(fNameParts, nameStr[:3])
			nameStr = nameStr[3:]
		}
	}
	fNameParts = append(fNameParts, nameStr+suffix)

	return filepath.Join(fNameParts...)
}
