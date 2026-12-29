//go:build !arm64 && !amd64

package p11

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
//go:linkname Fn72 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn72
func Fn72(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn96 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn96
func Fn96(*base.Module, int32, int32) int32
//go:linkname Fn98 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn98
func Fn98(*base.Module, int32, int32, int32) int32
//go:linkname Fn100 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn100
func Fn100(*base.Module, int32, int32) int32
//go:linkname Fn134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn134
func Fn134(*base.Module, int32, int32) int32
//go:linkname Fn142 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn142
func Fn142(*base.Module, int32) int32
//go:linkname Fn145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn145
func Fn145(*base.Module, int32, int32) int32
//go:linkname Fn162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn162
func Fn162(*base.Module, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn166
func Fn166(*base.Module, int32) int32
//go:linkname Fn168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn168
func Fn168(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn185
func Fn185(*base.Module, int32) int32
//go:linkname Fn186 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn186
func Fn186(*base.Module, int32) int32
//go:linkname Fn187 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn187
func Fn187(*base.Module, int32) int32
//go:linkname Fn190 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn190
func Fn190(*base.Module, int32) int32
//go:linkname Fn191 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn191
func Fn191(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn197
func Fn197(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn205 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn205
func Fn205(*base.Module, int32) int32
//go:linkname Fn206 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn206
func Fn206(*base.Module, int32) int32
//go:linkname Fn208 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn208
func Fn208(*base.Module, int32) int32
//go:linkname Fn238 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn238
func Fn238(*base.Module, int32) int32
//go:linkname Fn255 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn255
func Fn255(*base.Module, int32) int32
//go:linkname Fn256 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn256
func Fn256(*base.Module, int32) int32
//go:linkname Fn407 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn407
func Fn407(*base.Module, int32) int32
//go:linkname Fn408 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p19.Fn408
func Fn408(*base.Module, int32) int32
//go:linkname Fn513 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn513
func Fn513(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn880 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn880
func Fn880(*base.Module, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1560
func Fn1560(*base.Module, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1667
func Fn1667(*base.Module, int32) int32
//go:linkname Fn1670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1670
func Fn1670(*base.Module, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1786 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1786
func Fn1786(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2364 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2364
func Fn2364(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2462 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2462
func Fn2462(*base.Module, int32) int32
//go:linkname Fn2469 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2473 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2473
func Fn2473(*base.Module, int32) int32
//go:linkname Fn2524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn2524
func Fn2524(*base.Module, int32, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3168 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3168
func Fn3168(*base.Module, int32, int32) int32
//go:linkname Fn3172 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3172
func Fn3172(*base.Module, int32, int32) int32
//go:linkname Fn3442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3445 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3445
func Fn3445(*base.Module, int32, int32) int32
//go:linkname Fn3457 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3457
func Fn3457(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3458 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3458
func Fn3458(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3459 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3459
func Fn3459(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3512 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3512
func Fn3512(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3516
func Fn3516(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3524
func Fn3524(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3603 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3603
func Fn3603(*base.Module, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3828 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3828
func Fn3828(*base.Module, int32, int32) int32
//go:linkname Fn3841 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn3841
func Fn3841(*base.Module, int32, int32, int32) int32
//go:linkname Fn3850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn3850
func Fn3850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3853 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn3853
func Fn3853(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p83.Fn3870
func Fn3870(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3898 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3898
func Fn3898(*base.Module, int32, int32) int32
//go:linkname Fn3913 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3913
func Fn3913(*base.Module, int32) int32
//go:linkname Fn3914 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3915
func Fn3915(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn3917 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn3917
func Fn3917(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3919 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn3919
func Fn3919(*base.Module, int32)
//go:linkname Fn3921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn3921
func Fn3921(*base.Module, int32)
//go:linkname Fn3923 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3923
func Fn3923(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3928 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn3928
func Fn3928(*base.Module, int32, int32) int32
//go:linkname Fn3933 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn3933
func Fn3933(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3940 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3940
func Fn3940(*base.Module, int32, int32) int32
//go:linkname Fn3941 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3941
func Fn3941(*base.Module, int32) int32
//go:linkname Fn3945 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3945
func Fn3945(*base.Module, int32) int32
//go:linkname Fn3946 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3946
func Fn3946(*base.Module, int32) int32
//go:linkname Fn3952 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3952
func Fn3952(*base.Module, int32) int32
//go:linkname Fn3954 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn3954
func Fn3954(*base.Module, int32, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4105 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4105
func Fn4105(*base.Module, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4111 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4111
func Fn4111(*base.Module, int32, int32)
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn4161
func Fn4161(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4162
func Fn4162(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4539 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4539
func Fn4539(*base.Module, int32) int32
//go:linkname Fn4540 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn4540
func Fn4540(*base.Module, int32, int32) int32
//go:linkname Fn4542 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4542
func Fn4542(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4543 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn4543
func Fn4543(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4544
func Fn4544(*base.Module, int32, int32, int32)
//go:linkname Fn4546 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4546
func Fn4546(*base.Module, int32, int32) int32
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn4994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4994
func Fn4994(*base.Module, int32, int32) int32
//go:linkname Fn4997 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4997
func Fn4997(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8648
func Fn8648(*base.Module, int32, int32) int32
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn9339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn9339
func Fn9339(*base.Module, int32, int32, int32)
//go:linkname Fn9344 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9344
func Fn9344(*base.Module, int32, int32, int32)
//go:linkname Fn9349 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn9349
func Fn9349(*base.Module, int32, int32, int32)
//go:linkname Fn9433 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9433
func Fn9433(*base.Module, int32, int32, int32)
//go:linkname Fn9468 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn9468
func Fn9468(*base.Module, int32, int32, int32)
//go:linkname Fn9486 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn9486
func Fn9486(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn9491
func Fn9491(*base.Module, int32, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn9789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9789
func Fn9789(*base.Module, int32)
//go:linkname Fn9804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9804
func Fn9804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12339 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12339
func Fn12339(*base.Module, int32, int32) int32
//go:linkname Fn12340 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12340
func Fn12340(*base.Module, int32, int32) int32
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12679
func Fn12679(*base.Module, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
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
