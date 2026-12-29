//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn66 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn66
func Fn66(*base.Module, int32, int32, int32) int32
//go:linkname Fn67 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn67
func Fn67(*base.Module, int32, int32, int32) int32
//go:linkname Fn68 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn68
func Fn68(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn70 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn70
func Fn70(*base.Module, int32, int32) int32
//go:linkname Fn74 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn74
func Fn74(*base.Module, int32) int32
//go:linkname Fn76 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn76
func Fn76(*base.Module, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn95 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn95
func Fn95(*base.Module, int32)
//go:linkname Fn123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn123
func Fn123(*base.Module, int32) int32
//go:linkname Fn131 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn131
func Fn131(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn136
func Fn136(*base.Module, int32, int32) int32
//go:linkname Fn184 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn184
func Fn184(*base.Module, int32) int32
//go:linkname Fn192 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn192
func Fn192(*base.Module, int32) int32
//go:linkname Fn198 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn198
func Fn198(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn213 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn213
func Fn213(*base.Module, int32) int32
//go:linkname Fn214 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn214
func Fn214(*base.Module, int32) int32
//go:linkname Fn219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p56.Fn219
func Fn219(*base.Module, int32) int32
//go:linkname Fn222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn222
func Fn222(*base.Module, int32) int32
//go:linkname Fn312 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn312
func Fn312(*base.Module, int32) int32
//go:linkname Fn313 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn313
func Fn313(*base.Module, int32) int32
//go:linkname Fn314 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn314
func Fn314(*base.Module, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn740 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn740
func Fn740(*base.Module, int32, int32) int32
//go:linkname Fn779 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn779
func Fn779(*base.Module, int32, int32) int32
//go:linkname Fn780 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn780
func Fn780(*base.Module, int32, int32) int32
//go:linkname Fn861 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn861
func Fn861(*base.Module, int32, int32, int32) int32
//go:linkname Fn862 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn862
func Fn862(*base.Module, int32, int32) int32
//go:linkname Fn868 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn868
func Fn868(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn924
func Fn924(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1130 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn1130
func Fn1130(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1655 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1655
func Fn1655(*base.Module, int32) int32
//go:linkname Fn1664 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1664
func Fn1664(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn1777 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1777
func Fn1777(*base.Module, int32)
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1807 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn1807
func Fn1807(*base.Module, int32, int32, int32) int32
//go:linkname Fn1844 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn1844
func Fn1844(*base.Module, int32, int32) int32
//go:linkname Fn1869 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1869
func Fn1869(*base.Module, int32, int32, int32) int32
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2145
func Fn2145(*base.Module, int32)
//go:linkname Fn2153 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn2153
func Fn2153(*base.Module, int32) int32
//go:linkname Fn2158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn2158
func Fn2158(*base.Module, int32, int32, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2270 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn2270
func Fn2270(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn2362 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2362
func Fn2362(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2365 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2365
func Fn2365(*base.Module, int32)
//go:linkname Fn2372 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2372
func Fn2372(*base.Module, int32) int32
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn2567
func Fn2567(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn2667
func Fn2667(*base.Module, int32, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3054 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3054
func Fn3054(*base.Module, int32, int32)
//go:linkname Fn3064 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3064
func Fn3064(*base.Module, int32, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3169 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn3169
func Fn3169(*base.Module, int32, int32) int32
//go:linkname Fn3416 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60.Fn3416
func Fn3416(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3489 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3489
func Fn3489(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3490 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn3490
func Fn3490(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3546 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p6.Fn3546
func Fn3546(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3721 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3721
func Fn3721(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3723 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn3723
func Fn3723(*base.Module, int32, int32) int32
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
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4498 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn4498
func Fn4498(*base.Module, int32, int32, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4699 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4699
func Fn4699(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4805
func Fn4805(*base.Module) int32
//go:linkname Fn5018 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn5018
func Fn5018(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8543 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p59.Fn8543
func Fn8543(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8544 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8544
func Fn8544(*base.Module, int32)
//go:linkname Fn8547 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8547
func Fn8547(*base.Module, int32)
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
//go:linkname Fn8568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8568
func Fn8568(*base.Module, int32, int32, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8591 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p94.Fn8591
func Fn8591(*base.Module, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8602 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn8602
func Fn8602(*base.Module, int32, int32, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8626 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn8626
func Fn8626(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8632 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8632
func Fn8632(*base.Module)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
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
//go:linkname Fn8678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8678
func Fn8678(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8690 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8690
func Fn8690(*base.Module, int32, int32)
//go:linkname Fn8814 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn8814
func Fn8814(*base.Module, int32, int32) int32
//go:linkname Fn8830 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn8830
func Fn8830(*base.Module, int32, int32, int32)
//go:linkname Fn8831 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn8831
func Fn8831(*base.Module, int32)
//go:linkname Fn8860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn8860
func Fn8860(*base.Module, int32, int32)
//go:linkname Fn8982 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn8985 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn8985
func Fn8985(*base.Module, int32, int32, int32) int32
//go:linkname Fn8997 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p10.Fn8997
func Fn8997(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn8998
func Fn8998(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn9002 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn9002
func Fn9002(*base.Module, int32, int32)
//go:linkname Fn9132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn9132
func Fn9132(*base.Module, int32, int32) int32
//go:linkname Fn9148 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn9148
func Fn9148(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9150 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9150
func Fn9150(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn9162
func Fn9162(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9351 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn9351
func Fn9351(*base.Module, int32, int32, int32)
//go:linkname Fn9434 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn9434
func Fn9434(*base.Module, int32, int32)
//go:linkname Fn9597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn9597
func Fn9597(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9641 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn9641
func Fn9641(*base.Module, int32, int32)
//go:linkname Fn9752 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn9752
func Fn9752(*base.Module, int32)
//go:linkname Fn9804 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn9804
func Fn9804(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9805
func Fn9805(*base.Module, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10464 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75.Fn10464
func Fn10464(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10465 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn10465
func Fn10465(*base.Module, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10915 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn10915
func Fn10915(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
//go:linkname Fn11158 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn11158
func Fn11158(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn11182
func Fn11182(*base.Module, int32, int32, int32) int32
//go:linkname Fn11203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn11203
func Fn11203(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11209 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11209
func Fn11209(*base.Module, int32, int32) int32
//go:linkname Fn11237 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn11237
func Fn11237(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11238 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn11238
func Fn11238(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11239 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn11239
func Fn11239(*base.Module, int32, int32)
//go:linkname Fn11242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn11242
func Fn11242(*base.Module, int32, int32, int32)
//go:linkname Fn11244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn11244
func Fn11244(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11406 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn11406
func Fn11406(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11411
func Fn11411(*base.Module, int32, int32)
//go:linkname Fn11458 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn11458
func Fn11458(*base.Module, int32, int32)
//go:linkname Fn11460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn11460
func Fn11460(*base.Module, int32, int32)
//go:linkname Fn12657 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12657
func Fn12657(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12661 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12661
func Fn12661(*base.Module, int32, int32, int32, int32) int32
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
