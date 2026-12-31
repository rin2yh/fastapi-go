module github.com/rin2yh/go-fastapi-wasm2go

go 1.27

// The translated parts are modules of their own: one module may hold 500 MiB at most.
// Inside this repository the replace lines below make the build use the folders; a module that requires this
// one does not read them and gets these versions.
require (
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0 v0.0.0-20261231074344-aa0d42f48ce5
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1 v0.0.0-20261231074344-aa0d42f48ce5
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2 v0.0.0-20261231074344-aa0d42f48ce5
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3 v0.0.0-20261231074344-aa0d42f48ce5
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h v0.0.0-20261231074344-aa0d42f48ce5
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p v0.0.0-20261231074344-aa0d42f48ce5
)

replace (
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0 => ./internal/parts/c0
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1 => ./internal/parts/c1
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2 => ./internal/parts/c2
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3 => ./internal/parts/c3
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h => ./internal/parts/h
	github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p => ./internal/parts/p
)
