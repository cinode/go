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
	"fmt"
	"strings"

	"github.com/cinode/go-core/public/datastore"
)

const (
	filePrefix     = "file://"
	rawFilePrefix  = "file-raw://"
	webPrefixHTTP  = "http://"
	webPrefixHTTPS = "https://"
	memoryPrefix   = datastore.MemoryAddress
)

var (
	ErrInvalidMemoryLocation = fmt.Errorf("memory datastore must not use any parameters, use only `%s`", memoryPrefix)
)

// FromLocation creates new instance of the datastore from location string.
//
// The string may be of the following form:
//   - file://<path> - create datastore using local filesystem's path (optimized) as the storage,
//     see InFileSystem for more details
//   - file-raw://<path> - create datastore using local filesystem's path (simplified) as the storage,
//     see InRawFileSystem for more details
//   - http://<address> or https://<address> - connects to datastore exposed through a http protocol,
//     see FromWeb for more details
//   - memory:// - creates a local in-process datastore without persistent storage
//   - <path> - equivalent to file://<path>
func FromLocation(location string) (*datastore.DS, error) {
	s, err := BackendFromLocation(location)
	if err != nil {
		return nil, err
	}
	return datastore.New(s), nil
}

// BackendFromLocation creates new instance of the storage backend from location string,
// see FromLocation for the list of supported locations.
//
// The backend does not validate the data, use it only to build a datastore on top of it.
func BackendFromLocation(location string) (datastore.StorageBackend, error) {
	switch {
	case strings.HasPrefix(location, filePrefix):
		return backendOrError(newStorageFilesystem(location[len(filePrefix):]))

	case strings.HasPrefix(location, rawFilePrefix):
		return backendOrError(newStorageRawFilesystem(location[len(rawFilePrefix):]))

	case strings.HasPrefix(location, webPrefixHTTP),
		strings.HasPrefix(location, webPrefixHTTPS):
		return backendOrError(newStorageWeb(location))

	case strings.HasPrefix(location, memoryPrefix):
		if location != memoryPrefix {
			return nil, ErrInvalidMemoryLocation
		}
		return datastore.NewMemoryStorageBackend(), nil

	default:
		return backendOrError(newStorageFilesystem(location))
	}
}

// backendOrError avoids returning a nil pointer wrapped in a non-nil interface
func backendOrError[T datastore.StorageBackend](s T, err error) (datastore.StorageBackend, error) {
	if err != nil {
		return nil, err
	}
	return s, nil
}
