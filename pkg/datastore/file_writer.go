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

	"github.com/cinode/go-core/public/datastore"
)

// openForReading opens a blob file for reading.
//
// The file is opened through os.OpenInRoot: on Windows it opens files with
// FILE_SHARE_DELETE (unlike os.Open) so that a blob can be deleted or
// replaced while it is being read, as on other systems. The reader keeps
// getting the old content.
func openForReading(dir, relativeName string) (*os.File, error) {
	return os.OpenInRoot(dir, relativeName)
}

// openTempFileWriter opens a temporary file for a new blob write. The
// temporary file name is fixed for given blob, it is opened in exclusive
// mode thus it is also the upload lock - only a single write of a blob can
// be in progress at a time.
//
// Like blob files opened for reading, the temporary file is opened through
// os.Root: on Windows it is opened with FILE_SHARE_DELETE (unlike
// os.OpenFile), so it can be removed while still open, as on other systems.
func openTempFileWriter(dir, tempRelativeName, destName string) (*tempFileWriter, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	fh, err := root.OpenFile(tempRelativeName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if os.IsExist(err) {
		return nil, datastore.ErrUploadInProgress
	}
	if err != nil {
		return nil, err
	}
	return &tempFileWriter{file: fh, destName: destName}, nil
}

// tempFileWriter writes blob data to a temporary file that is renamed to
// the destination on Close, see datastore.WriteCloseCanceller for the rules
// it follows.
type tempFileWriter struct {
	file     *os.File
	destName string

	// finished is set once Close or Cancel was called, methods of a single
	// stream are never called concurrently thus no locking is needed
	finished bool
}

var _ datastore.WriteCloseCanceller = (*tempFileWriter)(nil)

// errStreamFinished is returned when a finished write stream is used again.
// It is intentionally not exported: values returned from such calls are not
// a part of the datastore.WriteCloseCanceller contract.
var errStreamFinished = errors.New("operation on a finished stream")

func (w *tempFileWriter) Write(b []byte) (int, error) {
	if w.finished {
		return 0, errStreamFinished
	}
	return w.file.Write(b)
}

func (w *tempFileWriter) Close() error {
	if w.finished {
		return errStreamFinished
	}
	w.finished = true

	err := w.file.Close()
	if err == nil {
		err = renameFile(w.file.Name(), w.destName)
		if err == nil {
			return nil
		}
	}

	// Failed Close finishes the stream - the temporary file, which is also
	// the upload lock, must not stay behind
	w.removeTempFile()
	return err
}

func (w *tempFileWriter) Cancel() {
	if w.finished {
		return
	}
	w.finished = true

	_ = w.file.Close()
	w.removeTempFile()
}

// removeTempFile removes the temporary file, it also releases the upload lock
func (w *tempFileWriter) removeTempFile() {
	_ = os.Remove(w.file.Name())
}
