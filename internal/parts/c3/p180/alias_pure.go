//go:build !arm64 && !amd64

package p180

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "unsafe"
)
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn256
func Fn256(*base.Module, int32)
//go:linkname Fn408 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128.Fn408
func Fn408(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn460
func Fn460(*base.Module, int32)
//go:linkname Fn527 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p173.Fn527
func Fn527(*base.Module, int32, int32) int32
//go:linkname Fn679 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn679
func Fn679(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn719 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn719
func Fn719(*base.Module, int32)
//go:linkname Fn880 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn880
func Fn880(*base.Module, int32)
//go:linkname Fn1005 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn1005
func Fn1005(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1061 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn1061
func Fn1061(*base.Module, int32)
//go:linkname Fn1214 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn1214
func Fn1214(*base.Module, int32)
//go:linkname Fn1361 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn1361
func Fn1361(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1489 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn1489
func Fn1489(*base.Module, int32)
//go:linkname Fn1762 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn1762
func Fn1762(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1950 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn1950
func Fn1950(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2005 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn2005
func Fn2005(*base.Module, int32)
//go:linkname Fn2223 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn2223
func Fn2223(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2267 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn2267
func Fn2267(*base.Module, int32)
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn2476
func Fn2476(*base.Module, int32)
//go:linkname Fn2570 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn2570
func Fn2570(*base.Module, int32)
//go:linkname Fn2650 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn2650
func Fn2650(*base.Module, int32)
//go:linkname Fn2790 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn2790
func Fn2790(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn2799
func Fn2799(*base.Module, int32)
//go:linkname Fn3013 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn3013
func Fn3013(*base.Module, int32)
//go:linkname Fn3093 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn3093
func Fn3093(*base.Module, int32)
//go:linkname Fn3211 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p148.Fn3211
func Fn3211(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3238 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn3238
func Fn3238(*base.Module, int32)
//go:linkname Fn3472 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn3472
func Fn3472(*base.Module, int32)
//go:linkname Fn3599 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn3599
func Fn3599(*base.Module, int32)
//go:linkname Fn3747 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn3747
func Fn3747(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3756 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn3756
func Fn3756(*base.Module, int32)
//go:linkname Fn3951 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn3951
func Fn3951(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3961 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn3961
func Fn3961(*base.Module, int32)
//go:linkname Fn4071 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn4071
func Fn4071(*base.Module, int32)
//go:linkname Fn4141 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn4141
func Fn4141(*base.Module, int32)
//go:linkname Fn4327 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn4327
func Fn4327(*base.Module, int32)
//go:linkname Fn4490 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn4490
func Fn4490(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4535 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn4535
func Fn4535(*base.Module, int32)
//go:linkname Fn4766 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn4766
func Fn4766(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4775 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn4775
func Fn4775(*base.Module, int32)
//go:linkname Fn4877 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn4877
func Fn4877(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4887 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn4887
func Fn4887(*base.Module, int32)
//go:linkname Fn5043 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn5043
func Fn5043(*base.Module, int32)
//go:linkname Fn5115 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn5115
func Fn5115(*base.Module, int32, int32, int32) int32
//go:linkname Fn5157 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn5157
func Fn5157(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5171 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn5171
func Fn5171(*base.Module, int32)
//go:linkname Fn5265 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p168.Fn5265
func Fn5265(*base.Module, int32, int32, int32) int32
//go:linkname Fn5333 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn5333
func Fn5333(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5352 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn5352
func Fn5352(*base.Module, int32)
//go:linkname Fn5454 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn5454
func Fn5454(*base.Module, int32, int32, int32) int32
//go:linkname Fn5496 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn5496
func Fn5496(*base.Module, int32)
//go:linkname Fn5579 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn5579
func Fn5579(*base.Module, int32, int32, int32) int32
//go:linkname Fn5618 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn5618
func Fn5618(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5627 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn5627
func Fn5627(*base.Module, int32)
//go:linkname Fn5702 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn5702
func Fn5702(*base.Module, int32)
//go:linkname Fn5808 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn5808
func Fn5808(*base.Module, int32, int32, int32) int32
//go:linkname Fn5849 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn5849
func Fn5849(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5878 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn5878
func Fn5878(*base.Module, int32)
//go:linkname Fn6092 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6092
func Fn6092(*base.Module, int32)
//go:linkname Fn6177 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn6177
func Fn6177(*base.Module, int32, int32, int32) int32
//go:linkname Fn6216 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn6216
func Fn6216(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6225 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6225
func Fn6225(*base.Module, int32)
//go:linkname Fn6332 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6332
func Fn6332(*base.Module, int32)
//go:linkname Fn6419 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn6419
func Fn6419(*base.Module, int32, int32, int32) int32
//go:linkname Fn6460 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn6460
func Fn6460(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6479 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6479
func Fn6479(*base.Module, int32)
//go:linkname Fn6578 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn6578
func Fn6578(*base.Module, int32, int32, int32) int32
//go:linkname Fn6619 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn6619
func Fn6619(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6633 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6633
func Fn6633(*base.Module, int32)
//go:linkname Fn6721 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn6721
func Fn6721(*base.Module, int32, int32, int32) int32
//go:linkname Fn6756 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p161.Fn6756
func Fn6756(*base.Module, int32) int32
//go:linkname Fn6765 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn6765
func Fn6765(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6785 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6785
func Fn6785(*base.Module, int32)
//go:linkname Fn6877 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn6877
func Fn6877(*base.Module, int32, int32, int32) int32
//go:linkname Fn6919 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn6919
func Fn6919(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6933 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn6933
func Fn6933(*base.Module, int32)
//go:linkname Fn7032 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn7032
func Fn7032(*base.Module, int32, int32, int32) int32
//go:linkname Fn7066 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p161.Fn7066
func Fn7066(*base.Module, int32) int32
//go:linkname Fn7076 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn7076
func Fn7076(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7115 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn7115
func Fn7115(*base.Module, int32)
//go:linkname Fn7222 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn7222
func Fn7222(*base.Module, int32, int32, int32) int32
//go:linkname Fn7266 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn7266
func Fn7266(*base.Module, int32)
//go:linkname Fn7337 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn7337
func Fn7337(*base.Module, int32, int32, int32) int32
//go:linkname Fn7382 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn7382
func Fn7382(*base.Module, int32)
//go:linkname Fn7486 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p168.Fn7486
func Fn7486(*base.Module, int32, int32, int32) int32
//go:linkname Fn7541 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p139.Fn7541
func Fn7541(*base.Module, int32, int32, int32) int32
//go:linkname Fn7548 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p162.Fn7548
func Fn7548(*base.Module, int32, int32, int32) int32
//go:linkname Fn7555 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn7555
func Fn7555(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7608 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn7608
func Fn7608(*base.Module, int32)
//go:linkname Fn7759 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p168.Fn7759
func Fn7759(*base.Module, int32, int32, int32) int32
//go:linkname Fn7799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p157.Fn7799
func Fn7799(*base.Module, int32) int32
//go:linkname Fn7816 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p139.Fn7816
func Fn7816(*base.Module, int32, int32, int32) int32
//go:linkname Fn7823 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p162.Fn7823
func Fn7823(*base.Module, int32, int32, int32) int32
//go:linkname Fn7830 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn7830
func Fn7830(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn7921 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn7921
func Fn7921(*base.Module, int32)
//go:linkname Fn8131 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn8131
func Fn8131(*base.Module, int32, int32, int32) int32
//go:linkname Fn8174 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn8174
func Fn8174(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8280 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn8280
func Fn8280(*base.Module, int32)
//go:linkname Fn8481 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p164.Fn8481
func Fn8481(*base.Module, int32, int32, int32) int32
//go:linkname Fn8522 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn8522
func Fn8522(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8536 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn8536
func Fn8536(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn8629
func Fn8629(*base.Module, int32)
//go:linkname Fn8737 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p168.Fn8737
func Fn8737(*base.Module, int32, int32, int32) int32
//go:linkname Fn8792 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p139.Fn8792
func Fn8792(*base.Module, int32, int32, int32) int32
//go:linkname Fn8799 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p162.Fn8799
func Fn8799(*base.Module, int32, int32, int32) int32
//go:linkname Fn8805 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn8805
func Fn8805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8879 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn8879
func Fn8879(*base.Module, int32)
//go:linkname Fn9011 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn9011
func Fn9011(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9027 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn9027
func Fn9027(*base.Module, int32)
//go:linkname Fn9156 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn9156
func Fn9156(*base.Module, int32)
//go:linkname Fn9340 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn9340
func Fn9340(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9379 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn9379
func Fn9379(*base.Module, int32)
//go:linkname Fn9595 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn9595
func Fn9595(*base.Module, int32)
//go:linkname Fn9741 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn9741
func Fn9741(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9769 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn9769
func Fn9769(*base.Module, int32)
//go:linkname Fn10004 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn10004
func Fn10004(*base.Module, int32)
//go:linkname Fn10126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn10126
func Fn10126(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10145 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn10145
func Fn10145(*base.Module, int32)
//go:linkname Fn10255 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn10255
func Fn10255(*base.Module, int32)
//go:linkname Fn10385 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn10385
func Fn10385(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10439 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn10439
func Fn10439(*base.Module, int32)
//go:linkname Fn10695 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn10695
func Fn10695(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10714 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn10714
func Fn10714(*base.Module, int32)
//go:linkname Fn10919 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn10919
func Fn10919(*base.Module, int32)
//go:linkname Fn11037 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn11037
func Fn11037(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11088 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn11088
func Fn11088(*base.Module, int32)
//go:linkname Fn11316 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn11316
func Fn11316(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11375 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn11375
func Fn11375(*base.Module, int32)
//go:linkname Fn11701 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn11701
func Fn11701(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11710 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn11710
func Fn11710(*base.Module, int32)
//go:linkname Fn11833 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn11833
func Fn11833(*base.Module, int32)
//go:linkname Fn11936 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn11936
func Fn11936(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11945 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn11945
func Fn11945(*base.Module, int32)
//go:linkname Fn12021 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn12021
func Fn12021(*base.Module, int32)
//go:linkname Fn12126 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn12126
func Fn12126(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12140 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn12140
func Fn12140(*base.Module, int32)
//go:linkname Fn12270 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149.Fn12270
func Fn12270(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12284 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150.Fn12284
func Fn12284(*base.Module, int32)
