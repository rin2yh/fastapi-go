//go:build !arm64 && !amd64

package p139

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p159.Fn256
func Fn256(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn269 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn269
func Fn269(*base.Module, int32, int32, int32)
//go:linkname Fn401 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p161.Fn401
func Fn401(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn539 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p142.Fn539
func Fn539(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn543 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn543
func Fn543(*base.Module, int32, int32, int32)
//go:linkname Fn546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn546
func Fn546(*base.Module, int32) int32
//go:linkname Fn556 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158.Fn556
func Fn556(*base.Module, int32)
//go:linkname Fn699 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn699
func Fn699(*base.Module)
//go:linkname Fn1608 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn1608
func Fn1608(*base.Module, int32)
//go:linkname Fn1622 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn1622
func Fn1622(*base.Module, int32, int32, int32)
//go:linkname Fn1634 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn1634
func Fn1634(*base.Module, int32) int32
//go:linkname Fn1721 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn1721
func Fn1721(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1817 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn1817
func Fn1817(*base.Module, int32, int32, int32)
//go:linkname Fn1830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158.Fn1830
func Fn1830(*base.Module, int32)
//go:linkname Fn1842 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn1842
func Fn1842(*base.Module, int32, int32) int32
//go:linkname Fn2002 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn2002
func Fn2002(*base.Module)
//go:linkname Fn2648 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn2648
func Fn2648(*base.Module, int32, int32, int32)
//go:linkname Fn2920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn2920
func Fn2920(*base.Module, int32, int32, int32)
//go:linkname Fn2966 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn2966
func Fn2966(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn3049
func Fn3049(*base.Module, int32)
//go:linkname Fn3081 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn3081
func Fn3081(*base.Module, int32, int32, int32)
//go:linkname Fn3084 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn3084
func Fn3084(*base.Module, int32) int32
//go:linkname Fn3092 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p120.Fn3092
func Fn3092(*base.Module, int32) float64
//go:linkname Fn3096 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158.Fn3096
func Fn3096(*base.Module, int32)
//go:linkname Fn3107 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn3107
func Fn3107(*base.Module, int32, int32) int32
//go:linkname Fn3189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn3189
func Fn3189(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3329 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn3329
func Fn3329(*base.Module)
//go:linkname Fn5040 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn5040
func Fn5040(*base.Module, int32, int32, int32) int32
//go:linkname Fn5043 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn5043
func Fn5043(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5044 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn5044
func Fn5044(*base.Module, int32)
//go:linkname Fn5046 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn5046
func Fn5046(*base.Module, int32, int32, int32)
//go:linkname Fn5051 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn5051
func Fn5051(*base.Module, int32, int32, int32) int32
//go:linkname Fn5056 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn5056
func Fn5056(*base.Module, int32, int32) int32
//go:linkname Fn5057 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn5057
func Fn5057(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5146 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn5146
func Fn5146(*base.Module, int32)
//go:linkname Fn5362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p142.Fn5362
func Fn5362(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5384 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn5384
func Fn5384(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn5385
func Fn5385(*base.Module, int32)
//go:linkname Fn5387 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn5387
func Fn5387(*base.Module, int32, int32, int32)
//go:linkname Fn5396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn5396
func Fn5396(*base.Module, int32, int32) int32
//go:linkname Fn5397 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn5397
func Fn5397(*base.Module, int32, int32, int32)
//go:linkname Fn5485 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn5485
func Fn5485(*base.Module, int32, int32, int32) int32
//go:linkname Fn5507 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn5507
func Fn5507(*base.Module, int32, int32, int32) int32
//go:linkname Fn5510 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn5510
func Fn5510(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn5522
func Fn5522(*base.Module, int32, int32) int32
//go:linkname Fn5597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn5597
func Fn5597(*base.Module, int32)
//go:linkname Fn5798 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn5798
func Fn5798(*base.Module, int32, int32, int32)
//go:linkname Fn5843 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn5843
func Fn5843(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5893 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p142.Fn5893
func Fn5893(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5916 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn5916
func Fn5916(*base.Module, int32, int32, int32) int32
//go:linkname Fn5919 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn5919
func Fn5919(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5920 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn5920
func Fn5920(*base.Module, int32)
//go:linkname Fn5922 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn5922
func Fn5922(*base.Module, int32, int32, int32)
//go:linkname Fn5930 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p138.Fn5930
func Fn5930(*base.Module, int32) int32
//go:linkname Fn5931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn5931
func Fn5931(*base.Module, int32, int32) int32
//go:linkname Fn5932 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn5932
func Fn5932(*base.Module, int32, int32, int32)
//go:linkname Fn6131 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn6131
func Fn6131(*base.Module, int32)
//go:linkname Fn6267 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn6267
func Fn6267(*base.Module, int32, int32, int32) int32
//go:linkname Fn6286 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn6286
func Fn6286(*base.Module, int32, int32, int32) int32
//go:linkname Fn6289 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn6289
func Fn6289(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6290 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn6290
func Fn6290(*base.Module, int32)
//go:linkname Fn6292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn6292
func Fn6292(*base.Module, int32, int32, int32)
//go:linkname Fn6300 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn6300
func Fn6300(*base.Module, int32, int32) int32
//go:linkname Fn6301 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6301
func Fn6301(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6393 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn6393
func Fn6393(*base.Module, int32)
//go:linkname Fn6430 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn6430
func Fn6430(*base.Module, int32, int32, int32)
//go:linkname Fn6475 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p162.Fn6475
func Fn6475(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn6476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p159.Fn6476
func Fn6476(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6754 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn6754
func Fn6754(*base.Module, int32, int32, int32) int32
//go:linkname Fn6775 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn6775
func Fn6775(*base.Module, int32, int32, int32) int32
//go:linkname Fn6778 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn6778
func Fn6778(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6779 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn6779
func Fn6779(*base.Module, int32)
//go:linkname Fn6782 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn6782
func Fn6782(*base.Module, int32, int32, int32)
//go:linkname Fn6791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn6791
func Fn6791(*base.Module, int32, int32) int32
//go:linkname Fn6792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn6792
func Fn6792(*base.Module, int32, int32, int32)
//go:linkname Fn6878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn6878
func Fn6878(*base.Module, int32)
//go:linkname Fn6918 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn6918
func Fn6918(*base.Module, int32, int32, int32) int32
//go:linkname Fn6935 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn6935
func Fn6935(*base.Module, int32, int32, int32) int32
//go:linkname Fn6938 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn6938
func Fn6938(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6951 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn6951
func Fn6951(*base.Module, int32, int32) int32
//go:linkname Fn7035 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn7035
func Fn7035(*base.Module, int32)
//go:linkname Fn7079 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn7079
func Fn7079(*base.Module, int32, int32, int32) int32
//go:linkname Fn7082 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn7082
func Fn7082(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7083 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn7083
func Fn7083(*base.Module, int32)
//go:linkname Fn7086 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn7086
func Fn7086(*base.Module, int32, int32, int32)
//go:linkname Fn7091 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn7091
func Fn7091(*base.Module, int32, int32, int32) int32
//go:linkname Fn7095 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p138.Fn7095
func Fn7095(*base.Module, int32) int32
//go:linkname Fn7096 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn7096
func Fn7096(*base.Module, int32, int32) int32
//go:linkname Fn7097 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn7097
func Fn7097(*base.Module, int32, int32, int32)
//go:linkname Fn7189 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn7189
func Fn7189(*base.Module, int32)
//go:linkname Fn7236 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn7236
func Fn7236(*base.Module, int32, int32, int32) int32
//go:linkname Fn7239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn7239
func Fn7239(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn7240
func Fn7240(*base.Module, int32)
//go:linkname Fn7242 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn7242
func Fn7242(*base.Module, int32, int32, int32)
//go:linkname Fn7247 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn7247
func Fn7247(*base.Module, int32, int32, int32) int32
//go:linkname Fn7252 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn7252
func Fn7252(*base.Module, int32, int32) int32
//go:linkname Fn7253 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn7253
func Fn7253(*base.Module, int32, int32, int32)
//go:linkname Fn7339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p177.Fn7339
func Fn7339(*base.Module, int32)
//go:linkname Fn7374 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn7374
func Fn7374(*base.Module, int32, int32, int32) int32
//go:linkname Fn7395 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn7395
func Fn7395(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7396 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn7396
func Fn7396(*base.Module, int32)
//go:linkname Fn7399 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn7399
func Fn7399(*base.Module, int32, int32, int32)
//go:linkname Fn7407 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p138.Fn7407
func Fn7407(*base.Module, int32) int32
//go:linkname Fn7408 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn7408
func Fn7408(*base.Module, int32, int32) int32
//go:linkname Fn7409 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn7409
func Fn7409(*base.Module, int32, int32, int32)
//go:linkname Fn7586 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn7586
func Fn7586(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn7595
func Fn7595(*base.Module, int32, int32, int32) int32
//go:linkname Fn7702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn7702
func Fn7702(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7703 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn7703
func Fn7703(*base.Module, int32)
//go:linkname Fn7706 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn7706
func Fn7706(*base.Module, int32, int32, int32)
//go:linkname Fn7711 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn7711
func Fn7711(*base.Module, int32, int32, int32) int32
//go:linkname Fn7716 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn7716
func Fn7716(*base.Module, int32, int32) int32
//go:linkname Fn7717 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn7717
func Fn7717(*base.Module, int32, int32, int32)
//go:linkname Fn7793 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn7793
func Fn7793(*base.Module, int32)
//go:linkname Fn7816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn7816
func Fn7816(*base.Module, int32, int32, int32)
//go:linkname Fn7866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn7866
func Fn7866(*base.Module, int32, int32, int32)
//go:linkname Fn8002 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p161.Fn8002
func Fn8002(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8014 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p175.Fn8014
func Fn8014(*base.Module, int32, int32) int32
//go:linkname Fn8105 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn8105
func Fn8105(*base.Module, int32, int32, int32)
//go:linkname Fn8316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn8316
func Fn8316(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p142.Fn8476
func Fn8476(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8499 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn8499
func Fn8499(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8500 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn8500
func Fn8500(*base.Module, int32)
//go:linkname Fn8503 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn8503
func Fn8503(*base.Module, int32, int32, int32)
//go:linkname Fn8512 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn8512
func Fn8512(*base.Module, int32, int32) int32
//go:linkname Fn8513 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn8513
func Fn8513(*base.Module, int32, int32, int32)
//go:linkname Fn8834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn8834
func Fn8834(*base.Module, int32, int32, int32) int32
//go:linkname Fn8850 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166.Fn8850
func Fn8850(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8851 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn8851
func Fn8851(*base.Module, int32)
//go:linkname Fn8854 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn8854
func Fn8854(*base.Module, int32, int32, int32)
//go:linkname Fn8863 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn8863
func Fn8863(*base.Module, int32, int32) int32
//go:linkname Fn8864 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn8864
func Fn8864(*base.Module, int32, int32, int32)
//go:linkname Fn9085 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn9085
func Fn9085(*base.Module, int32, int32, int32)
//go:linkname Fn9099 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p156.Fn9099
func Fn9099(*base.Module, int32)
//go:linkname Fn9292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p136.Fn9292
func Fn9292(*base.Module, int32, int32, int32) int32
//go:linkname Fn9294 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p158.Fn9294
func Fn9294(*base.Module, int32)
//go:linkname Fn10080 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p129.Fn10080
func Fn10080(*base.Module, int32, int32, int32)
//go:linkname Fn10092 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn10092
func Fn10092(*base.Module, int32, int32, int32) int32
//go:linkname Fn10099 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn10099
func Fn10099(*base.Module, int32) int32
//go:linkname Fn11273 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn11273
func Fn11273(*base.Module, int32, int32, int32) int32
//go:linkname Fn11275 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p130.Fn11275
func Fn11275(*base.Module, int32, int32, int32)
//go:linkname Fn11284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn11284
func Fn11284(*base.Module, int32) int32
//go:linkname Fn11322 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn11322
func Fn11322(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p142.Fn11362
func Fn11362(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11364 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p130.Fn11364
func Fn11364(*base.Module, int32, int32, int32)
//go:linkname Fn11375 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p159.Fn11375
func Fn11375(*base.Module, int32)
//go:linkname Fn11386 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn11386
func Fn11386(*base.Module, int32, int32) int32
//go:linkname Fn11492 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p161.Fn11492
func Fn11492(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11541 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn11541
func Fn11541(*base.Module)
//go:linkname Fn11546 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn11546
func Fn11546(*base.Module, int32)
//go:linkname Fn12251 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p182.Fn12251
func Fn12251(*base.Module, int32)
//go:linkname Fn12266 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p130.Fn12266
func Fn12266(*base.Module, int32, int32, int32)
//go:linkname Fn12277 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p159.Fn12277
func Fn12277(*base.Module, int32)
//go:linkname Fn12288 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn12288
func Fn12288(*base.Module, int32, int32) int32
//go:linkname Fn12366 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn12366
func Fn12366(*base.Module)
//go:linkname Fn12602 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p130.Fn12602
func Fn12602(*base.Module, int32, int32, int32)
//go:linkname Fn12609 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p179.Fn12609
func Fn12609(*base.Module, int32) int32
//go:linkname Fn12610 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144.Fn12610
func Fn12610(*base.Module, int32, int32, int32) int32
//go:linkname Fn12693 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn12693
func Fn12693(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
