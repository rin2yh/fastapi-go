module github.com/rin2yh/go-fastapi-wasm2go

go 1.27

// The translated parts are modules of their own: one module may hold 500 MiB at most.
// Inside this repository, go.work makes the build use the folders instead of these versions.
require (
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0 v0.0.0-20261230024102-75f31b6dbbb3
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1 v0.0.0-20261230024102-75f31b6dbbb3
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2 v0.0.0-20261230024102-75f31b6dbbb3
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3 v0.0.0-20261230024102-75f31b6dbbb3
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h v0.0.0-20261230024102-75f31b6dbbb3
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p v0.0.0-20261230024102-75f31b6dbbb3
)
