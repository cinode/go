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

package blenc

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

// Tests run in a synctest bubble, the clock there advances only when all goroutines are blocked
func TestMonotonicVersionSource(t *testing.T) {
	micros := func() uint64 { return uint64(time.Now().UnixMicro()) }

	t.Run("follow the clock", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			generate := monotonicVersionSource(time.Now)

			require.Equal(t, micros(), generate())

			time.Sleep(time.Millisecond)
			require.Equal(t, micros(), generate())
		})
	})

	t.Run("increase the version if the clock did not advance", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			generate := monotonicVersionSource(time.Now)

			start := micros()
			require.Equal(t, start, generate())
			require.Equal(t, start+1, generate())
			require.Equal(t, start+2, generate())
		})
	})

	t.Run("do not decrease the version if the clock goes backwards", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			shift := time.Duration(0)
			generate := monotonicVersionSource(func() time.Time { return time.Now().Add(-shift) })

			start := micros()
			require.Equal(t, start, generate())

			shift = time.Second
			require.Equal(t, start+1, generate())
		})
	})

	t.Run("unique versions when generated concurrently", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			generate := monotonicVersionSource(time.Now)

			const workers, perWorker = 8, 100
			versions := make(chan uint64, workers*perWorker)

			var wg sync.WaitGroup
			for range workers {
				wg.Go(func() {
					for range perWorker {
						versions <- generate()
					}
				})
			}
			wg.Wait()
			close(versions)

			seen := map[uint64]bool{}
			for v := range versions {
				require.False(t, seen[v], "duplicated version %d", v)
				seen[v] = true
			}
			require.Len(t, seen, workers*perWorker)
		})
	})
}
