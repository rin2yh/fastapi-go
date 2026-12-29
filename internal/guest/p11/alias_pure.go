//go:build !arm64 && !amd64

package p11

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
//go:linkname Fn69 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn69
func Fn69(*base.Module, int32, int32) int32
//go:linkname Fn71 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn71
func Fn71(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn95 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32, int32) int32
//go:linkname Fn97 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn97
func Fn97(*base.Module, int32, int32, int32) int32
//go:linkname Fn99 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn99
func Fn99(*base.Module, int32, int32) int32
//go:linkname Fn133 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn133
func Fn133(*base.Module, int32, int32) int32
//go:linkname Fn141 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn141
func Fn141(*base.Module, int32) int32
//go:linkname Fn144 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn144
func Fn144(*base.Module, int32, int32) int32
//go:linkname Fn161 github.com/rin2yh/fastapi-go/internal/guest/p69.Fn161
func Fn161(*base.Module, int32) int32
//go:linkname Fn164 github.com/rin2yh/fastapi-go/internal/guest/p51.Fn164
func Fn164(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn167 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn167
func Fn167(*base.Module, int32) int32
//go:linkname Fn170 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn170
func Fn170(*base.Module, int32) int32
//go:linkname Fn184 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn184
func Fn184(*base.Module, int32) int32
//go:linkname Fn185 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn185
func Fn185(*base.Module, int32) int32
//go:linkname Fn186 github.com/rin2yh/fastapi-go/internal/guest/p81.Fn186
func Fn186(*base.Module, int32) int32
//go:linkname Fn189 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn189
func Fn189(*base.Module, int32) int32
//go:linkname Fn190 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn190
func Fn190(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn196 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn196
func Fn196(*base.Module, int32) int32
//go:linkname Fn197 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn197
func Fn197(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn204 github.com/rin2yh/fastapi-go/internal/guest/p64.Fn204
func Fn204(*base.Module, int32) int32
//go:linkname Fn205 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn205
func Fn205(*base.Module, int32) int32
//go:linkname Fn207 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn207
func Fn207(*base.Module, int32) int32
//go:linkname Fn237 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn237
func Fn237(*base.Module, int32) int32
//go:linkname Fn254 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn254
func Fn254(*base.Module, int32) int32
//go:linkname Fn255 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn255
func Fn255(*base.Module, int32) int32
//go:linkname Fn406 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn406
func Fn406(*base.Module, int32) int32
//go:linkname Fn407 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn407
func Fn407(*base.Module, int32) int32
//go:linkname Fn512 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn512
func Fn512(*base.Module, int32, int32) int32
//go:linkname Fn758 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn758
func Fn758(*base.Module, int32) int32
//go:linkname Fn879 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn879
func Fn879(*base.Module, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1559 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn1559
func Fn1559(*base.Module, int32, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1666 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1666
func Fn1666(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1669
func Fn1669(*base.Module, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2461 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn2461
func Fn2461(*base.Module, int32) int32
//go:linkname Fn2468 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2468
func Fn2468(*base.Module, int32, int32) int32
//go:linkname Fn2472 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2472
func Fn2472(*base.Module, int32) int32
//go:linkname Fn2523 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn2523
func Fn2523(*base.Module, int32, int32, int32) int32
//go:linkname Fn2566 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn2566
func Fn2566(*base.Module, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3113 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3113
func Fn3113(*base.Module, int32, int32) int32
//go:linkname Fn3167 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3167
func Fn3167(*base.Module, int32, int32) int32
//go:linkname Fn3171 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3171
func Fn3171(*base.Module, int32, int32) int32
//go:linkname Fn3441 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3441
func Fn3441(*base.Module, int32, int32) int32
//go:linkname Fn3444 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3444
func Fn3444(*base.Module, int32, int32) int32
//go:linkname Fn3456 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3456
func Fn3456(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn3457
func Fn3457(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3458 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn3458
func Fn3458(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3511 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3511
func Fn3511(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3515 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3515
func Fn3515(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3523 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3523
func Fn3523(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3602 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn3602
func Fn3602(*base.Module, int32, int32) int32
//go:linkname Fn3720 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3720
func Fn3720(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3721
func Fn3721(*base.Module, int32)
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3840 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn3840
func Fn3840(*base.Module, int32, int32, int32) int32
//go:linkname Fn3849 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn3849
func Fn3849(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3852 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn3852
func Fn3852(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3869 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3869
func Fn3869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3897 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3897
func Fn3897(*base.Module, int32, int32) int32
//go:linkname Fn3912 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3912
func Fn3912(*base.Module, int32) int32
//go:linkname Fn3913 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3913
func Fn3913(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3915
func Fn3915(*base.Module, int32, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn3916
func Fn3916(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3918 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn3918
func Fn3918(*base.Module, int32)
//go:linkname Fn3920 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3920
func Fn3920(*base.Module, int32)
//go:linkname Fn3922 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3922
func Fn3922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3927 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3927
func Fn3927(*base.Module, int32, int32) int32
//go:linkname Fn3932 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3932
func Fn3932(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3939 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3939
func Fn3939(*base.Module, int32, int32) int32
//go:linkname Fn3940 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3940
func Fn3940(*base.Module, int32) int32
//go:linkname Fn3944 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3944
func Fn3944(*base.Module, int32) int32
//go:linkname Fn3945 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3945
func Fn3945(*base.Module, int32) int32
//go:linkname Fn3951 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3951
func Fn3951(*base.Module, int32) int32
//go:linkname Fn3953 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3953
func Fn3953(*base.Module, int32, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4107 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn4107
func Fn4107(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4110 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32, int32)
//go:linkname Fn4115 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4115
func Fn4115(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4118
func Fn4118(*base.Module, int32, int32)
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4160 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4160
func Fn4160(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4271 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4271
func Fn4271(*base.Module) int32
//go:linkname Fn4272 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4272
func Fn4272(*base.Module, int32)
//go:linkname Fn4538 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4538
func Fn4538(*base.Module, int32) int32
//go:linkname Fn4539 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn4539
func Fn4539(*base.Module, int32, int32) int32
//go:linkname Fn4541 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4541
func Fn4541(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4542 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn4542
func Fn4542(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4543 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4543
func Fn4543(*base.Module, int32, int32, int32)
//go:linkname Fn4545 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4545
func Fn4545(*base.Module, int32, int32) int32
//go:linkname Fn4697 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn4697
func Fn4697(*base.Module, int32, int32) int32
//go:linkname Fn4733 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4733
func Fn4733(*base.Module, int32, int32)
//go:linkname Fn4804 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn4804
func Fn4804(*base.Module) int32
//go:linkname Fn4993 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4993
func Fn4993(*base.Module, int32, int32) int32
//go:linkname Fn4996 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4996
func Fn4996(*base.Module, int32, int32, int32) int32
//go:linkname Fn8539 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8539
func Fn8539(*base.Module, int32)
//go:linkname Fn8558 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn8558
func Fn8558(*base.Module)
//go:linkname Fn8559 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn8559
func Fn8559(*base.Module, int32)
//go:linkname Fn8560 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn8560
func Fn8560(*base.Module, int32, int32)
//go:linkname Fn8561 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8561
func Fn8561(*base.Module, int32)
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8586 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn8586
func Fn8586(*base.Module, int32, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8644 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn8644
func Fn8644(*base.Module, int32, int32) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/fastapi-go/internal/guest/p63.Fn8682
func Fn8682(*base.Module, int32, int32)
//go:linkname Fn9332 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn9332
func Fn9332(*base.Module, int32, int32, int32)
//go:linkname Fn9337 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9337
func Fn9337(*base.Module, int32, int32, int32)
//go:linkname Fn9342 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn9342
func Fn9342(*base.Module, int32, int32, int32)
//go:linkname Fn9426 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn9426
func Fn9426(*base.Module, int32, int32, int32)
//go:linkname Fn9461 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn9461
func Fn9461(*base.Module, int32, int32, int32)
//go:linkname Fn9479 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn9479
func Fn9479(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9484 github.com/rin2yh/fastapi-go/internal/guest/p47.Fn9484
func Fn9484(*base.Module, int32, int32)
//go:linkname Fn9745 github.com/rin2yh/fastapi-go/internal/guest/p30.Fn9745
func Fn9745(*base.Module, int32)
//go:linkname Fn9782 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9782
func Fn9782(*base.Module, int32)
//go:linkname Fn9797 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9797
func Fn9797(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn12314 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12314
func Fn12314(*base.Module, int32)
//go:linkname Fn12338 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12338
func Fn12338(*base.Module, int32, int32) int32
//go:linkname Fn12339 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12339
func Fn12339(*base.Module, int32, int32) int32
//go:linkname Fn12656 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn12656
func Fn12656(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12674 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12678 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12678
func Fn12678(*base.Module, int32, int32) int32
//go:linkname Fn12684 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn12684
func Fn12684(*base.Module, int32) int32
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12726 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn12726
func Fn12726(*base.Module, int32, int32) int32
