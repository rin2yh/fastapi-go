//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn63 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn63
func Fn63(*base.Module, int32) int32
//go:linkname Fn65 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn65
func Fn65(*base.Module, int32, int32, int32) int32
//go:linkname Fn67 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn72 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn72
func Fn72(*base.Module, int32, int32) int32
//go:linkname Fn73 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn73
func Fn73(*base.Module, int32) int32
//go:linkname Fn74 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn74
func Fn74(*base.Module, int32, int32) int32
//go:linkname Fn75 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn75
func Fn75(*base.Module, int32) int32
//go:linkname Fn87 github.com/rin2yh/fastapi-go/internal/guest/p49.Fn87
func Fn87(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn94 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn94
func Fn94(*base.Module, int32)
//go:linkname Fn105 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn105
func Fn105(*base.Module, int32, int32) int32
//go:linkname Fn109 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn109
func Fn109(*base.Module, int32, int32, int32) int32
//go:linkname Fn133 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn133
func Fn133(*base.Module, int32, int32) int32
//go:linkname Fn141 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn141
func Fn141(*base.Module, int32) int32
//go:linkname Fn144 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn144
func Fn144(*base.Module, int32, int32) int32
//go:linkname Fn159 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn159
func Fn159(*base.Module, int32) int32
//go:linkname Fn160 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn160
func Fn160(*base.Module, int32) int32
//go:linkname Fn161 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn161
func Fn161(*base.Module, int32) int32
//go:linkname Fn162 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn162
func Fn162(*base.Module, int32) int32
//go:linkname Fn163 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn163
func Fn163(*base.Module, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn188 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn188
func Fn188(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn190 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn190
func Fn190(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn197
func Fn197(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn204 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn204
func Fn204(*base.Module, int32) int32
//go:linkname Fn209 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn209
func Fn209(*base.Module, int32) int32
//go:linkname Fn212 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn212
func Fn212(*base.Module, int32) int32
//go:linkname Fn252 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn252
func Fn252(*base.Module, int32) int32
//go:linkname Fn291 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn291
func Fn291(*base.Module, int32) int32
//go:linkname Fn296 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn296
func Fn296(*base.Module, int32) int32
//go:linkname Fn316 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn316
func Fn316(*base.Module, int32) int32
//go:linkname Fn317 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn317
func Fn317(*base.Module, int32) int32
//go:linkname Fn318 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn318
func Fn318(*base.Module, int32) int32
//go:linkname Fn319 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn319
func Fn319(*base.Module, int32)
//go:linkname Fn322 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn322
func Fn322(*base.Module, int32) int32
//go:linkname Fn324 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn324
func Fn324(*base.Module, int32) int32
//go:linkname Fn325 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn325
func Fn325(*base.Module, int32) int32
//go:linkname Fn327 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn327
func Fn327(*base.Module, int32) int32
//go:linkname Fn350 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn350
func Fn350(*base.Module, int32) int32
//go:linkname Fn351 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn351
func Fn351(*base.Module, int32) int32
//go:linkname Fn505 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn505
func Fn505(*base.Module, int32, int32) int32
//go:linkname Fn506 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn506
func Fn506(*base.Module, int32) int32
//go:linkname Fn514 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn514
func Fn514(*base.Module, int32)
//go:linkname Fn515 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn515
func Fn515(*base.Module, int32, int32, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1101 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1101
func Fn1101(*base.Module, int32, int32)
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1645 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn1645
func Fn1645(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1663 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1663
func Fn1663(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1689 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn1689
func Fn1689(*base.Module, int64) int32
//go:linkname Fn1705 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1705
func Fn1705(*base.Module, int32, int32, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1791 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1791
func Fn1791(*base.Module, int32, int32, int32) int32
//go:linkname Fn1868 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1868
func Fn1868(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2161 github.com/rin2yh/fastapi-go/internal/guest/p9.Fn2161
func Fn2161(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2214 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2214
func Fn2214(*base.Module, int32, int32, int32)
//go:linkname Fn2215 github.com/rin2yh/fastapi-go/internal/guest/p55.Fn2215
func Fn2215(*base.Module, int32)
//go:linkname Fn2276 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn2276
func Fn2276(*base.Module, int32, int32)
//go:linkname Fn2360 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2360
func Fn2360(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2365 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2365
func Fn2365(*base.Module, int32) int32
//go:linkname Fn2367 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2367
func Fn2367(*base.Module, int32) int32
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2995 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn2995
func Fn2995(*base.Module, int32, int32, int32) int32
//go:linkname Fn3035 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3035
func Fn3035(*base.Module) int32
//go:linkname Fn3038 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3038
func Fn3038(*base.Module, int32) int32
//go:linkname Fn3039 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3039
func Fn3039(*base.Module, int32) int32
//go:linkname Fn3040 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn3040
func Fn3040(*base.Module, int32, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3046 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn3046
func Fn3046(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3051 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3051
func Fn3051(*base.Module, int32) int32
//go:linkname Fn3053 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3053
func Fn3053(*base.Module, int32, int32)
//go:linkname Fn3056 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn3056
func Fn3056(*base.Module, int32, int32) int32
//go:linkname Fn3057 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn3057
func Fn3057(*base.Module, int32, int32) int32
//go:linkname Fn3061 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3061
func Fn3061(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3073 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn3073
func Fn3073(*base.Module, int32, int32) int32
//go:linkname Fn3086 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3086
func Fn3086(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3104 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn3104
func Fn3104(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3105 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3105
func Fn3105(*base.Module, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3122 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3122
func Fn3122(*base.Module, int32, int32, int32) int32
//go:linkname Fn3415 github.com/rin2yh/fastapi-go/internal/guest/p60.Fn3415
func Fn3415(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3450 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3450
func Fn3450(*base.Module, int32, int32) int32
//go:linkname Fn3452 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3452
func Fn3452(*base.Module, int32, int32, int32) int32
//go:linkname Fn3459 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3459
func Fn3459(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3462 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3462
func Fn3462(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3478 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3478
func Fn3478(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3479 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3479
func Fn3479(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3480 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3480
func Fn3480(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3481 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3481
func Fn3481(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3482 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3482
func Fn3482(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3483 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3483
func Fn3483(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3529 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3529
func Fn3529(*base.Module, int32, int32, int32) int32
//go:linkname Fn3602 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3602
func Fn3602(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3791 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn3791
func Fn3791(*base.Module, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4231 github.com/rin2yh/fastapi-go/internal/guest/p34.Fn4231
func Fn4231(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4233 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn4233
func Fn4233(*base.Module, int32, int32) int32
//go:linkname Fn4243 github.com/rin2yh/fastapi-go/internal/guest/p53.Fn4243
func Fn4243(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4662 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4662
func Fn4662(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4722 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn4722
func Fn4722(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn5017 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn5017
func Fn5017(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn5219 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn5219
func Fn5219(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5437 github.com/rin2yh/fastapi-go/internal/guest/p101.Fn5437
func Fn5437(*base.Module, int32, int32) int32
//go:linkname Fn5439 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn5439
func Fn5439(*base.Module, int32, int32) int32
//go:linkname Fn7462 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn7462
func Fn7462(*base.Module, int32, int32, int32) int32
//go:linkname Fn7463 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn7463
func Fn7463(*base.Module, int32, int32, int32) int32
//go:linkname Fn8123 github.com/rin2yh/fastapi-go/internal/guest/p93.Fn8123
func Fn8123(*base.Module, int32, int32, int32)
//go:linkname Fn8132 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8132
func Fn8132(*base.Module, int32, int32, int32)
//go:linkname Fn8137 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8137
func Fn8137(*base.Module, int32, int32, int32)
//go:linkname Fn8141 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8141
func Fn8141(*base.Module, int32, int32, int32)
//go:linkname Fn8146 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8146
func Fn8146(*base.Module, int32, int32, int32)
//go:linkname Fn8168 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8168
func Fn8168(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8188 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn8188
func Fn8188(*base.Module, int32, int32, int32, int64, int32, int32)
//go:linkname Fn8201 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8201
func Fn8201(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8239 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn8239
func Fn8239(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8242 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn8242
func Fn8242(*base.Module, int32, int32, int32) int32
//go:linkname Fn8244 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn8244
func Fn8244(*base.Module, int32)
//go:linkname Fn8250 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn8250
func Fn8250(*base.Module, int32) int32
//go:linkname Fn8251 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn8251
func Fn8251(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8252 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8252
func Fn8252(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8253 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn8253
func Fn8253(*base.Module, int32, int32) int32
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8559
func Fn8559(*base.Module, int32)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8560
func Fn8560(*base.Module, int32, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8561
func Fn8561(*base.Module, int32)
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8562
func Fn8562(*base.Module, int32, int32, int32)
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8595 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8595
func Fn8595(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8619 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8619
func Fn8619(*base.Module, int32)
//go:linkname Fn8621 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn8621
func Fn8621(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn8630
func Fn8630(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8637 github.com/rin2yh/fastapi-go/internal/guest/p68.Fn8637
func Fn8637(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8668 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn8668
func Fn8668(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn8807 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn8807
func Fn8807(*base.Module, int32, int32) int32
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8843 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn8843
func Fn8843(*base.Module, int32, int32) int32
//go:linkname Fn8984 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8984
func Fn8984(*base.Module, int32) int32
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9344 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9344
func Fn9344(*base.Module, int32, int32, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9628 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn9628
func Fn9628(*base.Module, int32, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9779 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn9779
func Fn9779(*base.Module, int32)
//go:linkname Fn10160 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn10160
func Fn10160(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10198 github.com/rin2yh/fastapi-go/internal/guest/p59.Fn10198
func Fn10198(*base.Module, int64) int32
//go:linkname Fn10236 github.com/rin2yh/fastapi-go/internal/guest/p38.Fn10236
func Fn10236(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10257 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn10257
func Fn10257(*base.Module, int32) int32
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10429 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10429
func Fn10429(*base.Module, int32, int32, int32)
//go:linkname Fn10430 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn10430
func Fn10430(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10726 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10726
func Fn10726(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11363 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn11363
func Fn11363(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11389 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11389
func Fn11389(*base.Module, int32) int32
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11440 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn11440
func Fn11440(*base.Module, int32, int32, int32)
//go:linkname Fn11444 github.com/rin2yh/fastapi-go/internal/guest/p54.Fn11444
func Fn11444(*base.Module, int32, int32, int32)
//go:linkname Fn11566 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn11566
func Fn11566(*base.Module, int32)
//go:linkname Fn11567 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11567
func Fn11567(*base.Module, int32) int32
//go:linkname Fn11568 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn11568
func Fn11568(*base.Module, int32) int32
//go:linkname Fn11577 github.com/rin2yh/fastapi-go/internal/guest/p61.Fn11577
func Fn11577(*base.Module, int32)
//go:linkname Fn12162 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12162
func Fn12162(*base.Module, int32, int32)
//go:linkname Fn12174 github.com/rin2yh/fastapi-go/internal/guest/p52.Fn12174
func Fn12174(*base.Module, int32, int32)
//go:linkname Fn12176 github.com/rin2yh/fastapi-go/internal/guest/p57.Fn12176
func Fn12176(*base.Module, int32, int32, int32)
//go:linkname Fn12313 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12313
func Fn12313(*base.Module) int32
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module, int32)
//go:linkname Fn12333 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12333
func Fn12333(*base.Module, int32) int32
//go:linkname Fn12459 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn12459
func Fn12459(*base.Module)
//go:linkname Fn12461 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12461
func Fn12461(*base.Module, int32)
//go:linkname Fn12544 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12544
func Fn12544(*base.Module, int32) int32
//go:linkname Fn12549 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn12549
func Fn12549(*base.Module, int32, int32) int32
//go:linkname Fn12620 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn12620
func Fn12620(*base.Module)
//go:linkname Fn12624 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12624
func Fn12624(*base.Module, int32) int32
//go:linkname Fn12633 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12633
func Fn12633(*base.Module, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12716 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn12716
func Fn12716(*base.Module, int32, int32, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12727 github.com/rin2yh/fastapi-go/internal/guest/p73.Fn12727
func Fn12727(*base.Module, int32, int32) int32
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
