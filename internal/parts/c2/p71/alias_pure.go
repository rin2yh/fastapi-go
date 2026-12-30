//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn1478 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn1478
func Fn1478(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn1486
func Fn1486(*base.Module, int32, int32, int32)
//go:linkname Fn1488 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn1488
func Fn1488(*base.Module, int32) int32
//go:linkname Fn1533 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p161.Fn1533
func Fn1533(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn1534
func Fn1534(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1541 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn1541
func Fn1541(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn1542
func Fn1542(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3445 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn3445
func Fn3445(*base.Module, int32, int32, int32)
//go:linkname Fn3446 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn3446
func Fn3446(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3456 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn3456
func Fn3456(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3462 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p170.Fn3462
func Fn3462(*base.Module, int32, int32) int32
//go:linkname Fn3464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn3464
func Fn3464(*base.Module, int32) int32
//go:linkname Fn3483 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn3483
func Fn3483(*base.Module, int32, int32) int32
//go:linkname Fn3484 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn3484
func Fn3484(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3493 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn3493
func Fn3493(*base.Module, int32, int32, int32, int32)
//go:linkname Fn3571 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn3571
func Fn3571(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3584 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn3584
func Fn3584(*base.Module, int32, int32) int32
//go:linkname Fn3585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn3585
func Fn3585(*base.Module, int32, int32) int32
//go:linkname Fn3595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn3595
func Fn3595(*base.Module, int32, int32) int32
//go:linkname Fn3639 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn3639
func Fn3639(*base.Module, int32, int32) int32
//go:linkname Fn3640 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn3640
func Fn3640(*base.Module) int32
//go:linkname Fn3662 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn3662
func Fn3662(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3663 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p136.Fn3663
func Fn3663(*base.Module, int32, int32) int32
//go:linkname Fn4485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn4485
func Fn4485(*base.Module, int32)
//go:linkname Fn4496 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn4496
func Fn4496(*base.Module, int32) int32
//go:linkname Fn4501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn4501
func Fn4501(*base.Module, int32, int32, int32) int32
//go:linkname Fn4502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn4502
func Fn4502(*base.Module, int32, int32, int32)
//go:linkname Fn4505 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn4505
func Fn4505(*base.Module, int32) int32
//go:linkname Fn4524 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn4524
func Fn4524(*base.Module, int32, int32) int32
//go:linkname Fn4535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn4535
func Fn4535(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn4585
func Fn4585(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5667 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn5667
func Fn5667(*base.Module, int32, int32, int32) int32
//go:linkname Fn5680 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn5680
func Fn5680(*base.Module, int32, int32, int32)
//go:linkname Fn5683 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn5683
func Fn5683(*base.Module, int32) int32
//go:linkname Fn5684 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p168.Fn5684
func Fn5684(*base.Module, int32, int32) int32
//go:linkname Fn5685 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn5685
func Fn5685(*base.Module, int32, int32) int32
//go:linkname Fn5882 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn5882
func Fn5882(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7235 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn7235
func Fn7235(*base.Module, int32, int32, int32) int32
//go:linkname Fn7238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn7238
func Fn7238(*base.Module, int32, int32, int32)
//go:linkname Fn7240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn7240
func Fn7240(*base.Module, int32) int32
//go:linkname Fn7284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn7284
func Fn7284(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7286 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn7286
func Fn7286(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7294 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn7294
func Fn7294(*base.Module, int32, int32) int32
//go:linkname Fn7295 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn7295
func Fn7295(*base.Module, int32, int32) int32
//go:linkname Fn7296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn7296
func Fn7296(*base.Module, int32, int32, int32, int32)
//go:linkname Fn7297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn7297
func Fn7297(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8538 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn8538
func Fn8538(*base.Module, int32, int32, int32) int32
//go:linkname Fn8545 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn8545
func Fn8545(*base.Module, int32, int32, int32)
//go:linkname Fn8548 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn8548
func Fn8548(*base.Module, int32) int32
//go:linkname Fn8649 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn8649
func Fn8649(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8729 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn8729
func Fn8729(*base.Module, int32, int32, int32) int32
//go:linkname Fn8736 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn8736
func Fn8736(*base.Module, int32, int32, int32)
//go:linkname Fn8739 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn8739
func Fn8739(*base.Module, int32) int32
//go:linkname Fn8873 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162.Fn8873
func Fn8873(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9598 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn9598
func Fn9598(*base.Module, int32)
//go:linkname Fn9612 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn9612
func Fn9612(*base.Module, int32, int32, int32) int32
//go:linkname Fn9626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn9626
func Fn9626(*base.Module, int32, int32, int32)
//go:linkname Fn9629 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn9629
func Fn9629(*base.Module, int32) int32
//go:linkname Fn9730 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn9730
func Fn9730(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9758 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn9758
func Fn9758(*base.Module, int32, int32) int32
