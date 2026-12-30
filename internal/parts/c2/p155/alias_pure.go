//go:build !arm64 && !amd64

package p155

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "unsafe"
)
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn256
func Fn256(*base.Module) int32
//go:linkname Fn380 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p176.Fn380
func Fn380(*base.Module, int32, int32, int32) int32
//go:linkname Fn381 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn381
func Fn381(*base.Module, int32, int32, int32) int32
//go:linkname Fn382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn382
func Fn382(*base.Module, int32, int32) int32
//go:linkname Fn416 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn416
func Fn416(*base.Module, int32)
//go:linkname Fn417 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn417
func Fn417(*base.Module, int32, int32, int32) int32
//go:linkname Fn547 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn547
func Fn547(*base.Module) int32
//go:linkname Fn548 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn548
func Fn548(*base.Module, int32)
//go:linkname Fn549 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn549
func Fn549(*base.Module, int32, int32, int32) int32
//go:linkname Fn557 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn557
func Fn557(*base.Module, int32, int32, int32) int32
//go:linkname Fn558 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn558
func Fn558(*base.Module, int32, int32, int32) int32
//go:linkname Fn559 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn559
func Fn559(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn868
func Fn868(*base.Module) int32
//go:linkname Fn869 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn869
func Fn869(*base.Module, int32)
//go:linkname Fn870 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p157.Fn870
func Fn870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1921 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p150.Fn1921
func Fn1921(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2451 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn2451
func Fn2451(*base.Module, int32, int32, int32)
//go:linkname Fn2537 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn2537
func Fn2537(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2560 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn2560
func Fn2560(*base.Module, int32, int32, int32) int32
//go:linkname Fn2561 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn2561
func Fn2561(*base.Module, int32, int32, int32) int32
//go:linkname Fn2562 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn2562
func Fn2562(*base.Module, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn2567
func Fn2567(*base.Module) int32
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn2574
func Fn2574(*base.Module, int32)
//go:linkname Fn2575 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn2575
func Fn2575(*base.Module, int32, int32, int32) int32
//go:linkname Fn3199 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn3199
func Fn3199(*base.Module, int32, int32, int32)
//go:linkname Fn3314 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p161.Fn3314
func Fn3314(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3602 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn3602
func Fn3602(*base.Module, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn3603
func Fn3603(*base.Module, int32, int32, int32) int32
//go:linkname Fn3604 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn3604
func Fn3604(*base.Module, int32, int32) int32
//go:linkname Fn4053 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn4053
func Fn4053(*base.Module, int32, int32, int32) int32
//go:linkname Fn4054 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn4054
func Fn4054(*base.Module, int32, int32, int32) int32
//go:linkname Fn4055 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn4055
func Fn4055(*base.Module, int32, int32) int32
//go:linkname Fn4121 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p127.Fn4121
func Fn4121(*base.Module, int32, int32, int32)
//go:linkname Fn4142 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn4142
func Fn4142(*base.Module, int32, int32, int32) int32
//go:linkname Fn4143 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn4143
func Fn4143(*base.Module, int32, int32, int32) int32
//go:linkname Fn4144 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn4144
func Fn4144(*base.Module, int32, int32) int32
//go:linkname Fn4263 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4263
func Fn4263(*base.Module) int32
//go:linkname Fn4264 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn4264
func Fn4264(*base.Module, int32)
//go:linkname Fn4265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn4265
func Fn4265(*base.Module, int32, int32, int32) int32
//go:linkname Fn4379 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn4379
func Fn4379(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4625 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4625
func Fn4625(*base.Module) int32
//go:linkname Fn4626 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn4626
func Fn4626(*base.Module, int32)
//go:linkname Fn4627 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p157.Fn4627
func Fn4627(*base.Module, int32, int32, int32) int32
//go:linkname Fn4864 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4864
func Fn4864(*base.Module) int32
//go:linkname Fn4865 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn4865
func Fn4865(*base.Module, int32)
//go:linkname Fn4866 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p157.Fn4866
func Fn4866(*base.Module, int32, int32, int32) int32
//go:linkname Fn4993 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn4993
func Fn4993(*base.Module) int32
//go:linkname Fn4994 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn4994
func Fn4994(*base.Module, int32)
//go:linkname Fn4995 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn4995
func Fn4995(*base.Module, int32, int32, int32) int32
//go:linkname Fn5119 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5119
func Fn5119(*base.Module, int32, int32, int32) int32
//go:linkname Fn5120 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5120
func Fn5120(*base.Module, int32, int32, int32) int32
//go:linkname Fn5121 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn5121
func Fn5121(*base.Module, int32, int32) int32
//go:linkname Fn5266 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5266
func Fn5266(*base.Module, int32, int32, int32) int32
//go:linkname Fn5267 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5267
func Fn5267(*base.Module, int32, int32, int32) int32
//go:linkname Fn5268 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn5268
func Fn5268(*base.Module, int32, int32) int32
//go:linkname Fn5541 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5541
func Fn5541(*base.Module, int32, int32, int32) int32
//go:linkname Fn5542 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5542
func Fn5542(*base.Module, int32, int32, int32) int32
//go:linkname Fn5543 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn5543
func Fn5543(*base.Module, int32, int32) int32
//go:linkname Fn5899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5899
func Fn5899(*base.Module, int32, int32, int32) int32
//go:linkname Fn5900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn5900
func Fn5900(*base.Module, int32, int32, int32) int32
//go:linkname Fn5901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn5901
func Fn5901(*base.Module, int32, int32) int32
//go:linkname Fn6181 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p161.Fn6181
func Fn6181(*base.Module, int32, int32) int32
//go:linkname Fn6244 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn6244
func Fn6244(*base.Module) int32
//go:linkname Fn6337 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn6337
func Fn6337(*base.Module, int32, int32, int32) int32
//go:linkname Fn6338 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn6338
func Fn6338(*base.Module, int32, int32, int32) int32
//go:linkname Fn6339 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn6339
func Fn6339(*base.Module, int32, int32) int32
//go:linkname Fn6365 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn6365
func Fn6365(*base.Module, int32)
//go:linkname Fn6366 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn6366
func Fn6366(*base.Module, int32, int32, int32) int32
//go:linkname Fn6829 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn6829
func Fn6829(*base.Module, int32, int32, int32) int32
//go:linkname Fn6830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn6830
func Fn6830(*base.Module, int32, int32, int32) int32
//go:linkname Fn6831 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn6831
func Fn6831(*base.Module, int32, int32) int32
//go:linkname Fn7239 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn7239
func Fn7239(*base.Module) int32
//go:linkname Fn7240 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn7240
func Fn7240(*base.Module, int32)
//go:linkname Fn7241 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p157.Fn7241
func Fn7241(*base.Module, int32, int32, int32) int32
//go:linkname Fn7362 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn7362
func Fn7362(*base.Module, int32, int32, int32) int32
//go:linkname Fn7431 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn7431
func Fn7431(*base.Module) int32
//go:linkname Fn7432 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn7432
func Fn7432(*base.Module, int32)
//go:linkname Fn7433 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn7433
func Fn7433(*base.Module, int32, int32, int32) int32
//go:linkname Fn7495 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn7495
func Fn7495(*base.Module, int32, int32, int32) int32
//go:linkname Fn7597 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn7597
func Fn7597(*base.Module, int32, int32, int32) int32
//go:linkname Fn7598 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn7598
func Fn7598(*base.Module, int32, int32, int32) int32
//go:linkname Fn7599 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn7599
func Fn7599(*base.Module, int32, int32) int32
//go:linkname Fn7677 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn7677
func Fn7677(*base.Module, int32, int32, int32) int32
//go:linkname Fn7757 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn7757
func Fn7757(*base.Module, int32, int32, int32) int32
//go:linkname Fn7839 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn7839
func Fn7839(*base.Module, int32, int32, int32) int32
//go:linkname Fn7931 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn7931
func Fn7931(*base.Module) int32
//go:linkname Fn7932 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn7932
func Fn7932(*base.Module, int32)
//go:linkname Fn7933 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn7933
func Fn7933(*base.Module, int32, int32, int32) int32
//go:linkname Fn7934 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn7934
func Fn7934(*base.Module, int32, int32, int32) int32
//go:linkname Fn8046 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn8046
func Fn8046(*base.Module, int32, int32, int32) int32
//go:linkname Fn8047 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn8047
func Fn8047(*base.Module, int32, int32, int32) int32
//go:linkname Fn8048 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn8048
func Fn8048(*base.Module, int32, int32) int32
//go:linkname Fn8145 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn8145
func Fn8145(*base.Module, int32, int32, int32) int32
//go:linkname Fn8230 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn8230
func Fn8230(*base.Module, int32, int32, int32) int32
//go:linkname Fn8333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn8333
func Fn8333(*base.Module, int32, int32, int32) int32
//go:linkname Fn8583 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn8583
func Fn8583(*base.Module, int32, int32, int32) int32
//go:linkname Fn8765 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn8765
func Fn8765(*base.Module, int32, int32, int32)
//go:linkname Fn8775 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn8775
func Fn8775(*base.Module, int32, int32, int32) int32
//go:linkname Fn8899 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn8899
func Fn8899(*base.Module, int32, int32, int32) int32
//go:linkname Fn8900 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn8900
func Fn8900(*base.Module, int32, int32, int32) int32
//go:linkname Fn8901 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn8901
func Fn8901(*base.Module, int32, int32) int32
//go:linkname Fn8903 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn8903
func Fn8903(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9165 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn9165
func Fn9165(*base.Module, int32, int32, int32) int32
//go:linkname Fn9309 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn9309
func Fn9309(*base.Module, int32, int32, int32) int32
//go:linkname Fn9310 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn9310
func Fn9310(*base.Module, int32, int32, int32) int32
//go:linkname Fn9311 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn9311
func Fn9311(*base.Module, int32, int32) int32
//go:linkname Fn9365 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn9365
func Fn9365(*base.Module, int32, int32, int32) int32
//go:linkname Fn9430 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn9430
func Fn9430(*base.Module, int32, int32, int32) int32
//go:linkname Fn9508 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn9508
func Fn9508(*base.Module, int32, int32, int32) int32
//go:linkname Fn9657 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p128.Fn9657
func Fn9657(*base.Module, int32, int32, int32)
//go:linkname Fn9667 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn9667
func Fn9667(*base.Module) int32
//go:linkname Fn9668 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn9668
func Fn9668(*base.Module, int32)
//go:linkname Fn9669 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn9669
func Fn9669(*base.Module, int32, int32, int32) int32
//go:linkname Fn9670 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn9670
func Fn9670(*base.Module, int32, int32, int32) int32
//go:linkname Fn9671 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn9671
func Fn9671(*base.Module, int32, int32, int32) int32
//go:linkname Fn9672 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn9672
func Fn9672(*base.Module, int32, int32) int32
//go:linkname Fn9673 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn9673
func Fn9673(*base.Module, int32, int32, int32) int32
//go:linkname Fn9762 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p163.Fn9762
func Fn9762(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9948 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn9948
func Fn9948(*base.Module, int32, int32, int32) int32
//go:linkname Fn10070 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn10070
func Fn10070(*base.Module, int32, int32, int32) int32
//go:linkname Fn10292 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn10292
func Fn10292(*base.Module) int32
//go:linkname Fn10293 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn10293
func Fn10293(*base.Module, int32)
//go:linkname Fn10294 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn10294
func Fn10294(*base.Module, int32, int32, int32) int32
//go:linkname Fn10295 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn10295
func Fn10295(*base.Module, int32, int32, int32) int32
//go:linkname Fn10412 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn10412
func Fn10412(*base.Module, int32, int32, int32) int32
//go:linkname Fn10413 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn10413
func Fn10413(*base.Module, int32, int32, int32) int32
//go:linkname Fn10414 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn10414
func Fn10414(*base.Module, int32, int32) int32
//go:linkname Fn10511 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn10511
func Fn10511(*base.Module, int32, int32, int32) int32
//go:linkname Fn10614 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn10614
func Fn10614(*base.Module, int32, int32, int32) int32
//go:linkname Fn10714 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn10714
func Fn10714(*base.Module, int32, int32, int32) int32
//go:linkname Fn10715 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn10715
func Fn10715(*base.Module, int32, int32, int32) int32
//go:linkname Fn10716 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn10716
func Fn10716(*base.Module, int32, int32) int32
//go:linkname Fn10800 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn10800
func Fn10800(*base.Module, int32, int32, int32) int32
//go:linkname Fn10834 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn10834
func Fn10834(*base.Module, int32, int32, int32) int32
//go:linkname Fn10835 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn10835
func Fn10835(*base.Module, int32, int32, int32) int32
//go:linkname Fn10836 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn10836
func Fn10836(*base.Module, int32, int32) int32
//go:linkname Fn10871 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn10871
func Fn10871(*base.Module, int32, int32, int32)
//go:linkname Fn10877 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn10877
func Fn10877(*base.Module) int32
//go:linkname Fn10878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn10878
func Fn10878(*base.Module, int32)
//go:linkname Fn10879 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p157.Fn10879
func Fn10879(*base.Module, int32, int32, int32) int32
//go:linkname Fn10915 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn10915
func Fn10915(*base.Module, int32, int32, int32) int32
//go:linkname Fn10990 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p177.Fn10990
func Fn10990(*base.Module) int32
//go:linkname Fn10991 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p173.Fn10991
func Fn10991(*base.Module, int32)
//go:linkname Fn10992 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p164.Fn10992
func Fn10992(*base.Module, int32, int32, int32) int32
//go:linkname Fn11061 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11061
func Fn11061(*base.Module, int32, int32, int32) int32
//go:linkname Fn11246 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11246
func Fn11246(*base.Module, int32, int32, int32) int32
//go:linkname Fn11401 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11401
func Fn11401(*base.Module, int32, int32, int32) int32
//go:linkname Fn11556 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11556
func Fn11556(*base.Module, int32, int32, int32) int32
//go:linkname Fn11676 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn11676
func Fn11676(*base.Module, int32, int32, int32) int32
//go:linkname Fn11677 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p179.Fn11677
func Fn11677(*base.Module, int32, int32, int32) int32
//go:linkname Fn11678 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p180.Fn11678
func Fn11678(*base.Module, int32, int32) int32
//go:linkname Fn11791 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p174.Fn11791
func Fn11791(*base.Module, int32, int32, int32) int32
