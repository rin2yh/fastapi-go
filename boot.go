package fastapi

import (
	"sync"

	"github.com/rin2yh/go-fastapi-wasm2go/internal/py"
)

var booted = sync.OnceValues(func() (*py.Image, error) {
	fsys, err := guestFS()
	if err != nil {
		return nil, err
	}
	return py.NewImage(fsys, &worker{}, errorsPy)
})
