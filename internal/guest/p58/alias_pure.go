//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn111 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn111
func Fn111(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn171 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn171
func Fn171(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn210 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn210
func Fn210(*base.Module, int32) int32
//go:linkname Fn242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn242
func Fn242(*base.Module, int32) int32
//go:linkname Fn243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn243
func Fn243(*base.Module, int32)
//go:linkname Fn289 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn289
func Fn289(*base.Module, int32) int32
//go:linkname Fn307 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn307
func Fn307(*base.Module, int32) int32
//go:linkname Fn308 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn308
func Fn308(*base.Module, int32)
//go:linkname Fn309 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn309
func Fn309(*base.Module, int32)
//go:linkname Fn451 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn451
func Fn451(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn746 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn746
func Fn746(*base.Module, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1341 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn1341
func Fn1341(*base.Module, int32) float64
//go:linkname Fn1434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn1434
func Fn1434(*base.Module, int32, int32) int32
//go:linkname Fn1567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1567
func Fn1567(*base.Module, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1684 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1684
func Fn1684(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2361
func Fn2361(*base.Module, int32)
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2366 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2366
func Fn2366(*base.Module, int32) int32
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn2574
func Fn2574(*base.Module, int32, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn3003 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn3003
func Fn3003(*base.Module, int32, int32) int32
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3047 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3049
func Fn3049(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3115
func Fn3115(*base.Module, int32) int32
//go:linkname Fn3123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3123
func Fn3123(*base.Module, int32, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn3442
func Fn3442(*base.Module, int32, int32) int32
//go:linkname Fn3492 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3492
func Fn3492(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3509 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3509
func Fn3509(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn3792
func Fn3792(*base.Module, int32) int32
//go:linkname Fn4103 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4103
func Fn4103(*base.Module, int32, int32, int32) int32
//go:linkname Fn4107 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4107
func Fn4107(*base.Module, int32, int32, int32)
//go:linkname Fn4108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4108
func Fn4108(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4116 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4116
func Fn4116(*base.Module, int32, int32)
//go:linkname Fn4117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4117
func Fn4117(*base.Module) int32
//go:linkname Fn4118 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4118
func Fn4118(*base.Module, int32, int32) int32
//go:linkname Fn4119 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4119
func Fn4119(*base.Module, int32, int32)
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4157 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn4157
func Fn4157(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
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
//go:linkname Fn4821 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn4821
func Fn4821(*base.Module, int32)
//go:linkname Fn5220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5220
func Fn5220(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn7463 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn7463
func Fn7463(*base.Module, int32, int32, int32) int32
//go:linkname Fn7464 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn7464
func Fn7464(*base.Module, int32, int32, int32) int32
//go:linkname Fn8345 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8345
func Fn8345(*base.Module, int32, int32)
//go:linkname Fn8346 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn8346
func Fn8346(*base.Module, int32, int32, int32, int32, int32, int32, int32)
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
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8609 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn8609
func Fn8609(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8611
func Fn8611(*base.Module, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8634 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn8634
func Fn8634(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn8641
func Fn8641(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8725 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8725
func Fn8725(*base.Module, int32, int32)
//go:linkname Fn8799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8799
func Fn8799(*base.Module, int32, int32)
//go:linkname Fn8801 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn8801
func Fn8801(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8802 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8802
func Fn8802(*base.Module, int32, int32)
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8816 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8816
func Fn8816(*base.Module, int32)
//go:linkname Fn8818 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn8818
func Fn8818(*base.Module) int32
//go:linkname Fn8835 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn8835
func Fn8835(*base.Module, int32, int32)
//go:linkname Fn8896 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34.Fn8896
func Fn8896(*base.Module, int32, int32, int32)
//go:linkname Fn8921 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn8921
func Fn8921(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8956 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn8956
func Fn8956(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8971 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8971
func Fn8971(*base.Module, int32)
//go:linkname Fn8991 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn8991
func Fn8991(*base.Module, int32) int32
//go:linkname Fn8994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p7.Fn8994
func Fn8994(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p8.Fn8996
func Fn8996(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9002 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn9002
func Fn9002(*base.Module, int32, int32)
//go:linkname Fn9023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9023
func Fn9023(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn9145
func Fn9145(*base.Module, int32, int32, int32)
//go:linkname Fn9152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9152
func Fn9152(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9358
func Fn9358(*base.Module, int32)
//go:linkname Fn9376 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p29.Fn9376
func Fn9376(*base.Module, int32, int32, int32)
//go:linkname Fn9377 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn9377
func Fn9377(*base.Module, int32, int32) int32
//go:linkname Fn9380 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9380
func Fn9380(*base.Module, int32, int32)
//go:linkname Fn9409 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn9409
func Fn9409(*base.Module, int32, int32)
//go:linkname Fn9427 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9427
func Fn9427(*base.Module, int32, int32)
//go:linkname Fn9433 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9433
func Fn9433(*base.Module, int32, int32, int32)
//go:linkname Fn9434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9434
func Fn9434(*base.Module, int32, int32)
//go:linkname Fn9632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn9632
func Fn9632(*base.Module, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9644
func Fn9644(*base.Module, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn9646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9646
func Fn9646(*base.Module, int32)
//go:linkname Fn9647 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn9647
func Fn9647(*base.Module, int32)
//go:linkname Fn9648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44.Fn9648
func Fn9648(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9666 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p22.Fn9666
func Fn9666(*base.Module, int32, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn9804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9804
func Fn9804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9805
func Fn9805(*base.Module, int32, int32)
//go:linkname Fn10106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn10106
func Fn10106(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn10243
func Fn10243(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn10359
func Fn10359(*base.Module, int32, int32) int32
//go:linkname Fn10369 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p52.Fn10369
func Fn10369(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10370 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn10370
func Fn10370(*base.Module, int32, int32)
//go:linkname Fn10399 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn10399
func Fn10399(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10400
func Fn10400(*base.Module, int32, int32)
//go:linkname Fn10441 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn10441
func Fn10441(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10460
func Fn10460(*base.Module, int32, int32, int32)
//go:linkname Fn10491 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn10491
func Fn10491(*base.Module, int32, int32)
//go:linkname Fn10607 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn10607
func Fn10607(*base.Module, int32, int32, int32)
//go:linkname Fn10723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn10723
func Fn10723(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10724 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn10724
func Fn10724(*base.Module, int32, int32, int32)
//go:linkname Fn10746 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn10746
func Fn10746(*base.Module, int32, int32)
//go:linkname Fn11028 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11028
func Fn11028(*base.Module, int32)
//go:linkname Fn11044 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11044
func Fn11044(*base.Module, int32)
//go:linkname Fn11106 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn11106
func Fn11106(*base.Module, int32, int32)
//go:linkname Fn11108 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11108
func Fn11108(*base.Module, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11262 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p38.Fn11262
func Fn11262(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11270 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn11270
func Fn11270(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn11273
func Fn11273(*base.Module, int32, int32, int32)
//go:linkname Fn11349 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn11349
func Fn11349(*base.Module, int32)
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
//go:linkname Fn11533 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn11533
func Fn11533(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11534 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p24.Fn11534
func Fn11534(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11702 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p47.Fn11702
func Fn11702(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11703 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn11703
func Fn11703(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11706 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn11706
func Fn11706(*base.Module, int32, int32, int32, int32)
//go:linkname Fn12545 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12545
func Fn12545(*base.Module, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12685 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn12685
func Fn12685(*base.Module, int32) int32
//go:linkname Fn12692 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12692
func Fn12692(*base.Module, int32, int32) int32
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
