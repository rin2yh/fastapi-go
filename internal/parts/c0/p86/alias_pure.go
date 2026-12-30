//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "unsafe"
)
//go:linkname Fn384 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p143.Fn384
func Fn384(*base.Module, int32, int32, int32) int32
//go:linkname Fn386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p161.Fn386
func Fn386(*base.Module, int32, int32) int32
//go:linkname Fn389 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn389
func Fn389(*base.Module, int32, int32, int32)
//go:linkname Fn390 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn390
func Fn390(*base.Module, int32, int32, int32, int32)
//go:linkname Fn393 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p125.Fn393
func Fn393(*base.Module, int32, int32) int32
//go:linkname Fn400 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p133.Fn400
func Fn400(*base.Module, int32, int32, int32) int32
//go:linkname Fn402 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn402
func Fn402(*base.Module, int32, int32, int32)
//go:linkname Fn411 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn411
func Fn411(*base.Module, int32) int32
//go:linkname Fn412 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p164.Fn412
func Fn412(*base.Module, int32, int32) int32
//go:linkname Fn424 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn424
func Fn424(*base.Module, int32) int32
//go:linkname Fn526 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p144.Fn526
func Fn526(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn540 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn540
func Fn540(*base.Module, int32, int32, int32) int32
//go:linkname Fn632 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p125.Fn632
func Fn632(*base.Module, int32, int32) int32
//go:linkname Fn1366 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p133.Fn1366
func Fn1366(*base.Module, int32, int32, int32) int32
//go:linkname Fn1374 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn1374
func Fn1374(*base.Module, int32, int32, int32)
//go:linkname Fn1407 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn1407
func Fn1407(*base.Module, int32, int32, int32)
//go:linkname Fn1502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn1502
func Fn1502(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1504 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn1504
func Fn1504(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2025 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn2025
func Fn2025(*base.Module, int32, int32, int32)
//go:linkname Fn2026 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn2026
func Fn2026(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2028 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p133.Fn2028
func Fn2028(*base.Module, int32, int32, int32) int32
//go:linkname Fn2032 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn2032
func Fn2032(*base.Module, int32) int32
//go:linkname Fn2033 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p164.Fn2033
func Fn2033(*base.Module, int32, int32) int32
//go:linkname Fn2063 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn2063
func Fn2063(*base.Module, int32, int32) int32
//go:linkname Fn2378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p133.Fn2378
func Fn2378(*base.Module, int32, int32, int32) int32
//go:linkname Fn2382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn2382
func Fn2382(*base.Module, int32, int32, int32)
//go:linkname Fn2385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn2385
func Fn2385(*base.Module, int32) int32
//go:linkname Fn2395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn2395
func Fn2395(*base.Module, int32)
//go:linkname Fn2412 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p168.Fn2412
func Fn2412(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2889 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p124.Fn2889
func Fn2889(*base.Module, int32, int32, int32) int32
//go:linkname Fn2890 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn2890
func Fn2890(*base.Module, int32)
//go:linkname Fn2892 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn2892
func Fn2892(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2983 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p164.Fn2983
func Fn2983(*base.Module, int32, int32) int32
//go:linkname Fn3449 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p114.Fn3449
func Fn3449(*base.Module, int32, int32, int32)
//go:linkname Fn3640 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p146.Fn3640
func Fn3640(*base.Module, int32, int32, int32) int32
//go:linkname Fn3645 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn3645
func Fn3645(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3670 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn3670
func Fn3670(*base.Module) int32
//go:linkname Fn3671 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p163.Fn3671
func Fn3671(*base.Module, int32, int32) int32
//go:linkname Fn3692 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn3692
func Fn3692(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6553 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn6553
func Fn6553(*base.Module, int32, int32, int32)
//go:linkname Fn6556 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn6556
func Fn6556(*base.Module, int32) int32
//go:linkname Fn6710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn6710
func Fn6710(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8164 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn8164
func Fn8164(*base.Module, int32)
//go:linkname Fn8188 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn8188
func Fn8188(*base.Module, int32) int32
//go:linkname Fn8190 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn8190
func Fn8190(*base.Module, int32, int32, int32) int32
//go:linkname Fn8198 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn8198
func Fn8198(*base.Module, int32, int32, int32)
//go:linkname Fn8201 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn8201
func Fn8201(*base.Module, int32) int32
//go:linkname Fn8211 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn8211
func Fn8211(*base.Module, int32)
//go:linkname Fn8375 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p128.Fn8375
func Fn8375(*base.Module, int32, int32, int32) int32
//go:linkname Fn8376 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn8376
func Fn8376(*base.Module)
//go:linkname Fn8378 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn8378
func Fn8378(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8383 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p172.Fn8383
func Fn8383(*base.Module, int32, int32) int32
//go:linkname Fn8407 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p136.Fn8407
func Fn8407(*base.Module)
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn9145
func Fn9145(*base.Module, int32)
//go:linkname Fn9193 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn9193
func Fn9193(*base.Module, int32, int32, int32)
//go:linkname Fn9194 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn9194
func Fn9194(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9195 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p169.Fn9195
func Fn9195(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9203 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p131.Fn9203
func Fn9203(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9213 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn9213
func Fn9213(*base.Module, int32) int32
//go:linkname Fn9221 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn9221
func Fn9221(*base.Module, int32)
//go:linkname Fn9238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p168.Fn9238
func Fn9238(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9526 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn9526
func Fn9526(*base.Module)
//go:linkname Fn9534 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p128.Fn9534
func Fn9534(*base.Module, int32, int32, int32) int32
//go:linkname Fn9822 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn9822
func Fn9822(*base.Module, int32, int32, int32)
//go:linkname Fn9825 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn9825
func Fn9825(*base.Module, int32) int32
//go:linkname Fn9826 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn9826
func Fn9826(*base.Module, int32, int32, int32) int32
//go:linkname Fn9933 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn9933
func Fn9933(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9980 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p164.Fn9980
func Fn9980(*base.Module, int32, int32) int32
//go:linkname Fn11579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p150.Fn11579
func Fn11579(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11582 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p131.Fn11582
func Fn11582(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11585 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115.Fn11585
func Fn11585(*base.Module, int32, int32, int32)
//go:linkname Fn11588 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn11588
func Fn11588(*base.Module, int32) int32
//go:linkname Fn11596 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p149.Fn11596
func Fn11596(*base.Module, int32)
//go:linkname Fn11736 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p128.Fn11736
func Fn11736(*base.Module, int32, int32, int32) int32
//go:linkname Fn11737 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p156.Fn11737
func Fn11737(*base.Module)
//go:linkname Fn11753 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p163.Fn11753
func Fn11753(*base.Module, int32, int32) int32
//go:linkname Fn11754 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn11754
func Fn11754(*base.Module) int32
//go:linkname Fn11757 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p164.Fn11757
func Fn11757(*base.Module, int32, int32) int32
//go:linkname Fn11758 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p120.Fn11758
func Fn11758(*base.Module, int32, int32) int32
//go:linkname Fn12494 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p151.Fn12494
func Fn12494(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn13239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn13239
func Fn13239(*base.Module, int32)
//go:linkname Fn13246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116.Fn13246
func Fn13246(*base.Module, int32, int32, int32)
//go:linkname Fn13286 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn13286
func Fn13286(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn13288 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p126.Fn13288
func Fn13288(*base.Module, int32, int32) int32
//go:linkname Fn13289 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p129.Fn13289
func Fn13289(*base.Module, int32, int32) int32
//go:linkname Fn13296 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p161.Fn13296
func Fn13296(*base.Module, int32, int32) int32
//go:linkname Fn13297 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn13297
func Fn13297(*base.Module, int32) int32
//go:linkname Fn13301 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p131.Fn13301
func Fn13301(*base.Module, int32, int32) int32
//go:linkname Fn13317 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p143.Fn13317
func Fn13317(*base.Module, int32, int32) int32
//go:linkname Fn13318 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn13318
func Fn13318(*base.Module, int32) int32
//go:linkname Fn13320 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p170.Fn13320
func Fn13320(*base.Module, int32) int32
//go:linkname Fn13321 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn13321
func Fn13321(*base.Module, int32, int32) int32
//go:linkname Fn13432 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p177.Fn13432
func Fn13432(*base.Module, int32)
//go:linkname Fn13451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn13451
func Fn13451(*base.Module, int32, int32, int32) int32
//go:linkname Fn13458 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p172.Fn13458
func Fn13458(*base.Module, int32, int32) int32
//go:linkname Fn13461 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116.Fn13461
func Fn13461(*base.Module, int32, int32, int32)
//go:linkname Fn13464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn13464
func Fn13464(*base.Module, int32) int32
//go:linkname Fn13485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p168.Fn13485
func Fn13485(*base.Module, int32, int32, int32, int32)
//go:linkname Fn13583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn13583
func Fn13583(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn13593 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p157.Fn13593
func Fn13593(*base.Module, int32, int32, int32, int32)
//go:linkname Fn13594 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p169.Fn13594
func Fn13594(*base.Module, int32, int32, int32, int32)
//go:linkname Fn13609 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p125.Fn13609
func Fn13609(*base.Module, int32, int32) int32
//go:linkname Fn13911 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn13911
func Fn13911(*base.Module, int32, int32, int32) int32
//go:linkname Fn13916 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116.Fn13916
func Fn13916(*base.Module, int32, int32, int32)
//go:linkname Fn13918 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn13918
func Fn13918(*base.Module, int32) int32
//go:linkname Fn13962 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p155.Fn13962
func Fn13962(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn13969 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p163.Fn13969
func Fn13969(*base.Module, int32, int32) int32
//go:linkname Fn13970 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p173.Fn13970
func Fn13970(*base.Module) int32
//go:linkname Fn14063 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p134.Fn14063
func Fn14063(*base.Module, int32, int32, int32) int32
//go:linkname Fn14065 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p116.Fn14065
func Fn14065(*base.Module, int32, int32, int32)
//go:linkname Fn14322 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p153.Fn14322
func Fn14322(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
