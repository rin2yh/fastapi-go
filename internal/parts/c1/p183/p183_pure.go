//go:build !arm64 && !amd64

package p183

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p182"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32) int32 {
	Fn380(m, l0)
	return 0
}
func Fn563(m *base.Module, l0 int32) int32 {
	Fn557(m, l0)
	return 0
}
func Fn681(m *base.Module, l0 int32) int32 {
	Fn675(m, l0)
	return 0
}
func Fn902(m *base.Module, l0 int32) int32 {
	Fn896(m, l0)
	return 0
}
func Fn1210(m *base.Module, l0 int32) int32 {
	Fn1204(m, l0)
	return 0
}
func Fn1384(m *base.Module, l0 int32) int32 {
	Fn1378(m, l0)
	return 0
}
func Fn1485(m *base.Module, l0 int32) int32 {
	Fn1479(m, l0)
	return 0
}
func Fn1563(m *base.Module, l0 int32) int32 {
	Fn1557(m, l0)
	return 0
}
func Fn1681(m *base.Module, l0 int32) int32 {
	Fn1675(m, l0)
	return 0
}
func Fn1788(m *base.Module, l0 int32) int32 {
	Fn1782(m, l0)
	return 0
}
func Fn1858(m *base.Module, l0 int32) int32 {
	Fn1852(m, l0)
	return 0
}
func Fn1977(m *base.Module, l0 int32) int32 {
	Fn1971(m, l0)
	return 0
}
func Fn2136(m *base.Module, l0 int32) int32 {
	Fn2130(m, l0)
	return 0
}
func Fn2332(m *base.Module, l0 int32) int32 {
	Fn2326(m, l0)
	return 0
}
func Fn2520(m *base.Module, l0 int32) int32 {
	Fn2514(m, l0)
	return 0
}
func Fn2565(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+739412)
	return b
}
func Fn2600(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn2670(m *base.Module, l0 int32) int32 {
	Fn2664(m, l0)
	return 0
}
func Fn2822(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+743480)
	return b
}
func Fn2850(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn2864(m *base.Module, l0 int32) int32 {
	Fn2858(m, l0)
	return 0
}
func Fn2903(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+744704)
	return b
}
func Fn2934(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn2986(m *base.Module, l0 int32) int32 {
	Fn2980(m, l0)
	return 0
}
func Fn3043(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+746548)
	return b
}
func Fn3070(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn3126(m *base.Module, l0 int32) int32 {
	Fn3120(m, l0)
	return 0
}
func Fn3205(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+748984)
	return b
}
func Fn3211(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+749072)
	return b
}
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn3317(m *base.Module, l0 int32) int32 {
	Fn3311(m, l0)
	return 0
}
func Fn3370(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+751984)
	return b
}
func Fn3376(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+752080)
	return b
}
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn3472(m *base.Module, l0 int32) int32 {
	Fn3466(m, l0)
	return 0
}
func Fn3527(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+754648)
	return b
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn3626(m *base.Module, l0 int32) int32 {
	Fn3620(m, l0)
	return 0
}
func Fn3707(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+757620)
	return b
}
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn3739(m *base.Module, l0 int32) int32 {
	Fn3733(m, l0)
	return 0
}
func Fn3767(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+758440)
	return b
}
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3827(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3948(m *base.Module, l0 int32) int32 {
	Fn3942(m, l0)
	return 0
}
func Fn4032(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+763920)
	return b
}
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn4099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4067(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4115(m *base.Module, l0 int32) int32 {
	Fn4109(m, l0)
	return 0
}
func Fn4149(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+765600)
	return b
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4183(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4272(m *base.Module, l0 int32) int32 {
	Fn4266(m, l0)
	return 0
}
func Fn4320(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+768548)
	return b
}
func Fn4352(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn4392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4359(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4425(m *base.Module, l0 int32) int32 {
	Fn4419(m, l0)
	return 0
}
func Fn4477(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+771104)
	return b
}
func Fn4508(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn4560(m *base.Module, l0 int32) int32 {
	Fn4554(m, l0)
	return 0
}
func Fn4614(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+773120)
	return b
}
func Fn4668(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn4715(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4716(m, b)
	a = m.M
	return c
}
func Fn4717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn4675(m, b, l1, l2)
	a = m.M
	return c
}
func Fn4732(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4733(m, l0, a, 1)
	return b
}
func Fn4734(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4733(m, l0, l1, 0)
	return a
}
func Fn4739(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4740(m, l0, a, 1)
	return b
}
func Fn4741(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4740(m, l0, l1, 0)
	return a
}
func Fn4895(m *base.Module, l0 int32) int32 {
	Fn4889(m, l0)
	return 0
}
func Fn5058(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+782980)
	return b
}
func Fn5088(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn5096(m *base.Module, l0 int32) int32 {
	Fn5090(m, l0)
	return 0
}
func Fn5158(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+784024)
	return b
}
func Fn5180(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5187(m, b, l1, l2)
	a = m.M
	return c
}
func Fn5249(m *base.Module, l0 int32) int32 {
	Fn5243(m, l0)
	return 0
}
func Fn5287(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+786116)
	return b
}
func Fn5315(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn5323(m *base.Module, l0 int32) int32 {
	Fn5317(m, l0)
	return 0
}
func Fn5365(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+787172)
	return b
}
func Fn5372(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+787264)
	return b
}
func Fn5377(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+787360)
	return b
}
func Fn5398(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn5405(m, b, l1, l2)
	a = m.M
	return c
}
func Fn5455(m *base.Module, l0 int32) int32 {
	Fn5449(m, l0)
	return 0
}
func Fn5489(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789060)
	return b
}
func Fn5494(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789152)
	return b
}
func Fn5499(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789248)
	return b
}
func Fn5504(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789344)
	return b
}
func Fn5509(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789440)
	return b
}
func Fn5513(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789536)
	return b
}
func Fn5531(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn5539(m *base.Module, l0 int32) int32 {
	Fn5533(m, l0)
	return 0
}
func Fn5581(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+790488)
	return b
}
func Fn5619(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn5661(m *base.Module, l0 int32) int32 {
	Fn5655(m, l0)
	return 0
}
func Fn5699(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+792064)
	return b
}
func Fn5729(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn5793(m *base.Module, l0 int32) int32 {
	Fn5787(m, l0)
	return 0
}
func Fn5861(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+794524)
	return b
}
func Fn5891(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn5913(m *base.Module, l0 int32) int32 {
	Fn5907(m, l0)
	return 0
}
func Fn5950(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+796496)
	return b
}
func Fn5992(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn6014(m *base.Module, l0 int32) int32 {
	Fn6008(m, l0)
	return 0
}
func Fn6079(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+798504)
	return b
}
func Fn6085(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+798592)
	return b
}
func Fn6116(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn6124(m *base.Module, l0 int32) int32 {
	Fn6118(m, l0)
	return 0
}
func Fn6158(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+799500)
	return b
}
func Fn6266(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn6313(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6314(m, b)
	a = m.M
	return c
}
func Fn6315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn6273(m, b, l1, l2)
	a = m.M
	return c
}
func Fn6330(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn6331(m, l0, a, 1)
	return b
}
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6331(m, l0, l1, 0)
	return a
}
func Fn6337(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn6338(m, l0, a, 1)
	return b
}
func Fn6339(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6338(m, l0, l1, 0)
	return a
}
func Fn6658(m *base.Module, l0 int32) int32 {
	Fn6652(m, l0)
	return 0
}
func Fn6981(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+819448)
	return b
}
func Fn6987(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+819536)
	return b
}
func Fn7018(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7025(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7085(m *base.Module, l0 int32) int32 {
	Fn7079(m, l0)
	return 0
}
func Fn7128(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+821812)
	return b
}
func Fn7135(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+821904)
	return b
}
func Fn7165(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn7204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7172(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7237(m *base.Module, l0 int32) int32 {
	Fn7231(m, l0)
	return 0
}
func Fn7288(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+824464)
	return b
}
func Fn7321(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn7360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7328(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7394(m *base.Module, l0 int32) int32 {
	Fn7388(m, l0)
	return 0
}
func Fn7440(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+827116)
	return b
}
func Fn7466(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn7505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7473(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7521(m *base.Module, l0 int32) int32 {
	Fn7515(m, l0)
	return 0
}
func Fn7553(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+828812)
	return b
}
func Fn7567(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn7575(m *base.Module, l0 int32) int32 {
	Fn7569(m, l0)
	return 0
}
func Fn7608(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+829624)
	return b
}
func Fn7633(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn7641(m *base.Module, l0 int32) int32 {
	Fn7635(m, l0)
	return 0
}
func Fn7679(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+830568)
	return b
}
func Fn7685(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+830656)
	return b
}
func Fn7711(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn7756(m *base.Module, l0 int32) int32 {
	Fn7750(m, l0)
	return 0
}
func Fn7804(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+832344)
	return b
}
func Fn7841(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn7882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7883(m, b)
	a = m.M
	return c
}
func Fn7884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn7848(m, b, l1, l2)
	a = m.M
	return c
}
func Fn7933(m *base.Module, l0 int32) int32 {
	Fn7927(m, l0)
	return 0
}
func Fn8012(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+836096)
	return b
}
func Fn8028(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+836200)
	return b
}
func Fn8050(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn8064(m *base.Module, l0 int32) int32 {
	Fn8058(m, l0)
	return 0
}
func Fn8119(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+837408)
	return b
}
func Fn8125(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+837504)
	return b
}
func Fn8170(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn8211(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn8212(m, b)
	a = m.M
	return c
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn8177(m, b, l1, l2)
	a = m.M
	return c
}
func Fn8315(m *base.Module, l0 int32) int32 {
	Fn8309(m, l0)
	return 0
}
func Fn8389(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8385(m, l0)
	return a
}
func Fn8433(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+843784)
	return b
}
func Fn8455(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn8499(m *base.Module, l0 int32) int32 {
	Fn8493(m, l0)
	return 0
}
func Fn8555(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+845388)
	return b
}
func Fn8595(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn8663(m *base.Module, l0 int32) int32 {
	Fn8657(m, l0)
	return 0
}
func Fn8819(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+848748)
	return b
}
func Fn8873(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn8999(m *base.Module, l0 int32) int32 {
	Fn8993(m, l0)
	return 0
}
func Fn9172(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+854904)
	return b
}
func Fn9215(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn9333(m *base.Module, l0 int32) int32 {
	Fn9327(m, l0)
	return 0
}
func Fn9441(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+860152)
	return b
}
func Fn9476(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn9484(m *base.Module, l0 int32) int32 {
	Fn9478(m, l0)
	return 0
}
func Fn9526(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+861040)
	return b
}
func Fn9557(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn9601(m *base.Module, l0 int32) int32 {
	Fn9595(m, l0)
	return 0
}
func Fn9686(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+862848)
	return b
}
func Fn9725(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn9779(m *base.Module, l0 int32) int32 {
	Fn9773(m, l0)
	return 0
}
func Fn9832(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+865120)
	return b
}
func Fn9854(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn9862(m *base.Module, l0 int32) int32 {
	Fn9856(m, l0)
	return 0
}
func Fn9904(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+865984)
	return b
}
func Fn9922(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+866080)
	return b
}
func Fn9947(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn9955(m *base.Module, l0 int32) int32 {
	Fn9949(m, l0)
	return 0
}
func Fn9995(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+867064)
	return b
}
func Fn10045(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn10106(m *base.Module, l0 int32) int32 {
	Fn10100(m, l0)
	return 0
}
func Fn10283(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+870880)
	return b
}
func Fn10321(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn10376(m *base.Module, l0 int32) int32 {
	Fn10370(m, l0)
	return 0
}
func Fn10467(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+873628)
	return b
}
func Fn10496(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn10504(m *base.Module, l0 int32) int32 {
	Fn10498(m, l0)
	return 0
}
func Fn10550(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+874480)
	return b
}
func Fn10570(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn10578(m *base.Module, l0 int32) int32 {
	Fn10572(m, l0)
	return 0
}
func Fn10607(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+875304)
	return b
}
func Fn10643(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn10651(m *base.Module, l0 int32) int32 {
	Fn10645(m, l0)
	return 0
}
func Fn10697(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+876432)
	return b
}
func Fn10751(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn10907(m *base.Module, l0 int32) int32 {
	Fn10901(m, l0)
	return 0
}
func Fn11088(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+884312)
	return b
}
func Fn11118(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn11132(m *base.Module, l0 int32) int32 {
	Fn11126(m, l0)
	return 0
}
func Fn11183(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+885560)
	return b
}
func Fn11211(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn11225(m *base.Module, l0 int32) int32 {
	Fn11219(m, l0)
	return 0
}
func Fn11257(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+886660)
	return b
}
func Fn11283(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn11306(m *base.Module, l0 int32) int32 {
	Fn11300(m, l0)
	return 0
}
func Fn11351(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+888092)
	return b
}
func Fn11375(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn11403(m *base.Module, l0 int32) int32 {
	Fn11397(m, l0)
	return 0
}
func Fn11440(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+889688)
	return b
}
func Fn11465(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn11529(m *base.Module, l0 int32) int32 {
	Fn11523(m, l0)
	return 0
}
func Fn11582(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+891956)
	return b
}
func Fn11607(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn11615(m *base.Module, l0 int32) int32 {
	Fn11609(m, l0)
	return 0
}
func Fn11658(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+893072)
	return b
}
func Fn11685(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn11693(m *base.Module, l0 int32) int32 {
	Fn11687(m, l0)
	return 0
}
func Fn11747(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+894080)
	return b
}
func Fn11756(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+894176)
	return b
}
func Fn11808(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn11961(m *base.Module, l0 int32) int32 {
	Fn11955(m, l0)
	return 0
}
func Fn12253(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+902496)
	return b
}
func Fn12275(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn12283(m *base.Module, l0 int32) int32 {
	Fn12277(m, l0)
	return 0
}
func Fn12332(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+903600)
	return b
}
func Fn12377(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn12399(m *base.Module, l0 int32) int32 {
	Fn12393(m, l0)
	return 0
}
func Fn12458(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+905216)
	return b
}
func Fn12486(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn12500(m *base.Module, l0 int32) int32 {
	Fn12494(m, l0)
	return 0
}
func Fn12550(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+906292)
	return b
}
