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

package multisource

import (
	"log/slog"
	"time"

	"github.com/cinode/go-core/public/datastore"
)

type Option func(*multiSourceBackend)

func WithDynamicDataRefreshTime(refreshTime time.Duration) Option {
	return func(m *multiSourceBackend) {
		m.dynamicDataRefreshTime = refreshTime
	}
}

func WithLogger(log *slog.Logger) Option {
	return func(m *multiSourceBackend) {
		m.log = log
	}
}

func WithAdditionalDatastores(additional ...*datastore.DS) Option {
	return func(m *multiSourceBackend) {
		m.additional = append(m.additional, additional...)
	}
}

func WithNotFoundRecheckTime(notFoundRecheckTime time.Duration) Option {
	return func(m *multiSourceBackend) {
		m.notFoundRecheckTime = notFoundRecheckTime
	}
}
