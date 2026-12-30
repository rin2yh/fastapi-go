//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn206 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn206
func Fn206(*base.Module, int32)
//go:linkname Fn225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p114.Fn225
func Fn225(*base.Module, int32, int32, int32)
//go:linkname Fn226 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p144.Fn226
func Fn226(*base.Module, int32, int32, int32, int32)
//go:linkname Fn227 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p152.Fn227
func Fn227(*base.Module, int32, int32, int32, int32)
//go:linkname Fn236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn236
func Fn236(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn244
func Fn244(*base.Module, int32) int32
//go:linkname Fn264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p151.Fn264
func Fn264(*base.Module, int32, int32, int32, int32)
//go:linkname Fn274 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p153.Fn274
func Fn274(*base.Module, int32, int32, int32) int32
//go:linkname Fn351 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn351
func Fn351(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn363 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p147.Fn363
func Fn363(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1221 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p133.Fn1221
func Fn1221(*base.Module, int32)
//go:linkname Fn2447 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn2447
func Fn2447(*base.Module, int32, int32, int32) int32
//go:linkname Fn2448 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn2448
func Fn2448(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115.Fn2460
func Fn2460(*base.Module, int32, int32, int32)
//go:linkname Fn2463 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn2463
func Fn2463(*base.Module, int32) int32
//go:linkname Fn2478 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p144.Fn2478
func Fn2478(*base.Module, int32, int32, int32) int32
//go:linkname Fn2495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p132.Fn2495
func Fn2495(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2662 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p142.Fn2662
func Fn2662(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn2678
func Fn2678(*base.Module) int32
//go:linkname Fn2681 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn2681
func Fn2681(*base.Module, int32, int32) int32
//go:linkname Fn2770 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p144.Fn2770
func Fn2770(*base.Module, int32, int32, int32, int32)
//go:linkname Fn2805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p147.Fn2805
func Fn2805(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5484 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn5484
func Fn5484(*base.Module, int32)
//go:linkname Fn5501 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p132.Fn5501
func Fn5501(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5502 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p147.Fn5502
func Fn5502(*base.Module, int32, int32) int32
//go:linkname Fn5503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p153.Fn5503
func Fn5503(*base.Module, int32) int32
//go:linkname Fn5509 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn5509
func Fn5509(*base.Module, int32, int32, int32) int32
//go:linkname Fn5516 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115.Fn5516
func Fn5516(*base.Module, int32, int32, int32)
//go:linkname Fn5519 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn5519
func Fn5519(*base.Module, int32) int32
//go:linkname Fn5551 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p132.Fn5551
func Fn5551(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5653 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p143.Fn5653
func Fn5653(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5654 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn5654
func Fn5654(*base.Module, int32, int32) int32
//go:linkname Fn5669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn5669
func Fn5669(*base.Module, int32) int32
//go:linkname Fn5685 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p144.Fn5685
func Fn5685(*base.Module, int32, int32) int32
//go:linkname Fn5688 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p143.Fn5688
func Fn5688(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5752 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p147.Fn5752
func Fn5752(*base.Module, int32, int32) int32
//go:linkname Fn5843 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn5843
func Fn5843(*base.Module, int32, int32) int32
//go:linkname Fn5844 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn5844
func Fn5844(*base.Module, int32, int32) int32
//go:linkname Fn5845 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn5845
func Fn5845(*base.Module, int32, int32) int32
//go:linkname Fn6392 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn6392
func Fn6392(*base.Module, int32, int32, int32) int32
//go:linkname Fn6406 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115.Fn6406
func Fn6406(*base.Module, int32, int32, int32)
//go:linkname Fn6409 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn6409
func Fn6409(*base.Module, int32) int32
//go:linkname Fn6414 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p147.Fn6414
func Fn6414(*base.Module, int32, int32) int32
//go:linkname Fn6415 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn6415
func Fn6415(*base.Module, int32, int32) int32
//go:linkname Fn6510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p143.Fn6510
func Fn6510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn7242
func Fn7242(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115.Fn7247
func Fn7247(*base.Module, int32, int32, int32)
//go:linkname Fn7249 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn7249
func Fn7249(*base.Module, int32) int32
//go:linkname Fn7289 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn7289
func Fn7289(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7301 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p146.Fn7301
func Fn7301(*base.Module, int32)
//go:linkname Fn7314 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p149.Fn7314
func Fn7314(*base.Module, int32, int32) int32
//go:linkname Fn7317 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn7317
func Fn7317(*base.Module, int32)
//go:linkname Fn7335 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn7335
func Fn7335(*base.Module, int32) int32
//go:linkname Fn7343 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn7343
func Fn7343(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7346 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115.Fn7346
func Fn7346(*base.Module, int32, int32, int32)
//go:linkname Fn7383 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p136.Fn7383
func Fn7383(*base.Module, int32, int32, int32)
//go:linkname Fn7464 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn7464
func Fn7464(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7497 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn7497
func Fn7497(*base.Module) int32
//go:linkname Fn7500 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148.Fn7500
func Fn7500(*base.Module, int32, int32) int32
//go:linkname Fn7783 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn7783
func Fn7783(*base.Module, int32, int32, int32) int32
//go:linkname Fn7795 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p116.Fn7795
func Fn7795(*base.Module, int32, int32, int32)
//go:linkname Fn7798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn7798
func Fn7798(*base.Module, int32) int32
//go:linkname Fn7819 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn7819
func Fn7819(*base.Module, int32, int32) int32
//go:linkname Fn7900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn7900
func Fn7900(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn7936 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p140.Fn7936
func Fn7936(*base.Module) int32
//go:linkname Fn8256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn8256
func Fn8256(*base.Module, int32)
//go:linkname Fn8273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn8273
func Fn8273(*base.Module, int32) int32
//go:linkname Fn8274 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn8274
func Fn8274(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8287 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p116.Fn8287
func Fn8287(*base.Module, int32, int32, int32)
//go:linkname Fn8290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn8290
func Fn8290(*base.Module, int32) int32
//go:linkname Fn8322 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p132.Fn8322
func Fn8322(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8405 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p141.Fn8405
func Fn8405(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8452 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn8452
func Fn8452(*base.Module, int32, int32) int32
//go:linkname Fn8468 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p144.Fn8468
func Fn8468(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9133 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn9133
func Fn9133(*base.Module, int32) int32
//go:linkname Fn9141 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p116.Fn9141
func Fn9141(*base.Module, int32, int32, int32)
//go:linkname Fn9143 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn9143
func Fn9143(*base.Module, int32) int32
//go:linkname Fn9144 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn9144
func Fn9144(*base.Module, int32, int32, int32) int32
//go:linkname Fn9188 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p143.Fn9188
func Fn9188(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
