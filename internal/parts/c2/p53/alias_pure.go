//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn1337 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p138.Fn1337
func Fn1337(*base.Module, int32, int32, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p154.Fn1341
func Fn1341(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1351 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p124.Fn1351
func Fn1351(*base.Module, int32, int32, int32)
//go:linkname Fn1354 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn1354
func Fn1354(*base.Module, int32) int32
//go:linkname Fn1453 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p156.Fn1453
func Fn1453(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4894 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn4894
func Fn4894(*base.Module, int32)
//go:linkname Fn4925 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn4925
func Fn4925(*base.Module, int32) int32
//go:linkname Fn4931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn4931
func Fn4931(*base.Module, int32, int32, int32) int32
//go:linkname Fn4944 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn4944
func Fn4944(*base.Module, int32, int32, int32)
//go:linkname Fn4947 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn4947
func Fn4947(*base.Module, int32) int32
//go:linkname Fn4969 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn4969
func Fn4969(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4979 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p145.Fn4979
func Fn4979(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5146 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn5146
func Fn5146(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5254 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn5254
func Fn5254(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5258 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn5258
func Fn5258(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6104 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn6104
func Fn6104(*base.Module, int32)
//go:linkname Fn6117 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn6117
func Fn6117(*base.Module, int32) int32
//go:linkname Fn6125 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn6125
func Fn6125(*base.Module, int32, int32, int32)
//go:linkname Fn6128 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn6128
func Fn6128(*base.Module, int32) int32
//go:linkname Fn6131 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn6131
func Fn6131(*base.Module, int32, int32, int32) int32
//go:linkname Fn6230 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn6230
func Fn6230(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn6241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn6241
func Fn6241(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn6244
func Fn6244(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn6255
func Fn6255(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn6256
func Fn6256(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6257 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn6257
func Fn6257(*base.Module, int32, int32) int32
//go:linkname Fn7968 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn7968
func Fn7968(*base.Module, int32)
//go:linkname Fn7987 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn7987
func Fn7987(*base.Module, int32) int32
//go:linkname Fn7993 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p139.Fn7993
func Fn7993(*base.Module, int32, int32, int32) int32
//go:linkname Fn8000 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125.Fn8000
func Fn8000(*base.Module, int32, int32, int32)
//go:linkname Fn8025 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn8025
func Fn8025(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8036 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171.Fn8036
func Fn8036(*base.Module, int32, int32) int32
//go:linkname Fn8137 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p158.Fn8137
func Fn8137(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8152 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p160.Fn8152
func Fn8152(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p149.Fn8157
func Fn8157(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn8158 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn8158
func Fn8158(*base.Module, int32, int32) int32
//go:linkname Fn8163 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p166.Fn8163
func Fn8163(*base.Module, int32, int32) int32
//go:linkname Fn8173 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn8173
func Fn8173(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8175 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p169.Fn8175
func Fn8175(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8187 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p134.Fn8187
func Fn8187(*base.Module, int32, int32) int32
//go:linkname Fn8268 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn8268
func Fn8268(*base.Module, int32, int32) int32
//go:linkname Fn11087 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p175.Fn11087
func Fn11087(*base.Module, int32)
//go:linkname Fn11106 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn11106
func Fn11106(*base.Module, int32) int32
//go:linkname Fn11107 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137.Fn11107
func Fn11107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p126.Fn11121
func Fn11121(*base.Module, int32, int32, int32)
//go:linkname Fn11124 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p172.Fn11124
func Fn11124(*base.Module, int32) int32
//go:linkname Fn11132 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p153.Fn11132
func Fn11132(*base.Module, int32)
//go:linkname Fn11143 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11143
func Fn11143(*base.Module, int32)
//go:linkname Fn11264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p149.Fn11264
func Fn11264(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn11267 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn11267
func Fn11267(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn11292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p159.Fn11292
func Fn11292(*base.Module)
//go:linkname Fn11310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn11310
func Fn11310(*base.Module, int32, int32) int32
//go:linkname Fn11311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn11311
func Fn11311(*base.Module, int32, int32) int32
//go:linkname Fn11343 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p165.Fn11343
func Fn11343(*base.Module, int32, int32, int32) int32
//go:linkname Fn11347 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11347
func Fn11347(*base.Module, int32, int32) int32
