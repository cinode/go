//go:build !windows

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

package securefifo

import "os"

// tempFileRemovedWhileOpen tells whether the temporary file is removed while still open
const tempFileRemovedWhileOpen = true

// postCreateRemove removes the temporary file right after it is created, an unlinked
// file can still be accessed through already opened handles
func postCreateRemove(name string) error { return os.Remove(name) }

// postCloseRemove does nothing, the temporary file is already removed
func postCloseRemove(string) error { return nil }
