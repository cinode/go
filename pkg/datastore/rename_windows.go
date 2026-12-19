//go:build windows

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
	"errors"
	"os"
	"syscall"
	"time"
)

const (
	errorSharingViolation = syscall.Errno(32)

	renameRetryTimeout  = 2 * time.Second
	renameRetryMaxDelay = 100 * time.Millisecond
)

// renameFile atomically replaces the destination file. Windows fails to replace a file that is
// being replaced or opened at the same time by someone else, such errors are temporary and the
// rename is retried.
func renameFile(from, to string) error {
	deadline := time.Now().Add(renameRetryTimeout)
	delay := time.Millisecond
	for {
		err := os.Rename(from, to)
		if err == nil || !isTemporaryRenameError(err) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(delay)
		delay = min(delay*2, renameRetryMaxDelay)
	}
}

func isTemporaryRenameError(err error) bool {
	var errno syscall.Errno
	if !errors.As(err, &errno) {
		return false
	}
	return errno == syscall.ERROR_ACCESS_DENIED || errno == errorSharingViolation
}
