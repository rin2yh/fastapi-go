//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn1109 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn1109
func Fn1109(*base.Module, int32, int32, int32)
//go:linkname Fn3496 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn3496
func Fn3496(*base.Module, int32, int32, int32)
//go:linkname Fn3499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p160.Fn3499
func Fn3499(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p143.Fn3502
func Fn3502(*base.Module, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn3510
func Fn3510(*base.Module, int32) int32
//go:linkname Fn3550 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn3550
func Fn3550(*base.Module, int32, int32) int32
//go:linkname Fn3552 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn3552
func Fn3552(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3554 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p170.Fn3554
func Fn3554(*base.Module, int32, int32) int32
//go:linkname Fn3560 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn3560
func Fn3560(*base.Module, int32) int32
//go:linkname Fn3575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p178.Fn3575
func Fn3575(*base.Module, int32, int32, int32) int32
//go:linkname Fn3576 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p169.Fn3576
func Fn3576(*base.Module, int32, int32) int32
//go:linkname Fn3595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn3595
func Fn3595(*base.Module, int32)
//go:linkname Fn3607 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn3607
func Fn3607(*base.Module, int32) int32
//go:linkname Fn3608 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p143.Fn3608
func Fn3608(*base.Module, int32, int32, int32) int32
//go:linkname Fn3622 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn3622
func Fn3622(*base.Module, int32, int32, int32)
//go:linkname Fn3625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn3625
func Fn3625(*base.Module, int32) int32
//go:linkname Fn6492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn6492
func Fn6492(*base.Module, int32)
//go:linkname Fn6511 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn6511
func Fn6511(*base.Module, int32) int32
//go:linkname Fn6515 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn6515
func Fn6515(*base.Module, int32, int32, int32) int32
//go:linkname Fn6522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn6522
func Fn6522(*base.Module, int32, int32, int32)
//go:linkname Fn6525 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn6525
func Fn6525(*base.Module, int32) int32
//go:linkname Fn6535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn6535
func Fn6535(*base.Module, int32)
//go:linkname Fn6546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn6546
func Fn6546(*base.Module, int32)
//go:linkname Fn6553 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p175.Fn6553
func Fn6553(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6558 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6558
func Fn6558(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6700 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p176.Fn6700
func Fn6700(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p180.Fn6701
func Fn6701(*base.Module, int32, int32) int32
//go:linkname Fn6702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn6702
func Fn6702(*base.Module, int32, int32, int32) int32
//go:linkname Fn6703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p165.Fn6703
func Fn6703(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6704 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p175.Fn6704
func Fn6704(*base.Module, int32, int32) int32
//go:linkname Fn6705 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158.Fn6705
func Fn6705(*base.Module, int32)
//go:linkname Fn8439 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn8439
func Fn8439(*base.Module, int32)
//go:linkname Fn8475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn8475
func Fn8475(*base.Module, int32) int32
//go:linkname Fn8476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p142.Fn8476
func Fn8476(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8478 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn8478
func Fn8478(*base.Module, int32, int32, int32)
//go:linkname Fn8485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn8485
func Fn8485(*base.Module, int32) int32
//go:linkname Fn8491 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p159.Fn8491
func Fn8491(*base.Module, int32)
//go:linkname Fn8501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn8501
func Fn8501(*base.Module, int32)
//go:linkname Fn8513 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn8513
func Fn8513(*base.Module, int32, int32, int32)
//go:linkname Fn8514 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn8514
func Fn8514(*base.Module, int32, int32) int32
//go:linkname Fn8687 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p140.Fn8687
func Fn8687(*base.Module, int32, int32, int32) int32
//go:linkname Fn8688 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn8688
func Fn8688(*base.Module)
//go:linkname Fn8709 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p171.Fn8709
func Fn8709(*base.Module, int32, int32) int32
//go:linkname Fn8710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn8710
func Fn8710(*base.Module) int32
//go:linkname Fn8712 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p172.Fn8712
func Fn8712(*base.Module, int32, int32) int32
//go:linkname Fn8713 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn8713
func Fn8713(*base.Module, int32) int32
//go:linkname Fn8720 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p175.Fn8720
func Fn8720(*base.Module, int32, int32) int32
//go:linkname Fn9344 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p155.Fn9344
func Fn9344(*base.Module, int32, int32, int32) int32
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn9345
func Fn9345(*base.Module) int32
//go:linkname Fn9346 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p170.Fn9346
func Fn9346(*base.Module) int32
//go:linkname Fn9347 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p106.Fn9347
func Fn9347(*base.Module) int32
//go:linkname Fn9348 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p180.Fn9348
func Fn9348(*base.Module) int32
//go:linkname Fn9349 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p180.Fn9349
func Fn9349(*base.Module) int32
//go:linkname Fn9350 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p180.Fn9350
func Fn9350(*base.Module) int32
//go:linkname Fn9351 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p181.Fn9351
func Fn9351(*base.Module) int32
//go:linkname Fn9352 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p172.Fn9352
func Fn9352(*base.Module, int32, int32) int32
//go:linkname Fn9353 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p157.Fn9353
func Fn9353(*base.Module, int32, int32, int32) int32
//go:linkname Fn9354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn9354
func Fn9354(*base.Module, int32) int32
//go:linkname Fn9355 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p138.Fn9355
func Fn9355(*base.Module, int32, int32) int32
//go:linkname Fn9356 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p159.Fn9356
func Fn9356(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p175.Fn9357
func Fn9357(*base.Module, int32, int32, int32) int32
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p173.Fn9358
func Fn9358(*base.Module, int32, int32, int32) int32
//go:linkname Fn9359 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn9359
func Fn9359(*base.Module, int32, int32, int32) int32
//go:linkname Fn9360 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p175.Fn9360
func Fn9360(*base.Module, int32) int32
//go:linkname Fn9363 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p178.Fn9363
func Fn9363(*base.Module, int32, int32)
//go:linkname Fn9364 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn9364
func Fn9364(*base.Module, int32, int32, int32)
