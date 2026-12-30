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

import "github.com/cinode/go-core/public/datastore"

// InMemory constructs an in-memory datastore
//
// The content is lost if the datastore is destroyed (either by garbage collection
// or by program termination)
//
// Deprecated: use github.com/cinode/go-core/public/datastore.InMemory instead.
//
//go:fix inline
func InMemory() *datastore.DS {
	return datastore.InMemory()
}

// InFileSystem constructs a datastore using filesystem as a storage layer.
//
// Contrary to InRawFileSystem, this datastore is optimized for large datastores
// and concurrent use.
func InFileSystem(path string) (*datastore.DS, error) {
	s, err := newStorageFilesystem(path)
	if err != nil {
		return nil, err
	}
	return datastore.New(s), nil
}

// InRawFilesystem is a simplified storage that uses filesystem as a storage layer.
//
// Datastore files are stored directly under base58-encoded blob names.
// This datastore should not be used for highly concurrent or highly modified
// cases. The main purpose is to dump files to a disk in a form that can
// be later used in a classic web server and used as a static web source.
func InRawFileSystem(path string) (*datastore.DS, error) {
	s, err := newStorageRawFilesystem(path)
	if err != nil {
		return nil, err
	}
	return datastore.New(s), nil
}
