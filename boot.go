package fastapi

import (
	"sync"

	"github.com/rin2yh/go-fastapi-wasm2go/internal/py"
)

// booted is the interpreter image every worker starts from.
var booted = sync.OnceValues(func() (*py.Image, error) {
	fsys, err := guestFS()
	if err != nil {
		return nil, err
	}
	return py.NewImage(fsys, &worker{})
})
