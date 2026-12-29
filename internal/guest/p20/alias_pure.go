//go:build !arm64 && !amd64

package p20

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "unsafe"
)
//go:linkname Fn88 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn88
func Fn88(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn574 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn574
func Fn574(*base.Module, int32, int32, int32) int32
//go:linkname Fn576 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn576
func Fn576(*base.Module, int32, int32) int32
//go:linkname Fn583 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn583
func Fn583(*base.Module, int32) int32
//go:linkname Fn860 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn860
func Fn860(*base.Module, int32, int32, int32) int32
//go:linkname Fn1565 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn1565
func Fn1565(*base.Module, int32, int32) int32
//go:linkname Fn1566 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn1566
func Fn1566(*base.Module, int32, int32) int32
//go:linkname Fn1568 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn1568
func Fn1568(*base.Module, int32, int32, int32) int32
//go:linkname Fn1573 github.com/rin2yh/fastapi-go/internal/guest/p65.Fn1573
func Fn1573(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn1784 github.com/rin2yh/fastapi-go/internal/guest/p98.Fn1784
func Fn1784(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn1798 github.com/rin2yh/fastapi-go/internal/guest/p97.Fn1798
func Fn1798(*base.Module, int32, int32, int32) int32
//go:linkname Fn2143 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn2143
func Fn2143(*base.Module, int32)
//go:linkname Fn2164 github.com/rin2yh/fastapi-go/internal/guest/p114.Fn2164
func Fn2164(*base.Module, int32) int32
//go:linkname Fn2184 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn2184
func Fn2184(*base.Module, int32) int32
//go:linkname Fn2196 github.com/rin2yh/fastapi-go/internal/guest/p66.Fn2196
func Fn2196(*base.Module, int32)
//go:linkname Fn2361 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2361
func Fn2361(*base.Module, int32) int32
//go:linkname Fn2363 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2363
func Fn2363(*base.Module, int32, int32) int32
//go:linkname Fn2364 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn2364
func Fn2364(*base.Module, int32)
//go:linkname Fn2371 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn2371
func Fn2371(*base.Module, int32) int32
//go:linkname Fn2441 github.com/rin2yh/fastapi-go/internal/guest/p86.Fn2441
func Fn2441(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn2469 github.com/rin2yh/fastapi-go/internal/guest/p109.Fn2469
func Fn2469(*base.Module, int32, int32) int32
//go:linkname Fn2623 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn2623
func Fn2623(*base.Module, int32, int32) int32
//go:linkname Fn2626 github.com/rin2yh/fastapi-go/internal/guest/p117.Fn2626
func Fn2626(*base.Module, int32, int32) int32
//go:linkname Fn3026 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3026
func Fn3026(*base.Module, int32) int32
//go:linkname Fn3063 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3063
func Fn3063(*base.Module, int32, int32) int32
//go:linkname Fn3167 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn3167
func Fn3167(*base.Module, int32, int32) int32
//go:linkname Fn3827 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn3827
func Fn3827(*base.Module, int32, int32) int32
//go:linkname Fn3829 github.com/rin2yh/fastapi-go/internal/guest/p11.Fn3829
func Fn3829(*base.Module, int32, int32) int32
//go:linkname Fn3913 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn3913
func Fn3913(*base.Module, int32, int32) int32
//go:linkname Fn3914 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn3914
func Fn3914(*base.Module, int32, int32) int32
//go:linkname Fn3915 github.com/rin2yh/fastapi-go/internal/guest/p74.Fn3915
func Fn3915(*base.Module, int32, int32, int32) int32
//go:linkname Fn3922 github.com/rin2yh/fastapi-go/internal/guest/p116.Fn3922
func Fn3922(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn3940 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn3940
func Fn3940(*base.Module, int32) int32
//go:linkname Fn4102 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4102
func Fn4102(*base.Module, int32, int32, int32) int32
//go:linkname Fn4104 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4104
func Fn4104(*base.Module, int32)
//go:linkname Fn4116 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4116
func Fn4116(*base.Module) int32
//go:linkname Fn4124 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4124
func Fn4124(*base.Module) int32
//go:linkname Fn4136 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4136
func Fn4136(*base.Module) int32
//go:linkname Fn4146 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn4146
func Fn4146(*base.Module, int32, int32)
//go:linkname Fn4160 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn4160
func Fn4160(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn4218 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4218
func Fn4218(*base.Module, int32)
//go:linkname Fn4219 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4219
func Fn4219(*base.Module, int32) int32
//go:linkname Fn4221 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn4221
func Fn4221(*base.Module, int32, int32) int32
//go:linkname Fn4224 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4224
func Fn4224(*base.Module, int32) int32
//go:linkname Fn4281 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn4281
func Fn4281(*base.Module, int32) int32
//go:linkname Fn4538 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4538
func Fn4538(*base.Module, int32) int32
//go:linkname Fn4539 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn4539
func Fn4539(*base.Module, int32, int32) int32
//go:linkname Fn4541 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn4541
func Fn4541(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn4808 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4808
func Fn4808(*base.Module) int32
//go:linkname Fn4828 github.com/rin2yh/fastapi-go/internal/guest/p120.Fn4828
func Fn4828(*base.Module) int32
//go:linkname Fn6923 github.com/rin2yh/fastapi-go/internal/guest/p89.Fn6923
func Fn6923(*base.Module, int32) int32
//go:linkname Fn7681 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn7681
func Fn7681(*base.Module, int32, int32) int32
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
//go:linkname Fn8589 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8589
func Fn8589(*base.Module, int32, int32, int32)
//go:linkname Fn8596 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8596
func Fn8596(*base.Module, int32)
//go:linkname Fn8606 github.com/rin2yh/fastapi-go/internal/guest/p118.Fn8606
func Fn8606(*base.Module, int32, int32, int32)
//go:linkname Fn8613 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8613
func Fn8613(*base.Module, int32, int32, int32, int32)
//go:linkname Fn8629 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn8629
func Fn8629(*base.Module, int32, int32)
//go:linkname Fn8631 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn8639 github.com/rin2yh/fastapi-go/internal/guest/p113.Fn8639
func Fn8639(*base.Module) int32
//go:linkname Fn8640 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn8640
func Fn8640(*base.Module) int32
//go:linkname Fn8674 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn8674
func Fn8674(*base.Module, int32, int32, int32, int32, int32) int32
//go:linkname Fn8784 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn8784
func Fn8784(*base.Module, int32, int32, int32)
//go:linkname Fn8980 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn8980
func Fn8980(*base.Module, int32, int32, int32)
//go:linkname Fn8981 github.com/rin2yh/fastapi-go/internal/guest/p112.Fn8981
func Fn8981(*base.Module, int32)
//go:linkname Fn8982 github.com/rin2yh/fastapi-go/internal/guest/p96.Fn8982
func Fn8982(*base.Module, int32, int32, int32)
//go:linkname Fn8986 github.com/rin2yh/fastapi-go/internal/guest/p95.Fn8986
func Fn8986(*base.Module, int32, int32) int32
//go:linkname Fn9153 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn9153
func Fn9153(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)
//go:linkname Fn9209 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9209
func Fn9209(*base.Module, int32, int32, int32) int32
//go:linkname Fn9231 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn9231
func Fn9231(*base.Module, int32, int32) int32
//go:linkname Fn9232 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9232
func Fn9232(*base.Module, int32, int32) int32
//go:linkname Fn9234 github.com/rin2yh/fastapi-go/internal/guest/p111.Fn9234
func Fn9234(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9235 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9235
func Fn9235(*base.Module, int32, int32) int32
//go:linkname Fn9236 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9236
func Fn9236(*base.Module, int32, int32) int32
//go:linkname Fn9237 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9237
func Fn9237(*base.Module, int32, int32) int32
//go:linkname Fn9238 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9238
func Fn9238(*base.Module, int32, int32) int32
//go:linkname Fn9239 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9239
func Fn9239(*base.Module, int32, int32) int32
//go:linkname Fn9240 github.com/rin2yh/fastapi-go/internal/guest/p99.Fn9240
func Fn9240(*base.Module, int32, int32) int32
//go:linkname Fn9241 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9241
func Fn9241(*base.Module, int32, int32) int32
//go:linkname Fn9242 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9242
func Fn9242(*base.Module, int32, int32) int32
//go:linkname Fn9243 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9243
func Fn9243(*base.Module, int32, int32) int32
//go:linkname Fn9244 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn9244
func Fn9244(*base.Module, int32, int32) int32
//go:linkname Fn9245 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9245
func Fn9245(*base.Module, int32, int32) int32
//go:linkname Fn9252 github.com/rin2yh/fastapi-go/internal/guest/p106.Fn9252
func Fn9252(*base.Module, int32, int32) int32
//go:linkname Fn9253 github.com/rin2yh/fastapi-go/internal/guest/p110.Fn9253
func Fn9253(*base.Module, int32, int32) int32
//go:linkname Fn9255 github.com/rin2yh/fastapi-go/internal/guest/p90.Fn9255
func Fn9255(*base.Module, int32, int32) int32
//go:linkname Fn9256 github.com/rin2yh/fastapi-go/internal/guest/p70.Fn9256
func Fn9256(*base.Module, int32, int32) int32
//go:linkname Fn9260 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9260
func Fn9260(*base.Module, int32, int32) int32
//go:linkname Fn9261 github.com/rin2yh/fastapi-go/internal/guest/p82.Fn9261
func Fn9261(*base.Module, int32, int32) int32
//go:linkname Fn9269 github.com/rin2yh/fastapi-go/internal/guest/p108.Fn9269
func Fn9269(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9307 github.com/rin2yh/fastapi-go/internal/guest/p107.Fn9307
func Fn9307(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn9316 github.com/rin2yh/fastapi-go/internal/guest/p77.Fn9316
func Fn9316(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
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
//go:linkname Fn10260 github.com/rin2yh/fastapi-go/internal/guest/p62.Fn10260
func Fn10260(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10324 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10324
func Fn10324(*base.Module, int32, int32)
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
//go:linkname Fn10344 github.com/rin2yh/fastapi-go/internal/guest/p71.Fn10344
func Fn10344(*base.Module, int32, int32)
//go:linkname Fn10352 github.com/rin2yh/fastapi-go/internal/guest/p105.Fn10352
func Fn10352(*base.Module, int32, int32) int32
//go:linkname Fn10365 github.com/rin2yh/fastapi-go/internal/guest/p87.Fn10365
func Fn10365(*base.Module, int32, int32, int32)
//go:linkname Fn10366 github.com/rin2yh/fastapi-go/internal/guest/p23.Fn10366
func Fn10366(*base.Module, int32, int32, int32, int32)
//go:linkname Fn10369 github.com/rin2yh/fastapi-go/internal/guest/p84.Fn10369
func Fn10369(*base.Module, int32, int32)
//go:linkname Fn10389 github.com/rin2yh/fastapi-go/internal/guest/p78.Fn10389
func Fn10389(*base.Module, int32, int32)
//go:linkname Fn10393 github.com/rin2yh/fastapi-go/internal/guest/p72.Fn10393
func Fn10393(*base.Module, int32, int32)
//go:linkname Fn10410 github.com/rin2yh/fastapi-go/internal/guest/p45.Fn10410
func Fn10410(*base.Module, int32, int32, int32)
//go:linkname Fn10736 github.com/rin2yh/fastapi-go/internal/guest/p119.Fn10736
func Fn10736(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11116 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11116
func Fn11116(*base.Module, int32, int32)
//go:linkname Fn11141 github.com/rin2yh/fastapi-go/internal/guest/p36.Fn11141
func Fn11141(*base.Module, int32)
//go:linkname Fn11411 github.com/rin2yh/fastapi-go/internal/guest/p104.Fn11411
func Fn11411(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11524 github.com/rin2yh/fastapi-go/internal/guest/p115.Fn11524
func Fn11524(*base.Module, int32, int32, int32, int32, int32)
//go:linkname Fn11528 github.com/rin2yh/fastapi-go/internal/guest/p103.Fn11528
func Fn11528(*base.Module, int32, int32, int32, int32, int32, int32)
//go:linkname Fn11549 github.com/rin2yh/fastapi-go/internal/guest/p91.Fn11549
func Fn11549(*base.Module, int32, int32, int32, int32)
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
