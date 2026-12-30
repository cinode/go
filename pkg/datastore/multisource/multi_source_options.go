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

//nolint:staticcheck // multisource composes legacy datastore.DS
package multisource

import (
	"log/slog"
	"time"

	"github.com/cinode/go/pkg/datastore"
)

type Option func(*multiSourceDatastore)

func WithDynamicDataRefreshTime(refreshTime time.Duration) Option {
	return func(m *multiSourceDatastore) {
		m.dynamicDataRefreshTime = refreshTime
	}
}

func WithLogger(log *slog.Logger) Option {
	return func(m *multiSourceDatastore) {
		m.log = log
	}
}

func WithAdditionalDatastores(additional ...datastore.DS) Option {
	return func(m *multiSourceDatastore) {
		m.additional = append(m.additional, additional...)
	}
}

func WithNotFoundRecheckTime(notFoundRecheckTime time.Duration) Option {
	return func(m *multiSourceDatastore) {
		m.notFoundRecheckTime = notFoundRecheckTime
	}
}
