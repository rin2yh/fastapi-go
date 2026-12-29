//go:build !arm64 && !amd64

package p94

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn64 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p49.Fn64
func Fn64(*base.Module, int32) int32
//go:linkname Fn75 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn75
func Fn75(*base.Module, int32, int32) int32
//go:linkname Fn89 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn89
func Fn89(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn110
func Fn110(*base.Module, int32, int32, int32) int32
//go:linkname Fn165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51.Fn165
func Fn165(*base.Module, int32) int32
//go:linkname Fn506 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn506
func Fn506(*base.Module, int32, int32) int32
//go:linkname Fn507 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn507
func Fn507(*base.Module, int32) int32
//go:linkname Fn515 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn515
func Fn515(*base.Module, int32)
//go:linkname Fn516 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn516
func Fn516(*base.Module, int32, int32, int32) int32
//go:linkname Fn524 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn524
func Fn524(*base.Module, int32, int32, int32) int32
//go:linkname Fn532 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn532
func Fn532(*base.Module, int32, int32) int32
//go:linkname Fn565 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn565
func Fn565(*base.Module, int32) int32
//go:linkname Fn567 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn567
func Fn567(*base.Module, int32, int32) int32
//go:linkname Fn571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn571
func Fn571(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn586
func Fn586(*base.Module, int32, int32, int32) int32
//go:linkname Fn597 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn597
func Fn597(*base.Module, int32, int32) int32
//go:linkname Fn600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn600
func Fn600(*base.Module, int32) int32
//go:linkname Fn644 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn644
func Fn644(*base.Module, int32, int32) int32
//go:linkname Fn743 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn743
func Fn743(*base.Module, int32, int32) int32
//go:linkname Fn744 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn744
func Fn744(*base.Module, int32, int32) int32
//go:linkname Fn759 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn759
func Fn759(*base.Module, int32) int32
//go:linkname Fn761 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn761
func Fn761(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn850
func Fn850(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn851 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn851
func Fn851(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn860 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn860
func Fn860(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn873 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn873
func Fn873(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn875 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn875
func Fn875(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1101 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1101
func Fn1101(*base.Module, int32) int32
//go:linkname Fn1104 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1104
func Fn1104(*base.Module, int32, int32)
//go:linkname Fn1132 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1132
func Fn1132(*base.Module, int32) int32
//go:linkname Fn1452 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1452
func Fn1452(*base.Module, int32) int32
//go:linkname Fn1558 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn1558
func Fn1558(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1569 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn1569
func Fn1569(*base.Module, int32, int32, int32) int32
//go:linkname Fn1574 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn1574
func Fn1574(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1646
func Fn1646(*base.Module, int32) int32
//go:linkname Fn1648 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1648
func Fn1648(*base.Module, int32) int32
//go:linkname Fn1653 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn1653
func Fn1653(*base.Module, int32, int32) int32
//go:linkname Fn1654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn1654
func Fn1654(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn1776
func Fn1776(*base.Module) int32
//go:linkname Fn1781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn1781
func Fn1781(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1785 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn1785
func Fn1785(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1786 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn1786
func Fn1786(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn1789
func Fn1789(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn1792 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn1792
func Fn1792(*base.Module, int32, int32, int32) int32
//go:linkname Fn1799 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn1799
func Fn1799(*base.Module, int32, int32, int32) int32
//go:linkname Fn1805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn1805
func Fn1805(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn1806
func Fn1806(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn1815
func Fn1815(*base.Module, int32, int32, int32, int32)
//go:linkname Fn1819 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn1819
func Fn1819(*base.Module, int32)
//go:linkname Fn1870 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn1870
func Fn1870(*base.Module, int32, int32, int32) int32
//go:linkname Fn1893 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn1893
func Fn1893(*base.Module, int32, int32)
//go:linkname Fn2004 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn2004
func Fn2004(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2117 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2117
func Fn2117(*base.Module, int32, int32, int32) int32
//go:linkname Fn2141 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p97.Fn2141
func Fn2141(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn2144 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn2144
func Fn2144(*base.Module, int32)
//go:linkname Fn2147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2147
func Fn2147(*base.Module, int32) int32
//go:linkname Fn2152 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p101.Fn2152
func Fn2152(*base.Module, int32) int32
//go:linkname Fn2161 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn2161
func Fn2161(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p9.Fn2162
func Fn2162(*base.Module, int32, int32, int32) int32
//go:linkname Fn2163 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2163
func Fn2163(*base.Module, int32) int32
//go:linkname Fn2165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn2165
func Fn2165(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2167 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2167
func Fn2167(*base.Module, int32, int32) int32
//go:linkname Fn2179 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn2179
func Fn2179(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2197 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2197
func Fn2197(*base.Module, int32)
//go:linkname Fn2253 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2253
func Fn2253(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn2254 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn2254
func Fn2254(*base.Module, int32, int32)
//go:linkname Fn2358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2358
func Fn2358(*base.Module, int32) int32
//go:linkname Fn2359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2359
func Fn2359(*base.Module, int32, int32) int32
//go:linkname Fn2360 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn2360
func Fn2360(*base.Module, int32, int32) int32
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
//go:linkname Fn2375 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2375
func Fn2375(*base.Module, int32)
//go:linkname Fn2442 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn2442
func Fn2442(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2448 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p96.Fn2448
func Fn2448(*base.Module, int32, int32) int32
//go:linkname Fn2476 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn2476
func Fn2476(*base.Module, int32, int32) int32
//go:linkname Fn2477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn2477
func Fn2477(*base.Module, int32, int32) int32
//go:linkname Fn2478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p109.Fn2478
func Fn2478(*base.Module, int32, int32) int32
//go:linkname Fn2484 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p66.Fn2484
func Fn2484(*base.Module, int32, int32) int32
//go:linkname Fn2502 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2502
func Fn2502(*base.Module, int32, int32) int32
//go:linkname Fn2608 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2608
func Fn2608(*base.Module, int32) int32
//go:linkname Fn2619 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2619
func Fn2619(*base.Module, int32) int32
//go:linkname Fn2627 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn2627
func Fn2627(*base.Module, int32, int32) int32
//go:linkname Fn2628 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn2628
func Fn2628(*base.Module, int32, int32) int32
//go:linkname Fn2676 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn2676
func Fn2676(*base.Module, int32, int32, int32) int32
//go:linkname Fn2678 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn2678
func Fn2678(*base.Module, int32) int32
//go:linkname Fn2720 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn2720
func Fn2720(*base.Module, int32, int32, int32) int32
//go:linkname Fn2994 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn2994
func Fn2994(*base.Module, int32)
//go:linkname Fn2996 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p85.Fn2996
func Fn2996(*base.Module, int32, int32, int32) int32
//go:linkname Fn2998 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn2998
func Fn2998(*base.Module, int32)
//go:linkname Fn3011 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3011
func Fn3011(*base.Module, int32) int32
//go:linkname Fn3047 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn3047
func Fn3047(*base.Module, int32, int32) int32
//go:linkname Fn3050 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn3050
func Fn3050(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn3052
func Fn3052(*base.Module, int32) int32
//go:linkname Fn3065 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn3065
func Fn3065(*base.Module, int32, int32, int32) int32
//go:linkname Fn3081 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn3081
func Fn3081(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3090 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn3090
func Fn3090(*base.Module, int32, int32, int32) int32
//go:linkname Fn3092 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p86.Fn3092
func Fn3092(*base.Module, int32, int32, int32) int32
//go:linkname Fn3093 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p68.Fn3093
func Fn3093(*base.Module, int32, int32, int32) int32
//go:linkname Fn3094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3094
func Fn3094(*base.Module, int32) int32
//go:linkname Fn3114 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn3114
func Fn3114(*base.Module, int32, int32) int32
//go:linkname Fn3176 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn3176
func Fn3176(*base.Module, int32, int32)
//go:linkname Fn3367 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn3367
func Fn3367(*base.Module, int32)
//go:linkname Fn3418 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn3418
func Fn3418(*base.Module, int32, int32, int32) int32
//go:linkname Fn3510 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn3510
func Fn3510(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3606 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39.Fn3606
func Fn3606(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44.Fn3611
func Fn3611(*base.Module, int32, int32) int32
//go:linkname Fn3722 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3722
func Fn3722(*base.Module, int32)
//go:linkname Fn3784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p112.Fn3784
func Fn3784(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn3915
func Fn3915(*base.Module, int32, int32) int32
//go:linkname Fn3916 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn3916
func Fn3916(*base.Module, int32, int32, int32) int32
//go:linkname Fn3941 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn3941
func Fn3941(*base.Module, int32) int32
//go:linkname Fn4035 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4035
func Fn4035(*base.Module, int32, int32) int32
//go:linkname Fn4043 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn4043
func Fn4043(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4071 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn4071
func Fn4071(*base.Module, int32)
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
//go:linkname Fn4109 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4109
func Fn4109(*base.Module, int32)
//go:linkname Fn4110 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4110
func Fn4110(*base.Module, int32) int32
//go:linkname Fn4112 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4112
func Fn4112(*base.Module, int32)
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
//go:linkname Fn4121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4121
func Fn4121(*base.Module, int32, int32) int32
//go:linkname Fn4122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4122
func Fn4122(*base.Module, int32) int32
//go:linkname Fn4125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4125
func Fn4125(*base.Module) int32
//go:linkname Fn4127 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4127
func Fn4127(*base.Module)
//go:linkname Fn4133 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4133
func Fn4133(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4136 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4137 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4137
func Fn4137(*base.Module) int32
//go:linkname Fn4138 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4138
func Fn4138(*base.Module, int32, int32) int32
//go:linkname Fn4139 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn4139
func Fn4139(*base.Module, int32, int32, int32) int32
//go:linkname Fn4147 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4147
func Fn4147(*base.Module, int32, int32)
//go:linkname Fn4149 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p92.Fn4149
func Fn4149(*base.Module, int32, int32, int32) int32
//go:linkname Fn4155 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4155
func Fn4155(*base.Module, int32)
//go:linkname Fn4165 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p16.Fn4165
func Fn4165(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4179 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn4179
func Fn4179(*base.Module, int32) int32
//go:linkname Fn4181 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p37.Fn4181
func Fn4181(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn4217 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn4217
func Fn4217(*base.Module, int32) int32
//go:linkname Fn4218 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4219
func Fn4219(*base.Module, int32)
//go:linkname Fn4220 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4220
func Fn4220(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4222 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn4222
func Fn4222(*base.Module, int32, int32) int32
//go:linkname Fn4235 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p35.Fn4235
func Fn4235(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4244 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p53.Fn4244
func Fn4244(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4245 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p100.Fn4245
func Fn4245(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4272 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4272
func Fn4272(*base.Module) int32
//go:linkname Fn4273 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4273
func Fn4273(*base.Module, int32)
//go:linkname Fn4277 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4277
func Fn4277(*base.Module, int32) int32
//go:linkname Fn4282 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4282
func Fn4282(*base.Module, int32) int32
//go:linkname Fn4336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn4336
func Fn4336(*base.Module, int32, int32, int32) int32
//go:linkname Fn4337 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4337
func Fn4337(*base.Module, int32, int32) int32
//go:linkname Fn4500 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn4500
func Fn4500(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn4542 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4542
func Fn4542(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4547 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn4547
func Fn4547(*base.Module, int32)
//go:linkname Fn4610 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4610
func Fn4610(*base.Module, int32)
//go:linkname Fn4611 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4611
func Fn4611(*base.Module, int32)
//go:linkname Fn4654 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4654
func Fn4654(*base.Module, int32, int32, int32) int32
//go:linkname Fn4673 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn4673
func Fn4673(*base.Module, int32, int32, int32, int64, int32, int32) int32
//go:linkname Fn4674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn4674
func Fn4674(*base.Module, int32, int32, int32)
//go:linkname Fn4675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn4675
func Fn4675(*base.Module, int32)
//go:linkname Fn4698 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn4698
func Fn4698(*base.Module, int32, int32) int32
//go:linkname Fn4734 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4734
func Fn4734(*base.Module, int32, int32)
//go:linkname Fn4760 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p70.Fn4760
func Fn4760(*base.Module, int32)
//go:linkname Fn4763 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p81.Fn4763
func Fn4763(*base.Module, int32, int32, int32)
//go:linkname Fn4764 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn4764
func Fn4764(*base.Module, int32)
//go:linkname Fn4770 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4770
func Fn4770(*base.Module, int32) int32
//go:linkname Fn4771 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4771
func Fn4771(*base.Module, int32) int32
//go:linkname Fn4781 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn4781
func Fn4781(*base.Module, int32)
//go:linkname Fn4784 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4784
func Fn4784(*base.Module) int32
//go:linkname Fn4786 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p98.Fn4786
func Fn4786(*base.Module, int32) int32
//go:linkname Fn4789 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4789
func Fn4789(*base.Module, int32) int32
//go:linkname Fn4809 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4809
func Fn4809(*base.Module) int32
//go:linkname Fn4829 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn4829
func Fn4829(*base.Module) int32
//go:linkname Fn5113 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5113
func Fn5113(*base.Module, int32) int32
//go:linkname Fn5115 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn5115
func Fn5115(*base.Module) int32
//go:linkname Fn5122 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5122
func Fn5122(*base.Module, int32)
//go:linkname Fn5124 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5124
func Fn5124(*base.Module, int32)
//go:linkname Fn5125 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn5125
func Fn5125(*base.Module, int32, int32) int32
//go:linkname Fn5242 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn5242
func Fn5242(*base.Module, int32, int32, int32) int32
//go:linkname Fn5336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p69.Fn5336
func Fn5336(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn5359 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn5359
func Fn5359(*base.Module, int32, int32, int64) int32
//go:linkname Fn5376 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn5376
func Fn5376(*base.Module, int32)
//go:linkname Fn5581 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p40.Fn5581
func Fn5581(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn5621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn5621
func Fn5621(*base.Module, int64, int64, int32) int32
//go:linkname Fn6812 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn6812
func Fn6812(*base.Module, int32, int32) int32
//go:linkname Fn6856 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn6856
func Fn6856(*base.Module, int32, int32) int32
//go:linkname Fn6924 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn6924
func Fn6924(*base.Module, int32) int32
//go:linkname Fn6972 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p105.Fn6972
func Fn6972(*base.Module, int32, int32, int32, int32)
//go:linkname Fn6980 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p80.Fn6980
func Fn6980(*base.Module, int32, int32) int32
//go:linkname Fn6983 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p88.Fn6983
func Fn6983(*base.Module, int32) int32
//go:linkname Fn6984 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn6984
func Fn6984(*base.Module, int32, int32, int32) int32
//go:linkname Fn7729 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn7729
func Fn7729(*base.Module, int32)
//go:linkname Fn7891 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p79.Fn7891
func Fn7891(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8134 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p30.Fn8134
func Fn8134(*base.Module, int32, int32)
//go:linkname Fn8143 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p25.Fn8143
func Fn8143(*base.Module, int32, int32)
//go:linkname Fn8228 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn8228
func Fn8228(*base.Module, int32) int32
//go:linkname Fn8229 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p74.Fn8229
func Fn8229(*base.Module, int32, int32, int32)
//go:linkname Fn8243 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn8243
func Fn8243(*base.Module, int32, int32, int32) int32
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
//go:linkname Fn8568 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8568
func Fn8568(*base.Module, int32, int32, int32)
//go:linkname Fn8570 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p67.Fn8570
func Fn8570(*base.Module, int32)
//go:linkname Fn8571 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8571
func Fn8571(*base.Module, int32, int32)
//go:linkname Fn8573 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn8573
func Fn8573(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8594 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8594
func Fn8594(*base.Module, int32, int32, int32)
//go:linkname Fn8599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p99.Fn8599
func Fn8599(*base.Module, int32, int32, int32)
//go:linkname Fn8601 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn8601
func Fn8601(*base.Module, int32)
//go:linkname Fn8618 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8618
func Fn8618(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8624 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8624
func Fn8624(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64.Fn8629
func Fn8629(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8630 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn8630
func Fn8630(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn8633 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn8633
func Fn8633(*base.Module, int32, int32)
//go:linkname Fn8635 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn8635
func Fn8635(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8670 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn8670
func Fn8670(*base.Module, int32, int32)
//go:linkname Fn8672 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn8672
func Fn8672(*base.Module, int32, int32, int32)
//go:linkname Fn8682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p89.Fn8682
func Fn8682(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn8815 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p87.Fn8815
func Fn8815(*base.Module, int32, int32, int32) int32
//go:linkname Fn8850 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p78.Fn8850
func Fn8850(*base.Module, int32, int32) int32
//go:linkname Fn8853 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn8853
func Fn8853(*base.Module, int32, int32)
//go:linkname Fn8982 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn8999 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn8999
func Fn8999(*base.Module, int32, int32)
//go:linkname Fn9023 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9023
func Fn9023(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9052 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9052
func Fn9052(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9094 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82.Fn9094
func Fn9094(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p77.Fn9121
func Fn9121(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9199 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p61.Fn9199
func Fn9199(*base.Module, float64, int32) int32
//go:linkname Fn9216 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p90.Fn9216
func Fn9216(*base.Module, int32, int32, int32) int32
//go:linkname Fn9226 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p33.Fn9226
func Fn9226(*base.Module, int32, int32, int32, int32)
//go:linkname Fn9276 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p108.Fn9276
func Fn9276(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9357 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p50.Fn9357
func Fn9357(*base.Module, int32)
//go:linkname Fn9358 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9358
func Fn9358(*base.Module, int32)
//go:linkname Fn9431 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p65.Fn9431
func Fn9431(*base.Module, int32, int32)
//go:linkname Fn9637 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p114.Fn9637
func Fn9637(*base.Module, int32)
//go:linkname Fn9645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn9645
func Fn9645(*base.Module, int32)
//go:linkname Fn9805 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p57.Fn9805
func Fn9805(*base.Module, int32, int32)
//go:linkname Fn10182 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p43.Fn10182
func Fn10182(*base.Module, int32, int32, int32)
//go:linkname Fn10185 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p54.Fn10185
func Fn10185(*base.Module, int32, int32, int32)
//go:linkname Fn10203 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn10203
func Fn10203(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10267 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62.Fn10267
func Fn10267(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10400 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p72.Fn10400
func Fn10400(*base.Module, int32, int32)
//go:linkname Fn11121 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11121
func Fn11121(*base.Module, int32, int32)
//go:linkname Fn11123 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn11123
func Fn11123(*base.Module, int32, int32, int32, int32)
//go:linkname Fn11145 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11145
func Fn11145(*base.Module, int32)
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
//go:linkname Fn11412 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11412
func Fn11412(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11430 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p93.Fn11430
func Fn11430(*base.Module, int32, int32, int32)
//go:linkname Fn11529 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn11529
func Fn11529(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11560 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p36.Fn11560
func Fn11560(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11599 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn11599
func Fn11599(*base.Module, int32)
//go:linkname Fn11600 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11600
func Fn11600(*base.Module, int32)
//go:linkname Fn11645 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84.Fn11645
func Fn11645(*base.Module, int32, int32) int32
//go:linkname Fn11679 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p55.Fn11679
func Fn11679(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11682 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p107.Fn11682
func Fn11682(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn11981 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p104.Fn11981
func Fn11981(*base.Module, int32, int32) int32
//go:linkname Fn12063 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12063
func Fn12063(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12102 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn12102
func Fn12102(*base.Module, int32, int32) int32
//go:linkname Fn12274 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106.Fn12274
func Fn12274(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn12315 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12315
func Fn12315(*base.Module, int32)
//go:linkname Fn12319 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12319
func Fn12319(*base.Module, int32, int32) int32
//go:linkname Fn12324 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12324
func Fn12324(*base.Module, int32, int32) int32
//go:linkname Fn12336 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12336
func Fn12336(*base.Module, int32, int32, int32) int32
//go:linkname Fn12360 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12360
func Fn12360(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12399 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12399
func Fn12399(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12425 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p115.Fn12425
func Fn12425(*base.Module, int32, int32) int32
//go:linkname Fn12439 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76.Fn12439
func Fn12439(*base.Module, int32, int32, int32) int32
//go:linkname Fn12460 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113.Fn12460
func Fn12460(*base.Module)
//go:linkname Fn12477 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p120.Fn12477
func Fn12477(*base.Module, int32) int32
//go:linkname Fn12478 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12478
func Fn12478(*base.Module, int32, int32) int32
//go:linkname Fn12561 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12561
func Fn12561(*base.Module, float64, float64) float64
//go:linkname Fn12563 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p71.Fn12563
func Fn12563(*base.Module, float64, int32) int32
//go:linkname Fn12564 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p116.Fn12564
func Fn12564(*base.Module, float64, float64, int32) float64
//go:linkname Fn12586 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p91.Fn12586
func Fn12586(*base.Module, float64) float64
//go:linkname Fn12614 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110.Fn12614
func Fn12614(*base.Module, int32) int32
//go:linkname Fn12615 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12615
func Fn12615(*base.Module, int32)
//go:linkname Fn12620 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12620
func Fn12620(*base.Module, int32) int32
//go:linkname Fn12621 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p95.Fn12621
func Fn12621(*base.Module)
//go:linkname Fn12623 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p118.Fn12623
func Fn12623(*base.Module, int32) int32
//go:linkname Fn12646 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p103.Fn12646
func Fn12646(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn12665 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12665
func Fn12665(*base.Module, int32, int64)
//go:linkname Fn12667 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p63.Fn12667
func Fn12667(*base.Module, int32, int32, int32, int64) int64
//go:linkname Fn12674 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p102.Fn12674
func Fn12674(*base.Module, int32, int32, int32) int32
//go:linkname Fn12675 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p119.Fn12675
func Fn12675(*base.Module, int32, int32, int32) int32
//go:linkname Fn12681 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23.Fn12681
func Fn12681(*base.Module, int32, int32) int32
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
//go:linkname Fn12728 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p73.Fn12728
func Fn12728(*base.Module, int32, int32) int32
//go:linkname Fn12730 github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p117.Fn12730
func Fn12730(*base.Module, int32, int32, int32) int32
