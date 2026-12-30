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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/public/datastore"
	"github.com/cinode/go/pkg/internal/utilities/securefifo"
)

var (
	ErrWebConnectionError = errors.New("connection error")
)

type webConnector struct {
	client           *http.Client
	customizeRequest func(*http.Request) error
	baseURL          string
}

var _ datastore.StorageBackend = (*webConnector)(nil)

type WebConnectorOption func(*webConnector)

func WebOptionHTTPClient(client *http.Client) WebConnectorOption {
	return func(wc *webConnector) { wc.client = client }
}

func WebOptionCustomizeRequest(f func(*http.Request) error) WebConnectorOption {
	return func(wc *webConnector) { wc.customizeRequest = f }
}

// FromWeb returns Datastore implementation that connects to external url
//
// The data is validated locally, the server does not have to be trusted.
func FromWeb(baseURL string, options ...WebConnectorOption) (*datastore.DS, error) {
	s, err := newStorageWeb(baseURL, options...)
	if err != nil {
		return nil, err
	}
	return datastore.New(s), nil
}

func newStorageWeb(baseURL string, options ...WebConnectorOption) (*webConnector, error) {
	_, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	ret := &webConnector{
		baseURL:          baseURL,
		client:           http.DefaultClient,
		customizeRequest: func(r *http.Request) error { return nil },
	}

	for _, o := range options {
		o(ret)
	}

	return ret, nil
}

func (w *webConnector) Kind() string {
	return "Web"
}

func (w *webConnector) Address() string {
	return w.baseURL
}

func (w *webConnector) OpenReadStream(ctx context.Context, name *blob.Name) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.baseURL+name.String(), http.NoBody)
	if err != nil {
		return nil, err
	}

	res, err := w.do(req)
	if err != nil {
		return nil, err
	}

	err = w.errCheck(res)
	if err != nil {
		res.Body.Close()
		return nil, err
	}

	return res.Body, nil
}

// OpenWriteStream starts a new upload.
//
// The data is collected locally and sent to the server on Close. Streaming it directly would
// require aborting the request on Cancel, the server would then hold its upload lock until
// it notices that, which may be long after Cancel returns.
func (w *webConnector) OpenWriteStream(
	ctx context.Context,
	name *blob.Name,
) (datastore.WriteCloseCanceller, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, w.baseURL+name.String(), http.NoBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("Accept", "application/json")

	buff, err := securefifo.New()
	if err != nil {
		return nil, err
	}

	return &webWriter{w: w, req: req, buff: buff}, nil
}

type webWriter struct {
	w    *webConnector
	req  *http.Request
	buff securefifo.Writer
	size int64

	// finished is set once Close or Cancel was called, methods of a single
	// stream are never called concurrently thus no locking is needed
	finished bool
}

func (w *webWriter) Write(b []byte) (int, error) {
	if w.finished {
		return 0, errStreamFinished
	}
	n, err := w.buff.Write(b)
	w.size += int64(n)
	return n, err
}

func (w *webWriter) Close() error {
	if w.finished {
		return errStreamFinished
	}
	w.finished = true

	data, err := w.buff.Done()
	if err != nil {
		w.buff.Close()
		return err
	}
	body := &webUploadBody{r: data}
	defer body.Close()

	if w.size > 0 {
		w.req.Body = body
		w.req.ContentLength = w.size
	}

	res, err := w.w.do(w.req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	return w.w.errCheck(res)
}

func (w *webWriter) Cancel() {
	if w.finished {
		return
	}
	w.finished = true
	w.buff.Close()
}

// webUploadBody allows closing the data while the http client still uses it, the
// client may read and close the request body even after it returned the response
type webUploadBody struct {
	r      io.ReadCloser
	m      sync.Mutex
	closed bool
}

func (b *webUploadBody) Read(p []byte) (int, error) {
	b.m.Lock()
	defer b.m.Unlock()
	if b.closed {
		return 0, errStreamFinished
	}
	return b.r.Read(p)
}

func (b *webUploadBody) Close() error {
	b.m.Lock()
	defer b.m.Unlock()
	if b.closed {
		return nil
	}
	b.closed = true
	return b.r.Close()
}

func (w *webConnector) Exists(ctx context.Context, name *blob.Name) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, w.baseURL+name.String(), http.NoBody)
	if err != nil {
		return false, err
	}
	res, err := w.do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()

	err = w.errCheck(res)
	if errors.Is(err, datastore.ErrNotFound) {
		return false, nil
	}

	if err == nil {
		return true, nil
	}
	return false, err
}

func (w *webConnector) Delete(ctx context.Context, name *blob.Name) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, w.baseURL+name.String(), http.NoBody)
	if err != nil {
		return err
	}

	res, err := w.do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	return w.errCheck(res)
}

func (w *webConnector) do(req *http.Request) (*http.Response, error) {
	err := w.customizeRequest(req)
	if err != nil {
		return nil, err
	}

	return w.client.Do(req)
}

func (w *webConnector) errCheck(res *http.Response) error {
	if res.StatusCode == http.StatusNotFound {
		return datastore.ErrNotFound
	}
	if res.StatusCode == http.StatusBadRequest {
		msg := webErrResponse{}
		err := json.NewDecoder(res.Body).Decode(&msg)
		if err == nil {
			err := webErrFromCode(msg.Code)
			if err != nil {
				return err
			}
			return fmt.Errorf(
				"%w: response status code: %v (%v), error code: %v, error message: %v",
				ErrWebConnectionError,
				res.StatusCode,
				res.Status,
				msg.Code,
				msg.Message,
			)
		}
		// Fallthrough to code below if can't decode json error
	}
	if res.StatusCode >= 400 {
		return fmt.Errorf(
			"%w: response status code: %v (%v)",
			ErrWebConnectionError,
			res.StatusCode,
			res.Status,
		)
	}
	return nil
}
