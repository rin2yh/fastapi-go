//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p61"
	"unsafe"
)

func Fn165(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511480
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 509036
	f = m.G2
	Fn196(m, l0, b+509052, f+1, b+41751, 10, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn168(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 514228
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+513216, f+2, b+41782, 12, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn169(m *base.Module, l0 int32) {
	c := m.M
	var f, d, a, b, g, e int32
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511624
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 509648
	g = m.G2
	e = 4
	Fn196(m, l0, b+509664, g+3, b+474120, e, a+e)
	c = m.M
	m.G0 = a + d
	return
}
func Fn170(m *base.Module, l0 int32) {
	c := m.M
	var f, d, a, b, g, e int32
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 512628
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	g = m.G2
	e = 4
	Fn196(m, l0, b+511736, g+e, b+41794, 3, a+e)
	c = m.M
	m.G0 = a + d
	return
}
func Fn171(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 514872
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+513812, f+5, b+41988, 19, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn172(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510516
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+510276, f+6, b+41952, 18, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn187(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	if h != 2 {
		Fn3034(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, c, e, k, l, n, f, o, g, p, h int32
	var q, r, s, t int64
	d = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(d)
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(j)
	c = b + 36
	e = b + 47
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch k {
	default:
	case 1:
		goto a
	case 2:
		goto b
	case 3:
		goto c
	}
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	if n == f {
		goto d
	}
	o = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(o)
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 48
	return
b:
	h = m.G1
	Fn217(m, h+204526, 113, h+525700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = m.G1
	Fn247(m, p+525668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = m.G1
	Fn217(m, g+204484, 85, g+525700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn189(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = m.Env.Malloc(m, int32(8))
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 45
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 205967
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 526236
		return
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn192(m *base.Module, l0 int32) {
	a := m.M
	var h, d, i, f, e, j, b, k, g, l, c, n int32
	h = m.G0
	d = h - 16
	m.G0 = d
	if l0 != -1 {
		g = m.G1
		l = m.G0
		c = l - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 125
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 205496
		n = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(n)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = g + 526124
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn2772(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = m.G2
		f = 8
		e = m.G1
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(i+f)<<32 | base.I64_extend_i32_u(e+525876)
		j = m.G0
		b = j - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + f
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 3861
		k = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(k)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 526108
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
		Fn2772(m, b+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn195(m *base.Module, l0 int32) {
	c := m.M
	var f, h, d, a, b, e, i, g int32
	f = 0
	h = m.G0
	d = 16
	a = h - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = f
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511480
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 509036
	e = m.G2
	i = m.G8
	g = 10
	Fn230(m, l0, i, e+9, e+g, e+11, b+37363, f, a+4, b+41751, g, b+41631, 28, d)
	c = m.M
	m.G0 = a + d
	return
}
func Fn197(m *base.Module, l0 int32) {
	c := m.M
	var g, e, a, b, d, h, f int32
	g = m.G0
	e = 16
	a = g - e
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 514228
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	d = m.G2
	h = m.G8
	f = 12
	Fn230(m, l0, h, d+f, d+10, d+11, b+35725, 1, a+4, b+41782, f, b+41631, 28, 112)
	c = m.M
	m.G0 = a + e
	return
}
func Fn198(m *base.Module, l0 int32) {
	c := m.M
	var f, h, d, a, b, e, i, g int32
	f = 0
	h = m.G0
	d = 16
	a = h - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = f
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511624
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 509648
	e = m.G2
	i = m.G8
	g = 4
	Fn230(m, l0, i, e+13, e+14, e+11, b+35538, f, a+g, b+474120, g, b+41631, 28, d)
	c = m.M
	m.G0 = a + d
	return
}
func Fn199(m *base.Module, l0 int32) {
	c := m.M
	var f, e, a, b, d, g int32
	f = m.G0
	e = 16
	a = f - e
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 512628
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	d = m.G2
	g = m.G8
	Fn230(m, l0, g, d+15, d+10, d+11, b+35734, 1, a+4, b+41794, 3, b+41631, 28, 100)
	c = m.M
	m.G0 = a + e
	return
}
func Fn201(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, h, i, d int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	b = m.G1
	h = m.G9
	i = *(*int32)(unsafe.Add(c, uint32(h)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510516
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	d = m.G2
	Fn230(m, l0, i, d+17, d+10, d+11, b+38336, e, a+4, b+41952, 18, b+41631, 28, 80)
	c = m.M
	m.G0 = a + f
	return
}
func Fn202(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511536
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+509460, f+18, b+41940, 12, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn203(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513056
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+512644, f+19, b+41872, 26, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn204(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 514988
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+514244, f+20, b+41898, 36, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn205(m *base.Module, l0 int32) {
	c := m.M
	var f, d, a, b, g, e int32
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513200
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	g = m.G2
	e = 21
	Fn196(m, l0, b+512784, g+e, b+41761, e, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn206(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 512968
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+512140, f+22, b+41970, 18, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn207(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511720
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+509712, f+23, b+41659, 11, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn208(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510024
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+509220, f+24, b+41670, d, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn209(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513796
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 512720
	f = m.G2
	Fn196(m, l0, b+512736, f+25, b+41616, 15, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn210(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513520
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+512832, f+26, b+41934, 6, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn211(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 512124
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+510104, f+27, b+42018, 15, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn215(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if h != 2 {
		Fn218(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, d, b, e, f, i, j, c, k int32
	var g int64
	h = m.G0
	d = 32
	b = h - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	e = m.G2
	g = 32
	f = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(e+28)<<(uint(g)%64) | base.I64_extend_i32_u(b+f)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(e+f)<<(uint(g)%64) | base.I64_extend_i32_u(b)
	i = m.G1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 3518
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, c, g, d, e, h, b, i int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn3036(m, l0)
	a = m.M
	m.Env.PyErr_WriteUnraisable(m, int32(0))
	a = m.M
	g = m.G2
	d = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(g+d)<<32 | base.I64_extend_i32_u(c)
	e = m.G1
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 30027
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 526384
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn226(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513200
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+29, d+10, d+11, b+38706, e, a+4, b+41761, 21, b+41631, 28, 8)
	c = m.M
	m.G0 = a + f
	return
}
func Fn233(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, e, k, l, f, g, n, o, c, p, h, d, i, q int32
	j = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if b <= -1 {
		o = m.G0
		c = o - 16
		m.G0 = c
		if b != -1 {
			i = m.G1
			Fn217(m, i+205496, 125, i+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			p = m.G2
			h = 8
			d = m.G1
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(p+h)<<32 | base.I64_extend_i32_u(d+525876)
			Fn217(m, d+3861, c+h, d+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = b + 1
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
		if k == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		l = m.G1
		f = m.Env.PyUnicode_FromStringAndSize(m, l+53670, int32(17))
		a = m.M
		if f == 0 {
			q = m.G1
			Fn167(m, q+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = m.G1
			n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = n + -1
			return f
		}
	}
}
func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, b, h, e, i, j, c, k int32
	var f int64
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	h = m.G2
	f = base.I64_extend_i32_u(h+d) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+8)
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+e)
	i = m.G1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 1375
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn239(m *base.Module, l0 int32) {
	a := m.M
	var g, d, c, h, i, j, k, l, e, n, f, b, o int32
	var p, q, r, s int64
	g = m.G0
	d = g - 16
	m.G0 = d
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if c == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	if j == 2 {
		goto b
	}
	Fn187(m, d+15)
	a = m.M
b:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	if i == l {
		goto c
	}
	e = 0
	n = m.G0
	f = 48
	b = n - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(e)
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(o)
	Fn3039(m, b+36, b+47)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + f
d:
	m.G0 = d + 16
	return
c:
	Fn193(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn189(m, l0)
	a = m.M
	goto d
}
func Fn240(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn2967(m, b+c, e, i, d, 4, 8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G12
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, k, l, f, g, n, o, c, p, h, d, i, q int32
	j = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if b <= -1 {
		o = m.G0
		c = o - 16
		m.G0 = c
		if b != -1 {
			i = m.G1
			Fn217(m, i+205496, 125, i+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			p = m.G2
			h = 8
			d = m.G1
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(p+h)<<32 | base.I64_extend_i32_u(d+525876)
			Fn217(m, d+3861, c+h, d+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = b + 1
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
		if k == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		l = m.G1
		f = m.Env.PyUnicode_FromStringAndSize(m, l+53670, int32(17))
		a = m.M
		if f == 0 {
			q = m.G1
			Fn167(m, q+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = m.G1
			n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = n + -1
			return f
		}
	}
}
func Fn251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b, d, g, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = m.Env.PyUnicode_AsUTF8AndSize(m, l1, b+12)
	a = m.M
	if d == c {
		Fn239(m, l0+8)
		a = m.M
		e = 1
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		e = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
}
func Fn252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, c, d, h, i, e, j, f int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if 8 < uint32(l1) {
		goto a
	}
	if uint32(l1) <= uint32(l0) {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	c = 4
	if uint32(c) < uint32(l1) {
		goto c
	}
	d = c
d:
	h = m.Env.Posix_memalign(m, a+12, d, l0)
	b = m.M
	i = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if h != 0 {
		goto e
	}
	e = i
f:
	f = e
g:
	m.G0 = a + 16
	return f
b:
	j = m.Env.Malloc(m, l0)
	b = m.M
	f = j
	goto g
c:
	d = l1
	goto d
e:
	e = 0
	goto f
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, c, g, h, l, d, i, e, f, n, j, o, p int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		g = 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l4 == 1 {
			d = 8
		} else {
			d = g
		}
		i = h << 1
		if uint32(c) < uint32(i) {
			e = i
		} else {
			e = c
		}
		if uint32(e) < uint32(d) {
			f = d
		} else {
			f = e
		}
		Fn259(m, b+g, h, l, f, l3, l4)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if n != 1 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
			m.G0 = b + 16
			return
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, j, o)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn262(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 509876
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 508900
	f = m.G2
	Fn196(m, l0, b+508916, f+36, b+41686, 22, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn270(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3157(m, b+c, e, i, d, 4, 8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, g, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	}
	b = m.Env.Malloc(m, int32(8))
	a = m.M
	if b == 0 {
		Fn2748(m, 8, 4)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g + 526564
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
		return
	}
}
func Fn272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, d, e, h, i, f, j int32
	var k int64
	g = m.G0
	b = g - 32
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 2 {
		Fn294(m, l0, b+8)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return l0 + 4
}
func Fn275(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, f, g, d, h, i, l, b, n, j, o, p int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(e) < 9 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < 0 {
		goto b
	}
	g = f
a:
	Fn295(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(g))%32))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == -1 {
		goto c
	}
	if d != 0 {
		goto d
	}
	h = m.G1
	Fn217(m, h+202154, 35, h+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2748(m, p, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.G1
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 202154
	n = m.G2
	j = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+j)<<32 | base.I64_extend_i32_u(b)
	o = m.G1
	Fn217(m, o+3861, b+j, i+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
}
func Fn277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, d, e int32
	var h, i, j, k int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn273(m, b+8, l2, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn281(m, l0, l1, c)
		a = m.M
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	} else {
		h = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 48
	return
}
func Fn286(m *base.Module, l0 int32) {
	a := m.M
	var i, e, c, j, k, l, n, o, d, f, p, g, b, q int32
	var r, s, t, u, h int64
	i = m.G0
	e = i - 16
	m.G0 = e
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if c == 0 {
		h = 0
		goto a
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	if l == 2 {
		goto b
	}
	Fn187(m, e+15)
	a = m.M
b:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if k == o {
		goto c
	}
	d = l0 + 8
	f = 0
	p = m.G0
	g = 48
	b = p - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(f)
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(q)
	Fn3039(m, b+36, b+47)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	m.G0 = b + g
	h = 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = e + 16
	return
c:
	Fn193(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn288(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 4
	Fn259(m, b+c, e, j, d, g, g)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 1 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, a, e, f, g, c int32
	d = m.G0
	a = d - 16
	m.G0 = a
	if uint32(l0) <= uint32(l1) {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	e = m.Env.Posix_memalign(m, a+12, l0, l1)
	b = m.M
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+12))
	c = f
c:
	if c != 0 {
		goto d
	}
b:
	Fn2748(m, l1, l0)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = a + 16
	return c
a:
	g = m.Env.Malloc(m, l1)
	b = m.M
	c = g
	goto c
}
func Fn291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, x, b, j, k, l, e, n, o, y, z, f, A, p, B int32
	var c, q, r, s, g, t, u, C, D, E, h, v, w, F int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(d) < 9 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != d {
		f = i
		goto a
	}
	x = m.G0
	b = x - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(j) < 9 {
		l = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k < 0 {
		goto d
	}
	l = k
c:
	Fn295(m, b+8, l0, int32(1)<<(uint(32-base.I32_clz(l))%32))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == -1 {
		goto e
	}
	if e != 0 {
		goto f
	}
	n = m.G1
	Fn296(m, n+202154, 17, n+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = l0 + 4
	if d == 8 {
		goto g
	}
	h = l0 + 36
	v = d
	w = p
h:
	*(*int32)(unsafe.Add(a, uint32(w+v<<2))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(A+f<<2))) = l1
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = z
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn194(m, e, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = m.G1
	Fn191(m, o+202154, 17, o+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 16
	goto i
g:
	B = m.G0
	c = B - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(q) < 9 {
		s = q
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < 0 {
		goto k
	}
	s = r
j:
	Fn295(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(s))%32))
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == -1 {
		goto l
	}
	if g != 0 {
		goto m
	}
	t = m.G1
	Fn296(m, t+202154, 17, t+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = p
	v = D
	w = E
	goto h
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn194(m, g, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	u = m.G1
	Fn191(m, u+202154, 17, u+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = c + 16
	goto n
}
func Fn292(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 4, 12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn298(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		return
	}
	Fn224(m, b)
	a = m.M
	return
}
func Fn304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, c, a, h, i, j, d, e, k, l int32
	var f int64
	g = m.G0
	c = 32
	a = g - c
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = base.I32_ctz(d)
	e = m.G2
	f = 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(e+39)<<(uint(f)%64) | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(e+41)<<(uint(f)%64) | base.I64_extend_i32_u(a+8)
	k = m.G1
	l = Fn306(m, i, h, k+33378, a+16)
	b = m.M
	m.G0 = a + c
	return l
}
func Fn317(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if h != 2 {
		Fn328(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, e, h, i, f int32
	if l1 != 0 {
		goto c
	}
	f = 0
b:
	return f
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	e = base.B2i32(c == b)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		f = e
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return e
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn318(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn319(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	Fn320(m, l0, g, l1, l2)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, b, d, k, e, l, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	k = Fn318(m, l0, l1, c+12)
	a = m.M
	e = k & 255
	if e != 39 {
		f = e
	} else {
		l = Fn319(m, l0, l1)
		a = m.M
		f = l & 255
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
	} else {
		h = g + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		if h != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	m.G0 = c + 16
	return f
}
func Fn335(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		m.Env.Free(m, c)
		a = m.M
		return
	}
a:
	return
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if !(0 < k) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn336(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, e, g, h, i, d, j, c, k, l, n, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = m.G27
	if e == g {
		b = l0
	} else {
		h = m.G27
		i = m.Env.PyType_IsSubtype(m, e, h)
		a = m.M
		if i != 0 {
			b = l0
		} else {
			d = 0
			j = m.G27
			c = *(*int32)(unsafe.Add(a, uint32(j)))
			if 1073741824 <= c {
				b = d
			} else {
				k = m.G27
				*(*int32)(unsafe.Add(a, uint32(k))) = c + 1
				if c == 1073741823 {
					b = d
				} else {
					l = m.G27
					*(*int32)(unsafe.Add(a, uint32(l))) = c
					if c != 0 {
						b = d
					} else {
						n = m.G27
						m.Env.X_Py_Dealloc(m, n)
						a = m.M
						b = d
					}
				}
			}
		}
	}
	return b
}
func Fn343(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, e, l, n, f, c, d, o, p, q, g, h, i, r, j int32
	var s int32
	k = m.G0
	b = k - 48
	m.G0 = b
	e = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))))
	if l != 3 {
		goto a
	}
	g = e + 513256
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != i {
		goto c
	}
	j = 1
d:
	m.G0 = b + 48
	return j
e:
	s = m.G1
	Fn225(m, b+16, s+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = m.G0
	f = 16
	c = n - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 514228
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 68004
	o = m.G2
	Fn196(m, b+8, d+513216, o+2, d+41782, 12, c+4)
	a = m.M
	m.G0 = c + f
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = q
	goto b
c:
	r = m.Env.PyType_IsSubtype(m, h, i)
	a = m.M
	j = base.B2i32(r != 0)
	goto d
}
func Fn345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d int32
	var f, g, h, i int64
	e = m.G0
	b = e - 48
	m.G0 = b
	c = m.Env.PyObject_Str(m, l1)
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		d = 0
	} else {
		Fn239(m, b+16)
		a = m.M
		f = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		g = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		d = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 48
	return
}
func Fn348(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, b, c, d, k, l, n, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(h < 1) {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.Env.Free(m, i)
		a = m.M
		return
	}
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto d
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	return
c:
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if !(0 < n) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn356(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, b, d, g, e int32
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = m.Env.PyUnicode_AsUTF8AndSize(m, l1, b+12)
	a = m.M
	if d == c {
		Fn239(m, l0+8)
		a = m.M
		e = 1
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		e = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
}
func Fn360(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = m.G21
	if c == e {
		goto a
	}
	f = m.G21
	g = m.Env.PyType_IsSubtype(m, c, f)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G21
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d {
		goto b
	}
	i = m.G21
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 1
b:
	j = m.G21
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
}
func Fn364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = m.G22
	if c == e {
		goto a
	}
	f = m.G22
	g = m.Env.PyType_IsSubtype(m, c, f)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G22
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d {
		goto b
	}
	i = m.G22
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 1
b:
	j = m.G22
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
}
func Fn367(m *base.Module, l0 int32) {
	a := m.M
	var i, j, d, b, c, e, f, g, h int32
	var k int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if c == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn369(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = m.G23
	if c == e {
		goto a
	}
	f = m.G23
	g = m.Env.PyType_IsSubtype(m, c, f)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G23
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d {
		goto b
	}
	i = m.G23
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 1
b:
	j = m.G23
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
}
func Fn393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, f, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = m.G24
	if c == e {
		goto a
	}
	f = m.G24
	g = m.Env.PyType_IsSubtype(m, c, f)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G24
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d {
		goto b
	}
	i = m.G24
	*(*int32)(unsafe.Add(a, uint32(i))) = d + 1
b:
	j = m.G24
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	return
}
func Fn399(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, j, b, k, g, h, i, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		c = d
		for {
			j = m.G1
			b = *(*int32)(unsafe.Add(a, uint32(c)))
			k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
			if 0 < k {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
			i = f + -1
			if i != 0 {
				f = i
				c = c + 4
				continue
			}
			break
			break
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
	} else {
		m.Env.Free(m, d)
		a = m.M
	}
	return
}
func Fn406(m *base.Module) {
	a := m.M
	var f, g, h, i, c, j, d, k, e, l, b, n int32
	f = m.G1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	switch g {
	default:
	case 2:
		goto a
	case 3:
		goto b
	}
	h = m.G1
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[7]))) = uint8(i)
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto c
	}
	j = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	d = m.G1
	k = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))) = c
b:
	return
a:
	e = m.G1
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 204526
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d int32
	var e int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c + 1
	if c < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn485(m, l0, l3)
		a = m.M
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+232)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+228)) = l2
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+236)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+216)) = e
		*(*uint8)(unsafe.Add(a, uint32(l0)+244)) = uint8(d)
		return
	}
}
func Fn431(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, h, i, d int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	b = m.G1
	h = m.G9
	i = *(*int32)(unsafe.Add(c, uint32(h)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513056
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	d = m.G2
	Fn230(m, l0, i, d+53, d+10, d+11, b+38500, e, a+4, b+41872, 26, b+41631, 28, 48)
	c = m.M
	m.G0 = a + f
	return
}
func Fn435(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, e, k, l, n, f, g, o, p, c, q, h, d, i, r int32
	j = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if b <= -1 {
		p = m.G0
		c = p - 16
		m.G0 = c
		if b != -1 {
			i = m.G1
			Fn217(m, i+205496, 125, i+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			q = m.G2
			h = 8
			d = m.G1
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(q+h)<<32 | base.I64_extend_i32_u(d+525876)
			Fn217(m, d+3861, c+h, d+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = b + 1
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
		if k == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		f = m.Env.PyUnicode_FromStringAndSize(m, l, n)
		a = m.M
		if f == 0 {
			r = m.G1
			Fn167(m, r+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = m.G1
			o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = o + -1
			return f
		}
	}
}
func Fn441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, d, e, g, h, i int32
	var j, k, l, n int64
	f = m.G0
	b = f - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = m.Env.PyObject_Str(m, c)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		e = 0
	} else {
		Fn239(m, b+48)
		a = m.M
		j = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		e = 1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Fn425(m, c, b, g, h)
	a = m.M
	m.G0 = b + 80
	return i
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y, z int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G1
	z = Fn306(m, l0, y+518148, l1, l2)
	a = m.M
	return z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn259(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn458(m *base.Module) {
	a := m.M
	var b, c, d, f, e, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 0
	d = m.Env.PyEval_SaveThread(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if f != 2 {
		goto a
	}
	m.Env.PyEval_RestoreThread(m, d)
	a = m.M
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
	if g != 0 {
		Fn186(m)
		a = m.M
		return
	}
b:
	return
a:
	Fn3113(m, c, d)
	a = m.M
	goto b
}
func Fn461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, c, d, k, f, l, e, g, n, o int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = 3
	d = j
	for {
		k = m.G1
		f = 15
		l = int32(*(*uint8)(unsafe.Add(a, uint32(k+477204+d&f))))
		*(*uint8)(unsafe.Add(a, uint32(b+14+c+-2))) = uint8(l)
		e = c + -1
		g = int32(uint32(d)>>4) & f
		if g != 0 {
			c = e
			d = g
			continue
		}
		break
		break
	}
	n = m.G1
	o = Fn789(m, l1, 1, n+476457, 2, b+14+e+-1, 3-e)
	a = m.M
	m.G0 = b + 16
	return o
}
func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, d, e, h, b, i int32
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		m.G0 = c + 16
		return l0 + 4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	d = 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + d
	e = m.G1
	Fn1245(m, c+d)
	a = m.M
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 29
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 39092
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 492944
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn486(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511840
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 509804
	f = m.G2
	Fn196(m, l0, b+509820, f+55, b+42071, 21, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn488(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511840
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 509804
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+56, d+57, d+11, b+39091, e, a+4, b+42071, 21, b+41631, 28, 264)
	c = m.M
	m.G0 = a + f
	return
}
func Fn491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, f, c, e, g int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if b == 0 {
		} else {
			d = b << 2 & -8
			if d+b == -17 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)))
				m.Env.Free(m, f-d+-8)
				a = m.M
			}
		}
		m.Env.Free(m, l0)
		a = m.M
	}
	if l1 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if c == 0 {
		} else {
			e = c << 2 & -8
			if e+c == -17 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				m.Env.Free(m, g-e+-8)
				a = m.M
			}
		}
		m.Env.Free(m, l1)
		a = m.M
	}
	return
}
func Fn497(m *base.Module, l0 int32) {
	a := m.M
	var b, d, f, h, c, e, g, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b+4)))
		if d == 0 {
		} else {
			f = d << 2 & -8
			if f+d == -17 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				m.Env.Free(m, h-f+-8)
				a = m.M
			}
		}
		m.Env.Free(m, b)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if e == 0 {
		} else {
			g = e << 2 & -8
			if g+e == -17 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)))
				m.Env.Free(m, i-g+-8)
				a = m.M
			}
		}
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn502(m *base.Module, l0 int32) {
	a := m.M
	var c, d, f, b, g, h, i, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if uint32(c) < 2 {
		goto a
	}
	switch c + -2 {
	default:
	case 1:
		goto c
	}
	d = m.G1
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 474617
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 595524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l0 == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
	if e != 1 {
		goto b
	}
	m.Env.Free(m, l0)
	a = m.M
b:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.Env.Free(m, i)
	a = m.M
	goto a
}
func Fn517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, e, i int32
	f = m.G33
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.PyUnicode_FromStringAndSize(m, d, h)
	a = m.M
	if e == 0 {
		i = m.G1
		Fn167(m, i+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if g == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
}
func Fn537(m *base.Module) int32 {
	a := m.M
	var h, b, i, d, j, c, e, f, k, l int32
	var n, o, p, q, g int64
	h = m.G0
	b = h - 80
	m.G0 = b
	Fn450(m, b+8)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.G0 = b + 80
		return l
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	d = m.G1
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 206064
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	e = m.G2
	g = 32
	f = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(e+28)<<(uint(g)%64) | base.I64_extend_i32_u(c+f)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e+f)<<(uint(g)%64) | base.I64_extend_i32_u(c)
	k = m.G1
	Fn217(m, k+3518, c+16, d+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn550(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 4, 36)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn551(m *base.Module, l0 int32) {
	a := m.M
	var c, d, i, b, j, e, f, g, h int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(c) < 2 {
		goto a
	}
	switch c + -2 {
	default:
	case 1:
		goto c
	}
	d = m.G1
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 474617
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 595524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l0 == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + -1
	if h != 1 {
		goto b
	}
	m.Env.Free(m, l0)
	a = m.M
b:
	return
c:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
		goto a
	}
	Fn489(m, e)
	a = m.M
	goto a
}
func Fn564(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, d, j, k, b, e, g, l, h, f, n, o, p, q, r, c int32
	var s int32
	var t, u, v, w int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if i == 0 {
		Fn422(m, l1)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != j {
		goto a
	}
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = g << 1
	if uint32(e) < uint32(h) {
		goto b
	}
	f = e
c:
	Fn259(m, b+e, g, l, f, 4, 36)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, o, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = r + d*36
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	return
b:
	f = h
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	m.G0 = b + 16
	goto a
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn318(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn319(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	Fn320(m, l0, g, l1, l2)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, h, i, j, w, g, x, b, k, l, y, e, z, n, f int32
	var o, d, A, p, q, B, r, s, C, D, E, F, t, G int32
	var u, H int64
	v = m.G0
	c = v - 16
	m.G0 = c
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = 0
	j = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if w == 3 {
		goto d
	}
	g = c + 4
	x = m.G0
	b = x - 64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch y + -2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(z)
	if e == 0 {
		goto g
	}
	Fn782(m, l, k)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)+24))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Fn569(m, b, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if o != 1 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A != 47 {
		goto b
	}
	if uint32(d) < uint32(f) {
		goto h
	}
	p = d + 1
	if uint32(p) <= uint32(f+n) {
		goto i
	}
h:
	q = m.G1
	Fn296(m, q+54394, 139, q+500016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return l0
d:
	m.Env.PyEval_RestoreThread(m, j)
	a = m.M
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0]))) = i
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[2]))))
	if G == 0 {
		goto a
	}
	Fn186(m)
	a = m.M
	goto a
b:
	Fn783(m, b+24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 64
	goto a
f:
	Fn782(m, l, k)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	s = d - f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + (s ^ -1)
	C = m.G2
	u = base.I64_extend_i32_u(C+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u | base.I64_extend_i32_u(b+32)
	D = m.G1
	Fn214(m, b+12, D+300, b+48)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	F = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(F)
	goto c
e:
	r = m.G1
	Fn217(m, r+204526, 113, r+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = m.G1
	Fn247(m, B+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn585(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, c, j, b, d, e int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if f == 3 {
		goto b
	}
	g = Fn615(m, l0)
	a = m.M
	c = g
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
d:
	return b
a:
	e = m.G1
	Fn217(m, e+211340, 81, e+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i != 0 {
		goto a
	}
	c = l0 + 24
	goto c
}
func Fn598(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, h, i, d int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	b = m.G1
	h = m.G9
	i = *(*int32)(unsafe.Add(c, uint32(h)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 514988
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	d = m.G2
	Fn230(m, l0, i, d+62, d+63, d+11, b+38389, e, a+4, b+41898, 36, b+41631, 28, 72)
	c = m.M
	m.G0 = a + f
	return
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn318(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn319(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	Fn635(m, l0, g, l1, l2, l3)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, c, f, g, h, i int32
	var j int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn618(m, b+4, g+8, l2, l4, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+4))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = e
	m.G0 = b + 16
	return
}
func Fn633(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		m.Env.Free(m, c)
		a = m.M
		return
	}
a:
	return
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if !(0 < k) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn637(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		m.Env.Free(m, c)
		a = m.M
		return
	}
a:
	return
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if !(0 < k) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, g, d, D, b, h, s, t, E, u, v, i, j, F, G, H int32
	var I, J, e, f, k, w, K, L, l, N, c, n, x, y, O, z int32
	var A, o, p, P, Q, R, S, T, U, q, B, V, r, W int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != g {
		e = g
		goto b
	}
	d = 1
	D = m.G0
	b = D - 16
	m.G0 = b
	h = d + g
	if uint32(d) <= uint32(h) {
		goto d
	}
	s = 0
	Fn257(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = 1
	k = e + f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 91
	*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(K)
	if l2 != f {
		r = f
		goto a
	}
	if l3 != 0 {
		r = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != k {
		q = k
		B = w
		goto c
	}
	l = 1
	N = m.G0
	c = N - 16
	m.G0 = c
	n = e + 2
	if uint32(l) <= uint32(n) {
		goto e
	}
	x = 0
	Fn257(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = J
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = 8
	v = t << 1
	if uint32(h) < uint32(v) {
		goto g
	}
	i = h
h:
	if uint32(i) < uint32(u) {
		goto i
	}
	j = i
j:
	Fn259(m, b+4, t, E, j, d, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = v
	goto h
i:
	j = u
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	m.G0 = b + 16
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(r)
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q + 1
	V = 93
	*(*uint8)(unsafe.Add(a, uint32(B+q))) = uint8(V)
	r = 0
	goto a
l:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = U
	B = T
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 8
	A = y << 1
	if uint32(n) < uint32(A) {
		goto m
	}
	o = n
n:
	if uint32(o) < uint32(z) {
		goto o
	}
	p = o
p:
	Fn259(m, c+4, y, O, p, l, l)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 1 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, Q, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	o = A
	goto n
o:
	p = z
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S
	m.G0 = c + 16
	goto l
}
func Fn640(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, e, d, s, c, f, j, k, t, l, n, g, h int32
	var u, v, w, x, y, i, z, A, o int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 1 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if q == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != e {
		i = e
		goto b
	}
	d = 1
	s = m.G0
	c = s - 16
	m.G0 = c
	f = d + e
	if uint32(d) <= uint32(f) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = m.G1
	Fn217(m, o+211340, 81, o+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 93
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(A)
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = y
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 8
	n = k << 1
	if uint32(f) < uint32(n) {
		goto f
	}
	g = f
g:
	if uint32(g) < uint32(l) {
		goto h
	}
	h = g
i:
	Fn259(m, c+4, k, t, h, d, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = n
	goto g
h:
	h = l
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	m.G0 = c + 16
	goto e
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, f, d, D, b, g, q, r, E, s, t, h, i, F, G, H int32
	var I, J, e, u, j, v, K, L, k, N, c, l, w, x, O, y int32
	var z, n, o, P, Q, R, S, T, U, p, A, V, B, W int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != f {
		e = f
		goto a
	}
	d = 1
	D = m.G0
	b = D - 16
	m.G0 = b
	g = d + f
	if uint32(d) <= uint32(g) {
		goto d
	}
	q = 0
	Fn257(m, q, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 1
	j = e + u
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 123
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(K)
	if l2 != 0 {
		B = u
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != j {
		p = j
		A = v
		goto c
	}
	k = 1
	N = m.G0
	c = N - 16
	m.G0 = c
	l = e + 2
	if uint32(k) <= uint32(l) {
		goto e
	}
	w = 0
	Fn257(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = J
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = 8
	t = r << 1
	if uint32(g) < uint32(t) {
		goto g
	}
	h = g
h:
	if uint32(h) < uint32(s) {
		goto i
	}
	i = h
j:
	Fn259(m, b+4, r, E, i, d, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = t
	goto h
i:
	i = s
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	m.G0 = b + 16
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(B)
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + 1
	V = 125
	*(*uint8)(unsafe.Add(a, uint32(A+p))) = uint8(V)
	B = 0
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = U
	A = T
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = 8
	z = x << 1
	if uint32(l) < uint32(z) {
		goto m
	}
	n = l
n:
	if uint32(n) < uint32(y) {
		goto o
	}
	o = n
p:
	Fn259(m, c+4, x, O, o, k, k)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 1 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, Q, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = z
	goto n
o:
	o = y
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S
	m.G0 = c + 16
	goto l
}
func Fn642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, e, d, s, c, f, j, k, t, l, n, g, h int32
	var u, v, w, x, y, i, z, A, o int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 1 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if q == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != e {
		i = e
		goto b
	}
	d = 1
	s = m.G0
	c = s - 16
	m.G0 = c
	f = d + e
	if uint32(d) <= uint32(f) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = m.G1
	Fn217(m, o+211340, 81, o+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 125
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(A)
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = y
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 8
	n = k << 1
	if uint32(f) < uint32(n) {
		goto f
	}
	g = f
g:
	if uint32(g) < uint32(l) {
		goto h
	}
	h = g
i:
	Fn259(m, c+4, k, t, h, d, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = n
	goto g
h:
	h = l
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	m.G0 = c + 16
	goto e
}
func Fn656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(d+33)<<32 | base.I64_extend_i32_u(l1)
	e = m.G1
	Fn214(m, l0, e+3861, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		m.Env.Free(m, g)
		a = m.M
	}
	m.G0 = b + 16
	return
}
func Fn658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, b, j, k, d, l, c, f, g, n, o int32
	var h, p int64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	k = Fn438(m, l1, b+12)
	a = m.M
	if k == e {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 32
		return
	}
	d = m.G1
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	f = m.G2
	h = 32
	g = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(f+28)<<(uint(h)%64) | base.I64_extend_i32_u(c+g)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(c)
	n = m.G1
	Fn217(m, n+3518, c+16, d+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn659(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, h, i, j, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		m.Env.Free(m, c)
		a = m.M
		return
	}
a:
	return
b:
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if !(0 < j) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, e, k, l, v, o, w, x, f, n, b, y, z, p, i, j int32
	var d, c, A, B, q, r, C, D, E, F, s, t, G, H, g, h int32
	var I, J int32
	_ = H
	u = m.G0
	e = u - 16
	m.G0 = e
	k = 24
	l = 20
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if v != 1 {
		g = k
		h = l
		goto a
	}
	o = e + 8
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 1 {
		goto e
	}
	p = l1 + 4
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(d) < uint32(c) {
		goto b
	}
	if uint32(i) < uint32(d) {
		goto b
	}
	if c == i {
		goto d
	}
	if c == 0 {
		goto g
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(j+c))))
	if A <= -65 {
		goto b
	}
g:
	if d == i {
		goto d
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(j+d))))
	if B <= -65 {
		goto b
	}
d:
	q = d - c
	r = j + c
h:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D != 1 {
		g = k
		h = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F != 47 {
		g = k
		h = l
		goto a
	}
	s = 80
	t = 76
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if G == 3 {
		g = s
		h = t
		goto a
	}
	H = Fn570(m, l1+72, l1)
	a = m.M
	g = s
	h = t
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	m.G0 = e + 16
	return
b:
	C = m.G1
	Fn258(m, j, i, c, d, C+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x != 0 {
		p = l1 + 12
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(f) {
		goto i
	}
	if f == b {
		goto c
	}
j:
	z = m.G1
	Fn258(m, n, f, b, f, z+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = f - b
	r = n + b
	goto h
i:
	y = int32(*(*int8)(unsafe.Add(a, uint32(n+b))))
	if y < -64 {
		goto j
	}
	goto c
	goto c
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn318(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn319(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	Fn671(m, l0, g, l1, l2, l3)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, c, f, g, h, i int32
	var j int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn620(m, b+4, g+8, l2, l4, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+4))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = e
	m.G0 = b + 16
	return
}
func Fn688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, b, r, e, d, s, c, f, j, k, t, l, n, g, h int32
	var u, v, w, x, y, i, z, A, o int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 1 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if q == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != e {
		i = e
		goto b
	}
	d = 1
	s = m.G0
	c = s - 16
	m.G0 = c
	f = d + e
	if uint32(d) <= uint32(f) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = m.G1
	Fn217(m, o+211340, 81, o+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 125
	*(*uint8)(unsafe.Add(a, uint32(z+i))) = uint8(A)
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = y
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = 8
	n = k << 1
	if uint32(f) < uint32(n) {
		goto f
	}
	g = f
g:
	if uint32(g) < uint32(l) {
		goto h
	}
	h = g
i:
	Fn259(m, c+4, k, t, h, d, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = n
	goto g
h:
	h = l
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	m.G0 = c + 16
	goto e
}
func Fn690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn318(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn319(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	Fn698(m, l0, g, l1, l2, l3)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, c, f, g, h, i int32
	var j int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn621(m, b+4, g+8, l2, l4, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+4))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = e
	m.G0 = b + 16
	return
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn318(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn319(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	Fn726(m, l0, g, l1, l2, l3)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, c, f, g, h, i int32
	var j int64
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = f
	g = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn622(m, b+4, g+8, l2, l4, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+4))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+204)) = e
	m.G0 = b + 16
	return
}
func Fn749(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510260
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 514644
	f = m.G2
	Fn196(m, l0, b+514660, f+65, b+42033, 17, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, h, i, j, k, d, l int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	f = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(f+68)<<32 | base.I64_extend_i32_u(b+4)
	g = m.G1
	Fn214(m, l0, g+3861, b+8)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	switch h {
	case 0:
		i = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if i == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)+4))
			m.Env.Free(m, j)
			a = m.M
		}
	case 1:
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if k != 3 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = *(*int32)(unsafe.Add(a, uint32(d)+12))
			m.T0[l].(func(*base.Module, int32))(m, d)
			a = m.M
		}
	default:
	}
	m.Env.Free(m, c)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, g, n, h, i, o, d, e, j, p, q, f, k, r int32
	l = m.G0
	b = l - 16
	m.G0 = b
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 10 {
		d = 3
		e = c
		goto a
	}
	g = 1
	n = m.G1
	h = 100
	i = base.I32_div_u_s(c, h)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n+489912+(c-i*h)&255<<(uint(g)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(o)
	d = g
	e = i
a:
	if c == 0 {
		goto b
	}
	if e == 0 {
		f = d
		goto c
	}
b:
	j = d + -1
	p = m.G1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+489912+e<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+13+j))) = uint8(q)
	f = j
c:
	k = 1
	r = Fn789(m, l1, k, k, 0, b+13+f, f^3)
	a = m.M
	m.G0 = b + 16
	return r
}
func Fn779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, c int32
	switch l1 + -2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	default:
		c = 0
	}
e:
	return c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = base.B2i32(l == 1701603686)
	goto e
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	b = l0 + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if (h^29559|(i^115))&65535 != 0 {
		goto g
	}
	return 1
a:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	return base.B2i32(g == 29559)
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	return base.B2i32(e^1886680168|(f^115) == 0)
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1886680168 {
		goto f
	}
	return 1
g:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	return base.B2i32((j^29798|(k^112))&65535 == 0)
}
func Fn787(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, h, c, d, i, j, e, f, k, l int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 9
	d = h
	for {
		i = m.G1
		j = int32(*(*uint8)(unsafe.Add(b, uint32(i+477204+d&15))))
		*(*uint8)(unsafe.Add(b, uint32(a+8+c+-2))) = uint8(j)
		e = c + -1
		f = int32(uint32(d) >> 4)
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	k = m.G1
	l = Fn789(m, l1, 1, k+476457, 2, a+8+e+-1, 9-e)
	b = m.M
	m.G0 = a + 16
	return l
}
func Fn788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, c, d, j, k, e, f, l, n int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	c = 5
	d = i
	for {
		j = m.G1
		k = int32(*(*uint8)(unsafe.Add(a, uint32(j+477204+d&15))))
		*(*uint8)(unsafe.Add(a, uint32(b+12+c+-2))) = uint8(k)
		e = c + -1
		f = int32(uint32(d)>>4) & 4095
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	l = m.G1
	n = Fn789(m, l1, 1, l+476457, 2, b+12+e+-1, 5-e)
	a = m.M
	m.G0 = b + 16
	return n
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, q, e, k, r, d, g, l, n, s, o, p, h, i, t int32
	var u, v, w, x, f, y, j, z, A int32
	if l2&1 == 0 {
		goto c
	}
	c = int32(uint32(l2) >> 1)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(c) <= uint32(q-e) {
		goto d
	}
	k = 1
	r = m.G0
	d = r - 16
	m.G0 = d
	g = c + e
	if uint32(c) <= uint32(g) {
		goto e
	}
	l = 0
	Fn257(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G1
	A = Fn306(m, l0, z+494072, l1, l2)
	a = m.M
	return A
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + c
	return 0
b:
	if c == 0 {
		j = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, y+f, l1, c)
	j = f
	goto a
d:
	if c == 0 {
		j = e
		goto a
	}
	f = e
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = x
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(g) < uint32(p) {
		goto g
	}
	h = g
h:
	if uint32(h) < uint32(o) {
		goto i
	}
	i = h
j:
	Fn259(m, d+4, n, s, i, k, k)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t != 1 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = p
	goto h
i:
	i = o
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	m.G0 = d + 16
	goto f
}
func Fn802(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, b, c, d, k, l, n, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(h < 1) {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		m.Env.Free(m, i)
		a = m.M
		return
	}
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto d
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	return
c:
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if !(0 < n) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn318(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn319(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	Fn773(m, l0, g, l1, l2)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn807(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, g, h, i, c, d, e, f int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if h == -1 {
		goto b
	}
	d = h
	e = a
	f = g
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	return
c:
	Fn194(m, 1, a)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if a == 0 {
		i = 0
		d = i
		e = i
		f = 1
		goto a
	}
	c = m.Env.Malloc(m, a)
	b = m.M
	if c == 0 {
		goto c
	}
	if a == 0 {
		goto d
	}
	base.MemoryCopy(m, c, g, a)
d:
	d = a
	e = a
	f = c
	goto a
}
func Fn808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h int32
	b = 255
	c = 1
	if uint32(c) < uint32(l1&b) {
		goto b
	}
	d = 0
c:
	switch d {
	case 0:
		goto a
	case 1:
		goto d
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto a
	}
e:
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		goto a
	}
	goto e
b:
	d = (l1+-2)&b + c
	goto c
}
func Fn811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, e, i int32
	f = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.PyUnicode_FromStringAndSize(m, d, h)
	a = m.M
	if e == 0 {
		i = m.G1
		Fn167(m, i+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if g == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
}
func Fn837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, c, d int32
	e = 1
	if l2&e == 0 {
		goto b
	}
	a = int32(uint32(l2) >> 1)
	if a == 0 {
		d = e
		goto a
	}
	c = m.Env.Malloc(m, a)
	b = m.M
	if c == 0 {
		goto c
	}
	if a == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, a)
	d = c
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = a
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return
c:
	Fn194(m, 1, a)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn214(m, l0, l1, l2)
	b = m.M
	return
}
func Fn838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, i, j, d, k, l, n, o, e int32
	var f, g int64
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		d = m.G2
		f = 32
		g = base.I64_extend_i32_u(d+32) << (uint(f) % 64)
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(c+16)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(c+12)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(d+78)<<(uint(f)%64) | base.I64_extend_i32_u(c)
		k = m.G1
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = Fn306(m, l, n, k+1565, b+8)
		a = m.M
		e = o
	} else {
		j = Fn3819(m, c, l1)
		a = m.M
		e = j
	}
	m.G0 = b + 32
	return e
}
func Fn841(m *base.Module, l0 int32) {
	c := m.M
	var f, h, d, a, b, e, i, g int32
	f = 0
	h = m.G0
	d = 16
	a = h - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = f
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510024
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	e = m.G2
	i = m.G8
	g = 80
	Fn230(m, l0, i, e+79, e+g, e+11, b+35475, f, a+4, b+41670, d, b+41631, 28, g)
	c = m.M
	m.G0 = a + d
	return
}
func Fn877(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var i, b, c, d, a, e, f, g, j int32
	i = m.G0
	b = 16
	c = i - b
	m.G0 = c
	d = m.G2
	a = m.G1
	*(*int32)(unsafe.Add(h, uint32(c)+12)) = l0
	e = 14
	f = 12
	g = d + 83
	j = Fn900(m, l1, a+63267, e, a+63064, e, l0+f, g, a+63078, b, l0+b, g, a+63094, 6, l0+20, d+93, a+480022, 4, c+f, d+94)
	h = m.M
	m.G0 = c + b
	return j
}
func Fn878(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var i, b, c, d, a, e, f, g, j int32
	i = m.G0
	b = 16
	c = i - b
	m.G0 = c
	d = m.G2
	a = m.G1
	*(*int32)(unsafe.Add(h, uint32(c)+12)) = l0
	e = 20
	f = 12
	g = d + 83
	j = Fn900(m, l1, a+63044, e, a+63064, 14, l0+f, g, a+63078, b, l0+b, g, a+63094, 6, l0+e, d+93, a+480022, 4, c+f, d+94)
	h = m.M
	m.G0 = c + b
	return j
}
func Fn879(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var h, b, c, d, a, e, f, i int32
	h = m.G0
	b = 16
	c = h - b
	m.G0 = c
	d = m.G2
	a = m.G1
	*(*int32)(unsafe.Add(g, uint32(c)+12)) = l0
	e = 12
	f = d + 83
	i = Fn900(m, l1, a+63137, 21, a+63064, 14, l0+e, f, a+63078, b, l0+b, f, a+63094, 6, l0+20, d+93, a+480022, 4, c+e, d+94)
	g = m.M
	m.G0 = c + b
	return i
}
func Fn880(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var h, b, c, d, a, e, f, i int32
	h = m.G0
	b = 16
	c = h - b
	m.G0 = c
	d = m.G2
	a = m.G1
	*(*int32)(unsafe.Add(g, uint32(c)+12)) = l0
	e = 12
	f = d + 83
	i = Fn900(m, l1, a+63398, 17, a+63064, 14, l0+e, f, a+63078, b, l0+b, f, a+63094, 6, l0+20, d+93, a+480022, 4, c+e, d+94)
	g = m.M
	m.G0 = c + b
	return i
}
func Fn882(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, d, b, e, c, a, h int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	e = 12
	*(*int32)(unsafe.Add(f, uint32(b)+12)) = l0 + e
	c = m.G2
	a = m.G1
	h = Fn900(m, l1, a+64238, 19, a+51596, 5, l0+24, c+89, a+62883, 10, l0+28, c+83, a+56268, 6, l0, c+96, a+480022, 4, b+e, c+94)
	f = m.M
	m.G0 = b + d
	return h
}
func Fn888(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, d, b, c, a, e, h int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(f, uint32(b)+12)) = l0 + 32
	c = m.G2
	a = m.G1
	e = 12
	h = Fn900(m, l1, a+65383, 21, a+51601, 13, l0+e, c+100, a+64619, 6, l0+d, c+101, a+56196, 7, l0, c+102, a+480022, 4, b+e, c+103)
	f = m.M
	m.G0 = b + d
	return h
}
func Fn889(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, e, b, c, a, d, h int32
	g = m.G0
	e = 16
	b = g - e
	m.G0 = b
	c = m.G2
	a = m.G1
	*(*int32)(unsafe.Add(f, uint32(b)+12)) = l0
	d = 12
	h = Fn900(m, l1, a+63876, 17, a+63893, d, l0+d, c+104, a+63905, d, l0+e, c+105, a+63917, 11, l0+20, c+106, a+480022, 4, b+d, c+94)
	f = m.M
	m.G0 = b + e
	return h
}
func Fn893(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, d, b, c, a, g int32
	f = m.G0
	d = 16
	b = f - d
	m.G0 = b
	*(*int32)(unsafe.Add(e, uint32(b)+12)) = l0 + 20
	c = m.G2
	a = m.G1
	g = Fn900(m, l1, a+64223, 15, a+63824, 11, l0+8, c+108, a+56936, 19, l0, c+109, a+63094, 6, l0+32, c+91, a+480022, 4, b+12, c+94)
	e = m.M
	m.G0 = b + d
	return g
}
func Fn894(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, d, b, e, c, a, h int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	e = 12
	*(*int32)(unsafe.Add(f, uint32(b)+12)) = l0 + e
	c = m.G2
	a = m.G1
	h = Fn900(m, l1, a+63804, 20, a+51596, 5, l0+24, c+89, a+63824, 11, l0, c+108, a+63094, 6, l0+28, c+91, a+480022, 4, b+e, c+94)
	f = m.M
	m.G0 = b + d
	return h
}
func Fn936(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, j, b, k, g, h, i, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		c = d
		for {
			j = m.G1
			b = *(*int32)(unsafe.Add(a, uint32(c)))
			k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
			if 0 < k {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
			i = f + -1
			if i != 0 {
				f = i
				c = c + 4
				continue
			}
			break
			break
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
	} else {
		m.Env.Free(m, d)
		a = m.M
	}
	return
}
func Fn971(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch g + -254 {
	case 0:
		goto b
	case 1:
		goto a
	default:
	}
	Fn492(m, l0)
	a = m.M
	return
a:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto d
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	return
c:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if !(0 < k) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn977(m *base.Module, l0 int32) {
	c := m.M
	var e, h, f, a, b, i, j, d, g int32
	e = 0
	h = m.G0
	f = 16
	a = h - f
	m.G0 = a
	b = m.G1
	i = m.G36
	j = *(*int32)(unsafe.Add(c, uint32(i)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511720
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	d = m.G2
	g = 11
	Fn230(m, l0, j, d+125, d+126, d+g, b+38139, e, a+4, b+41659, g, b+41631, 28, 60)
	c = m.M
	m.G0 = a + f
	return
}
func Fn990(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if h != 2 {
		Fn994(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn995(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if h != 2 {
		Fn1015(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn998(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if h != 2 {
		Fn1016(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn1006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, v, h, c, w, b, i, j, k, x, l, y, z, n, A, o int32
	var B, p, C, q, D, r, E, e, f, F, d, s, t, G, H int32
	var u, I int64
	g = 0
	v = m.G0
	h = 16
	c = v - h
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	w = m.G0
	b = w - h
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < g {
		j = i ^ -2147483648
	} else {
		j = 1
	}
	switch j {
	default:
		k = 8
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + k
		x = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(x+129)<<32 | base.I64_extend_i32_u(b+4)
		l = m.G1
		y = Fn306(m, c, l+518148, l+3861, b+k)
		a = m.M
		e = y
	case 1:
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		z = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(z+130)<<32 | base.I64_extend_i32_u(b+4)
		n = m.G1
		A = Fn306(m, c, n+518148, n+3861, b+8)
		a = m.M
		e = A
	case 2:
		o = 8
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + o
		B = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(B+131)<<32 | base.I64_extend_i32_u(b+4)
		p = m.G1
		C = Fn306(m, c, p+518148, p+3861, b+o)
		a = m.M
		e = C
	case 3:
		q = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + q
		D = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(D+46)<<32 | base.I64_extend_i32_u(b+q)
		r = m.G1
		E = Fn306(m, c, r+518148, r+3861, b+8)
		a = m.M
		e = E
	}
	m.G0 = b + 16
	if e == 0 {
		H = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
		I = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = I
		m.G0 = c + 16
		return
	}
	f = m.G1
	F = m.G0
	d = F - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 15
	s = m.G2
	u = 32
	t = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(s+28)<<(uint(u)%64) | base.I64_extend_i32_u(d+t)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(s+t)<<(uint(u)%64) | base.I64_extend_i32_u(d)
	G = m.G1
	Fn217(m, G+3518, d+16, f+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1021(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, b, c, d, k, l, n, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		m.Env.Free(m, i)
		a = m.M
		return
	}
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto d
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	return
c:
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if !(0 < n) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1032(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if h != 2 {
		Fn1045(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn1056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h, i, j, k int32
	var l, n, o, p int64
	f = m.G0
	b = f - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.Env.PyObject_Str(m, g)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		e = 0
	} else {
		Fn239(m, b+48)
		a = m.M
		l = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		e = 1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn425(m, h, b, i, j)
	a = m.M
	m.G0 = b + 80
	return k
}
func Fn1058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, d, e, f, i, j, g, k, b, l, n, o, p int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 2 {
		goto b
	}
	switch c + -2 {
	default:
	case 1:
		goto a
	}
	g = m.G1
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 204526
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = m.T0[n].(func(*base.Module) int32)(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	goto a
b:
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if d == e {
		goto d
	}
	if c != 1 {
		goto c
	}
	f = m.G1
	Fn217(m, f+475254, 93, f+595764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = m.G1
	j = m.G1
	Fn296(m, j+76355, 43, i+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1059(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 502168
		Fn1058(m, c+502172, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1061(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500904
		Fn1058(m, c+500908, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1062(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500872
		Fn1058(m, c+500876, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h, c, i, e int32
	var j, k, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn852(m, b+8, l1)
	a = m.M
	d = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != d {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
c:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(h)
	i = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	e = 0
	goto b
}
func Fn1065(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h, c, i, e int32
	var j, k, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn852(m, b+8, l1)
	a = m.M
	d = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != d {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
c:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(h)
	i = 16
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	e = 0
	goto b
}
func Fn1066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h, c, i, e int32
	var j, k, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn852(m, b+8, l1)
	a = m.M
	d = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != d {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
c:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(h)
	i = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	e = 0
	goto b
}
func Fn1076(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 507536
		Fn1058(m, c+507540, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1077(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500808
		Fn1058(m, c+500812, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1085(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500896
		Fn1058(m, c+500900, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1089(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500880
		Fn1058(m, c+500884, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1098(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = m.Env.Malloc(m, int32(8))
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 50
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		d = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 64173
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e + 493600
		return
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1108(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, e, i int32
	f = m.G17
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.PyUnicode_FromStringAndSize(m, d, h)
	a = m.M
	if e == 0 {
		i = m.G1
		Fn167(m, i+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if g == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
}
func Fn1109(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G17
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var b, e, c, d, f, g, l, h int32
	var n, i, o, j, k, p int64
	b = l1 & base.I32_wrap_i64(l2)
	n = *(*int64)(unsafe.Add(a, uint32(l0+b)))
	i = n & -9187201950435737472
	if i != 0 {
		k = i
		f = b
	} else {
		e = b
		c = 8
		for {
			d = (e + c) & l1
			o = *(*int64)(unsafe.Add(a, uint32(l0+d)))
			j = o & -9187201950435737472
			if j == 0 {
				e = d
				c = c + 8
				continue
			}
			break
			break
		}
		k = j
		f = d
	}
	g = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(k)))>>3) + f) & l1
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0+g))))
	if l < 0 {
		h = g
	} else {
		p = *(*int64)(unsafe.Add(a, uint32(l0)))
		h = int32(uint32(base.I32_wrap_i64(base.I64_ctz(p&-9187201950435737472))) >> 3)
	}
	return h
}
func Fn1119(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, b, h, e, i, j, c, k int32
	var f int64
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	h = m.G2
	f = base.I64_extend_i32_u(h+d) << 32
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	i = m.G1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 33259
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, d, h, i, j, e, k, b, l int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch f + -2 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	g = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if c == d {
		goto c
	}
	h = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
b:
	return
a:
	e = m.G1
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 204526
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = m.G1
	j = m.G1
	Fn296(m, j+76355, 43, i+494736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1150(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, f, g, d, h, i, l, b, n, j, o, p int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e) < 2 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < 0 {
		goto b
	}
	g = f
a:
	Fn1149(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(g))%32))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == -1 {
		goto c
	}
	if d != 0 {
		goto d
	}
	h = m.G1
	Fn217(m, h+202154, 35, h+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2748(m, p, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.G1
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 202154
	n = m.G2
	j = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+j)<<32 | base.I64_extend_i32_u(b)
	o = m.G1
	Fn217(m, o+3861, b+j, i+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
}
func Fn1179(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513568
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+512880, f+135, b+42050, 21, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn1180(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510260
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 514644
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+136, d+137, d+11, b+39091, e, a+4, b+42033, 17, b+41631, 28, 56)
	c = m.M
	m.G0 = a + f
	return
}
func Fn1181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G33
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1206(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513568
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+140, d+141, d+11, b+39091, e, a+4, b+42050, 21, b+41631, 28, 240)
	c = m.M
	m.G0 = a + f
	return
}
func Fn1212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, e, i int32
	f = m.G7
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.PyUnicode_FromStringAndSize(m, d, h)
	a = m.M
	if e == 0 {
		i = m.G1
		Fn167(m, i+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if g == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
}
func Fn1214(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, h, i, d int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	b = m.G1
	h = m.G36
	i = *(*int32)(unsafe.Add(c, uint32(h)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511536
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	d = m.G2
	Fn230(m, l0, i, d+143, d+144, d+11, b+38663, e, a+4, b+41940, 12, b+41631, 28, 40)
	c = m.M
	m.G0 = a + f
	return
}
func Fn1245(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, d, e, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < d {
			} else {
				e = d + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = e
				if e != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
				}
			}
		}
		if b == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn1261(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch g {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto e
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
b:
	Fn1268(m, l0+4)
	a = m.M
	return
d:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if !(0 < k) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return
}
func Fn1263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, i, j int32
	var d int64
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = m.G2
	d = base.I64_extend_i32_u(f+32) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d | base.I64_extend_i32_u(l0+4)
	*(*int64)(unsafe.Add(b, uint32(a))) = d | base.I64_extend_i32_u(l0)
	g = m.G1
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = Fn306(m, h, i, g+1588, a)
	b = m.M
	m.G0 = a + c
	return j
}
func Fn1269(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, h, i, j, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 0 {
		goto b
	}
	c = 3
c:
	switch c {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	if e != 1 {
		goto a
	}
	Fn1270(m, l0+4)
	a = m.M
a:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
		goto a
	}
	Fn1271(m, l0+4)
	a = m.M
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, j)
	a = m.M
	return
d:
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, h)
	a = m.M
	return
b:
	c = b ^ -2147483648
	goto c
}
func Fn1278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, a, i, c, d, j, f, k, e, g, l, n int32
	h = m.G0
	a = h - 16
	m.G0 = a
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	c = 3
	d = i
	for {
		j = m.G1
		f = 15
		k = int32(*(*uint8)(unsafe.Add(b, uint32(j+477204+d&f))))
		*(*uint8)(unsafe.Add(b, uint32(a+14+c+-2))) = uint8(k)
		e = c + -1
		g = int32(uint32(d)>>4) & f
		if g != 0 {
			c = e
			d = g
			continue
		}
		break
		break
	}
	l = m.G1
	n = Fn789(m, l1, 1, l+476457, 2, a+14+e+-1, 3-e)
	b = m.M
	m.G0 = a + 16
	return n
}
func Fn1279(m *base.Module, l0 int32) {
	c := m.M
	var f, e, a, b, g, h, d int32
	f = m.G0
	e = 16
	a = f - e
	m.G0 = a
	b = m.G1
	g = m.G9
	h = *(*int32)(unsafe.Add(c, uint32(g)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 512124
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	d = m.G2
	Fn230(m, l0, h, d+152, d+10, d+11, b+35555, 1, a+4, b+42018, 15, b+41631, 28, 56)
	c = m.M
	m.G0 = a + e
	return
}
func Fn1282(m *base.Module, l0 int32) {
	b := m.M
	var f, d, a, c, e, g int32
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = 0
	c = m.G1
	e = c + 68004
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	g = m.G2
	Fn196(m, l0, c+512984, g+153, c+42007, 11, a+4)
	b = m.M
	m.G0 = a + d
	return
}
func Fn1284(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 8, 56)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1289(m *base.Module, l0 int32) {
	b := m.M
	var c, i, f, a, d, g, e, j, h int32
	c = 0
	i = m.G0
	f = 16
	a = i - f
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = m.G1
	g = d + 68004
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	e = m.G2
	j = m.G8
	h = 11
	Fn230(m, l0, j, e+154, e+155, e+h, d+28193, c, a+4, d+42007, h, c, a, 72)
	b = m.M
	m.G0 = a + f
	return
}
func Fn1292(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == -1 {
		goto b
	}
	if b != 0 {
		goto c
	}
	d = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
d:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	c = m.Env.Malloc(m, b)
	a = m.M
	if c == 0 {
		goto d
	}
	if b == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, e, b)
	d = c
	goto a
}
func Fn1301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, e, k, f, g, l, n, c, o, h, d, i, p int32
	var q int64
	j = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if b <= -1 {
		n = m.G0
		c = n - 16
		m.G0 = c
		if b != -1 {
			i = m.G1
			Fn217(m, i+205496, 125, i+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			o = m.G2
			h = 8
			d = m.G1
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(o+h)<<32 | base.I64_extend_i32_u(d+525876)
			Fn217(m, d+3861, c+h, d+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = b + 1
		k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
		if k == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		q = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
		f = m.Env.PyLong_FromUnsignedLongLong(m, q)
		a = m.M
		if f == 0 {
			p = m.G1
			Fn167(m, p+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = m.G1
			l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = l + -1
			return f
		}
	}
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, r, b, s, d, i, j, t, c, e, k, l, u, n, o, f int32
	var g, v, w, x, y, z, h, A, B, C, D, p int32
	Fn708(m, l0, l1, l2, l3)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != -1 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if r == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(s-d) {
		h = d
		goto b
	}
	i = 2
	j = 1
	t = m.G0
	c = t - 16
	m.G0 = c
	e = i + d
	if uint32(i) <= uint32(e) {
		goto d
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = m.G1
	Fn217(m, p+211340, 81, p+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + 2
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = 8250
	*(*uint16)(unsafe.Add(a, uint32(A+h))) = uint16(B)
	Fn1228(m, l0, l4, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != -1 {
		goto a
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(D)
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = z
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(e) < uint32(o) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(n) {
		goto h
	}
	g = f
i:
	Fn259(m, c+4, l, u, g, j, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, w, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = o
	goto g
h:
	g = n
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	m.G0 = c + 16
	goto e
}
func Fn1315(m *base.Module) {
	a := m.M
	var b, c, d, f, e, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 0
	d = m.Env.PyEval_SaveThread(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if f != 2 {
		goto a
	}
	m.Env.PyEval_RestoreThread(m, d)
	a = m.M
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = c
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
	if g != 0 {
		Fn186(m)
		a = m.M
		return
	}
b:
	return
a:
	Fn1329(m, c, d)
	a = m.M
	goto b
}
func Fn1352(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513796
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 512720
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+165, d+166, d+11, b+35413, e, a+4, b+41616, 15, b+41631, 28, 80)
	c = m.M
	m.G0 = a + f
	return
}
func Fn1363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k != 0 {
		goto f
	}
	return 0
a:
	return b
f:
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	b = l
	goto a
}
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto f
	}
	return 0
a:
	return b
f:
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	b = l
	goto a
}
func Fn1368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, j, b, f, k, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		i = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e != 0 {
		goto c
	}
	return 0
a:
	return i
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	b = j
	f = e << 2
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if g != 0 {
		i = g
		goto a
	}
	h = f + -4
	if h != 0 {
		b = b + 4
		f = h
		goto d
	}
	return 0
}
func Fn1369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, k, b, h, l, i, j, c int32
	d = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	if d != 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if e == 0 {
		goto b
	}
	f = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, l3)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if g != 0 {
		goto c
	}
	return 0
a:
	return c
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	b = k
	h = g << 2
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	i = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l, l3)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
	j = h + -4
	if j != 0 {
		b = b + 4
		h = j
		goto d
	}
	return 0
}
func Fn1378(m *base.Module, l0 int32) {
	a := m.M
	var c, d, i, b, j, e, f, g, h int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(c) < 2 {
		goto a
	}
	switch c + -2 {
	default:
	case 1:
		goto c
	}
	d = m.G1
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 474617
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 595524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l0 == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + -1
	if h != 1 {
		goto b
	}
	m.Env.Free(m, l0)
	a = m.M
b:
	return
c:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
		goto a
	}
	Fn1374(m, e)
	a = m.M
	goto a
}
func Fn1387(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, b, i, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == -1 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto c
	}
	Fn1410(m, l0+28)
	a = m.M
	return
a:
	return
c:
	h = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	if !(0 < i) {
		Fn224(m, b)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1388(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d < 1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		m.Env.Free(m, e)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f < 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		m.Env.Free(m, g)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h < 1 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		m.Env.Free(m, i)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j < 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		m.Env.Free(m, k)
		a = m.M
	}
	m.Env.Free(m, l0)
	a = m.M
	return
}
func Fn1398(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d, g, h, i, j, k, l int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	} else {
		Fn224(m, b)
		a = m.M
	}
	Fn1412(m, l0+40)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, h)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, j)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		m.Env.Free(m, l)
		a = m.M
	}
	return
}
func Fn1399(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d, g, h, i, j int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	} else {
		Fn224(m, b)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, h)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, j)
		a = m.M
	}
	return
}
func Fn1406(m *base.Module, l0 int32) {
	a := m.M
	var c, e, b, f, d, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e + -1
	if e != 1 {
	} else {
		Fn501(m, c)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == -1 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + -1
		if f != 1 {
		} else {
			m.Env.Free(m, b)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g + -1
	if g != 1 {
	} else {
		Fn502(m, d)
		a = m.M
	}
	return
}
func Fn1408(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, b, j, k, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, g)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, i)
	a = m.M
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		goto a
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if 0 < k {
		goto e
	}
	Fn224(m, b)
	a = m.M
	return
a:
	return
b:
	Fn981(m, l0)
	a = m.M
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return
}
func Fn1414(m *base.Module, l0 int32) {
	a := m.M
	var b, c, g, h, d, e, i, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn1417(m, g, h)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	if e != 1 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn1418(m, i)
		a = m.M
	}
	if l0 == -1 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + -1
		if f != 1 {
		} else {
			m.Env.Free(m, l0)
			a = m.M
		}
	}
	return
}
func Fn1417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, h, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
	} else {
		m.T0[d].(func(*base.Module, int32))(m, l0+(b+-1)&-8+8)
		a = m.M
	}
	if l0 == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
		if e != 1 {
		} else {
			f = 4
			if uint32(f) < uint32(b) {
				c = b
			} else {
				c = f
			}
			h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			g = 0
			if (c+h+7)&(g-c) == g {
			} else {
				m.Env.Free(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1425(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, i, j, h, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
			if g != 1 {
			} else {
				Fn1374(m, b)
				a = m.M
			}
			i = *(*int32)(unsafe.Add(a, uint32(b+4)))
			if i < 1 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(b+8)))
				m.Env.Free(m, j)
				a = m.M
			}
			h = e + -1
			if h != 0 {
				e = h
				b = b + 16
				continue
			}
			break
			break
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn1434(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var i, f, b, c, d, a, g, h, j int32
	i = m.G0
	f = 16
	b = i - f
	m.G0 = b
	c = *(*int32)(unsafe.Add(e, uint32(l0)))
	*(*int32)(unsafe.Add(e, uint32(b)+12)) = c + 52
	d = m.G2
	a = m.G1
	g = 4
	h = 12
	j = Fn900(m, l1, a+65598, 14, a+209228, g, c+64, d+235, a+56196, 7, c+40, d+236, a+58433, h, c, d+237, a+480022, g, b+h, d+94)
	e = m.M
	m.G0 = b + f
	return j
}
func Fn1464(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var h, b, c, d, e, a, g, i int32
	h = m.G0
	b = 16
	c = h - b
	m.G0 = c
	d = *(*int32)(unsafe.Add(f, uint32(l0)))
	*(*int32)(unsafe.Add(f, uint32(c)+12)) = d
	e = m.G2
	a = m.G1
	g = 12
	i = Fn900(m, l1, a+62496, 13, a+56444, 8, d+g, e+89, a+62509, 19, d+b, e+168, a+62528, b, d+20, e+239, a+480022, 4, c+g, e+94)
	f = m.M
	m.G0 = c + b
	return i
}
func Fn1474(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var h, e, b, c, d, a, f, i int32
	h = m.G0
	e = 16
	b = h - e
	m.G0 = b
	c = *(*int32)(unsafe.Add(g, uint32(l0)))
	*(*int32)(unsafe.Add(g, uint32(b)+12)) = c + 8
	d = m.G2
	a = m.G1
	f = 10
	i = Fn900(m, l1, a+65048, 25, a+53741, 6, c+e, d+95, a+54208, f, c+17, d+243, a+51536, f, c, d+109, a+51513, f, b+12, d+244)
	g = m.M
	m.G0 = b + e
	return i
}
func Fn1477(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var h, f, b, c, d, a, g, i int32
	h = m.G0
	f = 16
	b = h - f
	m.G0 = b
	c = *(*int32)(unsafe.Add(e, uint32(l0)))
	*(*int32)(unsafe.Add(e, uint32(b)+12)) = c + 102
	d = m.G2
	a = m.G1
	g = 17
	i = Fn900(m, l1, a+64751, g, a+53741, 6, c+100, d+95, a+62850, 11, c, d+247, a+56417, 22, c+101, d+248, a+56012, g, b+12, d+249)
	e = m.M
	m.G0 = b + f
	return i
}
func Fn1487(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var j, b, c, d, e, a, g, h, i, k int32
	j = m.G0
	b = 16
	c = j - b
	m.G0 = c
	d = *(*int32)(unsafe.Add(f, uint32(l0)))
	*(*int32)(unsafe.Add(f, uint32(c)+12)) = d
	e = m.G2
	a = m.G1
	g = 20
	h = 12
	i = e + 168
	k = Fn900(m, l1, a+62386, g, a+53741, 6, d+g, e+95, a+62406, 13, d+h, i, a+62419, b, d+b, i, a+480022, 4, c+h, e+94)
	f = m.M
	m.G0 = c + b
	return k
}
func Fn1530(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g int32
	Fn510(m, l0+32)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(c) {
		goto a
	}
	if c != 0 {
		Fn510(m, l0+4)
		a = m.M
		return
	}
b:
	return
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	b = d
	f = e
d:
	Fn510(m, b)
	a = m.M
	g = f + -1
	if g != 0 {
		b = b + 24
		f = g
		goto d
	}
c:
	m.Env.Free(m, d)
	a = m.M
	goto b
}
func Fn1564(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, g, k, b, l, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if f == 0 {
		} else {
			c = e
			g = f
			for {
				k = m.G1
				b = *(*int32)(unsafe.Add(a, uint32(c)))
				l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
				if 0 < l {
					h = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < h {
					} else {
						i = h + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = i
						if i != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, b)
							a = m.M
						}
					}
				} else {
					Fn224(m, b)
					a = m.M
				}
				j = g + -1
				if j != 0 {
					c = c + 8
					g = j
					continue
				}
				break
				break
			}
		}
		if d == 0 {
		} else {
			m.Env.Free(m, e)
			a = m.M
		}
	}
	return
}
func Fn1576(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, d, g, e, h, i, j int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 53
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 68471
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = Fn306(m, h, i, d+31046, a+e)
	b = m.M
	m.G0 = a + c
	return j
}
func Fn1577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, d, g, e, h, i, j int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 53
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 68418
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = Fn306(m, h, i, d+31046, a+e)
	b = m.M
	m.G0 = a + c
	return j
}
func Fn1578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, d, g, e, h, i, j int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 51
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 68367
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = Fn306(m, h, i, d+31046, a+e)
	b = m.M
	m.G0 = a + c
	return j
}
func Fn1579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, d, g, e, h, i, j int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 51
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 68316
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = Fn306(m, h, i, d+31046, a+e)
	b = m.M
	m.G0 = a + c
	return j
}
func Fn1590(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, b, i, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == -1 {
		goto a
	}
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto c
	}
	Fn1410(m, l0+12)
	a = m.M
	return
a:
	return
c:
	h = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	if !(0 < i) {
		Fn224(m, b)
		a = m.M
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1621(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch g + 3 {
	case 0:
		goto b
	case 1:
		goto a
	default:
	}
	Fn1376(m, l0)
	a = m.M
	return
a:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto d
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	return
c:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if !(0 < k) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1645(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500184
		Fn1058(m, c+500188, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1653(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500304
		Fn1058(m, c+500308, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1655(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500064
		Fn1058(m, c+500068, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1664(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[35]))))
	if h == 3 {
	} else {
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500296
		Fn1058(m, c+500300, b+12)
		a = m.M
	}
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e < 0 {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		j = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		m.G0 = b + 16
		return
	}
}
func Fn1686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, d, g, b, h, i, j, k, l, n int32
	var o int64
	e = m.G0
	c = e - 32
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch f + -2 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(i)
	j = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j+8)<<32 | base.I64_extend_i32_u(l1)
	k = m.G1
	Fn214(m, c+12, k+30457, c+24)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	o = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	n = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
b:
	m.G0 = c + 32
	return
a:
	d = m.G1
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 204526
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1687(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, d, g, b, h, i, j, k, l, n int32
	var o int64
	e = m.G0
	c = e - 32
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch f + -2 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(i)
	j = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j+8)<<32 | base.I64_extend_i32_u(l1)
	k = m.G1
	Fn214(m, c+12, k+30572, c+24)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	o = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	n = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(n)
b:
	m.G0 = c + 32
	return
a:
	d = m.G1
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 204526
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1691(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 4, 76)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1700(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 4, 8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i int32
	var j, k, l, n int64
	d = m.G0
	b = d - 48
	m.G0 = b
	Fn973(m, b+8, l1, l3)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 1 {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
		if c == 2 {
			if l2 == 0 {
				i = 512
				*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(i)
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l2)))
				Fn973(m, l0, h, l4)
				a = m.M
			}
		} else {
			g = 0
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
		}
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		f = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	}
	m.G0 = b + 48
	return
}
func Fn1705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f int32
	var g, h, i, j int64
	d = m.G0
	b = d - 48
	m.G0 = b
	Fn963(m, b+8, l1, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if c == 0 {
			if l2 == 0 {
				*(*int64)(unsafe.Add(a, uint32(l0))) = 0
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l2)))
				Fn963(m, l0, f, l3)
				a = m.M
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 48
	return
}
func Fn1714(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 4, 72)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != -1 {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		o = Fn439(m, l1, l, n)
		a = m.M
		c = o
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		g = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(g+32)<<32 | base.I64_extend_i32_u(b+4)
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		k = Fn306(m, i, j, h+31138, b+8)
		a = m.M
		c = k
	}
	m.G0 = b + 16
	return c
}
func Fn1734(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		b = d
		for {
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
				}
			}
			i = f + -1
			if i != 0 {
				f = i
				b = b + 4
				continue
			}
			break
			break
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
	} else {
		m.Env.Free(m, d)
		a = m.M
	}
	return
}
func Fn1748(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 4, 80)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, c, g, h, i int32
	var j, k, l, n int64
	d = m.G0
	b = d - 48
	m.G0 = b
	Fn973(m, b+8, l1, l3)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 1 {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
		if c == 2 {
			if l2 == 0 {
				i = 512
				*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(i)
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l2)))
				Fn973(m, l0, h, l3)
				a = m.M
			}
		} else {
			g = 0
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
			*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c)
		}
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
		f = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	}
	m.G0 = b + 48
	return
}
func Fn1789(m *base.Module, l0 int32, l1 int32, l2 float64) {
	b := m.M
	var c, a, d int32
	var e float64
	c = m.G0
	a = c - 48
	m.G0 = a
	if base.F64_ne(l2, l2) != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+20)) = 24
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = -2147483577
		d = m.G1
		*(*int32)(unsafe.Add(b, uint32(a)+16)) = d + 41362
		Fn1267(m, l0, a+8, l1)
		b = m.M
	} else {
		e = m.Env.Round(m, base.F64_mul(base.F64_abs(base.F64_sub(l2, base.F64_trunc(l2))), float64(1e+06)))
		b = m.M
		Fn1790(m, l0, l1, base.I64_trunc_sat_f64_s(base.F64_floor(l2)), base.I32_trunc_sat_f64_u(e))
		b = m.M
	}
	m.G0 = a + 48
	return
}
func Fn1802(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != -1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < 0 {
		goto c
	}
	d = 2
d:
	switch d {
	case 0, 1:
		goto a
	case 2:
		goto e
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		m.Env.X_Py_Dealloc(m, b)
		a = m.M
		return
	}
a:
	return
b:
	Fn1261(m, l0)
	a = m.M
	goto a
e:
	if c == 0 {
		goto a
	}
	m.Env.Free(m, b)
	a = m.M
	return
c:
	d = c ^ -2147483648
	goto d
}
func Fn1816(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn2827(m, b+c, e, i, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1884(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 8, 16)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1889(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, j, b, k, g, h, i, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		f = e
		c = d
		for {
			j = m.G1
			b = *(*int32)(unsafe.Add(a, uint32(c)))
			k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
			if 0 < k {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
			i = f + -1
			if i != 0 {
				f = i
				c = c + 4
				continue
			}
			break
			break
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
	} else {
		m.Env.Free(m, d)
		a = m.M
	}
	return
}
func Fn1947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn1891(m, l0, d+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn2084(m, b+8, l1, f)
		a = m.M
		Fn1261(m, l0)
		a = m.M
		g = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
	}
	m.G0 = b + 48
	return
}
func Fn1962(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 8, 72)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn1973(m *base.Module, l0 int32) {
	a := m.M
	var c, d, h, e, i, j, k, b, l, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	d = c << 3
	if d+c == -17 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.Env.Free(m, h-d+-8)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
		goto a
	}
	switch e {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	return
d:
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	if 0 < l {
		goto e
	}
	Fn224(m, b)
	a = m.M
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, j)
	a = m.M
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, e, f, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != -2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= d {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
a:
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1&255 == 0 {
		goto c
	}
	f = m.Env.PyUnicode_FromStringAndSize(m, b, e)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = Fn1970(m, b, e)
	a = m.M
	c = i
	goto a
}
func Fn2001(m *base.Module, l0 int32) {
	a := m.M
	var h, c, d, e, b, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(h) < 2 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		d = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if b == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn2035(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, d, k, c, e, f, l, n, g int32
	var o, p, q, r, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	Fn297(m, b+8, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch j {
	case 0:
		goto b
	default:
	case 2:
		g = 0
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	d = m.G1
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 206377
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	e = m.G2
	h = 32
	f = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(e+28)<<(uint(h)%64) | base.I64_extend_i32_u(c+f)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e+f)<<(uint(h)%64) | base.I64_extend_i32_u(c)
	l = m.G1
	Fn217(m, l+3518, c+16, d+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return g
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = n
	goto a
}
func Fn2036(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, d, k, c, e, f, l, n, g int32
	var o, p, q, r, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	Fn297(m, b+8, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch j {
	case 0:
		goto b
	default:
	case 2:
		g = 0
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	d = m.G1
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 206343
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	e = m.G2
	h = 32
	f = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(e+28)<<(uint(h)%64) | base.I64_extend_i32_u(c+f)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(e+f)<<(uint(h)%64) | base.I64_extend_i32_u(c)
	l = m.G1
	Fn217(m, l+3518, c+16, d+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return g
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = n
	goto a
}
func Fn2039(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, c, d, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == -2 {
		goto a
	}
	if g != -1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == 0 {
		m.Env.X_Py_Dealloc(m, c)
		a = m.M
		return
	}
a:
	return
d:
	Fn1261(m, l0)
	a = m.M
	goto a
}
func Fn2043(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513884
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+513264, f+299, b+41811, 17, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn2053(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, b, j, k, d, l, c, f, g, n, o int32
	var h, p int64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	k = Fn473(m, l1, b+12)
	a = m.M
	if k == e {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 32
		return
	}
	d = m.G1
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	f = m.G2
	h = 32
	g = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(f+28)<<(uint(h)%64) | base.I64_extend_i32_u(c+g)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(c)
	n = m.G1
	Fn217(m, n+3518, c+16, d+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2056(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, c, e, h, i, j, f int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	c = m.G1
	e = l1 & 255
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+491156+e))))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c+601072+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(a)
	Fn975(m, l0, c+2718, a+f)
	b = m.M
	m.G0 = a + d
	return
}
func Fn2058(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, b, j, k, d, l, c, f, g, n, o int32
	var h, p int64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	k = Fn474(m, l1, b+12)
	a = m.M
	if k == e {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 32
		return
	}
	d = m.G1
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	f = m.G2
	h = 32
	g = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(f+28)<<(uint(h)%64) | base.I64_extend_i32_u(c+g)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(c)
	n = m.G1
	Fn217(m, n+3518, c+16, d+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2064(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, c, e, h, i, j, f int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	c = m.G1
	e = l1 & 255
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+491116+e))))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c+600912+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(a)
	Fn975(m, l0, c+2742, a+f)
	b = m.M
	m.G0 = a + d
	return
}
func Fn2071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, g, c, r, d, s, b, h, o, i, p, t, q, j, k int32
	var u, v, w, x, y, e, z, l, A, B int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = n - f
	c = base.I32_div_u_s(g, int32(72))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(r-d) {
		goto c
	}
	s = m.G0
	b = s - 16
	m.G0 = b
	h = c + d
	if uint32(c) <= uint32(h) {
		goto d
	}
	o = 0
	Fn257(m, o, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + c
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.Env.Free(m, B)
	a = m.M
e:
	return
b:
	if g == 0 {
		l = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, z+e*72, f, g)
	l = e
	goto a
c:
	if n == f {
		l = d
		goto a
	}
	e = d
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = y
	goto b
d:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = p << 1
	if uint32(h) < uint32(q) {
		goto g
	}
	j = h
h:
	if uint32(j) < uint32(i) {
		goto i
	}
	k = j
j:
	Fn259(m, b+i, p, t, k, 8, 72)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u != 1 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	j = q
	goto h
i:
	k = i
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	m.G0 = b + 16
	goto f
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, c, h, d int32
	var i, j, k, l int64
	e = m.G0
	b = e - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
b:
	Fn297(m, b+40, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 2 {
		goto c
	}
	d = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 80
	return
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = l
	d = c
	goto d
c:
	Fn2388(m, b, l2, b+40)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == -1 {
		goto b
	}
	goto a
	goto a
}
func Fn2082(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511916
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+510056, f+300, b+41855, 17, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn2091(m *base.Module, l0 int32) {
	a := m.M
	var q, g, b, d, h, i, r, c, j, s, k, l, e, f, t, u int32
	var v, w, x, n, o, p, y int32
	var z, A int64
	q = m.G0
	g = 16
	b = q - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	d = b + 4
	h = 10
	i = 1
	r = m.G0
	c = r - g
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = 8
	l = j << 1
	if uint32(h) < uint32(l) {
		e = l
	} else {
		e = h
	}
	if uint32(e) < uint32(k) {
		f = k
	} else {
		f = e
	}
	Fn259(m, c+4, j, s, f, i, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 1 {
		w = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(d))) = f
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
		m.G0 = c + 16
		z = *(*int64)(unsafe.Add(a, uint32(b)+4))
		*(*int64)(unsafe.Add(a, uint32(l0))) = z
		x = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		o = x + n
		p = m.G1
		A = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
		*(*int64)(unsafe.Add(a, uint32(o))) = A
		y = int32(*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[38]))))
		*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(y)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n + 10
		m.G0 = b + 16
		return
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2094(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, d, g, b, h, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, f)
	a = m.M
b:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(c) < 2 {
		goto a
	}
	switch c + -2 {
	default:
	case 1:
		goto c
	}
	d = m.G1
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 474617
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 595524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.Env.Free(m, j)
	a = m.M
	goto a
}
func Fn2101(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	if h != 2 {
		Fn2102(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn2153(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, d, e int32
	f = m.G0
	b = f - 96
	m.G0 = b
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c != 0 {
		d = b + 80
		Fn2183(m, d, l1)
		a = m.M
		e = b + 8
		Fn2184(m, e, d)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 2147483711
		base.MemoryCopy(m, c, e, int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = b + 96
		return
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e int32
	var f, g, h, i, j int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn1873(m, l0, d+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
	} else {
		Fn2231(m, b+8, l1, l2)
		a = m.M
		Fn1261(m, l0)
		a = m.M
		f = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		g = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	m.G0 = b + 48
	return
}
func Fn2225(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, c, e, h, i, j, f int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	c = m.G1
	e = l1 & 255
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+490836+e))))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c+599792+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(a)
	Fn975(m, l0, c+2718, a+f)
	b = m.M
	m.G0 = a + d
	return
}
func Fn2228(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, c, e, h, i, j, f int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	c = m.G1
	e = l1 & 255
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+490796+e))))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c+599632+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(a)
	Fn975(m, l0, c+2742, a+f)
	b = m.M
	m.G0 = a + d
	return
}
func Fn2236(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 511916
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+303, d+304, d+11, b+39091, e, a+4, b+41855, 17, b+41631, 28, 248)
	c = m.M
	m.G0 = a + f
	return
}
func Fn2248(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, d, f, l, b, g, h, n int32
	var i, j, o, p int64
	k = m.G0
	c = k - 32
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	e = m.Wasi_snapshot_preview1.Random_get(m, c+8, int32(16))
	a = m.M
	if e == 0 {
		o = *(*int64)(unsafe.Add(a, uint32(c)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		p = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = c + 32
		return
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(e)
	d = m.G1
	f = 30
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 475543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 595816
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + f
	g = m.G2
	j = 32
	h = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(g+28)<<(uint(j)%64) | base.I64_extend_i32_u(b+h)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(g+h)<<(uint(j)%64) | base.I64_extend_i32_u(b)
	n = m.G1
	Fn217(m, n+3518, b+16, d+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2251(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 4
	Fn3691(m, b+c, e, j, d, g, g)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 1 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2258(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 513884
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+307, d+308, d+11, b+39091, e, a+4, b+41811, 17, b+41631, 28, 216)
	c = m.M
	m.G0 = a + f
	return
}
func Fn2259(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510752
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 510672
	f = m.G2
	Fn196(m, l0, b+510688, f+309, b+41797, 14, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn2263(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, h, i, d int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	b = m.G1
	h = m.G36
	i = *(*int32)(unsafe.Add(c, uint32(h)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 512968
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	d = m.G2
	Fn230(m, l0, i, d+143, d+144, d+11, b+38637, e, a+4, b+41970, 18, b+41631, 28, 40)
	c = m.M
	m.G0 = a + f
	return
}
func Fn2266(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510752
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 510672
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+310, d+311, d+11, b+39091, e, a+4, b+41797, 14, b+41631, 28, 32)
	c = m.M
	m.G0 = a + f
	return
}
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d int32
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		d = 1
		goto a
	}
	c = m.Env.Malloc(m, l2)
	a = m.M
	if c == 0 {
		goto c
	}
	if l2 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, l2)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2147483711
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, d, e int32
	var f, g, h, i, j int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2216(m, l0, d+8, l2, l3, l4)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
	} else {
		Fn2342(m, b+8, l1, l2, l3)
		a = m.M
		Fn1261(m, l0)
		a = m.M
		f = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		g = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	m.G0 = b + 48
	return
}
func Fn2356(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, c, e, h, i, j, f int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	c = m.G1
	e = l1 & 255
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+491076+e))))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c+600752+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(a)
	Fn975(m, l0, c+2718, a+f)
	b = m.M
	m.G0 = a + d
	return
}
func Fn2358(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, c, e, h, i, j, f int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	c = m.G1
	e = l1 & 255
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+491036+e))))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c+600592+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(a)
	Fn975(m, l0, c+2742, a+f)
	b = m.M
	m.G0 = a + d
	return
}
func Fn2374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, h, b, i, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == -1 {
		goto a
	}
	switch c {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
a:
	return
c:
	h = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	if 0 < i {
		goto d
	}
	Fn224(m, b)
	a = m.M
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.Env.Free(m, g)
	a = m.M
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn2377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, h, b, i, d, e int32
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == -1 {
		goto a
	}
	switch c {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
a:
	return
c:
	h = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	if 0 < i {
		goto d
	}
	Fn224(m, b)
	a = m.M
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.Env.Free(m, g)
	a = m.M
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn2380(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, f, g, d, h, i, l, b, n, j, o, p int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if uint32(e) < 17 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < 0 {
		goto b
	}
	g = f
a:
	Fn2379(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(g))%32))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == -1 {
		goto c
	}
	if d != 0 {
		goto d
	}
	h = m.G1
	Fn217(m, h+202154, 35, h+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2748(m, p, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.G1
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 202154
	n = m.G2
	j = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+j)<<32 | base.I64_extend_i32_u(b)
	o = m.G1
	Fn217(m, o+3861, b+j, i+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
}
func Fn2385(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, g, d, h, e, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 4294967293 < uint32(b) {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		if c == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
			m.Env.Free(m, f+(c^-1)<<2&-8)
			a = m.M
		}
		if b == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
			m.Env.Free(m, g)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if h == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if i == 0 {
		} else {
			m.Env.Free(m, e)
			a = m.M
		}
	}
	return
}
func Fn2387(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 4, 20)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, d, f, g, b, h int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2452(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510348
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+514888, f+314, b+41828, 27, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn2454(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 510348
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+315, d+316, d+11, b+39091, e, a+4, b+41828, 27, b+41631, 28, 232)
	c = m.M
	m.G0 = a + f
	return
}
func Fn2491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = -1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2147483711
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn2512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn1876(m, l0, d+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		Fn2084(m, b+8, l1, f)
		a = m.M
		Fn1261(m, l0)
		a = m.M
		g = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
	}
	m.G0 = b + 48
	return
}
func Fn2537(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, c, e, h, i, j, f int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	c = m.G1
	e = l1 & 255
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+491396+e))))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c+602032+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(a)
	Fn975(m, l0, c+2718, a+f)
	b = m.M
	m.G0 = a + d
	return
}
func Fn2538(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, d, a, c, e, h, i, j, f int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	c = m.G1
	e = l1 & 255
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c+491356+e))))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	i = *(*int32)(unsafe.Add(b, uint32(c+601872+e<<2)))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(a)
	Fn975(m, l0, c+2742, a+f)
	b = m.M
	m.G0 = a + d
	return
}
func Fn2549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, d, k, e, f, g, h, c, i int32
	var l, n, o, p int64
	j = m.G0
	b = j - 48
	m.G0 = b
	Fn1033(m, b+8, l1+40)
	a = m.M
	d = 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != d {
		e = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if e != 0 {
			c = e
		} else {
			f = m.G15
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < g {
				c = f
			} else {
				h = m.G15
				*(*int32)(unsafe.Add(a, uint32(h))) = g + 1
				c = h
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		i = 0
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		i = d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 48
	return
}
func Fn2557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, h, e, f, g, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if b == 0 {
		e = m.G15
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < f {
			c = e
		} else {
			g = m.G15
			*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
			c = g
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741824 <= d {
			c = b
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
			h = *(*int32)(unsafe.Add(a, uint32(l1)+60))
			c = h
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
}
func Fn2566(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, j, k, l, f, n, o, c, p, g, d, h int32
	i = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if b <= -1 {
		o = m.G0
		c = o - 16
		m.G0 = c
		if b != -1 {
			h = m.G1
			Fn217(m, h+205496, 125, h+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			p = m.G2
			g = 8
			d = m.G1
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(p+g)<<32 | base.I64_extend_i32_u(d+525876)
			Fn217(m, d+3861, c+g, d+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = b + 1
		j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))))
		if j == 0 {
			f = b
		} else {
			k = m.G1
			Fn186(m)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
			f = l + -1
		}
		n = m.G1
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = f
		return 1
	}
}
func Fn2567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, f, e, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(b) < uint32(d) {
		goto b
	}
	if b == d {
		goto a
	}
c:
	h = m.G1
	Fn2785(m, c, d, 0, b, h+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = m.Env.PyUnicode_FromStringAndSize(m, c, b)
	a = m.M
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	return
b:
	f = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if f <= -65 {
		goto c
	}
	goto a
d:
	g = m.G1
	Fn167(m, g+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, g, o, p, h, b, d, c, x, k, l, q, y, z, e, f int32
	var A, B, i, j, C, D, r, E, s, F, t, u, v, n int32
	w = m.G0
	g = w - 16
	m.G0 = g
	o = 8
	p = g + o
	h = l1 + o
	b = *(*int32)(unsafe.Add(a, uint32(h)+24))
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if c == 0 {
		goto a
	}
	if uint32(c) < uint32(b) {
		goto e
	}
	if b == c {
		goto a
	}
f:
	D = m.G1
	Fn258(m, d, b, c, b, D+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = m.Env.PyUnicode_FromStringAndSize(m, E, r)
	a = m.M
	if s != 0 {
		n = s
		goto b
	}
	F = m.G1
	Fn167(m, F+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = 1
	l = 0
	if uint32(b-c) < 3 {
		i = k
		j = l
		goto c
	}
	q = d + c
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if (y^12090|(z^47))&65535 != 0 {
		i = k
		j = l
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+36))
	f = c + 3
	if uint32(e) <= uint32(f) {
		i = k
		j = l
		goto c
	}
	if uint32(b) < uint32(e) {
		goto d
	}
	if f == 0 {
		goto i
	}
	A = int32(*(*int8)(unsafe.Add(a, uint32(d+f))))
	if A <= -65 {
		goto d
	}
i:
	if e == b {
		goto j
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(d+e))))
	if B <= -65 {
		goto d
	}
j:
	i = d + f
	j = e - f
c:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	goto g
e:
	x = int32(*(*int8)(unsafe.Add(a, uint32(d+c))))
	if x < -64 {
		goto f
	}
	goto a
d:
	C = m.G1
	Fn258(m, d, b, f, e, C+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	m.G0 = g + 16
	return
h:
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		n = t
		goto b
	}
	v = m.G15
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	n = v
	goto b
}
func Fn2570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, g, p, q, h, b, c, d, x, n, i, y, z, e, A, j int32
	var B, f, C, D, k, l, E, F, G, r, H, s, I, t, u, v int32
	var o int32
	w = m.G0
	g = w - 16
	m.G0 = g
	p = 8
	q = g + p
	h = l1 + p
	b = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(b) {
		goto f
	}
	if b == d {
		goto c
	}
g:
	G = m.G1
	Fn258(m, c, b, d, b, G+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = m.Env.PyUnicode_FromStringAndSize(m, r, H)
	a = m.M
	if s != 0 {
		o = s
		goto d
	}
	I = m.G1
	Fn167(m, I+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 0
	if 3 <= uint32(b-d) {
		goto j
	}
	k = d
	l = n
a:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	goto h
f:
	x = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if x < -64 {
		goto g
	}
	goto c
b:
	F = m.G1
	Fn258(m, c, b, j, f, F+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	E = m.G1
	Fn234(m, e, b, E+596152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = c + d
	y = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if (y^12090|(z^47))&65535 != 0 {
		k = i
		l = n
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if e == b {
		k = i
		l = n
		goto a
	}
	if uint32(b) <= uint32(e) {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+e))))
	if A != 58 {
		k = i
		l = n
		goto a
	}
	j = e + 1
	B = *(*int32)(unsafe.Add(a, uint32(h)+40))
	f = B + -1
	if uint32(f) <= uint32(e) {
		goto b
	}
	if uint32(b) < uint32(f) {
		goto b
	}
	if j == b {
		goto e
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(c+j))))
	if C < -64 {
		goto b
	}
	if f == b {
		goto e
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if D <= -65 {
		goto b
	}
e:
	k = f - j
	l = c + j
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	m.G0 = g + 16
	return
i:
	t = m.G15
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		o = t
		goto d
	}
	v = m.G15
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	o = v
	goto d
}
func Fn2576(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, e, v, w, l, n, h, b, c, i, x, y, z, A, B, o int32
	var C, j, D, E, F, d, f, g, G, H, I, p, q, J, r, s int32
	var t, k int32
	u = m.G0
	e = u - 16
	m.G0 = e
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	if v != 1 {
		goto f
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+38)))
	p = w
g:
	q = m.Env.PyLong_FromLong(m, p&65535)
	a = m.M
	if q != 0 {
		k = q
		goto c
	}
	J = m.G1
	Fn167(m, J+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	m.G0 = e + 16
	return
h:
	r = m.G15
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < s {
		k = r
		goto c
	}
	t = m.G15
	*(*int32)(unsafe.Add(a, uint32(t))) = s + 1
	k = t
	goto c
f:
	l = 8
	n = e + l
	h = l1 + l
	b = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if b == 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(b) < uint32(i) {
		goto i
	}
	if b == i {
		goto d
	}
j:
	G = m.G1
	Fn258(m, c, i, 0, b, G+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if H&1 == 0 {
		goto h
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	p = I
	goto g
b:
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(f)
	goto k
e:
	f = 1
	g = 80
	goto b
a:
	f = 0
	g = d
	goto b
d:
	switch b + -2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
		d = b
		goto a
	}
i:
	x = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if x < -64 {
		goto j
	}
	goto d
m:
	o = 1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = c + 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if (C^29559|(D^115))&65535 != 0 {
		goto p
	}
	f = o
	g = 443
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if A^1886680168|(B^115) != 0 {
		d = b
		goto a
	}
	f = 1
	g = 443
	goto b
l:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if z == 29559 {
		goto e
	}
	d = b
	goto a
n:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != 1886680168 {
		d = b
		goto a
	}
	goto e
p:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if (E^29798|(F^112))&65535 != 0 {
		d = j
		goto a
	}
	f = o
	g = 21
	goto b
}
func Fn2578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, l, n, b, y, z, g, j, c, A, B, o, h, i, e int32
	var d, C, D, p, q, E, r, s, F, G, t, H, u, v, w, k int32
	x = m.G0
	f = x - 16
	m.G0 = f
	l = 8
	n = f + l
	b = l1 + l
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 1 {
		goto g
	}
	o = l1 + 12
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(e) < uint32(d) {
		goto a
	}
	if uint32(h) < uint32(e) {
		goto a
	}
	if d == h {
		goto e
	}
	if d == 0 {
		goto i
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(i+d))))
	if C <= -65 {
		goto a
	}
i:
	if e == h {
		goto e
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(i+e))))
	if D <= -65 {
		goto a
	}
e:
	p = e - d
	q = i + d
j:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch s {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
b:
	t = m.Env.PyUnicode_FromStringAndSize(m, r, s)
	a = m.M
	if t != 0 {
		k = t
		goto c
	}
	H = m.G1
	Fn167(m, H+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	E = m.G1
	Fn258(m, i, h, d, e, E+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != 0 {
		o = l1 + 20
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto d
	}
	if uint32(c) < uint32(g) {
		goto l
	}
	if g == c {
		goto d
	}
m:
	B = m.G1
	Fn258(m, j, g, c, g, B+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = g - c
	q = j + c
	goto j
l:
	A = int32(*(*int8)(unsafe.Add(a, uint32(j+c))))
	if A < -64 {
		goto m
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	m.G0 = f + 16
	return
f:
	u = m.G15
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		k = u
		goto c
	}
	w = m.G15
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	k = w
	goto c
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F != 47 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if G != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn2579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, g, k, l, e, t, u, b, c, d, v, w, x, f, y, z int32
	var A, h, i, n, B, o, C, p, q, r, j int32
	s = m.G0
	g = s - 16
	m.G0 = g
	k = 8
	l = g + k
	e = l1 + k
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == 1 {
		goto f
	}
	h = 0
	i = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if n == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = m.Env.PyUnicode_FromStringAndSize(m, n, B)
	a = m.M
	if o != 0 {
		j = o
		goto b
	}
	C = m.G1
	Fn167(m, C+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = u + 1
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != 0 {
		goto h
	}
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(c) {
		goto i
	}
	if c == b {
		goto c
	}
j:
	x = m.G1
	Fn258(m, d, c, b, c, x+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(f) < uint32(b) {
		goto a
	}
	if uint32(c) < uint32(f) {
		goto a
	}
	if c == b {
		goto e
	}
	if b == 0 {
		goto k
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+b))))
	if y <= -65 {
		goto a
	}
k:
	if f == c {
		goto e
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(d+f))))
	if z <= -65 {
		goto a
	}
e:
	h = d + b
	i = f - b
	goto d
c:
	h = d + b
	i = c - b
	goto d
i:
	w = int32(*(*int8)(unsafe.Add(a, uint32(d+b))))
	if w < -64 {
		goto j
	}
	goto c
a:
	A = m.G1
	Fn258(m, d, c, b, f, A+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.G0 = g + 16
	return
g:
	p = m.G15
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		j = p
		goto b
	}
	r = m.G15
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	j = r
	goto b
}
func Fn2595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, i, q, c, j, k, l, r, n, o, p int32
	var s, t int64
	d = l0
	f = l0 + 8
	h = 0
	b = d
	e = f
	g = h
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(q) <= uint32(i) {
		goto c
	}
	s = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	c = g
d:
	j = l0 + c
	t = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = t
	if c != 0 {
		goto e
	}
	n = l0
f:
	*(*int64)(unsafe.Add(a, uint32(n))) = s<<32 | base.I64_extend_i32_u(i)
c:
	o = 8
	p = e + o
	if p != l0+l1<<3 {
		d = e
		f = p
		h = g + o
		b = d
		e = f
		g = h
		goto b
	}
	return
a:
	n = l + 8
	goto f
e:
	k = c + -8
	l = k + l0
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(i) < uint32(r) {
		c = k
		goto d
	}
	goto a
	goto a
}
func Fn2619(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn259(m, b+c, e, i, d, 4, 40)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2620(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, i, j, k, l, f, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g < 1 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+4)))
				m.Env.Free(m, h)
				a = m.M
			}
			i = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if i < 1 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(b+16)))
				m.Env.Free(m, j)
				a = m.M
			}
			k = *(*int32)(unsafe.Add(a, uint32(b+24)))
			if k < 1 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b+28)))
				m.Env.Free(m, l)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 40
				continue
			}
			break
			break
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn2627(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, e, h, f, i int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if h != 2 {
		Fn3062(m, b+4)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if i == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, n, g, c, o, p, af, ag, ah, q, r, s, G, H int32
	var I, J, K, L, h, i, d, t, u, ai, aj, ak, v, w, x, N int32
	var O, P, Q, R, S, j, k, e, y, z, al, am, an, A, B, C int32
	var T, U, V, W, X, Y, D, E, F, Z, aa, ab, ac, ad, ae int32
	if uint32(l3) < 8 {
		D = l0
		E = l1
		F = l2
	} else {
		b = int32(uint32(l3) >> 3)
		l = b << 4
		f = l0 + l
		n = b * 28
		g = l0 + n
		if uint32(b) < 8 {
			q = l0
			r = f
			s = g
		} else {
			c = int32(uint32(b) >> 3)
			o = c << 4
			p = c * 28
			af = Fn2650(m, l0, l0+o, l0+p, c)
			a = m.M
			ag = Fn2650(m, f, f+o, f+p, c)
			a = m.M
			ah = Fn2650(m, g, g+o, g+p, c)
			a = m.M
			q = af
			r = ag
			s = ah
		}
		G = *(*int32)(unsafe.Add(a, uint32(q)))
		H = *(*int32)(unsafe.Add(a, uint32(r)))
		I = base.B2i32(uint32(G) < uint32(H))
		J = *(*int32)(unsafe.Add(a, uint32(s)))
		if I^base.B2i32(uint32(H) < uint32(J)) != 0 {
			K = s
		} else {
			K = r
		}
		if I^base.B2i32(uint32(G) < uint32(J)) != 0 {
			L = q
		} else {
			L = K
		}
		h = l1 + l
		i = l1 + n
		if uint32(b) < 8 {
			v = l1
			w = h
			x = i
		} else {
			d = int32(uint32(b) >> 3)
			t = d << 4
			u = d * 28
			ai = Fn2650(m, l1, l1+t, l1+u, d)
			a = m.M
			aj = Fn2650(m, h, h+t, h+u, d)
			a = m.M
			ak = Fn2650(m, i, i+t, i+u, d)
			a = m.M
			v = ai
			w = aj
			x = ak
		}
		N = *(*int32)(unsafe.Add(a, uint32(v)))
		O = *(*int32)(unsafe.Add(a, uint32(w)))
		P = base.B2i32(uint32(N) < uint32(O))
		Q = *(*int32)(unsafe.Add(a, uint32(x)))
		if P^base.B2i32(uint32(O) < uint32(Q)) != 0 {
			R = x
		} else {
			R = w
		}
		if P^base.B2i32(uint32(N) < uint32(Q)) != 0 {
			S = v
		} else {
			S = R
		}
		j = l2 + l
		k = l2 + n
		if uint32(b) < 8 {
			A = l2
			B = j
			C = k
		} else {
			e = int32(uint32(b) >> 3)
			y = e << 4
			z = e * 28
			al = Fn2650(m, l2, l2+y, l2+z, e)
			a = m.M
			am = Fn2650(m, j, j+y, j+z, e)
			a = m.M
			an = Fn2650(m, k, k+y, k+z, e)
			a = m.M
			A = al
			B = am
			C = an
		}
		T = *(*int32)(unsafe.Add(a, uint32(A)))
		U = *(*int32)(unsafe.Add(a, uint32(B)))
		V = base.B2i32(uint32(T) < uint32(U))
		W = *(*int32)(unsafe.Add(a, uint32(C)))
		if V^base.B2i32(uint32(U) < uint32(W)) != 0 {
			X = C
		} else {
			X = B
		}
		if V^base.B2i32(uint32(T) < uint32(W)) != 0 {
			Y = A
		} else {
			Y = X
		}
		D = L
		E = S
		F = Y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = base.B2i32(uint32(Z) < uint32(aa))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab^base.B2i32(uint32(aa) < uint32(ac)) != 0 {
		ad = F
	} else {
		ad = E
	}
	if ab^base.B2i32(uint32(Z) < uint32(ac)) != 0 {
		ae = D
	} else {
		ae = ad
	}
	return ae
}
func Fn2653(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 4
	Fn2655(m, b+c, e, j, d, g, g)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 1 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2654(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn2655(m, b+c, e, i, d, 4, 12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, h, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
	} else {
		m.T0[d].(func(*base.Module, int32))(m, l0+(b+-1)&-8+8)
		a = m.M
	}
	if l0 == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
		if e != 1 {
		} else {
			f = 4
			if uint32(f) < uint32(b) {
				c = b
			} else {
				c = f
			}
			h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			g = 0
			if (c+h+7)&(g-c) == g {
			} else {
				m.Env.Free(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn2669(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn2655(m, b+c, e, i, d, 4, 8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2670(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, h, i, f, j, k, l, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if h == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b+4)))
				m.Env.Free(m, i)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 12
				continue
			}
			break
			break
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		m.Env.Free(m, l)
		a = m.M
	}
	if l0 == -1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + -1
		if g != 1 {
		} else {
			m.Env.Free(m, l0)
			a = m.M
		}
	}
	return
}
func Fn2671(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var h, e, b, c, a, d, f, i int32
	h = m.G0
	e = 16
	b = h - e
	m.G0 = b
	*(*int32)(unsafe.Add(g, uint32(b)+12)) = l0 + 258
	c = m.G2
	a = m.G1
	d = 5
	f = c + 271
	i = Fn900(m, l1, a+69275, 14, a+69263, 7, l0, c+324, a+69246, d, l0+256, f, a+69270, d, l0+257, f, a+69289, d, b+12, c+272)
	g = m.M
	m.G0 = b + e
	return i
}
func Fn2690(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var i, d, b, c, a, e, f, g, j int32
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(h, uint32(b)+12)) = l0 + 20
	c = m.G2
	a = m.G1
	e = 9
	f = 8
	g = 12
	j = Fn900(m, l1, a+208779, e, a+208788, f, l0+g, c+327, a+208796, 7, l0, c+333, a+208803, f, l0+d, c+39, a+208811, e, b+g, c+113)
	h = m.M
	m.G0 = b + d
	return j
}
func Fn2713(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var h, a, d, f, g, i, e, j, b int32
	h = m.G0
	a = h - 16
	m.G0 = a
	if uint32(l1) <= uint32(l0) {
		j = m.Env.Calloc(m, l0, int32(1))
		c = m.M
		b = j
	} else {
		d = 0
		*(*int32)(unsafe.Add(c, uint32(a)+12)) = d
		f = 4
		if uint32(f) < uint32(l1) {
			g = l1
		} else {
			g = f
		}
		i = m.Env.Posix_memalign(m, a+12, g, l0)
		c = m.M
		if i != 0 {
			b = d
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(a)+12))
			if e == 0 {
				b = d
			} else {
				if l0 == 0 {
				} else {
					base.MemoryFill(m, e, int32(0), l0)
				}
				b = e
			}
		}
	}
	m.G0 = a + 16
	return b
}
func Fn2716(m *base.Module, l0 int32) {
	a := m.M
	var c, t, b, e, u, i, f, j, v, w, x, y, g, k, l, d int32
	var h, n, o, p, q, r, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = m.G0
	b = t - 16
	m.G0 = b
	e = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = c << 1
	if uint32(e) < uint32(i) {
		goto b
	}
	f = e
c:
	j = 4
	Fn2655(m, b+e, c, u, f, j, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, w, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(g) <= uint32(c-k) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = c - g
	h = k - d
	if uint32(d) <= uint32(h) {
		goto f
	}
	if uint32(h) <= uint32(l-c) {
		goto g
	}
f:
	n = l - d
	o = d << 2
	if o == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 2
	base.MemoryCopy(m, p+n<<(uint(q)%32), p+g<<(uint(q)%32), o)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	return
b:
	f = i
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	m.G0 = b + 16
	goto e
a:
	return
g:
	r = h << 2
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+c<<2, s, r)
	goto a
}
func Fn2717(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, c, b, d, g, h, f, i, k, l int32
	var n, o, p int64
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	base.MemoryFill(m, l0, e, int32(256))
	b = e
	d = e
a:
	g = l1 + int32(uint32(b)>>3)&16
	n = *(*int64)(unsafe.Add(a, uint32(g)))
	o = *(*int64)(unsafe.Add(a, uint32(g)+8))
	m.Env.X__lshrti3(m, c, n, o, b&127)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	if p&1 == 0 {
		f = d
		goto b
	}
	h = 255
	if d&h == h {
		goto c
	}
	f = d + 1
b:
	*(*uint8)(unsafe.Add(a, uint32(l0+1+b))) = uint8(f)
	i = b + 1
	if i != 255 {
		b = i
		d = f
		goto a
	}
	m.G0 = c + 16
	return
c:
	k = m.G1
	l = m.G1
	Fn296(m, l+76355, 43, k+520072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2719(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, l, f, g, c, h, d, i, n, j, o, p int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	g = l2 + l1
	if uint32(g) < uint32(f) {
		c = f
	} else {
		c = g
	}
	h = 4
	if uint32(h) < uint32(c) {
		d = c
	} else {
		d = h
	}
	i = 4
	Fn2655(m, b+4, e, l, d, i, i)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 1 {
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
		m.G0 = b + 16
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, j, o)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2728(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 1
	Fn2655(m, b+c, e, j, d, g, 9)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != g {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2729(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn2655(m, b+c, e, i, d, 4, 20)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, c, f, b, g, E, aa, j, ab, ac, F, G, d, l, n, o int32
	var h, p, q, r, ad, H, s, I, t, J, K, ae, af, ag, L, u int32
	var N, O, ah, ai, P, aj, k, ak, al, Q, R, e, v, w, x, i int32
	var y, z, A, am, S, B, T, C, U, V, an, ao, ap, W, D, X int32
	var Y, aq, ar int32
	var as, at, au, av, aw, ax int64
	Z = m.G0
	c = Z - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+784))
	b = l1 + 436
	g = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(E) <= uint32(g) {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = aa + g*20
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ab != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = 0
	l = F
	o = F * 9
	p = G
	r = G
	d = l
	n = o
	h = p
	q = r
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != ad {
		goto f
	}
	Fn2728(m, l1+448)
	a = m.M
f:
	H = 1
	s = d + H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = I + n
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(q)
	J = 0
	*(*int32)(unsafe.Add(a, uint32(t+5))) = J
	*(*int32)(unsafe.Add(a, uint32(t+H))) = 1
	if h == J {
		goto g
	}
	if uint32(d) < uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I+h*9)+5)) = d
i:
	L = 255
	u = q&L + 1
	if u&L == u {
		l = s
		o = n + 9
		p = d
		r = u
		d = l
		n = o
		h = p
		q = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai == -1 {
		goto j
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
a:
	m.G0 = c + 32
	return
b:
	ah = m.G1
	Fn234(m, g, E, ah+520840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G1
	Fn2632(m, j+4, O+68985, 55, O+520856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G1
	Fn2632(m, j, N+69012, 65, N+520872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ag+g*20))) = d
	goto i
h:
	af = m.G1
	Fn234(m, h, s, af+520888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g) < uint32(K) {
		goto k
	}
	ae = m.G1
	Fn234(m, g, K, ae+520904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(P) <= uint32(f) {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = aj + f*20
	ak = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ak != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if al != 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = 0
	v = Q
	x = Q * 9
	y = R
	A = R
	e = v
	w = x
	i = y
	z = A
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != am {
		goto p
	}
	Fn2728(m, l1+448)
	a = m.M
p:
	S = 1
	B = e + S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	T = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = T + w
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(z)
	U = 0
	*(*int32)(unsafe.Add(a, uint32(C+5))) = U
	*(*int32)(unsafe.Add(a, uint32(C+S))) = 1
	if i == U {
		goto q
	}
	if uint32(e) < uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T+i*9)+5)) = e
s:
	W = 255
	D = z&W + 1
	if D&W == D {
		v = B
		x = w + 9
		y = e
		A = D
		e = v
		w = x
		i = y
		z = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == -1 {
		goto t
	}
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto a
l:
	aq = m.G1
	Fn234(m, f, P, aq+520840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Y = m.G1
	Fn2632(m, k+4, Y+68985, 55, Y+520856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	X = m.G1
	Fn2632(m, k, X+69012, 65, X+520872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ap+f*20))) = e
	goto s
r:
	ao = m.G1
	Fn234(m, i, B, ao+520888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(f) < uint32(V) {
		goto u
	}
	an = m.G1
	Fn234(m, f, V, an+520904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn2749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, f, k, g, d, h, e, l, i, n, o int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = f << 1
		if uint32(c) < uint32(g) {
			d = g
		} else {
			d = c
		}
		h = 8
		if uint32(h) < uint32(d) {
			e = d
		} else {
			e = h
		}
		Fn2750(m, b+4, f, k, e)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l != 1 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
			m.G0 = b + 16
			return
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if i == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, i, n)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, b, c, d, e, f, g int32
	if -1 < l3 {
		if l1 == 0 {
			i = m.Env.Malloc(m, l3)
			a = m.M
			b = i
		} else {
			h = m.Env.Realloc(m, l2, l3)
			a = m.M
			b = h
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			d = 0
		} else {
			c = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			d = c
		}
		e = d
		f = 8
		g = l3
	} else {
		e = 1
		f = 4
		g = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
}
func Fn2758(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, f, c, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d << 1
	f = 8
	if uint32(f) < uint32(e) {
		c = e
	} else {
		c = f
	}
	Fn2750(m, b+4, d, i, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, b, h, e, i, j, c, k int32
	var f int64
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	h = m.G2
	f = base.I64_extend_i32_u(h+d) << 32
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	i = m.G1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 33208
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, d, p, c, f, j, k, q, l, g, n, h, r, s, t int32
	var u, v, e, w, i, x, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(o-d) {
		goto d
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G1
	y = Fn306(m, l0, x+521556, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = v
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k << 1
	if uint32(f) < uint32(l) {
		goto g
	}
	g = f
h:
	n = 8
	if uint32(n) < uint32(g) {
		goto i
	}
	h = n
j:
	Fn2750(m, c+4, k, q, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 1 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = l
	goto h
i:
	h = g
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = c + 16
	goto f
}
func Fn2764(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if uint32(a) < uint32(c) {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(e) < uint32(a) {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	f = e - a
	if a != c {
		goto c
	}
	if e == a {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = f + c
a:
	return
c:
	if e == a {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	base.MemoryCopy(m, g+c, g+a, f)
	goto b
}
func Fn2765(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, g, c, d int32
	var h int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != -1 {
		f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
		h = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 0 {
		goto b
	}
	d = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
c:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = m.Env.Malloc(m, b)
	a = m.M
	if c == 0 {
		goto c
	}
	if b == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, g, b)
	d = c
	goto a
}
func Fn2788(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, f, g, h, a int32
	b = 0
	c = int32(uint32(l0) >> 8)
	switch c + -22 {
	case 0:
		a = base.B2i32(l0 == 5760)
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		a = b
	case 10:
		g = m.G1
		h = int32(*(*uint8)(unsafe.Add(d, uint32(g+462338+l0&255))))
		a = int32(uint32(h&2) >> 1)
	case 26:
		a = base.B2i32(l0 == 12288)
	default:
		if c != 0 {
			a = b
		} else {
			e = m.G1
			f = int32(*(*uint8)(unsafe.Add(d, uint32(e+462338+l0&255))))
			a = f
		}
	}
	return a & 1
}
func Fn2792(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, s, I, b, f, t, J, g, u, K, h, v, L, i, w int32
	var x, N, j, y, O, k, z, P, A, B, C, l, n, Q, o, R int32
	var D, E, S, F, p, G, e, T, U, H, q, r int32
	d = 1
	if uint32(l0) < 888 {
		c = d
		goto a
	}
	if uint32(l0) < 262142 {
		goto c
	}
	if l0 == 917505 {
		c = d
		goto a
	}
	if uint32(l0+-917536) < 96 {
		c = d
		goto a
	}
	if uint32(l0+-917760) < 240 {
		c = d
		goto a
	}
	if uint32(l0+-983040) < 65534 {
		c = d
		goto a
	}
	c = base.B2i32(uint32(l0+-1048576) < 65534)
a:
	return c
c:
	s = 0
	I = m.G1
	b = I + 80284
	if uint32(l0) < 111356 {
		goto d
	}
	f = 30
e:
	t = f + 15
	J = *(*int32)(unsafe.Add(a, uint32(b+t<<2)))
	if uint32(l0) < uint32(J&2097151) {
		goto f
	}
	g = t
g:
	u = g + 7
	K = *(*int32)(unsafe.Add(a, uint32(b+u<<2)))
	if uint32(l0) < uint32(K&2097151) {
		goto h
	}
	h = u
i:
	v = h + 4
	L = *(*int32)(unsafe.Add(a, uint32(b+v<<2)))
	if uint32(l0) < uint32(L&2097151) {
		goto j
	}
	i = v
k:
	w = 2
	x = i + w
	N = *(*int32)(unsafe.Add(a, uint32(b+x<<(uint(w)%32))))
	if uint32(l0) < uint32(N&2097151) {
		goto l
	}
	j = x
m:
	y = j + 1
	O = *(*int32)(unsafe.Add(a, uint32(b+y<<2)))
	if uint32(l0) < uint32(O&2097151) {
		goto n
	}
	k = y
o:
	z = 2
	P = *(*int32)(unsafe.Add(a, uint32(b+k<<(uint(z)%32))))
	A = 11
	B = P << (uint(A) % 32)
	C = l0 << (uint(A) % 32)
	l = base.B2i32(B == C) + base.B2i32(uint32(B) < uint32(C)) + k
	n = b + l<<(uint(z)%32)
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	o = int32(uint32(Q) >> 21)
	if 58 < uint32(l) {
		E = 1461
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	D = int32(uint32(R) >> 21)
	if l == 0 {
		F = s
		p = D
		goto q
	}
	E = D
p:
	S = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	F = S & 2097151
	p = E
q:
	if p+(o^-1) == 0 {
		r = o
		goto b
	}
	G = 0
	e = o
r:
	T = m.G1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+71028+e))))
	H = G + U
	if uint32(l0-F) < uint32(H) {
		r = e
		goto b
	}
	q = e + 1
	if p+-1 != q {
		G = H
		e = q
		goto r
	}
	r = q
b:
	return r&1 ^ 1
d:
	f = s
	goto e
f:
	g = f
	goto g
h:
	h = g
	goto i
j:
	i = h
	goto k
l:
	j = i
	goto m
n:
	k = j
	goto o
}
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, d, b, h, e, i, j, c, k int32
	var f int64
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	h = m.G2
	f = base.I64_extend_i32_u(h+d) << 32
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	i = m.G1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 33113
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2814(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, h, c, d, i, j, e, f, k, l int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	c = 5
	d = h
	for {
		i = m.G1
		j = int32(*(*uint8)(unsafe.Add(b, uint32(i+477204+d&15))))
		*(*uint8)(unsafe.Add(b, uint32(a+12+c+-2))) = uint8(j)
		e = c + -1
		f = int32(uint32(d)>>4) & 4095
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	k = m.G1
	l = Fn789(m, l1, 1, k+476457, 2, a+12+e+-1, 5-e)
	b = m.M
	m.G0 = a + 16
	return l
}
func Fn2818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, g, h, i, j, f int32
	b = 1
	if l2&b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = int32(uint32(l2) >> 1)
	e = c + d
	if uint32(e) < uint32(c) {
		f = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(e) {
		f = b
		goto a
	}
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, h+c, l1, d)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	return 0
a:
	return f
b:
	i = m.G1
	j = Fn306(m, l0, i+522960, l1, l2)
	a = m.M
	f = j
	goto a
}
func Fn2821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, h, c, d, i, j, e, f, k, l int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 9
	d = h
	for {
		i = m.G1
		j = int32(*(*uint8)(unsafe.Add(b, uint32(i+86023+d&15))))
		*(*uint8)(unsafe.Add(b, uint32(a+8+c+-2))) = uint8(j)
		e = c + -1
		f = int32(uint32(d) >> 4)
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	k = m.G1
	l = Fn789(m, l1, 1, k+476457, 2, a+8+e+-1, 9-e)
	b = m.M
	m.G0 = a + 16
	return l
}
func Fn2822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var i, a, d, g, h, j, e, f, k, c int32
	i = m.G0
	a = i - 16
	m.G0 = a
	if 8 < uint32(l2) {
		goto b
	}
	if uint32(l2) <= uint32(l3) {
		goto c
	}
b:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	g = 4
	if uint32(g) < uint32(l2) {
		goto d
	}
	h = g
e:
	j = m.Env.Posix_memalign(m, a+12, h, l3)
	b = m.M
	if j != 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if e == 0 {
		c = d
		goto a
	}
	if uint32(l1) < uint32(l3) {
		goto f
	}
	f = l3
g:
	if f == 0 {
		goto h
	}
	base.MemoryCopy(m, e, l0, f)
h:
	m.Env.Free(m, l0)
	b = m.M
	c = e
a:
	m.G0 = a + 16
	return c
c:
	k = m.Env.Realloc(m, l0, l3)
	b = m.M
	c = k
	goto a
d:
	h = l2
	goto e
f:
	f = l1
	goto g
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, e, c int32
	if 1073741823 < uint32(l3) {
		goto a
	}
	b = l3 << 2
	if uint32(b) < 2147483645 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
b:
	if l1 == 0 {
		goto c
	}
	d = m.Env.Realloc(m, l2, b)
	a = m.M
	c = d
d:
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
c:
	e = m.Env.Malloc(m, b)
	a = m.M
	c = e
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, n, g, c, o, p, aj, ak, al, q, r, s, am, t int32
	var K, an, L, N, ao, O, P, Q, h, i, d, u, v, ap, aq, ar int32
	var w, x, y, as, z, R, at, S, T, au, U, V, W, j, k, e int32
	var A, B, av, aw, ax, C, D, E, ay, F, X, az, Y, Z, aA, aa int32
	var ab, ac, G, H, I, aB, J, ad, aC, ae, af, aD, ag, ah, ai int32
	if uint32(l3) < 8 {
		G = l0
		H = l1
		I = l2
	} else {
		b = int32(uint32(l3) >> 3)
		l = b << 4
		f = l0 + l
		n = b * 28
		g = l0 + n
		if uint32(b) < 8 {
			q = l0
			r = f
			s = g
		} else {
			c = int32(uint32(b) >> 3)
			o = c << 4
			p = c * 28
			aj = Fn2833(m, l0, l0+o, l0+p, c)
			a = m.M
			ak = Fn2833(m, f, f+o, f+p, c)
			a = m.M
			al = Fn2833(m, g, g+o, g+p, c)
			a = m.M
			q = aj
			r = ak
			s = al
		}
		am = *(*int32)(unsafe.Add(a, uint32(q)))
		t = 24
		K = int32(uint32(am) >> (uint(t) % 32))
		an = *(*int32)(unsafe.Add(a, uint32(r)))
		L = int32(uint32(an) >> (uint(t) % 32))
		N = base.B2i32(uint32(K) < uint32(L))
		ao = *(*int32)(unsafe.Add(a, uint32(s)))
		O = int32(uint32(ao) >> (uint(t) % 32))
		if N^base.B2i32(uint32(L) < uint32(O)) != 0 {
			P = s
		} else {
			P = r
		}
		if N^base.B2i32(uint32(K) < uint32(O)) != 0 {
			Q = q
		} else {
			Q = P
		}
		h = l1 + l
		i = l1 + n
		if uint32(b) < 8 {
			w = l1
			x = h
			y = i
		} else {
			d = int32(uint32(b) >> 3)
			u = d << 4
			v = d * 28
			ap = Fn2833(m, l1, l1+u, l1+v, d)
			a = m.M
			aq = Fn2833(m, h, h+u, h+v, d)
			a = m.M
			ar = Fn2833(m, i, i+u, i+v, d)
			a = m.M
			w = ap
			x = aq
			y = ar
		}
		as = *(*int32)(unsafe.Add(a, uint32(w)))
		z = 24
		R = int32(uint32(as) >> (uint(z) % 32))
		at = *(*int32)(unsafe.Add(a, uint32(x)))
		S = int32(uint32(at) >> (uint(z) % 32))
		T = base.B2i32(uint32(R) < uint32(S))
		au = *(*int32)(unsafe.Add(a, uint32(y)))
		U = int32(uint32(au) >> (uint(z) % 32))
		if T^base.B2i32(uint32(S) < uint32(U)) != 0 {
			V = y
		} else {
			V = x
		}
		if T^base.B2i32(uint32(R) < uint32(U)) != 0 {
			W = w
		} else {
			W = V
		}
		j = l2 + l
		k = l2 + n
		if uint32(b) < 8 {
			C = l2
			D = j
			E = k
		} else {
			e = int32(uint32(b) >> 3)
			A = e << 4
			B = e * 28
			av = Fn2833(m, l2, l2+A, l2+B, e)
			a = m.M
			aw = Fn2833(m, j, j+A, j+B, e)
			a = m.M
			ax = Fn2833(m, k, k+A, k+B, e)
			a = m.M
			C = av
			D = aw
			E = ax
		}
		ay = *(*int32)(unsafe.Add(a, uint32(C)))
		F = 24
		X = int32(uint32(ay) >> (uint(F) % 32))
		az = *(*int32)(unsafe.Add(a, uint32(D)))
		Y = int32(uint32(az) >> (uint(F) % 32))
		Z = base.B2i32(uint32(X) < uint32(Y))
		aA = *(*int32)(unsafe.Add(a, uint32(E)))
		aa = int32(uint32(aA) >> (uint(F) % 32))
		if Z^base.B2i32(uint32(Y) < uint32(aa)) != 0 {
			ab = E
		} else {
			ab = D
		}
		if Z^base.B2i32(uint32(X) < uint32(aa)) != 0 {
			ac = C
		} else {
			ac = ab
		}
		G = Q
		H = W
		I = ac
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	J = 24
	ad = int32(uint32(aB) >> (uint(J) % 32))
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = int32(uint32(aC) >> (uint(J) % 32))
	af = base.B2i32(uint32(ad) < uint32(ae))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = int32(uint32(aD) >> (uint(J) % 32))
	if af^base.B2i32(uint32(ae) < uint32(ag)) != 0 {
		ah = I
	} else {
		ah = H
	}
	if af^base.B2i32(uint32(ad) < uint32(ag)) != 0 {
		ai = G
	} else {
		ai = ah
	}
	return ai
}
func Fn2842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, n, g, c, o, p, af, ag, ah, q, r, s, G, H int32
	var I, J, K, L, h, i, d, t, u, ai, aj, ak, v, w, x, N int32
	var O, P, Q, R, S, j, k, e, y, z, al, am, an, A, B, C int32
	var T, U, V, W, X, Y, D, E, F, Z, aa, ab, ac, ad, ae int32
	if uint32(l3) < 8 {
		D = l0
		E = l1
		F = l2
	} else {
		b = int32(uint32(l3) >> 3)
		l = b << 5
		f = l0 + l
		n = b * 56
		g = l0 + n
		if uint32(b) < 8 {
			q = l0
			r = f
			s = g
		} else {
			c = int32(uint32(b) >> 3)
			o = c << 5
			p = c * 56
			af = Fn2842(m, l0, l0+o, l0+p, c)
			a = m.M
			ag = Fn2842(m, f, f+o, f+p, c)
			a = m.M
			ah = Fn2842(m, g, g+o, g+p, c)
			a = m.M
			q = af
			r = ag
			s = ah
		}
		G = *(*int32)(unsafe.Add(a, uint32(q)))
		H = *(*int32)(unsafe.Add(a, uint32(r)))
		I = base.B2i32(uint32(G) < uint32(H))
		J = *(*int32)(unsafe.Add(a, uint32(s)))
		if I^base.B2i32(uint32(H) < uint32(J)) != 0 {
			K = s
		} else {
			K = r
		}
		if I^base.B2i32(uint32(G) < uint32(J)) != 0 {
			L = q
		} else {
			L = K
		}
		h = l1 + l
		i = l1 + n
		if uint32(b) < 8 {
			v = l1
			w = h
			x = i
		} else {
			d = int32(uint32(b) >> 3)
			t = d << 5
			u = d * 56
			ai = Fn2842(m, l1, l1+t, l1+u, d)
			a = m.M
			aj = Fn2842(m, h, h+t, h+u, d)
			a = m.M
			ak = Fn2842(m, i, i+t, i+u, d)
			a = m.M
			v = ai
			w = aj
			x = ak
		}
		N = *(*int32)(unsafe.Add(a, uint32(v)))
		O = *(*int32)(unsafe.Add(a, uint32(w)))
		P = base.B2i32(uint32(N) < uint32(O))
		Q = *(*int32)(unsafe.Add(a, uint32(x)))
		if P^base.B2i32(uint32(O) < uint32(Q)) != 0 {
			R = x
		} else {
			R = w
		}
		if P^base.B2i32(uint32(N) < uint32(Q)) != 0 {
			S = v
		} else {
			S = R
		}
		j = l2 + l
		k = l2 + n
		if uint32(b) < 8 {
			A = l2
			B = j
			C = k
		} else {
			e = int32(uint32(b) >> 3)
			y = e << 5
			z = e * 56
			al = Fn2842(m, l2, l2+y, l2+z, e)
			a = m.M
			am = Fn2842(m, j, j+y, j+z, e)
			a = m.M
			an = Fn2842(m, k, k+y, k+z, e)
			a = m.M
			A = al
			B = am
			C = an
		}
		T = *(*int32)(unsafe.Add(a, uint32(A)))
		U = *(*int32)(unsafe.Add(a, uint32(B)))
		V = base.B2i32(uint32(T) < uint32(U))
		W = *(*int32)(unsafe.Add(a, uint32(C)))
		if V^base.B2i32(uint32(U) < uint32(W)) != 0 {
			X = C
		} else {
			X = B
		}
		if V^base.B2i32(uint32(T) < uint32(W)) != 0 {
			Y = A
		} else {
			Y = X
		}
		D = L
		E = S
		F = Y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = base.B2i32(uint32(Z) < uint32(aa))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab^base.B2i32(uint32(aa) < uint32(ac)) != 0 {
		ad = F
	} else {
		ad = E
	}
	if ab^base.B2i32(uint32(Z) < uint32(ac)) != 0 {
		ae = D
	} else {
		ae = ad
	}
	return ae
}
func Fn2854(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, f, g, d, h, i, l, b, n, j, o, p int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(e) < 60 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < 0 {
		goto b
	}
	g = f
a:
	Fn2853(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(g))%32))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == -1 {
		goto c
	}
	if d != 0 {
		goto d
	}
	h = m.G1
	Fn217(m, h+202154, 35, h+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2748(m, p, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.G1
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 202154
	n = m.G2
	j = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+j)<<32 | base.I64_extend_i32_u(b)
	o = m.G1
	Fn217(m, o+3861, b+j, i+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
}
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, f, k, g, d, h, e, l, i, n, o int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = f << 1
		if uint32(c) < uint32(g) {
			d = g
		} else {
			d = c
		}
		h = 8
		if uint32(h) < uint32(d) {
			e = d
		} else {
			e = h
		}
		Fn2861(m, b+4, f, k, e)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l != 1 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
			m.G0 = b + 16
			return
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if i == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, i, n)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, j, b, d, e, f, g, h int32
	c = 0
	if c <= l3 {
		if l1 == 0 {
			j = m.Env.Malloc(m, l3)
			a = m.M
			b = j
		} else {
			i = m.Env.Realloc(m, l2, l3)
			a = m.M
			b = i
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			e = 0
		} else {
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			e = d
		}
		f = e
		g = 8
		h = l3
	} else {
		f = 1
		g = 4
		h = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn2864(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, f, g, d, h, i, l, b, n, j, o, p int32
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(e) < 18 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < 0 {
		goto b
	}
	g = f
a:
	Fn2870(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(g))%32))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == -1 {
		goto c
	}
	if d != 0 {
		goto d
	}
	h = m.G1
	Fn217(m, h+202154, 35, h+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2748(m, p, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.G1
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 202154
	n = m.G2
	j = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+j)<<32 | base.I64_extend_i32_u(b)
	o = m.G1
	Fn217(m, o+3861, b+j, i+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
}
func Fn2868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b, n, o, p, q, r int32
	var s, t int32
	d = l0
	f = l0 + 4
	h = 0
	c = d
	e = f
	g = h
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = 24
	k = int32(uint32(i) >> (uint(j) % 32))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(int32(uint32(l)>>(uint(j)%32))) <= uint32(k) {
		goto c
	}
	b = g
	n = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0+b+4))) = n
	if b != 0 {
		goto e
	}
	r = l0
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
c:
	s = 4
	t = e + s
	if t != l0+l1<<2 {
		d = e
		f = t
		h = g + s
		c = d
		e = f
		g = h
		goto b
	}
	return
a:
	r = p + 4
	goto f
e:
	o = b + -4
	p = o + l0
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(k) < uint32(int32(uint32(q)>>24)) {
		b = o
		n = q
		goto d
	}
	goto a
	goto a
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, c, i, j, e, k, b, l, f, n, d, o, g, p, q int32
	var r, s int64
	h = m.G0
	c = h - 32
	m.G0 = c
	if uint32(l2) <= uint32(l3) {
		f = m.G1
		n = m.G0
		d = n - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 35
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 202815
		o = m.G2
		g = 8
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(o+g)<<32 | base.I64_extend_i32_u(d)
		p = m.G1
		Fn217(m, p+3861, d+g, f+524084)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
		Fn2898(m, c+12, l1, l2, l3, i, l4)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if j != -1 {
			q = *(*int32)(unsafe.Add(a, uint32(c)+28))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
			r = *(*int64)(unsafe.Add(a, uint32(c)+20))
			*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
			s = *(*int64)(unsafe.Add(a, uint32(c)+12))
			*(*int64)(unsafe.Add(a, uint32(l0)+4)) = s
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			m.G0 = c + 32
			return
		}
		e = m.G1
		k = m.G0
		b = k - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 202850
		l = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 524100
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
		Fn2772(m, b+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2893(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn2992(m, b+c, e, i, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, i, c, j, f, k, l, d, g, h, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b) < 9 {
		f = l0 + 4
		if b == 8 {
			Fn2935(m, l0)
			a = m.M
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			d = f
			g = k
			h = l
		} else {
			d = l0 + 36
			g = b
			h = f
		}
		*(*int32)(unsafe.Add(a, uint32(h+g<<2))) = l1
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != b {
		c = e
	} else {
		Fn2935(m, l0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j+c<<2))) = l1
	return
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, i, b, j, k, d, l, c, f, g, n, o int32
	var h, p int64
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 524476
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	k = Fn438(m, l1, b+12)
	a = m.M
	if k == e {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2
		m.G0 = b + 32
		return
	}
	d = m.G1
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 524500
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	f = m.G2
	h = 32
	g = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(f+28)<<(uint(h)%64) | base.I64_extend_i32_u(c+g)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(c)
	n = m.G1
	Fn217(m, n+3518, c+16, d+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2960(m *base.Module, l0 int32) {
	c := m.M
	var e, d, a, b, f int32
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 524364
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	f = m.G2
	Fn196(m, l0, b+524228, f+345, b+202490, 13, a+4)
	c = m.M
	m.G0 = a + d
	return
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, c, g, h, l, d, i, e, f, n, j, o, p int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		g = 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l4 == 1 {
			d = 8
		} else {
			d = g
		}
		i = h << 1
		if uint32(c) < uint32(i) {
			e = i
		} else {
			e = c
		}
		if uint32(e) < uint32(d) {
			f = d
		} else {
			f = e
		}
		Fn2967(m, b+g, h, l, f, l3, l4)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if n != 1 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
			m.G0 = b + 16
			return
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, j, o)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y, z int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G1
	z = Fn306(m, l0, y+524476, l1, l2)
	a = m.M
	return z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn2967(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn2970(m *base.Module, l0 int32) {
	c := m.M
	var e, g, f, a, b, d, h int32
	e = 0
	g = m.G0
	f = 16
	a = g - f
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = e
	b = m.G1
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 524364
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	d = m.G2
	h = m.G8
	Fn230(m, l0, h, d+346, d+347, d+11, b+31290, e, a+4, b+202490, 13, b+202503, 5, 24)
	c = m.M
	m.G0 = a + f
	return
}
func Fn2976(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var L, c, N, n, O, P, g, Q, b, e, o, p, q, r, j, d int32
	var s, t, u, v, w, x, y, h, z, A, R, S, B, T, U, V int32
	var W, X, Y int32
	var Z, f, C, aa, D, ab, i, E, ac, F, ad, G, k, H, I, ae int64
	var J, K, l, af, ag int64
	L = m.G0
	c = L - 32
	m.G0 = c
	if uint64(l1) < 4294967296 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l1
	Fn2895(m, c+12, n, N, c+24, 2)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == 0 {
		goto e
	}
	m.Env.Free(m, n)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	Z = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
f:
	m.G0 = c + 32
	return
d:
	g = base.I32_wrap_i64(l1)
	Q = m.G0
	b = Q - 16
	m.G0 = b
	switch g {
	case 0:
		goto g
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(g) == 1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto a
	}
	o = (e + -1) & 1073741823
	p = o + 1
	q = 3
	r = p & q
	f = base.I64_extend_i32_u(g)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(q) {
		y = j
		H = 0
		goto i
	}
	d = j
	s = p & 2147483644
	C = 0
j:
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	D = aa*f + C
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(D)
	t = d + 4
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	i = 32
	E = ab*f + int64(uint64(D)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(E)
	u = d + 8
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	F = ac*f + int64(uint64(E)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(F)
	v = d + 12
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	G = ad*f + int64(uint64(F)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(G)
	k = int64(uint64(G) >> (uint(i) % 64))
	w = d + 16
	x = s + -4
	if x != 0 {
		d = w
		s = x
		C = k
		goto j
	}
	if r == 0 {
		l = k
		goto k
	}
	y = w
	H = k
i:
	h = y
	z = r
	I = H
l:
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	J = ae*f + I
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(J)
	K = int64(uint64(J) >> 32)
	A = z + -1
	if A != 0 {
		h = h + 4
		z = A
		I = K
		goto l
	}
	l = K
k:
	if l == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != R {
		B = j
		goto m
	}
	Fn2893(m, l0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = S
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(B+e<<2))) = base.I32_wrap_i64(l)
a:
	m.G0 = b + 16
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == -1 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto a
b:
	Fn2996(m, b, l0, 0, base.I32_ctz(g))
	a = m.M
	goto c
n:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	goto c
}
func Fn2978(m *base.Module) {
	a := m.M
	var f, g, h, i, c, d, j, e, k, b, l int32
	f = m.G1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	switch g {
	default:
	case 2:
		goto a
	case 3:
		goto b
	}
	h = m.G1
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[41]))) = uint8(i)
	c = m.Env.Malloc(m, int32(20))
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = c
	j = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = uint8(j)
b:
	return
a:
	e = m.G1
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 204526
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2980(m *base.Module) {
	a := m.M
	var f, g, h, i, c, d, j, e, k, b, l int32
	f = m.G1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))))
	switch g {
	default:
	case 2:
		goto a
	case 3:
		goto b
	}
	h = m.G1
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[43]))) = uint8(i)
	c = m.Env.Malloc(m, int32(20))
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = c
	j = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = uint8(j)
b:
	return
a:
	e = m.G1
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 204526
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, c, d int32
	e = 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == e {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		return
	}
	if b == 0 {
		d = e
		goto a
	}
	c = m.Env.Malloc(m, b)
	a = m.M
	if c == 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, f, b)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
b:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2983(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn2967(m, b+c, e, i, d, 8, 32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2984(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn2967(m, b+c, e, i, d, 8, 16)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, h, s, t, i, j, k, g, b, c, d, l, u, v, n int32
	var o, p, q, w, x, r int32
	if uint32(l2) < 4 {
		b = l0
		c = l1
		d = l2
		goto a
	}
	e = l0
	f = l1
	h = l2
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == t {
		goto d
	}
	return 0
a:
	l = 1
	if uint32(d) <= uint32(l) {
		o = b
		p = c
		q = d
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if u == v {
		goto e
	}
	return 0
f:
	b = k
	c = j
	d = g
	goto a
d:
	i = 4
	j = f + i
	k = e + i
	g = h + -4
	if 3 < uint32(g) {
		e = k
		f = j
		h = g
		goto c
	}
	goto f
b:
	if q == 0 {
		r = l
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(w == x)
g:
	return r
e:
	n = 2
	o = b + n
	p = c + n
	q = d + -2
	goto b
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, b, j, k, d, i, e, f, g int32
	c = 1
	h = 4
	if uint32(l3) <= 1073741823 {
		b = l3 << 2
		if uint32(b) <= 2147483644 {
			if l1 == 0 {
				k = m.Env.Malloc(m, b)
				a = m.M
				d = k
			} else {
				j = m.Env.Realloc(m, l2, b)
				a = m.M
				d = j
			}
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
				i = 0
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
				i = c
			}
			e = b
			f = i
			g = 8
		} else {
			e = 0
			f = c
			g = h
		}
	} else {
		e = 0
		f = c
		g = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, f, k, g, d, h, e, l, i, n, o int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = f << 1
		if uint32(c) < uint32(g) {
			d = g
		} else {
			d = c
		}
		h = 4
		if uint32(h) < uint32(d) {
			e = d
		} else {
			e = h
		}
		Fn2992(m, b+4, f, k, e)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l != 1 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
			m.G0 = b + 16
			return
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if i == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, i, n)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, v, w, b, f, i, j, x, k, g, l, h, y, z, A int32
	var B, C, e, n, o, p, q, r, s, t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(d) {
		u = l1
		goto a
	}
	c = l1 - d
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= uint32(v-d) {
		e = d
		goto b
	}
	w = m.G0
	b = w - 16
	m.G0 = b
	f = c + d
	if uint32(c) <= uint32(f) {
		goto c
	}
	i = 0
	Fn257(m, i, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 2
	p = n + e<<(uint(o)%32)
	if uint32(c) < uint32(o) {
		s = e
		t = p
		goto d
	}
	q = c<<2 + -4
	if q == 0 {
		goto e
	}
	base.MemoryFill(m, p, int32(0), q)
e:
	r = e + c
	s = r + -1
	t = n + r<<2 + -4
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	u = s + 1
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = C
	goto b
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j << 1
	if uint32(f) < uint32(k) {
		goto g
	}
	g = f
h:
	l = 4
	if uint32(l) < uint32(g) {
		goto i
	}
	h = l
j:
	Fn2992(m, b+4, j, x, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, z, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = k
	goto h
i:
	h = g
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	m.G0 = b + 16
	goto f
}
func Fn3017(m *base.Module, l0 int32) int32 {
	var b, j, d, k, l, c, n, e, f, g, a, o, i, h, p, q int32
	if uint32(l0) < 4 {
		goto b
	}
	b = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(l0)))
	if b == 0 {
		goto c
	}
	j = base.I32_div_u_s(l0, b)
	d = int32(uint32(j+b) >> 1)
	if uint32(b) < uint32(d) {
		goto d
	}
	f = b
	g = d
e:
	if uint32(f) <= uint32(g) {
		h = f
		goto a
	}
	a = g
f:
	if a == 0 {
		goto g
	}
	o = base.I32_div_u_s(l0, a)
	i = int32(uint32(o+a) >> 1)
	if uint32(i) < uint32(a) {
		a = i
		goto f
	}
	h = a
a:
	return h
g:
	p = m.G1
	q = m.G1
	Fn217(m, q+203691, 51, p+525324)
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = d
h:
	n = base.I32_div_u_s(l0, c)
	e = int32(uint32(n+c) >> 1)
	if uint32(c) < uint32(e) {
		c = e
		goto h
	}
	f = c
	g = e
	goto e
c:
	k = m.G1
	l = m.G1
	Fn217(m, l+203691, 51, k+525324)
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = base.B2i32(l0 != 0)
	goto a
}
func Fn3019(m *base.Module, l0 int32) {
	a := m.M
	var c, d, g, h, e, f, i, b, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
		g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if g == d {
		} else {
			m.Env.Free(m, c)
			a = m.M
		}
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if h == 2 {
		f = m.G1
		i = m.G0
		b = i - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 474617
		j = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(j)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = f + 595524
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
		Fn2772(m, b+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if l0 == -1 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
			if e != 1 {
			} else {
				m.Env.Free(m, l0)
				a = m.M
			}
		}
		return
	}
}
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, f, k, g, d, h, e, l, i, n, o int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = f << 1
		if uint32(c) < uint32(g) {
			d = g
		} else {
			d = c
		}
		h = 8
		if uint32(h) < uint32(d) {
			e = d
		} else {
			e = h
		}
		Fn3023(m, b+4, f, k, e)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l != 1 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
			m.G0 = b + 16
			return
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if i == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, i, n)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, c int32
	if -1 < l3 {
		if l1 == 0 {
			e = m.Env.Malloc(m, l3)
			a = m.M
			b = e
		} else {
			d = m.Env.Realloc(m, l2, l3)
			a = m.M
			b = d
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn3026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, d, e, h, i, f, j int32
	var k int64
	g = m.G0
	b = g - 32
	m.G0 = b
	c = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	e = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 2 {
		Fn3047(m, l0, b+8)
		a = m.M
	} else {
		m.Env.PyEval_RestoreThread(m, e)
		a = m.M
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = d
		j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return l0 + 4
}
func Fn3028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, d, e, g, h, i int32
	var j, k, l, n int64
	f = m.G0
	b = f - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = m.Env.PyObject_Str(m, c)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		e = 0
	} else {
		Fn239(m, b+48)
		a = m.M
		j = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		e = 1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Fn425(m, c, b, g, h)
	a = m.M
	m.G0 = b + 80
	return i
}
func Fn3039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, d, j, e, k, b, l, n, o, f, p, c, q int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch g {
	default:
	case 1:
		goto a
	case 2:
		goto b
	case 3:
		goto c
	}
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(d)
	if i == d {
		goto d
	}
	j = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
c:
	return
b:
	f = m.G1
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 204526
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f + 525700
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = m.G1
	o = m.G1
	Fn296(m, o+76355, 43, n+525668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = m.G1
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 204484
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 525700
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3041(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G48
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3048(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, i, d, e, j, k, f, g int32
	h = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	if 0 < i {
		goto c
	}
	Fn224(m, c)
	a = m.M
a:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if !(0 < k) {
		Fn224(m, b)
		a = m.M
		return
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		goto d
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, c, g, h, l, d, i, e, f, n, j, o, p int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		g = 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l4 == 1 {
			d = 8
		} else {
			d = g
		}
		i = h << 1
		if uint32(c) < uint32(i) {
			e = i
		} else {
			e = c
		}
		if uint32(e) < uint32(d) {
			f = d
		} else {
			f = e
		}
		Fn3040(m, b+g, h, l, f, l3, l4)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if n != 1 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
			m.G0 = b + 16
			return
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, j, o)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3068(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y, z int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G1
	z = Fn306(m, l0, y+526628, l1, l2)
	a = m.M
	return z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn3040(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn3070(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 8
	Fn3040(m, b+c, e, j, d, g, g)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 1 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3071(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3040(m, b+c, e, i, d, 4, 12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, d, e, f, g, j, k, l, n, h, o, b, p, q int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 2 {
		goto b
	}
	switch c + -2 {
	default:
	case 1:
		goto a
	}
	h = m.G1
	o = m.G0
	b = o - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 204526
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	q = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	goto a
b:
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if d == e {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if g != 0 {
		goto c
	}
	j = m.G1
	k = m.G1
	Fn296(m, k+76355, 43, j+525716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = m.G1
	n = m.G1
	Fn296(m, n+76355, 43, l+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, e, i int32
	f = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.PyUnicode_FromStringAndSize(m, d, h)
	a = m.M
	if e == 0 {
		i = m.G1
		Fn167(m, i+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if g == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
}
func Fn3077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h, i, j, k int32
	var l, n, o, p int64
	f = m.G0
	b = f - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.Env.PyObject_Str(m, g)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		e = 0
	} else {
		Fn239(m, b+48)
		a = m.M
		l = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		e = 1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn425(m, h, b, i, j)
	a = m.M
	m.G0 = b + 80
	return k
}
func Fn3078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, e, i int32
	f = m.G7
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.PyUnicode_FromStringAndSize(m, d, h)
	a = m.M
	if e == 0 {
		i = m.G1
		Fn167(m, i+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if g == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
}
func Fn3081(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3040(m, b+c, e, i, d, 4, 20)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3082(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3040(m, b+c, e, i, d, 4, 16)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3083(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3040(m, b+c, e, i, d, 4, 8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G49
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3094(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	var l int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.Env.PyUnicodeWriter_Discard(m, g)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		m.Env.Free(m, c)
		a = m.M
		return
	}
a:
	return
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if !(0 < k) {
		Fn224(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn3107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G4
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3108(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G7
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G9
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, e, i int32
	f = m.G40
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.PyUnicode_FromStringAndSize(m, d, h)
	a = m.M
	if e == 0 {
		i = m.G1
		Fn167(m, i+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if g == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
}
func Fn3114(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, e, h, i, f, j, c, k, l, n, o, d, p int32
	b = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.Env.PyEval_RestoreThread(m, i)
	a = m.M
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
	if j == b {
	} else {
		Fn186(m)
		a = m.M
	}
	c = m.Env.PyLong_GetNativeLayout(m)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k != 30 {
		d = b
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		if l != 4 {
			d = b
		} else {
			n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
			if n != 255 {
				d = b
			} else {
				o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
				d = base.B2i32(o == 255)
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(d)
	return 1
}
func Fn3115(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, g, h, f, i, c, j, k, l, n, d, o, p int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.Env.PyEval_RestoreThread(m, h)
	a = m.M
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))))
	if i == b {
	} else {
		Fn186(m)
		a = m.M
	}
	c = m.Env.PyLong_GetNativeLayout(m)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != 30 {
		d = b
	} else {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		if k != 4 {
			d = b
		} else {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
			if l != 255 {
				d = b
			} else {
				n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
				d = base.B2i32(n == 255)
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(d)
	return 1
}
func Fn3116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, b, c, d, h int32
	e = m.G40
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, g, f)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	h = m.G1
	Fn167(m, h+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, c, g, h, l, d, i, e, f, n, j, o, p int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		g = 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l4 == 1 {
			d = 8
		} else {
			d = g
		}
		i = h << 1
		if uint32(c) < uint32(i) {
			e = i
		} else {
			e = c
		}
		if uint32(e) < uint32(d) {
			f = d
		} else {
			f = e
		}
		Fn3120(m, b+g, h, l, f, l3, l4)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if n != 1 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
			m.G0 = b + 16
			return
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, j, o)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y, z int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G1
	z = Fn306(m, l0, y+526724, l1, l2)
	a = m.M
	return z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn3120(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, c, g, h, l, d, i, e, f, n, j, o, p int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		g = 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l4 == 1 {
			d = 8
		} else {
			d = g
		}
		i = h << 1
		if uint32(c) < uint32(i) {
			e = i
		} else {
			e = c
		}
		if uint32(e) < uint32(d) {
			f = d
		} else {
			f = e
		}
		Fn3691(m, b+g, h, l, f, l3, l4)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if n != 1 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
			m.G0 = b + 16
			return
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, j, o)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, c, h, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
	} else {
		m.T0[d].(func(*base.Module, int32))(m, l0+(b+-1)&-8+8)
		a = m.M
	}
	if l0 == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + -1
		if e != 1 {
		} else {
			f = 4
			if uint32(f) < uint32(b) {
				c = b
			} else {
				c = f
			}
			h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			g = 0
			if (c+h+7)&(g-c) == g {
			} else {
				m.Env.Free(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn3134(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a, f, g, h, i, j int32
	var d int64
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = m.G2
	d = base.I64_extend_i32_u(f+32) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d | base.I64_extend_i32_u(l0+4)
	*(*int64)(unsafe.Add(b, uint32(a))) = d | base.I64_extend_i32_u(l0)
	g = m.G1
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	j = Fn306(m, h, i, g+438, a)
	b = m.M
	m.G0 = a + c
	return j
}
func Fn3146(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3157(m, b+c, e, i, d, 4, 12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, c, g, h, l, d, i, e, f, n, j, o, p int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		g = 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l4 == 1 {
			d = 8
		} else {
			d = g
		}
		i = h << 1
		if uint32(c) < uint32(i) {
			e = i
		} else {
			e = c
		}
		if uint32(e) < uint32(d) {
			f = d
		} else {
			f = e
		}
		Fn3157(m, b+g, h, l, f, l3, l4)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if n != 1 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
			m.G0 = b + 16
			return
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, j, o)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3165(m *base.Module, l0 int32) int32 {
	b := m.M
	var i, c, f, d, e, j, a, g, k int32
	var h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	f = int32(1) << (uint(l0) % 32)
	if 26 < uint32(l0&31) {
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = base.I64_extend_i32_u(f)
		d = m.G1
		e = 8
		j = m.G0
		a = j - 32
		m.G0 = a
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = 43
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 475994
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 530280
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + e
		g = m.G2
		h = 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(g+28)<<(uint(h)%64) | base.I64_extend_i32_u(a+e)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(g+e)<<(uint(h)%64) | base.I64_extend_i32_u(a)
		k = m.G1
		Fn217(m, k+3518, a+16, d+530648)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = c + 16
		return int32(int64(f) | int64(int32(1073741824)))
	}
}
func Fn3179(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 4
	Fn3157(m, b+c, e, j, d, g, g)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 1 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3203(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3210(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 28)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3221(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 24)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3222(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 20)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3231(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, b, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = c + -7
	if uint32(c) < uint32(d) {
		goto c
	}
	e = d
d:
	switch e {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	m.Env.Free(m, i)
	a = m.M
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto a
	}
	b = 8
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	b = 8
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto a
	}
	b = 8
	goto b
e:
	Fn3227(m, l0)
	a = m.M
	Fn3713(m, l0)
	a = m.M
	b = 24
	goto b
c:
	e = 0
	goto d
}
func Fn3250(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, c, d, e, f, b, l, n, g, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if h == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+372))
		m.Env.Free(m, i)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if j < 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+308))
		m.Env.Free(m, k)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if c == -1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+328))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+332))
		if e == 0 {
		} else {
			f = e
			b = d
			for {
				l = *(*int32)(unsafe.Add(a, uint32(b)))
				if l == 0 {
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(b+4)))
					m.Env.Free(m, n)
					a = m.M
				}
				g = f + -1
				if g != 0 {
					f = g
					b = b + 12
					continue
				}
				break
				break
			}
		}
		if c == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
		o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if o == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+340))
			m.Env.Free(m, p)
			a = m.M
		}
	}
	return
}
func Fn3251(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, b, c, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, e)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, g)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		m.Env.Free(m, i)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		m.Env.Free(m, k)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		m.Env.Free(m, n)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			Fn2666(m, b, o)
			a = m.M
		}
	}
	return
}
func Fn3280(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 64
	Fn3157(m, b+c, e, j, d, g, g)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 1 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3290(m *base.Module) int32 {
	a := m.M
	var d, e, j, f, k, b, g, h, l, c int32
	var i int64
	d = m.Env.Sysconf(m, int32(84))
	a = m.M
	switch d + 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = d
	}
b:
	return c
a:
	c = 8
	goto b
d:
	k = m.G1
	i = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	b = base.I32_wrap_i64(int64(uint64(i) >> 32))
	g = 255
	h = base.I32_wrap_i64(i) & g
	if h == g {
		c = b
		goto b
	}
	if h != 3 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	goto a
c:
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if j == e+595508 {
		goto a
	}
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))) = f + 595508
	goto a
}
func Fn3297(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3157(m, b+c, e, i, d, 4, 16)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3327(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, d, h, i, j, k, e, b, l, n, c, o, p, q, r int32
	var s int32
	f = Fn3328(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2368))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2372))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	j = m.T0[i].(func(*base.Module, int32) int32)(m, g+(h+-1)&-8+8)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2388)))
	if k != 1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
		l = *(*int32)(unsafe.Add(a, uint32(b)+336))
		n = *(*int32)(unsafe.Add(a, uint32(b)+348))
		c = *(*int32)(unsafe.Add(a, uint32(b)+324))
		o = *(*int32)(unsafe.Add(a, uint32(c)+16))
		p = *(*int32)(unsafe.Add(a, uint32(c)+28))
		q = *(*int32)(unsafe.Add(a, uint32(c)+40))
		r = *(*int32)(unsafe.Add(a, uint32(c)+44))
		s = *(*int32)(unsafe.Add(a, uint32(b)+320))
		return f + j + l*20 + n<<2 + o<<3 + p<<5 + q*12 + r + s + 392
	}
	e = m.G1
	Fn217(m, e+211340, 81, e+532232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3336(m *base.Module, l0 int32) {
	a := m.M
	var e, c, f, g, d, h, b, i int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(f) < 2 {
		m.Env.Free(m, l0)
		a = m.M
		m.G0 = c + 16
		return
	}
	g = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(g+369)<<32 | base.I64_extend_i32_u(c+4)
	d = m.G1
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 3000
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 534108
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, j, k, l, e, b, n, o, d, p, q, r, f int32
	var g int64
	if l2 != 0 {
		goto a
	}
	d = 0
b:
	if uint32(l1) <= uint32(l2) {
		f = d
		goto c
	}
	p = m.G1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l2))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(p+207168+q))))
	f = d ^ r
c:
	return f & 1
a:
	c = l2 + -1
	if !(uint32(l1) <= uint32(c)) {
		h = m.G1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(h+207168+i))))
		d = j
		goto b
	}
	k = m.G1
	l = m.G0
	e = 32
	b = l - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	n = m.G2
	g = base.I64_extend_i32_u(n+e) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+12)
	o = m.G1
	Fn217(m, o+1375, b+16, k+529224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(k)
		l = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l+370)<<32 | base.I64_extend_i32_u(b+7)
		n = m.G1
		o = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = Fn306(m, o, p, n+3861, b+8)
		a = m.M
		c = q
	} else {
		f = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = *(*int32)(unsafe.Add(a, uint32(h)+12))
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, f+209907, 3)
		a = m.M
		c = j
	}
	m.G0 = b + 16
	return c
}
func Fn3406(m *base.Module, l0 int32) {
	a := m.M
	var g, d, b, e, h, c, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 2 {
	} else {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
		if d == 255 {
		} else {
			if d == 2 {
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				e = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b))) = e + -1
				if e != 1 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					Fn3133(m, b, h)
					a = m.M
				}
			}
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = f + -1
		if f != 1 {
		} else {
			Fn3263(m, c)
			a = m.M
		}
	}
	return
}
func Fn3466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, k, l, f, n, d, o, a, p, q, r, s, t, u, v, g int32
	var h int32
	var e, i, j int64
	if uint32(l5) < uint32(l4) {
		goto a
	}
	if uint32(l3) < uint32(l5) {
		goto a
	}
	if l5 != l4 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	return
c:
	g = c + l4
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	h = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	return
a:
	n = m.G1
	d = n + 533740
	o = m.G0
	a = o - 32
	m.G0 = a
	if uint32(l3) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto e
	}
	p = m.G2
	e = base.I64_extend_i32_u(p+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l5
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+8)
	q = m.G1
	Fn217(m, q+1206, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 0
g:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l2+l4+c))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1+k))))
	if l != 0 {
		goto c
	}
	f = c + 1
	if l5-l4 != f {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	return
f:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+8)
	v = m.G1
	Fn217(m, v+1881, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	t = m.G2
	j = base.I64_extend_i32_u(t+32) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j | base.I64_extend_i32_u(a+8)
	u = m.G1
	Fn217(m, u+1881, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	r = m.G2
	i = base.I64_extend_i32_u(r+32) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i | base.I64_extend_i32_u(a+8)
	s = m.G1
	Fn217(m, s+1824, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3470(m *base.Module, l0 int32) {
	a := m.M
	var i, j, d, e, f, b, k, l, g, n, o, p, c, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, j)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
	} else {
		f = e
		b = d
		for {
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if k == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b+4)))
				m.Env.Free(m, l)
				a = m.M
			}
			g = f + -1
			if g != 0 {
				f = g
				b = b + 12
				continue
			}
			break
			break
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
	} else {
		m.Env.Free(m, d)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		m.Env.Free(m, p)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
		if h != 1 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			Fn2666(m, c, q)
			a = m.M
		}
	}
	return
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var i, d, b, c, a, e, f, g, j int32
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(h, uint32(b)+12)) = l0 + 20
	c = m.G2
	a = m.G1
	e = 9
	f = 8
	g = 12
	j = Fn900(m, l1, a+208779, e, a+208788, f, l0+g, c+394, a+208796, 7, l0, c+398, a+208803, f, l0+d, c+39, a+208811, e, b+g, c+113)
	h = m.M
	m.G0 = b + d
	return j
}
func Fn3489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var g, e, j, k, f, l, c, n, a, o, p, q, r, s, t, u int32
	var d, h, i int64
	if uint32(l5) < uint32(l4) {
		goto a
	}
	if uint32(l3) < uint32(l5) {
		goto a
	}
	g = 0
	e = *(*int32)(unsafe.Add(b, uint32(l1)+64))
	if uint32(l5-l4) < uint32(e) {
		f = g
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	k = m.Env.Memcmp(m, j, l2+l4, e)
	b = m.M
	if k != 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e + l4
	f = 1
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	return
a:
	l = m.G1
	c = l + 533724
	n = m.G0
	a = n - 32
	m.G0 = a
	if uint32(l3) < uint32(l4) {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	o = m.G2
	d = base.I64_extend_i32_u(o+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l5
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d | base.I64_extend_i32_u(a+8)
	p = m.G1
	Fn217(m, p+1206, a+16, c)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d | base.I64_extend_i32_u(a+8)
	u = m.G1
	Fn217(m, u+1881, a+16, c)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	s = m.G2
	i = base.I64_extend_i32_u(s+32) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i | base.I64_extend_i32_u(a+8)
	t = m.G1
	Fn217(m, t+1881, a+16, c)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	q = m.G2
	h = base.I64_extend_i32_u(q+32) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = h | base.I64_extend_i32_u(a+8)
	r = m.G1
	Fn217(m, r+1824, a+16, c)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3525(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3157(m, b+c, e, i, d, 8, 16)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3530(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, d, p, b, f, h, q, i, g, r, s, t, u, j int32
	var k, v, w, x, l, y, z, A, e, B, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if c != o {
		goto a
	}
	d = l1 + 52
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 4
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = h << 1
	if uint32(f) < uint32(i) {
		goto c
	}
	g = f
d:
	Fn3157(m, b+f, h, q, g, 4, 16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G1
	A = m.G0
	e = A - 16
	m.G0 = e
	B = m.G2
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(B+69)<<32 | base.I64_extend_i32_u(e+15)
	C = m.G1
	Fn217(m, C+3861, e, z+529960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = 1
	k = c + j
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(v+c<<4))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if w != j {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(l) < uint32(x+k<<4) {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = y + 1
	return
c:
	g = i
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	m.G0 = b + 16
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto h
}
func Fn3532(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3157(m, b+c, e, i, d, 8, 32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3533(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3157(m, b+c, e, i, d, 4, 20)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3536(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3157(m, b+c, e, i, d, 4, 56)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3537(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3157(m, b+c, e, i, d, 4, 24)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3543(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch d {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	}
e:
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l0+b))) = uint8(c)
	goto e
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+7)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+7)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(k)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+5)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(p)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(o)
	b = 6
	c = n
	goto a
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+5)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(h)
	b = 6
	c = j
	goto a
b:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+3)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(e)
	b = 4
	c = g
	goto a
}
func Fn3544(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 1
	Fn3157(m, b+c, e, j, d, g, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != g {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3548(m *base.Module, l0 int32, l1 int32) {
	var i, b, f, g, c, a, d, e, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	f = l1 - int32(uint32(l1)>>1)
	g = 4000000
	if uint32(l1) < uint32(g) {
		goto a
	}
	c = g
b:
	if uint32(c) < uint32(f) {
		goto c
	}
	a = c
d:
	if uint32(a) < 2049 {
		goto e
	}
	d = a << 1
	if d|a <= -1 {
		goto f
	}
	e = m.Env.Malloc(m, d)
	if e == 0 {
		goto g
	}
	Fn3682(m, l0, l1, e, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, e)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 1, d)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3682(m, l0, l1, b, 2048, base.B2i32(uint32(l1) < 65))
	goto h
a:
	c = l1
	goto b
c:
	a = f
	goto d
}
func Fn3550(m *base.Module, l0 int32) {
	a := m.M
	var i, b, c, e, j, f, d, g, k, h, l, n int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	g = 1
	Fn3691(m, b+c, e, j, d, g, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != g {
		n = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		m.G0 = b + 16
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, h, l)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, d, h, e, i, b, c int32
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	if f == 0 {
		goto c
	}
	b = f
	c = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
d:
	Fn2748(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2748(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = m.Env.Malloc(m, int32(2))
	a = m.M
	if e == 0 {
		goto d
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
	b = e
	c = 1
	goto a
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if g != 0 {
		b = g
		c = 0
		goto a
	}
	d = m.Env.Malloc(m, int32(2))
	a = m.M
	if d == 0 {
		goto e
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
	b = d
	c = h
	goto a
}
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, e, n, f, g, o, p, h, b, q, r, s, t, i, c int32
	var u, v, w, x int32
	var j, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	d = int32(uint32(l1)>>(uint(l)%32)) + -2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) <= uint32(d) {
		s = m.G1
		t = m.G0
		i = 32
		c = t - i
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		u = m.G2
		k = base.I64_extend_i32_u(u+i) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = k | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = k | base.I64_extend_i32_u(c+12)
		v = m.G1
		Fn217(m, v+1375, c+16, s+533044)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = n + d*12
		g = *(*int32)(unsafe.Add(a, uint32(f)+8))
		if uint32(l2) < uint32(g) {
			w = *(*int32)(unsafe.Add(a, uint32(f)+4))
			x = *(*int32)(unsafe.Add(a, uint32(w+l2<<2)))
			return x
		}
		o = m.G1
		p = m.G0
		h = 32
		b = p - h
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
		q = m.G2
		j = base.I64_extend_i32_u(q+h) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+12)
		r = m.G1
		Fn217(m, r+1375, b+16, o+533060)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3593(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, c, a, d, g, e int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 12
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 209910
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	Fn214(m, l0, d+1498, a+e)
	b = m.M
	m.G0 = a + c
	return
}
func Fn3616(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, c, a, d, g, e int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 7
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 209973
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	Fn214(m, l0, d+1498, a+e)
	b = m.M
	m.G0 = a + c
	return
}
func Fn3626(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, c, a, d, g, e int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 5
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 209922
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	Fn214(m, l0, d+1498, a+e)
	b = m.M
	m.G0 = a + c
	return
}
func Fn3638(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, c, a, d, g, e int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 6
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 209967
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	Fn214(m, l0, d+1498, a+e)
	b = m.M
	m.G0 = a + c
	return
}
func Fn3650(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, c, a, d, g, e int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 7
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 209402
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	Fn214(m, l0, d+1498, a+e)
	b = m.M
	m.G0 = a + c
	return
}
func Fn3657(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, c, a, d, g, e int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 7
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 209145
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	Fn214(m, l0, d+1498, a+e)
	b = m.M
	m.G0 = a + c
	return
}
func Fn3665(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var f, c, a, d, g, e int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 6
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a))) = d + 209961
	g = m.G2
	e = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+e)<<32 | base.I64_extend_i32_u(a)
	Fn214(m, l0, d+1498, a+e)
	b = m.M
	m.G0 = a + c
	return
}
func Fn3678(m *base.Module, l0 int32, l1 int32) {
	var i, b, c, f, d, a, g, e, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	f = 333333
	if uint32(l1) < uint32(f) {
		goto a
	}
	d = f
b:
	if uint32(d) < uint32(c) {
		goto c
	}
	a = d
d:
	if uint32(a) < 171 {
		goto e
	}
	if 89478486 <= uint32(c) {
		goto f
	}
	g = a * 24
	e = m.Env.Malloc(m, g)
	if e == 0 {
		goto g
	}
	Fn3679(m, l0, l1, e, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, e)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, g)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3679(m, l0, l1, b, 170, base.B2i32(uint32(l1) < 65))
	goto h
a:
	d = l1
	goto b
c:
	a = c
	goto d
}
func Fn3695(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 16)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y, z int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G1
	z = Fn306(m, l0, y+594628, l1, l2)
	a = m.M
	return z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn3691(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn3704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, e, g, b, h, i, j, c, k, l int32
	var n, o, p int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		i = m.G1
		j = m.G0
		c = j - 16
		m.G0 = c
		k = m.G2
		*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(k+69)<<32 | base.I64_extend_i32_u(c+15)
		l = m.G1
		Fn217(m, l+3861, c, i+571700)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = -1
		d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		if d != 0 {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
			g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			b = g + e*28
			n = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = n
			o = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
			p = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
			h = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		return
	}
}
func Fn3705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, g, d, h, b, i int32
	var j, k int64
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 10 {
		j = *(*int64)(unsafe.Add(a, uint32(l1)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l1)+4))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = c + 16
		return
	}
	g = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(g+357)<<32 | base.I64_extend_i32_u(l1)
	d = m.G1
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 2295
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 534876
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, g, n, c, d, o, b, i, p, j, h, q, r, s, t, u int32
	var e, v, k, w, x, y, f, z, A int32
	var B, C, D int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != n {
		goto a
	}
	c = 4
	d = l0 + c
	o = m.G0
	b = o - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = i << 1
	if uint32(c) < uint32(j) {
		goto c
	}
	h = c
d:
	Fn3691(m, b+c, i, p, h, 4, 28)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, r, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G1
	y = m.G0
	f = y - 16
	m.G0 = f
	z = m.G2
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(z+69)<<32 | base.I64_extend_i32_u(f+15)
	A = m.G1
	Fn217(m, A+3861, f, x+571716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = u + g*28
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	B = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + k
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + k
	return
c:
	h = j
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	m.G0 = b + 16
	goto a
}
func Fn3714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d int32
	var e, f, g int64
	if l2 == 0 {
		c = 1
		goto a
	}
	b = m.Env.Malloc(m, l2)
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		c = b
		goto a
	}
	base.MemoryCopy(m, b, l1, l2)
	c = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	e = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g
	return
b:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var h, d, b, c, a, e, f, i int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	*(*int32)(unsafe.Add(g, uint32(b)+12)) = l0 + 8
	c = m.G2
	a = m.G1
	e = 3
	f = 12
	i = Fn900(m, l1, a+459996, 10, a+460006, e, l0+f, c+39, a+460009, e, l0, c+422, a+460012, 6, l0+d, c+95, a+460018, e, b+f, c+423)
	g = m.M
	m.G0 = b + d
	return i
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, i, d, j, e, k, l int32
	var n int64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = m.G1
	Fn3747(m, b+20, g+211800, 6)
	a = m.M
	c = 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if h != c {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(i)
	e = c
b:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	m.G0 = b + 32
	return
c:
	k = m.G1
	l = m.G1
	Fn296(m, l+76355, 43, k+572084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3748(m, b+8, d, j, l1, l2)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n
	e = 0
	goto b
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, f, g, h, i, j, d, k, l, e int32
	c = 0
	b = -432
a:
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f+590292+b+436)))
	if l2 != g {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h+590292+b+432)))
	j = m.Env.Memcmp(m, l1, i, l2)
	a = m.M
	if j == 0 {
		goto c
	}
b:
	d = b + 16
	if d != 0 {
		c = c + 1
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(k)
	return
c:
	l = m.G1
	e = l + 590292
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + c<<4 + 16
	return
}
func Fn3771(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 36)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3775(m *base.Module, l0 int32) int32 {
	var b, a int32
	switch l0 + -35 {
	case 0, 1, 3, 5, 6, 7, 8, 10, 11, 28, 56, 57, 58, 59, 88, 89, 90, 91:
		a = 1
	default:
		b = 0
		if 128 <= uint32(l0) {
			a = b
		} else {
			if uint32(l0+-48) < 10 {
				a = b
			} else {
				if uint32(l0+-65) < 26 {
					a = b
				} else {
					if uint32(l0+-97) < 26 {
						a = b
					} else {
						a = base.B2i32(l0&125 != 60)
					}
				}
			}
		}
	}
	return a
}
func Fn3781(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 112)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3783(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 88)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3799(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, g, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2147483649 < uint32(b) {
		goto a
	}
	if b < 0 {
		goto b
	}
	c = 2
c:
	switch c {
	case 0:
		goto a
	case 1:
		goto d
	default:
	}
	if b == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	d = 16
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	m.Env.Free(m, h)
	a = m.M
a:
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	d = 8
	goto f
b:
	c = b ^ -2147483648
	goto c
}
func Fn3802(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 152)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3807(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, e, i, f, d, j, g, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	if uint32(c) < uint32(f) {
		d = f
	} else {
		d = c
	}
	Fn3691(m, b+c, e, i, d, 4, 40)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 1 {
		l = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		m.G0 = b + 16
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, g, k)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, e, k, f, g, c, h, d, l, i, n, o int32
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = e << 1
	g = l2 + l1
	if uint32(g) < uint32(f) {
		c = f
	} else {
		c = g
	}
	h = 8
	if uint32(h) < uint32(c) {
		d = c
	} else {
		d = h
	}
	Fn3821(m, b+4, e, k, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 1 {
		o = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
		m.G0 = b + 16
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn194(m, i, n)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, j, b, d, e, f, g, h int32
	c = 0
	if c <= l3 {
		if l1 == 0 {
			j = m.Env.Malloc(m, l3)
			a = m.M
			b = j
		} else {
			i = m.Env.Realloc(m, l2, l3)
			a = m.M
			b = i
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			e = 0
		} else {
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			e = d
		}
		f = e
		g = 8
		h = l3
	} else {
		f = 1
		g = 4
		h = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y, z int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G1
	z = Fn306(m, l0, y+518148, l1, l2)
	a = m.M
	return z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn259(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, b, g, e, f, h int32
	d = 1
	if l1&d == 0 {
		f = m.G1
		h = Fn306(m, l0, f+595196, f+474075, l1)
		c = m.M
		return h
	}
	a = int32(uint32(l1) >> 1)
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if uint32(6-b) < uint32(a) {
		e = d
	} else {
		g = m.G1
		if a == 0 {
		} else {
			base.MemoryCopy(m, l0+b+4, g+474075, a)
		}
		*(*int32)(unsafe.Add(c, uint32(l0))) = b + a
		e = 0
	}
	return e
}
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, a, b, f, g, e int32
	d = 1
	if l2&d == 0 {
		goto b
	}
	a = int32(uint32(l2) >> 1)
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if uint32(6-b) < uint32(a) {
		e = d
		goto a
	}
	if a == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+b+4, l1, a)
c:
	*(*int32)(unsafe.Add(c, uint32(l0))) = b + a
	return 0
a:
	return e
b:
	f = m.G1
	g = Fn306(m, l0, f+595196, l1, l2)
	c = m.M
	e = g
	goto a
}
func Fn3847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, b, j, k, d, f, e, l, n int32
	var o, g, h int64
	i = m.G0
	c = 32
	b = i - c
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	f = m.G2
	g = 32
	h = base.I64_extend_i32_u(f+c) << (uint(g) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h | base.I64_extend_i32_u(d+12)
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h | base.I64_extend_i32_u(d+e)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(f+e)<<(uint(g)%64) | base.I64_extend_i32_u(b)
	l = m.G1
	n = Fn306(m, k, j, l+416, b+e)
	a = m.M
	m.G0 = b + c
	return n
}
func Fn3855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, f, k, g, d, h, e, l, i, n, o int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = f << 1
		if uint32(c) < uint32(g) {
			d = g
		} else {
			d = c
		}
		h = 8
		if uint32(h) < uint32(d) {
			e = d
		} else {
			e = h
		}
		Fn3856(m, b+4, f, k, e)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if l != 1 {
			o = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
			m.G0 = b + 16
			return
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		n = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if i == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, i, n)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, i, j, b, d, e, f, g, h int32
	c = 0
	if c <= l3 {
		if l1 == 0 {
			j = m.Env.Malloc(m, l3)
			a = m.M
			b = j
		} else {
			i = m.Env.Realloc(m, l2, l3)
			a = m.M
			b = i
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			e = 0
		} else {
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			e = d
		}
		f = e
		g = 8
		h = l3
	} else {
		f = 1
		g = 4
		h = c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, f, g, h, e, b, i int32
	c = m.Env.Write(m, int32(2), l2, l3)
	a = m.M
	if c != -1 {
		i = 255
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		return
	}
	d = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	g = m.G45
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == d+595508 {
	} else {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = e + 595508
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(b)
	return
}
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, h, i, j, g, b, k int32
	c = 16
	if uint32(l3) < uint32(c) {
		d = l3
	} else {
		d = c
	}
	e = m.Env.Writev(m, int32(2), l2, d)
	a = m.M
	if e != -1 {
		k = 255
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		return
	}
	f = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	i = m.G45
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == f+595508 {
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45]))) = g + 595508
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(b)
	return
}
func Fn3879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, b, f int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if d == c {
		Fn3854(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		b = m.Env.Malloc(m, int32(8))
		a = m.M
		if b == 0 {
			Fn2748(m, 8, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 595944
			*(*int32)(unsafe.Add(a, uint32(l0))) = b
			return
		}
	}
}
func Fn3890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, c, d, o, e, f, b, p, q, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == -1 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(a, uint32(o)))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		if b&1 == 0 {
			r = Fn306(m, d, c, f, b)
			a = m.M
			return r
		}
		p = *(*int32)(unsafe.Add(a, uint32(c)+12))
		q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, f, int32(uint32(b)>>1))
		a = m.M
		return q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, h, i, j)
	a = m.M
	return n
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, d, p, c, f, j, k, q, l, g, n, h, r, s, t int32
	var u, v, e, w, i, x, y int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(o-d) {
		goto d
	}
	p = m.G0
	c = p - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = m.G1
	y = Fn306(m, l0, x+595600, l1, l2)
	a = m.M
	return y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = v
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = k << 1
	if uint32(f) < uint32(l) {
		goto g
	}
	g = f
h:
	n = 8
	if uint32(n) < uint32(g) {
		goto i
	}
	h = n
j:
	Fn3856(m, c+4, k, q, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 1 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = l
	goto h
i:
	h = g
	goto j
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = c + 16
	goto f
}
func Fn3909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, c, g, h, l, d, i, e, f, n, j, o, p int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = l2 + l1
	if uint32(l2) <= uint32(c) {
		g = 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l4 == 1 {
			d = 8
		} else {
			d = g
		}
		i = h << 1
		if uint32(c) < uint32(i) {
			e = i
		} else {
			e = c
		}
		if uint32(e) < uint32(d) {
			f = d
		} else {
			f = e
		}
		Fn3910(m, b+g, h, l, f, l3, l4)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if n != 1 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
			m.G0 = b + 16
			return
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+8))
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j == 0 {
			Fn256(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn194(m, j, o)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn256(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i, y, z int32
	if l2&1 == 0 {
		goto c
	}
	b = int32(uint32(l2) >> 1)
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(p-d) {
		goto d
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = b + d
	if uint32(b) <= uint32(f) {
		goto e
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G1
	z = Fn306(m, l0, y+597064, l1, l2)
	a = m.M
	return z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + b
	return 0
b:
	if b == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, x+e, l1, b)
	i = e
	goto a
d:
	if b == 0 {
		i = d
		goto a
	}
	e = d
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = w
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(n) {
		goto i
	}
	h = g
j:
	Fn3910(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = o
	goto h
i:
	h = n
	goto j
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	m.G0 = c + 16
	goto f
}
