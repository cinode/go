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

package base58compat

import (
	"bytes"
	"math/rand/v2"
	"testing"

	"github.com/cinode/go-core/public/blob"
	"github.com/cinode/go-core/shared/base58"
	jbenet "github.com/jbenet/go-base58"
	"github.com/stretchr/testify/require"
)

const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

// requireSameEncode checks that both implementations encode data the same way
func requireSameEncode(t *testing.T, data []byte) {
	t.Helper()
	require.Equal(t, jbenet.Encode(data), base58.Encode(data), "data: %v", data)
}

// requireSameDecode checks that both implementations decode s the same
// way. jbenet signals invalid input with an empty result, go-core with an
// error. Blob names must be accepted or rejected as before the split
// (non-empty decoded value of at most 0x7F bytes).
func requireSameDecode(t *testing.T, s string) {
	t.Helper()

	old := jbenet.Decode(s)
	decoded, err := base58.Decode(s)
	if err != nil {
		require.Empty(t, old, "input: %q", s)
	} else {
		require.True(t, bytes.Equal(old, decoded), "input: %q", s)
	}

	_, err = blob.NameFromString(s)
	oldValidName := len(old) != 0 && len(old) <= 0x7F
	require.Equal(t, oldValidName, err == nil, "input: %q", s)
}

func randomData(r *rand.Rand) []byte {
	data := make([]byte, r.IntN(140))
	for i := range data {
		data[i] = byte(r.Uint32())
	}
	// Leading zeros are encoded in a special way
	for i := range min(len(data), r.IntN(10)) {
		data[i] = 0
	}
	return data
}

func randomString(r *rand.Rand) string {
	s := make([]byte, r.IntN(200))
	for i := range s {
		switch r.IntN(20) {
		case 0:
			s[i] = byte(r.Uint32()) // invalid characters, including non-ASCII
		case 1, 2:
			s[i] = '1' // leading zeros
		default:
			s[i] = alphabet[r.IntN(len(alphabet))]
		}
	}
	return string(s)
}

func TestBase58SameAsJbenet(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		requireSameEncode(t, randomData(r))
		requireSameDecode(t, randomString(r))
	}

	for _, s := range []string{"", "1", "11", "0", "O", "I", "l", "z", "\x00", "ą", "1\xff"} {
		requireSameDecode(t, s)
	}
}

func FuzzBase58Encode(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0})
	f.Add([]byte{0, 0, 1})
	f.Add([]byte("Hello world"))
	f.Fuzz(requireSameEncode)
}

func FuzzBase58Decode(f *testing.F) {
	for _, s := range []string{"", "1", "11", "z", "0", "ą", "KDc2ijtWc9mGxb5hP29YSBgkMLH8wCWnVimpvP3M6jdAk"} {
		f.Add(s)
	}
	f.Fuzz(requireSameDecode)
}
