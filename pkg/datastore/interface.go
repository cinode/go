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

	"github.com/cinode/go-core/public/blob"
	coredatastore "github.com/cinode/go-core/public/datastore"
)

// ErrNotFound will be used when blob with given name was not found in datastore
//
// Deprecated: use github.com/cinode/go-core/public/datastore.ErrNotFound instead.
var ErrNotFound = coredatastore.ErrNotFound

// DS is the legacy datastore interface kept for backwards compatibility.
// The concrete go-core struct *github.com/cinode/go-core/public/datastore.DS (written
// coredatastore.DS in this package) satisfies DS directly.
//
// Deprecated: use *github.com/cinode/go-core/public/datastore.DS instead.
type DS interface {
	Kind() string
	Address() string
	Open(ctx context.Context, name *blob.Name) (io.ReadCloser, error)
	Update(ctx context.Context, name *blob.Name, r io.Reader) error
	Exists(ctx context.Context, name *blob.Name) (bool, error)
	Delete(ctx context.Context, name *blob.Name) error
}

var _ DS = (*coredatastore.DS)(nil)
