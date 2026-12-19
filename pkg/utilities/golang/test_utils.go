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

package golang

import (
	"os"
	"strings"
	"testing"
)

func SetTestOsArgs(t *testing.T, args ...string) {
	currentArgs := os.Args
	os.Args = args
	t.Cleanup(func() { os.Args = currentArgs })
}

// UnsetTestEnvPrefix unsets all environment variables starting with the prefix for the duration of the test.
// Unlike os.Clearenv, it keeps variables the system depends on, such as SystemRoot needed by sockets on Windows.
func UnsetTestEnvPrefix(t *testing.T, prefix string) {
	for _, e := range os.Environ() {
		name, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(name, prefix) {
			t.Setenv(name, "") // restores the original value once the test is finished
			os.Unsetenv(name)
		}
	}
}
