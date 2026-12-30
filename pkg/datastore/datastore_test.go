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
	"io/fs"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInvalidInFileSystemParameters(t *testing.T) {
	ds, err := InFileSystem("/some:invalid;path?*\x00")
	require.IsType(t, &fs.PathError{}, err)
	require.Nil(t, ds)
}

func TestInvalidInRawFileSystemParameters(t *testing.T) {
	ds, err := InRawFileSystem("/some:invalid;path?*\x00")
	require.IsType(t, &fs.PathError{}, err)
	require.Nil(t, ds)
}
