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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSetTestOsArgs(t *testing.T) {
	SetTestOsArgs(t, "initial", "args")
	t.Run("sub-test", func(t *testing.T) {
		SetTestOsArgs(t, "other", "set", "of", "args")
		require.Equal(t, []string{"other", "set", "of", "args"}, os.Args)
	})
	require.Equal(t, []string{"initial", "args"}, os.Args)
}

func TestUnsetTestEnvPrefix(t *testing.T) {
	t.Setenv("TEST_UNSET_ENV_PREFIX_A", "a")
	t.Setenv("TEST_UNSET_ENV_PREFIX_B", "b")
	t.Setenv("TEST_OTHER_ENV", "other")

	t.Run("sub-test", func(t *testing.T) {
		UnsetTestEnvPrefix(t, "TEST_UNSET_ENV_PREFIX_")

		_, found := os.LookupEnv("TEST_UNSET_ENV_PREFIX_A")
		require.False(t, found)
		_, found = os.LookupEnv("TEST_UNSET_ENV_PREFIX_B")
		require.False(t, found)
		require.Equal(t, "other", os.Getenv("TEST_OTHER_ENV"))
	})

	require.Equal(t, "a", os.Getenv("TEST_UNSET_ENV_PREFIX_A"))
	require.Equal(t, "b", os.Getenv("TEST_UNSET_ENV_PREFIX_B"))
}
