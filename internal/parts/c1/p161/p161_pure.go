//go:build !arm64 && !amd64

package p161

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p160"
	"unsafe"
)

func Fn438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto c
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn579(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+115 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+878996+d<<2+3124))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn664(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn663(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn771(m, k)
	a = m.M
	Fn771(m, j)
	a = m.M
	Fn771(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn891(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+312 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+882804+d<<2+736))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn941(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G11
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn944(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G26
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+68582)
	a = m.M
	return -1
f:
	A = Fn941(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G23
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G30
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G23
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn1051(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+381 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[5]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1058(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+383 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[7]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1073(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+389 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[9]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1078(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+391 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[11]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1083(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+393 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[13]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1103(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+401 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[15]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1108(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+403 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[17]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1113(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+405 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[19]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1118(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+407 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+883668+d<<2)+uint32(_consts[21]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn1295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn1176(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1298(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn1386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn1404(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn1503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn1463(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1507(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn1686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1677(m, k)
	a = m.M
	Fn1677(m, j)
	a = m.M
	Fn1677(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1753(m, k)
	a = m.M
	Fn1753(m, j)
	a = m.M
	Fn1753(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1871(m, k)
	a = m.M
	Fn1871(m, j)
	a = m.M
	Fn1871(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn1940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn1945(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1944(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn1998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn1990(m, k)
	a = m.M
	Fn1990(m, j)
	a = m.M
	Fn1990(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2120(m, k)
	a = m.M
	Fn2120(m, j)
	a = m.M
	Fn2120(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2275(m, k)
	a = m.M
	Fn2275(m, j)
	a = m.M
	Fn2275(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn2393(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2415(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn2408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn2479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2468(m, k)
	a = m.M
	Fn2468(m, j)
	a = m.M
	Fn2468(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G23
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G30
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G23
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn2490(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, d, f, p, q, g, r, e, h, s, t, i, u, j, v int32
	var w, c, x, k, y, z, l, n int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	u = m.G33
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j {
		goto d
	}
	v = m.G33
	*(*int32)(unsafe.Add(a, uint32(v))) = j + 1
d:
	w = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	x = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k {
		goto e
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = k + 1
e:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	return c
a:
	Fn2468(m, b)
	a = m.M
	l = 0
	Fn2468(m, l)
	a = m.M
	n = m.G1
	Fn2491(m, n+78454, 578, n+843)
	a = m.M
	return l
}
func Fn2539(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1198 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+897956+d<<2+1668))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn2659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn2582(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2661(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn2676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2664(m, k)
	a = m.M
	Fn2664(m, j)
	a = m.M
	Fn2664(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn2790(m, k)
	a = m.M
	Fn2790(m, j)
	a = m.M
	Fn2790(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn2963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn2930(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2965(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn3025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn3055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3046(m, k)
	a = m.M
	Fn3046(m, j)
	a = m.M
	Fn3046(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3127(m, k)
	a = m.M
	Fn3127(m, j)
	a = m.M
	Fn3127(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn3241(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn3240(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn3278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3266(m, k)
	a = m.M
	Fn3266(m, j)
	a = m.M
	Fn3266(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3334(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1654 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+904468+d<<2+1428))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn3402(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn3410(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn3430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3427(m, k)
	a = m.M
	Fn3427(m, j)
	a = m.M
	Fn3427(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3433(m, k)
	a = m.M
	Fn3433(m, j)
	a = m.M
	Fn3433(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3524(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1746 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+906260+d<<2+708))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3591(m, k)
	a = m.M
	Fn3591(m, j)
	a = m.M
	Fn3591(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3597(m, k)
	a = m.M
	Fn3597(m, j)
	a = m.M
	Fn3597(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3663(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1835 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+907284+d<<2+760))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3668(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1837 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+907284+d<<2+796))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3673(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1839 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+907284+d<<2+832))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3678(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1841 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+907284+d<<2+868))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3747(m, k)
	a = m.M
	Fn3747(m, j)
	a = m.M
	Fn3747(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn3868(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn3916(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto b
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn3933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3926(m, k)
	a = m.M
	Fn3926(m, j)
	a = m.M
	Fn3926(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn3995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn3986(m, k)
	a = m.M
	Fn3986(m, j)
	a = m.M
	Fn3986(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4102(m, k)
	a = m.M
	Fn4102(m, j)
	a = m.M
	Fn4102(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn4135(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn4136(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn4137(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn4138(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4272(m, k)
	a = m.M
	Fn4272(m, j)
	a = m.M
	Fn4272(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4345(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2227 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+912500+d<<2+728))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4352(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2229 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+912500+d<<2+764))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4357(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2231 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+912500+d<<2+800))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4428(m, k)
	a = m.M
	Fn4428(m, j)
	a = m.M
	Fn4428(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4454(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn4539(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn4538(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn4600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn4564(m, k)
	a = m.M
	Fn4564(m, j)
	a = m.M
	Fn4564(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn4624(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn4625(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn4626(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn4627(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn4702(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2400 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2+3572))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4717(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2406 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2+3680))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4800(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2438 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2)+uint32(_consts[64]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4805(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2440 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2)+uint32(_consts[66]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4810(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2442 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2)+uint32(_consts[68]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4815(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2444 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2)+uint32(_consts[70]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4820(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2446 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[71])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2)+uint32(_consts[72]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4825(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2448 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2)+uint32(_consts[74]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4830(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2450 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+914436+d<<2)+uint32(_consts[76]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto b
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn4920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn4912(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn4923(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn5015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[77])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5007(m, k)
	a = m.M
	Fn5007(m, j)
	a = m.M
	Fn5007(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto c
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn5117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[78])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5107(m, k)
	a = m.M
	Fn5107(m, j)
	a = m.M
	Fn5107(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5178(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2736 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+920500+d<<2+444))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5183(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2738 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+920500+d<<2+480))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5235(m, k)
	a = m.M
	Fn5235(m, j)
	a = m.M
	Fn5235(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5320(m, k)
	a = m.M
	Fn5320(m, j)
	a = m.M
	Fn5320(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[83])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5325(m, k)
	a = m.M
	Fn5325(m, j)
	a = m.M
	Fn5325(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5436(m, k)
	a = m.M
	Fn5436(m, j)
	a = m.M
	Fn5436(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5441(m, k)
	a = m.M
	Fn5441(m, j)
	a = m.M
	Fn5441(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[86])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5446(m, k)
	a = m.M
	Fn5446(m, j)
	a = m.M
	Fn5446(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5451(m, k)
	a = m.M
	Fn5451(m, j)
	a = m.M
	Fn5451(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5460(m, k)
	a = m.M
	Fn5460(m, j)
	a = m.M
	Fn5460(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[89])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5528(m, k)
	a = m.M
	Fn5528(m, j)
	a = m.M
	Fn5528(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5648(m *base.Module) int32 {
	a := m.M
	var j, c, e, k, f, l, g, n, o, p, q, r, s, b, d, t int32
	var h, i int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G23
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = d
		t = m.G22
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = b + 927052
		h = b + 926772
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = b + 927076
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = b + 926560
		i = 0
	} else {
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			o = m.G1
			p = m.G9
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+68755, c)
			a = m.M
		}
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97]))) = 0
		i = -1
	}
	m.G0 = c + 16
	return i
}
func Fn5657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5645(m, k)
	a = m.M
	Fn5645(m, j)
	a = m.M
	Fn5645(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, q, d, e, f, g, h, i, j, k, l, n, o, p int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, q, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
				if l1 == 2 {
				} else {
					h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					i = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < i {
					} else {
						*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
					}
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
						if l1 == 4 {
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							n = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < n {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
							}
							if l1 == 5 {
							} else {
								o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								p = *(*int32)(unsafe.Add(a, uint32(o)))
								if 1073741823 < p {
								} else {
									*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn5801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn5782(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn5803(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn5815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5806(m, k)
	a = m.M
	Fn5806(m, j)
	a = m.M
	Fn5806(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn5905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn5895(m, k)
	a = m.M
	Fn5895(m, j)
	a = m.M
	Fn5895(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6024(m, k)
	a = m.M
	Fn6024(m, j)
	a = m.M
	Fn6024(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6030(m, k)
	a = m.M
	Fn6030(m, j)
	a = m.M
	Fn6030(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6103(m, k)
	a = m.M
	Fn6103(m, j)
	a = m.M
	Fn6103(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6109(m, k)
	a = m.M
	Fn6109(m, j)
	a = m.M
	Fn6109(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6249(m, k)
	a = m.M
	Fn6249(m, j)
	a = m.M
	Fn6249(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[111])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6256(m, k)
	a = m.M
	Fn6256(m, j)
	a = m.M
	Fn6256(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6408(m, k)
	a = m.M
	Fn6408(m, j)
	a = m.M
	Fn6408(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[113])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6559(m, k)
	a = m.M
	Fn6559(m, j)
	a = m.M
	Fn6559(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[114])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6726(m, k)
	a = m.M
	Fn6726(m, j)
	a = m.M
	Fn6726(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6797(m, k)
	a = m.M
	Fn6797(m, j)
	a = m.M
	Fn6797(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6803(m, k)
	a = m.M
	Fn6803(m, j)
	a = m.M
	Fn6803(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6921(m, k)
	a = m.M
	Fn6921(m, j)
	a = m.M
	Fn6921(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn6949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn7071(m, l0, f)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn7070(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn7030(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3751 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[118])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+935732+d<<2+1948))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7035(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3753 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+935732+d<<2+1984))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7128(m, k)
	a = m.M
	Fn7128(m, j)
	a = m.M
	Fn7128(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7147(m *base.Module) int32 {
	a := m.M
	var l, b, c, n, o, p, f, e, q, g, h, r, i, d, s, t int32
	var u, j, k int32
	var v int64
	l = m.G0
	b = l - 16
	m.G0 = b
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	f = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = f
	if f == 0 {
		goto a
	}
	e = m.G1
	v = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = v
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	i = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	j = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = j
	if j != 0 {
		k = 0
		goto b
	}
a:
	k = -1
b:
	m.G0 = b + 16
	return k
}
func Fn7152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7144(m, k)
	a = m.M
	Fn7144(m, j)
	a = m.M
	Fn7144(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, g, b, h, o, i, p, q, r, s, c, t, j, k, l int32
	var y, z, n, u, A, B, C, D, d, v, e, f int32
	w = m.G5
	if l0 == w {
		goto c
	}
	x = m.G5
	if l1 == x {
		goto c
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto e
	}
	c = int32(uint32(b) >> 3)
f:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto g
	}
	t = c<<2 + 8
	j = l0 + t
	k = l1 + t
	l = c
h:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	n = y - z
	if uint32(l) < 2 {
		d = n
		goto d
	}
	u = -4
	if n == 0 {
		j = j + u
		k = k + u
		l = l + -1
		goto h
	}
	d = n
d:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto i
	}
	v = d
j:
	e = v
b:
	return int32(uint32(e) >> 31)
a:
	return f
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = C - D
	goto d
c:
	A = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	B = Fn7211(m, A)
	a = m.M
	f = B
	goto a
e:
	o = 3
	i = b & o
	p = h & o
	if !(uint32(i) <= uint32(p)) {
		e = -1
		goto b
	}
	if !(uint32(p) <= uint32(i)) {
		e = 1
		goto b
	}
	q = 3
	r = int32(uint32(b) >> (uint(q) % 32))
	s = (r - int32(uint32(h)>>(uint(q)%32))) * (1 - i)
	if s != 0 {
		e = s
		goto b
	}
	c = r
	goto f
i:
	v = 0 - d
	goto j
}
func Fn7238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7235(m, k)
	a = m.M
	Fn7235(m, j)
	a = m.M
	Fn7235(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7241(m, k)
	a = m.M
	Fn7241(m, j)
	a = m.M
	Fn7241(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7337(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3909 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+938804+d<<2+1976))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7388(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3929 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+938804+d<<2+2336))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, r, s, g, h, t, b, u, v int32
	var w, x, y, d, i, j, c int32
	k = m.G5
	if l1 != k {
		goto e
	}
	l = m.G5
	if l0 != l {
		goto b
	}
	return 1
a:
	return c
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G12
	if e == n {
		goto b
	}
	o = m.G11
	if e != o {
		goto g
	}
	if l0 != l1 {
		goto b
	}
	return 1
g:
	p = m.G17
	if e != p {
		goto b
	}
	if l0 == l1 {
		return 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != q {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r != s {
		goto c
	}
	g = 1
	if f == g {
		c = g
		goto a
	}
	h = 16
	t = m.Env.Memcmp(m, l0+h, l1+h, f)
	a = m.M
	if t == 0 {
		c = g
		goto a
	}
c:
	return 0
f:
	u = m.G33
	if b == u {
		goto d
	}
	v = m.G34
	if b == v {
		goto d
	}
	w = m.G5
	if b != w {
		goto h
	}
d:
	x = m.G33
	d = base.B2i32(b == x)
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
	goto a
h:
	y = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	d = y
	goto i
}
func Fn7484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn7488(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn7487(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn7496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto c
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn7561(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4071 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+941236+d<<2+628))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn7618(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn7626(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn7651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G23
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G30
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G23
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn7725(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, d, q, e, f, r, s, g, h, t, i, u, j, v, k int32
	var w, l, x, n int32
	var o, b, y float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = m.G12
	if c != p {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = q * (1 - d&3)
	if e != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 1073741823 {
		goto f
	}
	return l1
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	t = m.G43
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if t != i {
		n = i
		goto g
	}
	u = m.G43
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j {
		goto a
	}
	v = m.G43
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	if k != 0 {
		goto a
	}
	w = m.G43
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a:
	l = 0
	x = m.G1
	Fn7774(m, l0, l1, x+98311, l)
	a = m.M
	n = l
g:
	return n
b:
	y = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	s = m.Env.PyFloat_FromDouble(m, base.F64_add(b, y))
	a = m.M
	return s
e:
	b = base.F64_convert_i32_s(e)
	goto b
d:
	o = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(o, float64(-1)) != 0 {
		b = o
		goto b
	}
	r = m.Env.PyErr_Occurred(m)
	a = m.M
	if r == 0 {
		b = float64(-1)
		goto b
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	return l1
}
func Fn7781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, b, p, c, d, e, q, f, g, r, s, h, t, i int32
	var j, u, v, w, x, k int32
	l = m.G5
	if l0 == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G11
	if n != o {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(b) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = p * (1 - b&3)
	if c != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		k = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
b:
	return k
d:
	w = m.G5
	x = m.Env.PyNumber_Add(m, w, l1)
	a = m.M
	k = x
	goto b
a:
	v = Fn7779(m, l0, l1)
	a = m.M
	return v
c:
	t = m.G11
	i = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto a
	}
	u = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto g
	}
	return l0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(e) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = q * (1 - e&3)
	if f != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto i
	}
	return l0
h:
	r = m.Env.PyLong_FromSsize_t(m, f+c)
	a = m.M
	return r
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	return l0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	return l0
}
func Fn7810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn7918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7894(m, k)
	a = m.M
	Fn7894(m, j)
	a = m.M
	Fn7894(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G23
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G30
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G23
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn8012(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4275 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+944148+d<<2+2688))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8037(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8047(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4287 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+944148+d<<2+2904))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8052(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4289 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+944148+d<<2+2940))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn8132(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8131(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn8158(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn8350(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8356(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8362(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn8468(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8480(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn8530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[146])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8514(m, k)
	a = m.M
	Fn8514(m, j)
	a = m.M
	Fn8514(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn8703(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8736(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn8774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8758(m, k)
	a = m.M
	Fn8758(m, j)
	a = m.M
	Fn8758(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[148])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8903(m, k)
	a = m.M
	Fn8903(m, j)
	a = m.M
	Fn8903(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn8961(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8970(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn8969(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G11
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn8971(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G26
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+68582)
	a = m.M
	return -1
f:
	A = Fn8969(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn8979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto c
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn8986(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G11
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn8990(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G26
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+68582)
	a = m.M
	return -1
f:
	A = Fn8986(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G23
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G30
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G23
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn9078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9066(m, k)
	a = m.M
	Fn9066(m, j)
	a = m.M
	Fn9066(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto c
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn9152(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4922 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+971332+d<<2+2780))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9231(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9313(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9261(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9431(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5067 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+974308+d<<2+1644))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9477(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G11
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn9481(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G26
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+68582)
	a = m.M
	return -1
f:
	A = Fn9477(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn9486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9476(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9491(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9530(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9536(m, k)
	a = m.M
	Fn9536(m, j)
	a = m.M
	Fn9536(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9608(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9616(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9619(m, k)
	a = m.M
	Fn9619(m, j)
	a = m.M
	Fn9619(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9676(m, k)
	a = m.M
	Fn9676(m, j)
	a = m.M
	Fn9676(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn9766(m, k)
	a = m.M
	Fn9766(m, j)
	a = m.M
	Fn9766(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn9806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G23
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G30
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G23
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn9923(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5307 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[158])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+977540+d<<2+3832))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9929(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5309 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+977540+d<<2+3868))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn10067(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10125(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn10165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[160])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10156(m, k)
	a = m.M
	Fn10156(m, j)
	a = m.M
	Fn10156(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G23
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G30
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G23
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn10361(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn10428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10419(m, k)
	a = m.M
	Fn10419(m, j)
	a = m.M
	Fn10419(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10442(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5704 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+983476+d<<2+444))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10508(m, k)
	a = m.M
	Fn10508(m, j)
	a = m.M
	Fn10508(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[165])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10649(m, k)
	a = m.M
	Fn10649(m, j)
	a = m.M
	Fn10649(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10725(m, k)
	a = m.M
	Fn10725(m, j)
	a = m.M
	Fn10725(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10814(m, k)
	a = m.M
	Fn10814(m, j)
	a = m.M
	Fn10814(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11097(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn11103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn11109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, d, p, e, f, q, r, g, h, s, i, t, j, u, k int32
	var v, w, l int32
	var n, b, x float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G12
	if c != o {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = p * (1 - d&3)
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 1073741823 {
		goto h
	}
	return l1
c:
	return l
d:
	l = 0
	goto c
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	s = m.G43
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if s != i {
		l = i
		goto c
	}
	t = m.G43
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto a
	}
	u = m.G43
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	if k != 0 {
		goto a
	}
	v = m.G43
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a:
	w = m.G1
	Fn11088(m, l0, l1, w+98311, l2)
	a = m.M
	goto d
b:
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = m.Env.PyFloat_FromDouble(m, base.F64_add(b, x))
	a = m.M
	return r
g:
	b = base.F64_convert_i32_s(e)
	goto b
f:
	n = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		b = n
		goto b
	}
	q = m.Env.PyErr_Occurred(m)
	a = m.M
	if q == 0 {
		b = float64(-1)
		goto b
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	return l1
}
func Fn11119(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn11135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, k, w, c, e, l, n, o, p, q, b, r, s, f, g int32
	var h, x, y, i, t, z, A, B, C, d, D, E, j int32
	u = m.G5
	if l0 != u {
		goto d
	}
	v = m.G5
	if l1 != v {
		goto c
	}
	return 0
b:
	return base.B2i32(j != 0)
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = D - E
	goto b
a:
	return d
c:
	B = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	C = Fn11078(m, B)
	a = m.M
	d = C
	goto a
d:
	if l0 == l1 {
		d = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G11
	if k != w {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto g
	}
	b = int32(uint32(c) >> 3)
h:
	r = 0
	if b == r {
		d = r
		goto a
	}
	if b == 1 {
		goto e
	}
	s = b<<2 + 8
	f = l0 + s
	g = l1 + s
	h = b
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	i = x - y
	if uint32(h) < 2 {
		j = i
		goto b
	}
	t = -4
	if i == 0 {
		f = f + t
		g = g + t
		h = h + -1
		goto i
	}
	j = i
	goto b
f:
	z = m.G12
	if k != z {
		goto c
	}
	A = Fn11073(m, l0, l1)
	a = m.M
	return A
g:
	l = 3
	n = c & l
	if n != e&l {
		return 1
	}
	o = 1
	p = 3
	q = int32(uint32(c) >> (uint(p) % 32))
	if base.B2i32(q-int32(uint32(e)>>(uint(p)%32)) != 0)&base.B2i32(n != o) != 0 {
		d = o
		goto a
	}
	b = q
	goto h
}
func Fn11163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, b, p, c, d, e, q, f, g, r, s, h, t, i int32
	var j, u, v, w, x, k int32
	l = m.G5
	if l0 == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G11
	if n != o {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(b) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = p * (1 - b&3)
	if c != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		k = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
b:
	return k
d:
	w = m.G5
	x = m.Env.PyNumber_Add(m, w, l1)
	a = m.M
	k = x
	goto b
a:
	v = Fn11109(m, l0, l1, 0)
	a = m.M
	return v
c:
	t = m.G11
	i = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto a
	}
	u = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto g
	}
	return l0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(e) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = q * (1 - e&3)
	if f != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto i
	}
	return l0
h:
	r = m.Env.PyLong_FromSsize_t(m, f+c)
	a = m.M
	return r
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	return l0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	return l0
}
func Fn11224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn11145(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn11227(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn11327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11319(m, k)
	a = m.M
	Fn11319(m, j)
	a = m.M
	Fn11319(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11398(m, k)
	a = m.M
	Fn11398(m, j)
	a = m.M
	Fn11398(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11425(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, f, p, q, r, d, g, s, t, h, u, e, i, v, w int32
	var j, c, x, k, y, z, l, n int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	o = m.G33
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto b
	}
	p = m.G33
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
b:
	q = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	x = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k {
		goto e
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = k + 1
e:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	return c
a:
	Fn11398(m, b)
	a = m.M
	l = 0
	Fn11398(m, l)
	a = m.M
	n = m.G1
	Fn11411(m, n+78902, 70, n+2493)
	a = m.M
	return l
}
func Fn11426(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, f, p, q, r, d, g, s, t, h, u, e, i, v, w int32
	var j, c, x, k, y, z, l, n int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	o = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto b
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
b:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	x = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k {
		goto e
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = k + 1
e:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	return c
a:
	Fn11398(m, b)
	a = m.M
	l = 0
	Fn11398(m, l)
	a = m.M
	n = m.G1
	Fn11411(m, n+78902, 137, n+2493)
	a = m.M
	return l
}
func Fn11508(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G11
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn11491(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G26
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+68582)
	a = m.M
	return -1
f:
	A = Fn11508(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn11511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G33
	if a == n {
		goto c
	}
	o = m.G34
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G33
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn11532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11524(m, k)
	a = m.M
	Fn11524(m, j)
	a = m.M
	Fn11524(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11623(m, k)
	a = m.M
	Fn11623(m, j)
	a = m.M
	Fn11623(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn11767(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn11772(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn11822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11810(m, k)
	a = m.M
	Fn11810(m, j)
	a = m.M
	Fn11810(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11891(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6488 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1001428+d<<2+2892))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto c
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn11940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn11944(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G35
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G36
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+39442, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn11943(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn12113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn12106(m, k)
	a = m.M
	Fn12106(m, j)
	a = m.M
	Fn12106(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn12120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto c
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn12143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn12133(m, k)
	a = m.M
	Fn12133(m, j)
	a = m.M
	Fn12133(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn12250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G23
	if e == p {
		goto c
	}
	h = m.G18
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G16
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G22
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn12287(m *base.Module) int32 {
	a := m.M
	var l, b, d, n, e, f, g, o, c, p, q, h, r, s, i, t int32
	var u, j, k int32
	var v int64
	l = m.G0
	b = l - 16
	m.G0 = b
	d = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	v = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	g = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))) = g
	if g == 0 {
		goto a
	}
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = m.G19
	if p != q {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
d:
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181]))) = c
b:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = m.G1
	j = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182]))) = j
	if j != 0 {
		k = 0
		goto e
	}
a:
	k = -1
e:
	m.G0 = b + 16
	return k
c:
	s = m.G1
	i = m.Env.PyFrozenSet_New(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181]))) = i
	if i == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn12283(m, k)
	a = m.M
	Fn12283(m, j)
	a = m.M
	Fn12283(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+88282, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
