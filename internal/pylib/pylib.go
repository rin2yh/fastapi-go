// Package pylib holds the Python library the guest imports from: the standard library and FastAPI.
package pylib

import _ "embed"

//go:embed python.zip
var Zip []byte
