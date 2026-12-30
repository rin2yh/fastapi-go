//go:build !arm64 && !amd64

package p50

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
//go:linkname Fn69 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn69
func Fn69(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn73 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn73
func Fn73(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn88 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn106
func Fn106(*base.Module, int32, int32) int32
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn134
func Fn134(*base.Module, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn160
func Fn160(*base.Module, int32) int32
//go:linkname Fn161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p11.Fn161
func Fn161(*base.Module, int32) int32
//go:linkname Fn162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn162
func Fn162(*base.Module, int32) int32
//go:linkname Fn163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn163
func Fn163(*base.Module, int32) int32
//go:linkname Fn164 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn166
func Fn166(*base.Module, int32) int32
//go:linkname Fn189 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p20.Fn189
func Fn189(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn191 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn205 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn205
func Fn205(*base.Module, int32) int32
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn213 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn213
func Fn213(*base.Module, int32) int32
//go:linkname Fn253 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn253
func Fn253(*base.Module, int32) int32
//go:linkname Fn292 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn292
func Fn292(*base.Module, int32) int32
//go:linkname Fn297 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn297
func Fn297(*base.Module, int32) int32
//go:linkname Fn317 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn317
func Fn317(*base.Module, int32) int32
//go:linkname Fn318 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn318
func Fn318(*base.Module, int32) int32
//go:linkname Fn319 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn319
func Fn319(*base.Module, int32) int32
//go:linkname Fn320 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn320
func Fn320(*base.Module, int32)
//go:linkname Fn323 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn323
func Fn323(*base.Module, int32) int32
//go:linkname Fn325 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn325
func Fn325(*base.Module, int32) int32
//go:linkname Fn326 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn326
func Fn326(*base.Module, int32) int32
//go:linkname Fn328 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn328
func Fn328(*base.Module, int32) int32
//go:linkname Fn351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn351
func Fn351(*base.Module, int32) int32
//go:linkname Fn352 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn352
func Fn352(*base.Module, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1102 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1102
func Fn1102(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn1690
func Fn1690(*base.Module, int64) int32
//go:linkname Fn1706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1706
func Fn1706(*base.Module, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2215 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2215
func Fn2215(*base.Module, int32, int32, int32)
//go:linkname Fn2216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2216
func Fn2216(*base.Module, int32)
//go:linkname Fn2277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2277
func Fn2277(*base.Module, int32, int32)
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2368 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2368
func Fn2368(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2624
func Fn2624(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3036 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3036
func Fn3036(*base.Module) int32
//go:linkname Fn3039 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3040 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn3040
func Fn3040(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3042 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3042
func Fn3042(*base.Module, int32, int32) int32
//go:linkname Fn3047 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3057 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3058 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn3058
func Fn3058(*base.Module, int32, int32) int32
//go:linkname Fn3062 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn3062
func Fn3062(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3074 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn3074
func Fn3074(*base.Module, int32, int32) int32
//go:linkname Fn3087 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3087
func Fn3087(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn3105
func Fn3105(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3106
func Fn3106(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3123
func Fn3123(*base.Module, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3451 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3451
func Fn3451(*base.Module, int32, int32) int32
//go:linkname Fn3453 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3453
func Fn3453(*base.Module, int32, int32, int32) int32
//go:linkname Fn3460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3460
func Fn3460(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3463 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3463
func Fn3463(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3479 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3479
func Fn3479(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3480 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3480
func Fn3480(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3481 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3481
func Fn3481(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3482 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3482
func Fn3482(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3483 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3483
func Fn3483(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3484 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3484
func Fn3484(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3530 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3530
func Fn3530(*base.Module, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn3792
func Fn3792(*base.Module, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4232 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34.Fn4232
func Fn4232(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4234 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn4234
func Fn4234(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4663 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4663
func Fn4663(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn4723
func Fn4723(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5220
func Fn5220(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5438 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn5438
func Fn5438(*base.Module, int32, int32) int32
//go:linkname Fn5440 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn5440
func Fn5440(*base.Module, int32, int32) int32
//go:linkname Fn7463 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn7463
func Fn7463(*base.Module, int32, int32, int32) int32
//go:linkname Fn7464 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn7464
func Fn7464(*base.Module, int32, int32, int32) int32
//go:linkname Fn8124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn8124
func Fn8124(*base.Module, int32, int32, int32)
//go:linkname Fn8133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8133
func Fn8133(*base.Module, int32, int32, int32)
//go:linkname Fn8138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8138
func Fn8138(*base.Module, int32, int32, int32)
//go:linkname Fn8142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8142
func Fn8142(*base.Module, int32, int32, int32)
//go:linkname Fn8147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8147
func Fn8147(*base.Module, int32, int32, int32)
//go:linkname Fn8169 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn8169
func Fn8169(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8189 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn8189
func Fn8189(*base.Module, int32, int32, int32, int64, int32, int32)
//go:linkname Fn8202 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8202
func Fn8202(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8240 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8240
func Fn8240(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8243
func Fn8243(*base.Module, int32, int32, int32) int32
//go:linkname Fn8245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p48.Fn8245
func Fn8245(*base.Module, int32)
//go:linkname Fn8251 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn8251
func Fn8251(*base.Module, int32) int32
//go:linkname Fn8252 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn8252
func Fn8252(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8253 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8253
func Fn8253(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn8254
func Fn8254(*base.Module, int32, int32) int32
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
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8600
func Fn8600(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8626 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn8626
func Fn8626(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8641
func Fn8641(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8850
func Fn8850(*base.Module, int32, int32) int32
//go:linkname Fn8991 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8991
func Fn8991(*base.Module, int32) int32
//go:linkname Fn9160 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9160
func Fn9160(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9351
func Fn9351(*base.Module, int32, int32, int32)
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9358
func Fn9358(*base.Module, int32)
//go:linkname Fn9635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn9635
func Fn9635(*base.Module, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn9786 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9786
func Fn9786(*base.Module, int32)
//go:linkname Fn10167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn10167
func Fn10167(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10205 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn10205
func Fn10205(*base.Module, int64) int32
//go:linkname Fn10243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn10243
func Fn10243(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10264 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn10264
func Fn10264(*base.Module, int32) int32
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10400
func Fn10400(*base.Module, int32, int32)
//go:linkname Fn10436 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn10436
func Fn10436(*base.Module, int32, int32, int32)
//go:linkname Fn10437 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn10437
func Fn10437(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10733 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn10733
func Fn10733(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn11364
func Fn11364(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11390 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11390
func Fn11390(*base.Module, int32) int32
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11441 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn11441
func Fn11441(*base.Module, int32, int32, int32)
//go:linkname Fn11445 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn11445
func Fn11445(*base.Module, int32, int32, int32)
//go:linkname Fn11567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn11567
func Fn11567(*base.Module, int32)
//go:linkname Fn11568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn11569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn11569
func Fn11569(*base.Module, int32) int32
//go:linkname Fn11578 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn11578
func Fn11578(*base.Module, int32)
//go:linkname Fn12163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn12163
func Fn12163(*base.Module, int32, int32)
//go:linkname Fn12175 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn12175
func Fn12175(*base.Module, int32, int32)
//go:linkname Fn12177 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn12177
func Fn12177(*base.Module, int32, int32, int32)
//go:linkname Fn12314 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12314
func Fn12314(*base.Module) int32
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12334 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12334
func Fn12334(*base.Module, int32) int32
//go:linkname Fn12460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12462
func Fn12462(*base.Module, int32)
//go:linkname Fn12545 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12545
func Fn12545(*base.Module, int32) int32
//go:linkname Fn12550 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn12550
func Fn12550(*base.Module, int32, int32) int32
//go:linkname Fn12621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12625 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12625
func Fn12625(*base.Module, int32) int32
//go:linkname Fn12634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12634
func Fn12634(*base.Module, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12717 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn12717
func Fn12717(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
