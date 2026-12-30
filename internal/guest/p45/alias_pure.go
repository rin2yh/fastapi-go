//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn96 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn96
func Fn96(*base.Module, int32, int32) int32
//go:linkname Fn121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn121
func Fn121(*base.Module, int32, int32, int32) int32
//go:linkname Fn131 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn131
func Fn131(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn241 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn241
func Fn241(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn242
func Fn242(*base.Module, int32) int32
//go:linkname Fn244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn244
func Fn244(*base.Module, int32) int32
//go:linkname Fn271 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn271
func Fn271(*base.Module, int32) int32
//go:linkname Fn277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn277
func Fn277(*base.Module, int32) int32
//go:linkname Fn278 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn278
func Fn278(*base.Module, int32) int32
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn577 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn577
func Fn577(*base.Module, int32, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn598 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn598
func Fn598(*base.Module, int32, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn761 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn761
func Fn761(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn859 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn859
func Fn859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn925 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn925
func Fn925(*base.Module, int32, int32, int32) int32
//go:linkname Fn927 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn927
func Fn927(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn1146
func Fn1146(*base.Module, int32, int32) int32
//go:linkname Fn1402 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1402
func Fn1402(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1542 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn1542
func Fn1542(*base.Module, int32, int32, int32) int32
//go:linkname Fn1545 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1545
func Fn1545(*base.Module, int32) int32
//go:linkname Fn1547 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1547
func Fn1547(*base.Module, int32, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1831
func Fn1831(*base.Module, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2068 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2068
func Fn2068(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2460
func Fn2460(*base.Module, int32) int32
//go:linkname Fn2467 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2467
func Fn2467(*base.Module, int32, int32) int32
//go:linkname Fn2468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2469 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2470 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2470
func Fn2470(*base.Module, int32, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2663
func Fn2663(*base.Module, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3056 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn3056
func Fn3056(*base.Module, int32, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3058 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3058
func Fn3058(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3070 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3070
func Fn3070(*base.Module, int32, int32) int32
//go:linkname Fn3112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3159
func Fn3159(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn3181
func Fn3181(*base.Module, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3605 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3605
func Fn3605(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
//go:linkname Fn3750 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn3750
func Fn3750(*base.Module, int32, int32, int32) int32
//go:linkname Fn4100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4100
func Fn4100(*base.Module, int32, int32)
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4131 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4131
func Fn4131(*base.Module, int32)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4143
func Fn4143(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4215
func Fn4215(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4225 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4225
func Fn4225(*base.Module, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4393 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4393
func Fn4393(*base.Module, int32, int32) int32
//go:linkname Fn4398 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn4398
func Fn4398(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn4400
func Fn4400(*base.Module, int32, int32, int32) int32
//go:linkname Fn4506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4506
func Fn4506(*base.Module, int32, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn5136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn5136
func Fn5136(*base.Module, int32) int32
//go:linkname Fn6040 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn6040
func Fn6040(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn6695
func Fn6695(*base.Module, int32, int32) int32
//go:linkname Fn6696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn6696
func Fn6696(*base.Module, int32, int32, int32) int32
//go:linkname Fn6697 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn6697
func Fn6697(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn6698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn6698
func Fn6698(*base.Module, int32, int32, int32) int32
//go:linkname Fn8544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8544
func Fn8544(*base.Module, int32)
//go:linkname Fn8563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn8563
func Fn8563(*base.Module)
//go:linkname Fn8564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn8564
func Fn8564(*base.Module, int32)
//go:linkname Fn8565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8565
func Fn8565(*base.Module, int32, int32)
//go:linkname Fn8566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8566
func Fn8566(*base.Module, int32)
//go:linkname Fn8567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8567
func Fn8567(*base.Module, int32, int32, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8579 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8579
func Fn8579(*base.Module, int32)
//go:linkname Fn8583 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8583
func Fn8583(*base.Module, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8602 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8602
func Fn8602(*base.Module, int32, int32, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8626 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn8626
func Fn8626(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8632
func Fn8632(*base.Module)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8641
func Fn8641(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8692
func Fn8692(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8694 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn8694
func Fn8694(*base.Module, int32, int32, int32) int32
//go:linkname Fn8695 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8695
func Fn8695(*base.Module, int32, int32) int32
//go:linkname Fn8696 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p15.Fn8696
func Fn8696(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8697 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn8697
func Fn8697(*base.Module, int32, int32)
//go:linkname Fn8704 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8704
func Fn8704(*base.Module, int32)
//go:linkname Fn8798 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn8798
func Fn8798(*base.Module, int32)
//go:linkname Fn8810 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn8810
func Fn8810(*base.Module, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8865 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8865
func Fn8865(*base.Module, int32)
//go:linkname Fn8868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8868
func Fn8868(*base.Module, int32)
//go:linkname Fn8988 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn8988
func Fn8988(*base.Module, int32)
//go:linkname Fn8991 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8991
func Fn8991(*base.Module, int32) int32
//go:linkname Fn9035 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9035
func Fn9035(*base.Module, int32)
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn9226
func Fn9226(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9345
func Fn9345(*base.Module, int32, int32, int32)
//go:linkname Fn9349 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn9349
func Fn9349(*base.Module, int32, int32, int32)
//go:linkname Fn9425 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9425
func Fn9425(*base.Module, int32, int32, int32)
//go:linkname Fn9433 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9433
func Fn9433(*base.Module, int32, int32, int32)
//go:linkname Fn9434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9434
func Fn9434(*base.Module, int32, int32)
//go:linkname Fn9468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9468
func Fn9468(*base.Module, int32, int32, int32)
//go:linkname Fn9486 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn9486
func Fn9486(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn9491
func Fn9491(*base.Module, int32, int32)
//go:linkname Fn9498 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9498
func Fn9498(*base.Module, int32, int32, int32)
//go:linkname Fn9503 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn9503
func Fn9503(*base.Module, int32, int32)
//go:linkname Fn9504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn9504
func Fn9504(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn9505
func Fn9505(*base.Module, int32, int32, int32)
//go:linkname Fn9507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn9507
func Fn9507(*base.Module, int32, int32, int32)
//go:linkname Fn9510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9510
func Fn9510(*base.Module, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9659 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9659
func Fn9659(*base.Module, int32, int32)
//go:linkname Fn9666 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p22.Fn9666
func Fn9666(*base.Module, int32, int32)
//go:linkname Fn9706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9706
func Fn9706(*base.Module, int32, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn9797 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn9797
func Fn9797(*base.Module, int32)
//go:linkname Fn9804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9804
func Fn9804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10097 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn10097
func Fn10097(*base.Module, int32, int32, int32)
//go:linkname Fn10098 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn10098
func Fn10098(*base.Module, int32, int32) int32
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10264 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn10264
func Fn10264(*base.Module, int32) int32
//go:linkname Fn10474 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn10474
func Fn10474(*base.Module, int32, int32, int32)
//go:linkname Fn10475 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn10475
func Fn10475(*base.Module, int32, int32) int32
//go:linkname Fn10476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10476
func Fn10476(*base.Module, int32, int32, int32)
//go:linkname Fn10559 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn10559
func Fn10559(*base.Module, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn10596 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p58.Fn10596
func Fn10596(*base.Module, int32, int32)
//go:linkname Fn10597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10597
func Fn10597(*base.Module, int32, int32, int32) int32
//go:linkname Fn10724 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn10724
func Fn10724(*base.Module, int32, int32, int32)
//go:linkname Fn10725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn10725
func Fn10725(*base.Module, int32, int32, int32)
//go:linkname Fn10910 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn10910
func Fn10910(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11171
func Fn11171(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn11267
func Fn11267(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11268 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn11268
func Fn11268(*base.Module, int32, int32)
//go:linkname Fn11269 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn11269
func Fn11269(*base.Module, int32, int32, int64)
//go:linkname Fn11364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn11367
func Fn11367(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11391 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11391
func Fn11391(*base.Module, int32)
//go:linkname Fn11404 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn11404
func Fn11404(*base.Module, int32, int32)
//go:linkname Fn11405 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn11405
func Fn11405(*base.Module, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn11408
func Fn11408(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn12274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12274
func Fn12274(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12284 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn12284
func Fn12284(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn12292 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn12292
func Fn12292(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12727 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
