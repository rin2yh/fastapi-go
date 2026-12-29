//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn512 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn512
func Fn512(*base.Module, int32, int32) int32
//go:linkname Fn569 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn569
func Fn569(*base.Module, int32) int32
//go:linkname Fn570 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn570
func Fn570(*base.Module, int32) int32
//go:linkname Fn572 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn572
func Fn572(*base.Module, int32) int32
//go:linkname Fn583 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn583
func Fn583(*base.Module, int32) int32
//go:linkname Fn596 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn596
func Fn596(*base.Module, int32, int32) int32
//go:linkname Fn872 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn872
func Fn872(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn879 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn879
func Fn879(*base.Module, int32, int32) int32
//go:linkname Fn1131 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1131
func Fn1131(*base.Module, int32) int32
//go:linkname Fn1557 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn1557
func Fn1557(*base.Module, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1584 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn1584
func Fn1584(*base.Module, int32) int32
//go:linkname Fn1647 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1647
func Fn1647(*base.Module, int32) int32
//go:linkname Fn1652 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn1652
func Fn1652(*base.Module, int32, int32) int32
//go:linkname Fn1653 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn1653
func Fn1653(*base.Module, int32) int32
//go:linkname Fn1656 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn1656
func Fn1656(*base.Module, int32) int32
//go:linkname Fn1666 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn1666
func Fn1666(*base.Module, int32) int32
//go:linkname Fn1669 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn1669
func Fn1669(*base.Module, int32) int32
//go:linkname Fn1776 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1776
func Fn1776(*base.Module, int32)
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn1800 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn1800
func Fn1800(*base.Module, int32, int32) int32
//go:linkname Fn1806 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2157 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn2157
func Fn2157(*base.Module, int32, int32, int32) int32
//go:linkname Fn2162 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn2162
func Fn2162(*base.Module, int32) int32
//go:linkname Fn2166 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn2166
func Fn2166(*base.Module, int32, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn2993 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2993
func Fn2993(*base.Module, int32)
//go:linkname Fn2997 github.com/rin2yh/fastapi-go/internal/guest/p92.Fn2997
func Fn2997(*base.Module, int32)
//go:linkname Fn3010 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn3010
func Fn3010(*base.Module, int32) int32
//go:linkname Fn3041 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn3041
func Fn3041(*base.Module, int32, int32) int32
//go:linkname Fn3048 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3048
func Fn3048(*base.Module, int32, int32) int32
//go:linkname Fn3049 github.com/rin2yh/fastapi-go/internal/guest/p43.Fn3049
func Fn3049(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3055 github.com/rin2yh/fastapi-go/internal/guest/p100.Fn3055
func Fn3055(*base.Module, int32, int32, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3064 github.com/rin2yh/fastapi-go/internal/guest/p35.Fn3064
func Fn3064(*base.Module, int32, int32, int32) int32
//go:linkname Fn3111 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3111
func Fn3111(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn3181 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn3181
func Fn3181(*base.Module, int32) int32
//go:linkname Fn3640 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3640
func Fn3640(*base.Module, int32) int32
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3829 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn3829
func Fn3829(*base.Module, int32, int32) int32
//go:linkname Fn3840 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn3840
func Fn3840(*base.Module, int32, int32, int32) int32
//go:linkname Fn3852 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn3852
func Fn3852(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3859 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn3859
func Fn3859(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3860 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn3860
func Fn3860(*base.Module, int32, int32) int32
//go:linkname Fn3866 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn3866
func Fn3866(*base.Module, int32, int32) int32
//go:linkname Fn3868 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn3868
func Fn3868(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3869 github.com/rin2yh/fastapi-go/internal/guest/p83.Fn3869
func Fn3869(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3873 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn3873
func Fn3873(*base.Module, int32, int32) int32
//go:linkname Fn3875 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn3875
func Fn3875(*base.Module, int32, int32) int32
//go:linkname Fn3876 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn3876
func Fn3876(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3877 github.com/rin2yh/fastapi-go/internal/guest/p20.Fn3877
func Fn3877(*base.Module, int32, int32, int32) int32
//go:linkname Fn3904 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3904
func Fn3904(*base.Module, int32, int32) int32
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
//go:linkname Fn3921 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3921
func Fn3921(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn3922 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3922
func Fn3922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3923 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn3923
func Fn3923(*base.Module, int32, int32, int32)
//go:linkname Fn3924 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3924
func Fn3924(*base.Module, int32) int32
//go:linkname Fn3939 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3939
func Fn3939(*base.Module, int32, int32) int32
//go:linkname Fn3940 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3940
func Fn3940(*base.Module, int32) int32
//go:linkname Fn3943 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3943
func Fn3943(*base.Module, int32) int32
//go:linkname Fn3945 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3945
func Fn3945(*base.Module, int32) int32
//go:linkname Fn3953 github.com/rin2yh/fastapi-go/internal/guest/p94.Fn3953
func Fn3953(*base.Module, int32, int32) int32
//go:linkname Fn3960 github.com/rin2yh/fastapi-go/internal/guest/p80.Fn3960
func Fn3960(*base.Module, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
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
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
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
//go:linkname Fn4544 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4544
func Fn4544(*base.Module, int32, int32) int32
//go:linkname Fn4545 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4545
func Fn4545(*base.Module, int32, int32) int32
//go:linkname Fn4547 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4547
func Fn4547(*base.Module) int32
//go:linkname Fn4996 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4996
func Fn4996(*base.Module, int32, int32, int32) int32
//go:linkname Fn4997 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn4997
func Fn4997(*base.Module, int32, int32) int32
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
//go:linkname Fn8562 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn8562
func Fn8562(*base.Module, int32, int32, int32)
//go:linkname Fn8565 github.com/rin2yh/fastapi-go/internal/guest/p67.Fn8565
func Fn8565(*base.Module, int32)
//go:linkname Fn8566 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8566
func Fn8566(*base.Module, int32, int32)
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8666 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn8666
func Fn8666(*base.Module, int32, int32)
//go:linkname Fn8791 github.com/rin2yh/fastapi-go/internal/guest/p85.Fn8791
func Fn8791(*base.Module, int32, int32)
//go:linkname Fn8809 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8809
func Fn8809(*base.Module, int32)
//go:linkname Fn8980 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8980
func Fn8980(*base.Module, int32, int32, int32)
//go:linkname Fn8981 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8981
func Fn8981(*base.Module, int32)
//go:linkname Fn8982 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8986
func Fn8986(*base.Module, int32, int32) int32
//go:linkname Fn9350 github.com/rin2yh/fastapi-go/internal/guest/p50.Fn9350
func Fn9350(*base.Module, int32)
//go:linkname Fn9351 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9351
func Fn9351(*base.Module, int32)
//go:linkname Fn9630 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn9630
func Fn9630(*base.Module, int32)
//go:linkname Fn9634 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9634
func Fn9634(*base.Module, int32, int32)
//go:linkname Fn9638 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn9638
func Fn9638(*base.Module, int32)
//go:linkname Fn9683 github.com/rin2yh/fastapi-go/internal/guest/p79.Fn9683
func Fn9683(*base.Module, int32, int32)
//go:linkname Fn10196 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn10196
func Fn10196(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10253 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn10253
func Fn10253(*base.Module, int32)
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10324 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10324
func Fn10324(*base.Module, int32, int32)
//go:linkname Fn10325 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn10325
func Fn10325(*base.Module, int32, int32)
//go:linkname Fn10326 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10326
func Fn10326(*base.Module, int32, int32, int32)
//go:linkname Fn10327 github.com/rin2yh/fastapi-go/internal/guest/p88.Fn10327
func Fn10327(*base.Module, int32, int32, int32)
//go:linkname Fn10329 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn10329
func Fn10329(*base.Module, int32, int32, int32)
//go:linkname Fn10332 github.com/rin2yh/fastapi-go/internal/guest/p76.Fn10332
func Fn10332(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn10333 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn10333
func Fn10333(*base.Module, int32)
//go:linkname Fn10334 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10334
func Fn10334(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn10335 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn10335
func Fn10335(*base.Module, int32, int32)
//go:linkname Fn10336 github.com/rin2yh/fastapi-go/internal/guest/p48.Fn10336
func Fn10336(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10337 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn10337
func Fn10337(*base.Module, int32, int32, int32) int32
//go:linkname Fn10338 github.com/rin2yh/fastapi-go/internal/guest/p56.Fn10338
func Fn10338(*base.Module, int32, int32, int32) int32
//go:linkname Fn10343 github.com/rin2yh/fastapi-go/internal/guest/p31.Fn10343
func Fn10343(*base.Module, int32, int32, int32)
//go:linkname Fn10344 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10344
func Fn10344(*base.Module, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11296 github.com/rin2yh/fastapi-go/internal/guest/p102.Fn11296
func Fn11296(*base.Module, int32)
//go:linkname Fn11345 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn11345
func Fn11345(*base.Module, int32)
//go:linkname Fn11346 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn11346
func Fn11346(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn11405 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11405
func Fn11405(*base.Module, int32)
//go:linkname Fn11410 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn11410
func Fn11410(*base.Module, int32, int32)
//go:linkname Fn12721 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12721
func Fn12721(*base.Module, int32) int32
//go:linkname Fn12722 github.com/rin2yh/fastapi-go/internal/guest/p19.Fn12722
func Fn12722(*base.Module, int32) int32
//go:linkname Fn12724 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn12724
func Fn12724(*base.Module, int32)
//go:linkname Fn12725 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn12725
func Fn12725(*base.Module, int32)
//go:linkname Fn12729 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn12729
func Fn12729(*base.Module, int32, int32, int32) int32
