//go:build !arm64 && !amd64

package p183

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p182"
	"unsafe"
)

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
func Fn2275(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn2332(m *base.Module, l0 int32) int32 {
	Fn2326(m, l0)
	return 0
}
func Fn2438(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+736704)
	return b
}
func Fn2462(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn2520(m *base.Module, l0 int32) int32 {
	Fn2514(m, l0)
	return 0
}
func Fn2565(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+738692)
	return b
}
func Fn2600(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn2670(m *base.Module, l0 int32) int32 {
	Fn2664(m, l0)
	return 0
}
func Fn2822(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+742760)
	return b
}
func Fn2850(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn2864(m *base.Module, l0 int32) int32 {
	Fn2858(m, l0)
	return 0
}
func Fn2903(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+743984)
	return b
}
func Fn2934(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn2986(m *base.Module, l0 int32) int32 {
	Fn2980(m, l0)
	return 0
}
func Fn3043(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+745828)
	return b
}
func Fn3070(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn3126(m *base.Module, l0 int32) int32 {
	Fn3120(m, l0)
	return 0
}
func Fn3205(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+748264)
	return b
}
func Fn3211(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+748352)
	return b
}
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn3248(m, b, l1, l2)
	a = m.M
	return c
}
func Fn3317(m *base.Module, l0 int32) int32 {
	Fn3311(m, l0)
	return 0
}
func Fn3370(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+751264)
	return b
}
func Fn3376(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+751360)
	return b
}
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn3472(m *base.Module, l0 int32) int32 {
	Fn3466(m, l0)
	return 0
}
func Fn3527(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+753928)
	return b
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn3626(m *base.Module, l0 int32) int32 {
	Fn3620(m, l0)
	return 0
}
func Fn3707(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+756900)
	return b
}
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn3739(m *base.Module, l0 int32) int32 {
	Fn3733(m, l0)
	return 0
}
func Fn3767(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+757720)
	return b
}
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+763200)
	return b
}
func Fn4060(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+764880)
	return b
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
func Fn4245(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn4246(m, l0, a, 1)
	return b
}
func Fn4272(m *base.Module, l0 int32) int32 {
	Fn4266(m, l0)
	return 0
}
func Fn4320(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+767828)
	return b
}
func Fn4352(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+770384)
	return b
}
func Fn4508(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn4560(m *base.Module, l0 int32) int32 {
	Fn4554(m, l0)
	return 0
}
func Fn4614(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+772400)
	return b
}
func Fn4668(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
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
	b = m.Env.PyModuleDef_Init(m, a+782260)
	return b
}
func Fn5088(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn5096(m *base.Module, l0 int32) int32 {
	Fn5090(m, l0)
	return 0
}
func Fn5158(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+783304)
	return b
}
func Fn5180(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+785396)
	return b
}
func Fn5315(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn5323(m *base.Module, l0 int32) int32 {
	Fn5317(m, l0)
	return 0
}
func Fn5365(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+786452)
	return b
}
func Fn5372(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+786544)
	return b
}
func Fn5377(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+786640)
	return b
}
func Fn5398(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+788340)
	return b
}
func Fn5494(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+788432)
	return b
}
func Fn5499(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+788528)
	return b
}
func Fn5504(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+788624)
	return b
}
func Fn5509(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+788720)
	return b
}
func Fn5513(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+788816)
	return b
}
func Fn5531(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn5539(m *base.Module, l0 int32) int32 {
	Fn5533(m, l0)
	return 0
}
func Fn5581(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+789768)
	return b
}
func Fn5619(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn5661(m *base.Module, l0 int32) int32 {
	Fn5655(m, l0)
	return 0
}
func Fn5699(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+791344)
	return b
}
func Fn5729(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn5793(m *base.Module, l0 int32) int32 {
	Fn5787(m, l0)
	return 0
}
func Fn5861(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+793804)
	return b
}
func Fn5891(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn5913(m *base.Module, l0 int32) int32 {
	Fn5907(m, l0)
	return 0
}
func Fn5950(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+795776)
	return b
}
func Fn5992(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn6014(m *base.Module, l0 int32) int32 {
	Fn6008(m, l0)
	return 0
}
func Fn6079(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+797784)
	return b
}
func Fn6085(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+797872)
	return b
}
func Fn6116(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn6124(m *base.Module, l0 int32) int32 {
	Fn6118(m, l0)
	return 0
}
func Fn6158(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+798780)
	return b
}
func Fn6266(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+818728)
	return b
}
func Fn6987(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+818816)
	return b
}
func Fn7018(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+821092)
	return b
}
func Fn7135(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+821184)
	return b
}
func Fn7165(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+823744)
	return b
}
func Fn7321(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+826396)
	return b
}
func Fn7466(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+828092)
	return b
}
func Fn7567(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn7575(m *base.Module, l0 int32) int32 {
	Fn7569(m, l0)
	return 0
}
func Fn7608(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+828904)
	return b
}
func Fn7633(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn7641(m *base.Module, l0 int32) int32 {
	Fn7635(m, l0)
	return 0
}
func Fn7679(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+829848)
	return b
}
func Fn7685(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+829936)
	return b
}
func Fn7711(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn7756(m *base.Module, l0 int32) int32 {
	Fn7750(m, l0)
	return 0
}
func Fn7804(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+831624)
	return b
}
func Fn7841(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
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
	b = m.Env.PyModuleDef_Init(m, a+835376)
	return b
}
func Fn8028(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+835480)
	return b
}
func Fn8050(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn8064(m *base.Module, l0 int32) int32 {
	Fn8058(m, l0)
	return 0
}
func Fn8119(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+836688)
	return b
}
func Fn8125(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+836784)
	return b
}
func Fn8169(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn8176(m, b, l1, l2)
	a = m.M
	return c
}
func Fn8305(m *base.Module, l0 int32) int32 {
	Fn8299(m, l0)
	return 0
}
func Fn8377(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8373(m, l0)
	return a
}
func Fn8396(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn8397(m, l0)
	return a
}
func Fn8426(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+842512)
	return b
}
func Fn8448(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn8492(m *base.Module, l0 int32) int32 {
	Fn8486(m, l0)
	return 0
}
func Fn8548(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+844124)
	return b
}
func Fn8588(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn8656(m *base.Module, l0 int32) int32 {
	Fn8650(m, l0)
	return 0
}
func Fn8812(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+847484)
	return b
}
func Fn8866(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn8992(m *base.Module, l0 int32) int32 {
	Fn8986(m, l0)
	return 0
}
func Fn9165(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+853640)
	return b
}
func Fn9208(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn9326(m *base.Module, l0 int32) int32 {
	Fn9320(m, l0)
	return 0
}
func Fn9434(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+858888)
	return b
}
func Fn9469(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn9477(m *base.Module, l0 int32) int32 {
	Fn9471(m, l0)
	return 0
}
func Fn9519(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+859776)
	return b
}
func Fn9550(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn9594(m *base.Module, l0 int32) int32 {
	Fn9588(m, l0)
	return 0
}
func Fn9679(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+861584)
	return b
}
func Fn9718(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn9772(m *base.Module, l0 int32) int32 {
	Fn9766(m, l0)
	return 0
}
func Fn9825(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+863856)
	return b
}
func Fn9847(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn9855(m *base.Module, l0 int32) int32 {
	Fn9849(m, l0)
	return 0
}
func Fn9897(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+864720)
	return b
}
func Fn9915(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+864816)
	return b
}
func Fn9940(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn9948(m *base.Module, l0 int32) int32 {
	Fn9942(m, l0)
	return 0
}
func Fn9988(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+865800)
	return b
}
func Fn10038(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn10099(m *base.Module, l0 int32) int32 {
	Fn10093(m, l0)
	return 0
}
func Fn10276(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+869616)
	return b
}
func Fn10314(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn10369(m *base.Module, l0 int32) int32 {
	Fn10363(m, l0)
	return 0
}
func Fn10460(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+872364)
	return b
}
func Fn10489(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn10497(m *base.Module, l0 int32) int32 {
	Fn10491(m, l0)
	return 0
}
func Fn10543(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+873216)
	return b
}
func Fn10563(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn10571(m *base.Module, l0 int32) int32 {
	Fn10565(m, l0)
	return 0
}
func Fn10600(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+874040)
	return b
}
func Fn10636(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn10644(m *base.Module, l0 int32) int32 {
	Fn10638(m, l0)
	return 0
}
func Fn10690(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+875168)
	return b
}
func Fn10744(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn10900(m *base.Module, l0 int32) int32 {
	Fn10894(m, l0)
	return 0
}
func Fn11081(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+883048)
	return b
}
func Fn11111(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn11125(m *base.Module, l0 int32) int32 {
	Fn11119(m, l0)
	return 0
}
func Fn11176(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+884296)
	return b
}
func Fn11204(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn11218(m *base.Module, l0 int32) int32 {
	Fn11212(m, l0)
	return 0
}
func Fn11250(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+885396)
	return b
}
func Fn11276(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn11299(m *base.Module, l0 int32) int32 {
	Fn11293(m, l0)
	return 0
}
func Fn11344(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+886828)
	return b
}
func Fn11368(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn11396(m *base.Module, l0 int32) int32 {
	Fn11390(m, l0)
	return 0
}
func Fn11433(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+888424)
	return b
}
func Fn11458(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn11522(m *base.Module, l0 int32) int32 {
	Fn11516(m, l0)
	return 0
}
func Fn11575(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+890692)
	return b
}
func Fn11600(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn11608(m *base.Module, l0 int32) int32 {
	Fn11602(m, l0)
	return 0
}
func Fn11651(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+891808)
	return b
}
func Fn11678(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn11686(m *base.Module, l0 int32) int32 {
	Fn11680(m, l0)
	return 0
}
func Fn11740(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+892816)
	return b
}
func Fn11749(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+892912)
	return b
}
func Fn11801(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn11954(m *base.Module, l0 int32) int32 {
	Fn11948(m, l0)
	return 0
}
func Fn12246(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+901232)
	return b
}
func Fn12268(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn12276(m *base.Module, l0 int32) int32 {
	Fn12270(m, l0)
	return 0
}
func Fn12325(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+902336)
	return b
}
func Fn12370(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn12392(m *base.Module, l0 int32) int32 {
	Fn12386(m, l0)
	return 0
}
func Fn12451(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+903952)
	return b
}
func Fn12479(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97708)
	return b
}
func Fn12493(m *base.Module, l0 int32) int32 {
	Fn12487(m, l0)
	return 0
}
func Fn12543(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+905028)
	return b
}
