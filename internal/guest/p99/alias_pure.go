//go:build !arm64 && !amd64

package p99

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
//go:linkname Fn87 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn87
func Fn87(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn118
func Fn118(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn395 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn395
func Fn395(*base.Module, int32) int32
//go:linkname Fn451 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn451
func Fn451(*base.Module, int32, int32) int32
//go:linkname Fn462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn462
func Fn462(*base.Module, int32)
//go:linkname Fn463 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn463
func Fn463(*base.Module, int32)
//go:linkname Fn504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn504
func Fn504(*base.Module, int32, int32) int32
//go:linkname Fn505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn531 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn531
func Fn531(*base.Module, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn541 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn541
func Fn541(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn551 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn551
func Fn551(*base.Module, int32, int32) int32
//go:linkname Fn552 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn552
func Fn552(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn780
func Fn780(*base.Module, int32, int32) int32
//go:linkname Fn849 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn849
func Fn849(*base.Module, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1443 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn1443
func Fn1443(*base.Module, int32, int32, int32) int32
//go:linkname Fn1550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1550
func Fn1550(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn1665
func Fn1665(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn1899 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn1899
func Fn1899(*base.Module, int32, int32) int32
//go:linkname Fn1905 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn1905
func Fn1905(*base.Module, int32, int32) int32
//go:linkname Fn1907 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn1907
func Fn1907(*base.Module, int32)
//go:linkname Fn2001 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn2001
func Fn2001(*base.Module, int32, int32) int32
//go:linkname Fn2105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2105
func Fn2105(*base.Module, int32) int32
//go:linkname Fn2106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2106
func Fn2106(*base.Module, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2146 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2146
func Fn2146(*base.Module, int32, int32) int32
//go:linkname Fn2147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2157
func Fn2157(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn2159
func Fn2159(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn2161
func Fn2161(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2171
func Fn2171(*base.Module, int32, int32, int32) int32
//go:linkname Fn2176 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2176
func Fn2176(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2206
func Fn2206(*base.Module, int32, int32) int32
//go:linkname Fn2237 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn2237
func Fn2237(*base.Module, int32) int32
//go:linkname Fn2308 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn2308
func Fn2308(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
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
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2617
func Fn2617(*base.Module, int32, int32) int32
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn2632
func Fn2632(*base.Module, int32, int32, int32) int32
//go:linkname Fn2642 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p41.Fn2642
func Fn2642(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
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
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3070 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3070
func Fn3070(*base.Module, int32, int32) int32
//go:linkname Fn3090 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn3090
func Fn3090(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3112
func Fn3112(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn3142
func Fn3142(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3159 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3159
func Fn3159(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn3181
func Fn3181(*base.Module, int32, int32, int32) int32
//go:linkname Fn3182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3182
func Fn3182(*base.Module, int32) int32
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
//go:linkname Fn3780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3780
func Fn3780(*base.Module, int32) int32
//go:linkname Fn3781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn3781
func Fn3781(*base.Module, int32, int32, int32) int32
//go:linkname Fn4024 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4024
func Fn4024(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4104
func Fn4104(*base.Module, int32, int32, int32)
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4120 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn4120
func Fn4120(*base.Module, int32, int32, int32)
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4126 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4126
func Fn4126(*base.Module, int32, int32, int32)
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn4134
func Fn4134(*base.Module, int32, int32, int32, int32)
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4149
func Fn4149(*base.Module, int32, int32, int32) int32
//go:linkname Fn4187 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4187
func Fn4187(*base.Module, int32) int32
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4336
func Fn4336(*base.Module, int32, int32, int32) int32
//go:linkname Fn4337 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4337
func Fn4337(*base.Module, int32, int32) int32
//go:linkname Fn4339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn4339
func Fn4339(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4342 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn4342
func Fn4342(*base.Module, int32)
//go:linkname Fn4343 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4343
func Fn4343(*base.Module, int32)
//go:linkname Fn4353 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn4353
func Fn4353(*base.Module, int32) int32
//go:linkname Fn4367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4367
func Fn4367(*base.Module, int32, int32, int32) int32
//go:linkname Fn4396 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4396
func Fn4396(*base.Module, int32) int32
//go:linkname Fn4423 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn4423
func Fn4423(*base.Module, int32, int32, int32) int32
//go:linkname Fn4479 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn4479
func Fn4479(*base.Module, int32, int32, int32)
//go:linkname Fn4512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4512
func Fn4512(*base.Module, int32, int32, int32) int32
//go:linkname Fn4515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn4515
func Fn4515(*base.Module, int32, int32, int32) int32
//go:linkname Fn4595 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn4595
func Fn4595(*base.Module, int32, int64, int32) int32
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4622 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4622
func Fn4622(*base.Module, int32, int32) int32
//go:linkname Fn4648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn4648
func Fn4648(*base.Module, int32, int32) int32
//go:linkname Fn4649 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn4649
func Fn4649(*base.Module, int32, int32) int32
//go:linkname Fn4650 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4650
func Fn4650(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4669 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4669
func Fn4669(*base.Module, int32)
//go:linkname Fn4670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4670
func Fn4670(*base.Module, int32)
//go:linkname Fn4671 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4671
func Fn4671(*base.Module, int32, int64) int32
//go:linkname Fn4672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4672
func Fn4672(*base.Module, int32)
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn4678
func Fn4678(*base.Module, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4722
func Fn4722(*base.Module, int32, int32)
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn4873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn4873
func Fn4873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4953 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn4953
func Fn4953(*base.Module, int32) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5026 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn5026
func Fn5026(*base.Module, int32) int32
//go:linkname Fn5038 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn5038
func Fn5038(*base.Module, int32, int32, int32, int32)
//go:linkname Fn5172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn5172
func Fn5172(*base.Module) int32
//go:linkname Fn5177 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn5177
func Fn5177(*base.Module, int32, int32, int32) int32
//go:linkname Fn5637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn5637
func Fn5637(*base.Module, int32, int32, int32) int32
//go:linkname Fn5698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn5698
func Fn5698(*base.Module, int32) int32
//go:linkname Fn5774 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn5774
func Fn5774(*base.Module, int32, int32, int32) int32
//go:linkname Fn5782 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn5782
func Fn5782(*base.Module, int32, int32, int32) int32
//go:linkname Fn6806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn6806
func Fn6806(*base.Module, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn7788 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn7788
func Fn7788(*base.Module, int32, int32) int32
//go:linkname Fn8075 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn8075
func Fn8075(*base.Module, int32, int32, int32) int32
//go:linkname Fn8190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8190
func Fn8190(*base.Module, int32, int32, int32, int32, int64, int32)
//go:linkname Fn8237 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8237
func Fn8237(*base.Module, int32) int32
//go:linkname Fn8251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8251
func Fn8251(*base.Module, int32) int32
//go:linkname Fn8252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn8252
func Fn8252(*base.Module, int32, int32, int32, int32) int32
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
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8616 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn8616
func Fn8616(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8701 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8701
func Fn8701(*base.Module, int32, int32, int32)
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8982 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9327 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9327
func Fn9327(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9334 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9334
func Fn9334(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn9339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9339
func Fn9339(*base.Module, int32, int32, int32)
//go:linkname Fn9351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9351
func Fn9351(*base.Module, int32, int32, int32)
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9434
func Fn9434(*base.Module, int32, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10249 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10249
func Fn10249(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10560
func Fn10560(*base.Module, int32, int32)
//go:linkname Fn11030 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn11030
func Fn11030(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn11160
func Fn11160(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11516
func Fn11516(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11517 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p14.Fn11517
func Fn11517(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11918 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn11918
func Fn11918(*base.Module, int32, int32, int32)
//go:linkname Fn11919 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn11919
func Fn11919(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12224 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12224
func Fn12224(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12309 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12309
func Fn12309(*base.Module, int32) int32
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12338 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn12338
func Fn12338(*base.Module, int32) int32
//go:linkname Fn12346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12346
func Fn12346(*base.Module, int32, int32) int32
//go:linkname Fn12347 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12347
func Fn12347(*base.Module, int32, int32) int32
//go:linkname Fn12371 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12371
func Fn12371(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12421 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12421
func Fn12421(*base.Module, int32, int32) int32
//go:linkname Fn12480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn12480
func Fn12480(*base.Module, int32) int32
//go:linkname Fn12489 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12489
func Fn12489(*base.Module, int32, int32) int32
//go:linkname Fn12491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12491
func Fn12491(*base.Module, int32, int32, int32)
//go:linkname Fn12492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12492
func Fn12492(*base.Module, int32, int32, int32)
//go:linkname Fn12495 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12495
func Fn12495(*base.Module, int32) int32
//go:linkname Fn12502 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn12502
func Fn12502(*base.Module, int32, int32) int32
//go:linkname Fn12504 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12504
func Fn12504(*base.Module, int32) int32
//go:linkname Fn12505 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn12505
func Fn12505(*base.Module, int32, int32) int32
//go:linkname Fn12508 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12508
func Fn12508(*base.Module, int32) int32
//go:linkname Fn12608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12608
func Fn12608(*base.Module, int32, int32) int32
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12617 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12617
func Fn12617(*base.Module, int32) int32
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12627
func Fn12627(*base.Module, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
//go:linkname Fn12683 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12683
func Fn12683(*base.Module, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12718 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p28.Fn12718
func Fn12718(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn12722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn12723
func Fn12723(*base.Module, int32) int32
//go:linkname Fn12725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12726
func Fn12726(*base.Module, int32)
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
