//go:build !arm64 && !amd64

package p167

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166"
	"unsafe"
)

func Fn243(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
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
	Fn236(m, k)
	a = m.M
	Fn236(m, j)
	a = m.M
	Fn236(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn343(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn325(m, k)
	a = m.M
	Fn325(m, j)
	a = m.M
	Fn325(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn357(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, c, z, d, A, B, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	j = m.G5
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = m.Env.PyDict_SetItem(m, b, n, p)
	a = m.M
	if q < 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	t = m.G5
	u = m.Env.PyDict_SetItem(m, b, s, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	z = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d {
		goto c
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	return c
b:
	g = m.G1
	Fn359(m, g+79186, 959, g+2146)
	a = m.M
	return 0
a:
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
	goto b
}
func Fn417(m *base.Module, l0 int32) {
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
	if q != o+54 {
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
	*(*int32)(unsafe.Add(a, uint32(j+860884+d<<2+2844))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn618(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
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
	Fn602(m, k)
	a = m.M
	Fn602(m, j)
	a = m.M
	Fn602(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, k, w, x, y, c, e, l, n, o, p, q, b, r, s int32
	var f, g, h, z, A, i, t, B, C, d, D, E, j int32
	u = m.G5
	if l1 != u {
		goto d
	}
	v = m.G5
	if l0 != v {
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
	C = Fn782(m, B)
	a = m.M
	d = C
	goto a
d:
	if l0 == l1 {
		d = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = m.G22
	if k == w {
		x = Fn772(m, l0, l1)
		a = m.M
		return x
	}
	y = m.G25
	if k != y {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto f
	}
	b = int32(uint32(c) >> 3)
g:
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
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	i = z - A
	if uint32(h) < 2 {
		j = i
		goto b
	}
	t = -4
	if i == 0 {
		f = f + t
		g = g + t
		h = h + -1
		goto h
	}
	j = i
	goto b
f:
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
	goto g
}
func Fn843(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn943(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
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
	Fn924(m, k)
	a = m.M
	Fn924(m, j)
	a = m.M
	Fn924(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn950(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, c, z, d, A, B, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	j = m.G23
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	z = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d {
		goto c
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	return c
b:
	g = m.G1
	Fn956(m, g+79582, 222, g+2608)
	a = m.M
	return 0
a:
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
	goto b
}
func Fn1025(m *base.Module, l0 int32) int32 {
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
func Fn1029(m *base.Module, l0 int32) {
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
	if q != o+397 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+866948+d<<2+2356))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1035(m *base.Module, l0 int32) {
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
	if q != o+399 {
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
	*(*int32)(unsafe.Add(a, uint32(j+866948+d<<2+2392))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1188(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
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
	Fn1180(m, k)
	a = m.M
	Fn1180(m, j)
	a = m.M
	Fn1180(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn1294(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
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
	Fn1261(m, k)
	a = m.M
	Fn1261(m, j)
	a = m.M
	Fn1261(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[17])))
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
	y = m.G9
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
	s = m.G20
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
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
func Fn1417(m *base.Module, l0 int32) {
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
	if q != o+599 {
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
	*(*int32)(unsafe.Add(a, uint32(j+870148+d<<2+3668))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn1558(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn1596(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn1601(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn1662(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, i, g, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e int32
	var x, y, z, A, B, b, f float64
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G25
	if d != i {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(g) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = base.F64_convert_i32_s(j * (1 - g&3))
b:
	w = m.Env.PyFloat_FromDouble(m, f)
	a = m.M
	e = w
c:
	m.G0 = c + 16
	return e
a:
	if base.F64_ne(b, float64(-1)) != 0 {
		f = b
		goto b
	}
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		f = float64(-1)
		goto b
	}
	e = 0
	goto c
e:
	B = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	b = B
	goto a
d:
	k = m.G11
	if d != k {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l&64 == 0 {
		goto g
	}
	n = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = Fn1665(m, l0, n, o)
	a = m.M
	b = x
	goto a
f:
	p = m.G10
	if d != p {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn1665(m, l0, l0+16, q)
	a = m.M
	b = z
	goto a
g:
	y = Fn1666(m, l0)
	a = m.M
	b = y
	goto a
h:
	r = m.G26
	if d == r {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		A = Fn1665(m, l0, s, t)
		a = m.M
		b = A
		goto a
	}
	u = m.Env.PyNumber_Float(m, l0)
	a = m.M
	e = u
	goto c
}
func Fn1705(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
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
	Fn1694(m, k)
	a = m.M
	Fn1694(m, j)
	a = m.M
	Fn1694(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn1891(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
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
	Fn1872(m, k)
	a = m.M
	Fn1872(m, j)
	a = m.M
	Fn1872(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn1953(m *base.Module, l0 int32) {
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
	if q != o+970 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+876036+d<<2+2652))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn2056(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn2165(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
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
	Fn2149(m, k)
	a = m.M
	Fn2149(m, j)
	a = m.M
	Fn2149(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn2218(m *base.Module, l0 int32) {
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
	if q != o+1140 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+879140+d<<2+2200))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn2238(m *base.Module, l0 int32) {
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
	if q != o+1146 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+879140+d<<2+2308))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn2250(m *base.Module, l0 int32) {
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
	if q != o+1150 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+879140+d<<2+2380))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn2316(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn2338(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn2507(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2418(m, k)
	a = m.M
	Fn2418(m, j)
	a = m.M
	Fn2418(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn2522(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2513(m, k)
	a = m.M
	Fn2513(m, j)
	a = m.M
	Fn2513(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn2631(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2623(m, k)
	a = m.M
	Fn2623(m, j)
	a = m.M
	Fn2623(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn2702(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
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
	Fn2699(m, k)
	a = m.M
	Fn2699(m, j)
	a = m.M
	Fn2699(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn2724(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2714(m, k)
	a = m.M
	Fn2714(m, j)
	a = m.M
	Fn2714(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn2978(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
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
	Fn2975(m, k)
	a = m.M
	Fn2975(m, j)
	a = m.M
	Fn2975(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn2992(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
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
	Fn2985(m, k)
	a = m.M
	Fn2985(m, j)
	a = m.M
	Fn2985(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn3142(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3129(m, k)
	a = m.M
	Fn3129(m, j)
	a = m.M
	Fn3129(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn3160(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn3129(m, b)
	a = m.M
	h = 0
	Fn3129(m, h)
	a = m.M
	i = m.G1
	Fn3161(m, i+78993, 2146, i+811)
	a = m.M
	return h
}
func Fn3216(m *base.Module, l0 int32) int32 {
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
func Fn3331(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3332(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3356(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3401(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_le(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3446(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3439(m, k)
	a = m.M
	Fn3439(m, j)
	a = m.M
	Fn3439(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn3527(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3573(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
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
	Fn3562(m, k)
	a = m.M
	Fn3562(m, j)
	a = m.M
	Fn3562(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn3640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, h, r, s, t, k, d, i, e, u, v, j, l, w, f, n int32
	var b, x, y, z, A, B, g, o, p, c int32
	q = m.G5
	if l1 == q {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = m.G22
	if h == r {
		goto b
	}
	s = m.G25
	if h != s {
		goto e
	}
	if l0 != l1 {
		goto b
	}
	return 1
a:
	return c
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
e:
	t = m.G10
	if h != t {
		goto b
	}
	k = 1
	if l0 == l1 {
		c = k
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d < i {
		goto g
	}
	e = i
h:
	if e != 0 {
		goto i
	}
	if d == 0 {
		c = k
		goto a
	}
j:
	return 0
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	j = u - v
	if e < 2 {
		f = j
		goto c
	}
	if j != 0 {
		f = j
		goto c
	}
	l = 16
	w = m.Env.Memcmp(m, l0+l, l1+l, e)
	a = m.M
	f = w
c:
	if f != 0 {
		goto k
	}
	n = d - i
l:
	if n < 1 {
		c = 1
		goto a
	}
	goto j
g:
	e = d
	goto h
k:
	n = f
	goto l
f:
	x = m.G23
	if b == x {
		goto d
	}
	y = m.G24
	if b == y {
		goto d
	}
	z = m.G5
	if b != z {
		goto m
	}
d:
	A = m.G23
	g = base.B2i32(b == A)
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = g
	goto a
m:
	B = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	g = B
	goto n
}
func Fn3655(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3684(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3674(m, k)
	a = m.M
	Fn3674(m, j)
	a = m.M
	Fn3674(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn3821(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_le(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3836(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3837(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3839(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_le(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3842(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3870(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn3911(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, i, g, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e int32
	var x, y, z, A, B, b, f float64
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G25
	if d != i {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(g) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = base.F64_convert_i32_s(j * (1 - g&3))
b:
	w = m.Env.PyFloat_FromDouble(m, f)
	a = m.M
	e = w
c:
	m.G0 = c + 16
	return e
a:
	if base.F64_ne(b, float64(-1)) != 0 {
		f = b
		goto b
	}
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		f = float64(-1)
		goto b
	}
	e = 0
	goto c
e:
	B = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	b = B
	goto a
d:
	k = m.G11
	if d != k {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l&64 == 0 {
		goto g
	}
	n = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = Fn3913(m, l0, n, o)
	a = m.M
	b = x
	goto a
f:
	p = m.G10
	if d != p {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn3913(m, l0, l0+16, q)
	a = m.M
	b = z
	goto a
g:
	y = Fn3914(m, l0)
	a = m.M
	b = y
	goto a
h:
	r = m.G26
	if d == r {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		A = Fn3913(m, l0, s, t)
		a = m.M
		b = A
		goto a
	}
	u = m.Env.PyNumber_Float(m, l0)
	a = m.M
	e = u
	goto c
}
func Fn3930(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3919(m, k)
	a = m.M
	Fn3919(m, j)
	a = m.M
	Fn3919(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn3956(m *base.Module, l0 int32) int32 {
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
func Fn4033(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn4057(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4050(m, k)
	a = m.M
	Fn4050(m, j)
	a = m.M
	Fn4050(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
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
	Fn4112(m, k)
	a = m.M
	Fn4112(m, j)
	a = m.M
	Fn4112(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn4228(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn4266(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4257(m, k)
	a = m.M
	Fn4257(m, j)
	a = m.M
	Fn4257(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn4321(m *base.Module, l0 int32) {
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
	if q != o+2260 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+900276+d<<2+996))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4426(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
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
	Fn4405(m, k)
	a = m.M
	Fn4405(m, j)
	a = m.M
	Fn4405(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn4511(m *base.Module, l0 int32) {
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
	if q != o+2340 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+901380+d<<2+3144))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4578(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn4717(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4708(m, k)
	a = m.M
	Fn4708(m, j)
	a = m.M
	Fn4708(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn4769(m *base.Module, l0 int32) {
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
	if q != o+2496 {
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
	*(*int32)(unsafe.Add(a, uint32(j+904724+d<<2+552))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4838(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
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
	Fn4827(m, k)
	a = m.M
	Fn4827(m, j)
	a = m.M
	Fn4827(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn4858(m *base.Module, l0 int32) int32 {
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
	u = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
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
	Fn4827(m, b)
	a = m.M
	l = 0
	Fn4827(m, l)
	a = m.M
	n = m.G1
	Fn4841(m, n+79033, 672, n+890)
	a = m.M
	return l
}
func Fn4860(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, c, z, d, A, B, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	p = m.G5
	q = m.Env.PyDict_SetItem(m, b, o, p)
	a = m.M
	if q < 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	t = m.G24
	u = m.Env.PyDict_SetItem(m, b, s, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	x = m.G24
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	z = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d {
		goto c
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	return c
b:
	g = m.G1
	Fn4841(m, g+79033, 910, g+890)
	a = m.M
	return 0
a:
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
	goto b
}
func Fn4947(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn4957(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn5081(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5079(m, k)
	a = m.M
	Fn5079(m, j)
	a = m.M
	Fn5079(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn5093(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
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
	Fn5084(m, k)
	a = m.M
	Fn5084(m, j)
	a = m.M
	Fn5084(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn5165(m *base.Module, l0 int32) {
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
	if q != o+2706 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+908580+d<<2+560))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5237(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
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
	Fn5225(m, k)
	a = m.M
	Fn5225(m, j)
	a = m.M
	Fn5225(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn5341(m *base.Module, l0 int32) {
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
	if q != o+2785 {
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
	*(*int32)(unsafe.Add(a, uint32(j+909220+d<<2+936))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5433(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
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
	Fn5424(m, k)
	a = m.M
	Fn5424(m, j)
	a = m.M
	Fn5424(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn5555(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5547(m, k)
	a = m.M
	Fn5547(m, j)
	a = m.M
	Fn5547(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn5751(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, i, g, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, e int32
	var x, y, z, A, B, b, f float64
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G25
	if d != i {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(g) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = base.F64_convert_i32_s(j * (1 - g&3))
b:
	w = m.Env.PyFloat_FromDouble(m, f)
	a = m.M
	e = w
c:
	m.G0 = c + 16
	return e
a:
	if base.F64_ne(b, float64(-1)) != 0 {
		f = b
		goto b
	}
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		f = float64(-1)
		goto b
	}
	e = 0
	goto c
e:
	B = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	b = B
	goto a
d:
	k = m.G11
	if d != k {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l&64 == 0 {
		goto g
	}
	n = m.Env.PyUnicode_AsUTF8AndSize(m, l0, c+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = Fn5753(m, l0, n, o)
	a = m.M
	b = x
	goto a
f:
	p = m.G10
	if d != p {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn5753(m, l0, l0+16, q)
	a = m.M
	b = z
	goto a
g:
	y = Fn5754(m, l0)
	a = m.M
	b = y
	goto a
h:
	r = m.G26
	if d == r {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		A = Fn5753(m, l0, s, t)
		a = m.M
		b = A
		goto a
	}
	u = m.Env.PyNumber_Float(m, l0)
	a = m.M
	e = u
	goto c
}
func Fn5759(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_le(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn5779(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5765(m, k)
	a = m.M
	Fn5765(m, j)
	a = m.M
	Fn5765(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn5787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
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
	y = m.G9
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
	s = m.G20
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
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
func Fn5845(m *base.Module, l0 int32) {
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
	if q != o+3090 {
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
	*(*int32)(unsafe.Add(a, uint32(j+913092+d<<2+2724))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5857(m *base.Module, l0 int32) {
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
	if q != o+3094 {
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
	*(*int32)(unsafe.Add(a, uint32(j+913092+d<<2+2796))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5862(m *base.Module, l0 int32) {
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
	if q != o+3096 {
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
	*(*int32)(unsafe.Add(a, uint32(j+913092+d<<2+2832))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6076(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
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
	Fn6069(m, k)
	a = m.M
	Fn6069(m, j)
	a = m.M
	Fn6069(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn6146(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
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
	Fn6137(m, k)
	a = m.M
	Fn6137(m, j)
	a = m.M
	Fn6137(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn6269(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn6310(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	Fn6304(m, k)
	a = m.M
	Fn6304(m, j)
	a = m.M
	Fn6304(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn6394(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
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
	Fn6382(m, k)
	a = m.M
	Fn6382(m, j)
	a = m.M
	Fn6382(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn6468(m *base.Module, l0 int32) {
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
	if q != o+3450 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+918244+d<<2+736))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6558(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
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
	Fn6547(m, k)
	a = m.M
	Fn6547(m, j)
	a = m.M
	Fn6547(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn6702(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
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
	Fn6690(m, k)
	a = m.M
	Fn6690(m, j)
	a = m.M
	Fn6690(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn6768(m *base.Module, l0 int32) {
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
	if q != o+3623 {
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
	*(*int32)(unsafe.Add(a, uint32(j+920100+d<<2+936))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6773(m *base.Module, l0 int32) {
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
	if q != o+3625 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+920100+d<<2+972))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6858(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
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
	Fn6848(m, k)
	a = m.M
	Fn6848(m, j)
	a = m.M
	Fn6848(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn7004(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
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
	Fn6988(m, k)
	a = m.M
	Fn6988(m, j)
	a = m.M
	Fn6988(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn7175(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn7187(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_le(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn7204(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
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
	Fn7196(m, k)
	a = m.M
	Fn7196(m, j)
	a = m.M
	Fn7196(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn7319(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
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
	Fn7311(m, k)
	a = m.M
	Fn7311(m, j)
	a = m.M
	Fn7311(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn7449(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7430(m, k)
	a = m.M
	Fn7430(m, j)
	a = m.M
	Fn7430(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn7577(m *base.Module, l0 int32) {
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
	if q != o+4054 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+924372+d<<2+1780))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7729(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[79])))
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
	Fn7703(m, k)
	a = m.M
	Fn7703(m, j)
	a = m.M
	Fn7703(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn7858(m *base.Module, l0 int32) {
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
	if q != o+4233 {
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
	*(*int32)(unsafe.Add(a, uint32(j+927092+d<<2+2512))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	b = 0
a:
	return b
}
func Fn7911(m *base.Module, l0 int32) int32 {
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
func Fn7962(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn8037(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn8055(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn8061(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn8103(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8074(m, k)
	a = m.M
	Fn8074(m, j)
	a = m.M
	Fn8074(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn8254(m *base.Module, l0 int32) {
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
	if q != o+4474 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+930772+d<<2+3044))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8453(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8442(m, k)
	a = m.M
	Fn8442(m, j)
	a = m.M
	Fn8442(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn8617(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8610(m, k)
	a = m.M
	Fn8610(m, j)
	a = m.M
	Fn8610(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn8672(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8669(m, k)
	a = m.M
	Fn8669(m, j)
	a = m.M
	Fn8669(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn8709(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8686(m, k)
	a = m.M
	Fn8686(m, j)
	a = m.M
	Fn8686(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn8818(m *base.Module, l0 int32) {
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
	if q != o+4813 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+936436+d<<2+1156))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8823(m *base.Module, l0 int32) {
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
	if q != o+4815 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+936436+d<<2+1192))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8848(m *base.Module, l0 int32) {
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
	if q != o+4825 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+936436+d<<2+1372))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8853(m *base.Module, l0 int32) {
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
	if q != o+4827 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+936436+d<<2+1408))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8868(m *base.Module, l0 int32) {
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
	if q != o+4833 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+936436+d<<2+1516))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, b, d, e, c, f, g, h, i int32
	var j int64
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	b = m.Env.X_PyObject_GC_New(m, l)
	a = m.M
	if b == 0 {
	} else {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(b)+67)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		if l2 == d {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		j = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l4 == c {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
		if l3 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
		if l5 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
		if l1 == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn9014(m *base.Module, l0 int32) {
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
	if q != o+4999 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+938740+d<<2+1048))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9020(m *base.Module, l0 int32) {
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
	if q != o+5001 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+938740+d<<2+1084))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9073(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[95])))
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
	Fn8974(m, k)
	a = m.M
	Fn8974(m, j)
	a = m.M
	Fn8974(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn9109(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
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
	Fn9105(m, k)
	a = m.M
	Fn9105(m, j)
	a = m.M
	Fn9105(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn9121(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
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
	Fn9112(m, k)
	a = m.M
	Fn9112(m, j)
	a = m.M
	Fn9112(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn9275(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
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
	Fn9259(m, k)
	a = m.M
	Fn9259(m, j)
	a = m.M
	Fn9259(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn9287(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, d, f, p, q, g, r, e, h, s, t, i, u, j, v int32
	var w, c, x, k, y, z, l, n int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	g = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	i = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	u = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j {
		goto d
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = j + 1
d:
	w = m.G5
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
	Fn9259(m, b)
	a = m.M
	l = 0
	Fn9259(m, l)
	a = m.M
	n = m.G1
	Fn9284(m, n+79450, 455, n+2460)
	a = m.M
	return l
}
func Fn9316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn9310(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn9311(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9312(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn9569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn9563(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn9564(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn9565(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn9589(m *base.Module, l0 int32) {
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
	if q != o+5311 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+944548+d<<2+900))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn9650(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn9661(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_le(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn9663(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, s, g, h, i, j, b, f, k, l, d, t, n, o, u, v int32
	var w, p, x, y, q, r, z, A, B, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+84))
	g = s & 96
	if g == 32 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto b
	}
	j = -1
	b = m.Env.PyLong_FromSsize_t(m, j)
	a = m.M
	if b == 0 {
		e = j
		goto a
	}
	f = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		e = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return f
a:
	return e
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto e
	}
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if o < 0 {
		goto f
	}
	p = o + -1
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, 0)
	a = m.M
	return y
d:
	if g != 32 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto c
	}
	z = Fn9670(m, l0, r, -1)
	a = m.M
	return z
e:
	p = -1
	goto g
f:
	u = m.G32
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_ExceptionMatches(m, v)
	a = m.M
	if w == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
c:
	A = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	B = Fn9671(m, l0, A)
	a = m.M
	e = B
	goto a
}
func Fn9667(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn9672(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn9707(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9694(m, k)
	a = m.M
	Fn9694(m, j)
	a = m.M
	Fn9694(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn9764(m *base.Module, l0 int32) int32 {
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
func Fn9807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn9870(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn9883(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn10044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10067(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10055(m, k)
	a = m.M
	Fn10055(m, j)
	a = m.M
	Fn10055(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn10100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn10094(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn10095(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10096(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn10186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10231(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10223(m, k)
	a = m.M
	Fn10223(m, j)
	a = m.M
	Fn10223(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn10292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10320(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10302(m, k)
	a = m.M
	Fn10302(m, j)
	a = m.M
	Fn10302(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn10360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn10354(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn10355(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10356(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn10394(m *base.Module, l0 int32) {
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
	if q != o+5732 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+952324+d<<2+2904))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10405(m *base.Module, l0 int32) {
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
	if q != o+5736 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+952324+d<<2+2976))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10416(m *base.Module, l0 int32) {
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
	if q != o+5740 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+952324+d<<2+3048))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10432(m *base.Module, l0 int32) {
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
	if q != o+5746 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+952324+d<<2+3156))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10504(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn10529(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn10553(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, s, g, h, i, j, b, f, k, l, d, t, n, o, u, v int32
	var w, p, x, y, q, r, z, A, B, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c)+84))
	g = s & 96
	if g == 32 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i == 0 {
		goto b
	}
	j = -1
	b = m.Env.PyLong_FromSsize_t(m, j)
	a = m.M
	if b == 0 {
		e = j
		goto a
	}
	f = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		e = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return f
a:
	return e
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if t == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto e
	}
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if o < 0 {
		goto f
	}
	p = o + -1
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, 0)
	a = m.M
	return y
d:
	if g != 32 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto c
	}
	z = Fn10561(m, l0, r, -1)
	a = m.M
	return z
e:
	p = -1
	goto g
f:
	u = m.G32
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_ExceptionMatches(m, v)
	a = m.M
	if w == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
c:
	A = m.Env.PyLong_FromSsize_t(m, int32(-1))
	a = m.M
	B = Fn10562(m, l0, A)
	a = m.M
	e = B
	goto a
}
func Fn10632(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10620(m, k)
	a = m.M
	Fn10620(m, j)
	a = m.M
	Fn10620(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn10670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn10664(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn10665(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn10666(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn10698(m *base.Module, l0 int32) {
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
	if q != o+5917 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+955588+d<<2+2592))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10708(m *base.Module, l0 int32) {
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
	if q != o+5921 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+955588+d<<2+2664))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10761(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_le(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn10764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10765(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn10766(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn10872(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn10894(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10887(m, k)
	a = m.M
	Fn10887(m, j)
	a = m.M
	Fn10887(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn10953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn10979(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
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
	Fn10961(m, k)
	a = m.M
	Fn10961(m, j)
	a = m.M
	Fn10961(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn10986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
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
	y = m.G9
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
	s = m.G20
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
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
func Fn11011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn11005(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn11006(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn11007(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn11046(m *base.Module, l0 int32) {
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
	if q != o+6083 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+958852+d<<2+1608))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn11255(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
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
	Fn11230(m, k)
	a = m.M
	Fn11230(m, j)
	a = m.M
	Fn11230(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn11290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn11284(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn11285(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn11286(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn11409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn11427(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn11428(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_le(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_le(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn11454(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn11463(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn11425(m, B)
	a = m.M
	d = C
	goto a
d:
	if l0 == l1 {
		d = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G25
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
	z = m.G22
	if k != z {
		goto c
	}
	A = Fn11459(m, l0, l1)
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
func Fn11465(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn11470(m *base.Module, l0 int32, l1 int32) int32 {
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
	if base.F64_lt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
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
	if base.F64_lt(c, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		d = i
		goto a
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
		return 1
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto g
h:
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn11527(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn11557(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn11646(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[124])))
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
	Fn11636(m, k)
	a = m.M
	Fn11636(m, j)
	a = m.M
	Fn11636(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn11677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn11671(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn11672(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn11673(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn11697(m *base.Module, l0 int32) {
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
	if q != o+6472 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+966356+d<<2+1484))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn11826(m *base.Module, l0 int32) {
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
	if q != o+6576 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+967988+d<<2+304))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn11910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn11904(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn11905(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn11906(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn11939(m *base.Module, l0 int32) {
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
	if q != o+6619 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+968372+d<<2+608))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn12003(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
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
	Fn11996(m, k)
	a = m.M
	Fn11996(m, j)
	a = m.M
	Fn11996(m, i)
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
	E = m.Env.PyErr_Format(m, D, B+94289, c)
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
func Fn12100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn12094(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn12095(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn12096(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn12180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
func Fn12187(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	if a == n {
		goto c
	}
	o = m.G24
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G23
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
func Fn12245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, g, o, c, p, q, r, s, t, u int32
	var v, w, d, x, y, z, e, A, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	k = m.G1
	l = m.G35
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+45484)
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
	o = Fn12239(m, l0, g, l1, l2)
	a = m.M
	e = o
b:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(A)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	p = m.G5
	if l1 != p {
		goto c
	}
	q = m.Env.PyIter_Check(m, c)
	a = m.M
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+112))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = t
g:
	if d != 0 {
		goto h
	}
	x = Fn12240(m, l0, l2)
	a = m.M
	e = x
	goto b
f:
	z = Fn12241(m, l0, l1, l2)
	a = m.M
	e = z
	goto b
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	w = m.Env.PyObject_VectorcallMethod(m, v, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = w
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(y)
	f = 1
	goto a
}
func Fn12273(m *base.Module, l0 int32) {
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
	if q != o+6793 {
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
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+970244+d<<2+776))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn12321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, s, g, h, d, e, t, i, j, k, l, f, u, v int32
	var n, o, w, x, y, z, p, A, B, C, D, c int32
	_, _ = z, D
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&16 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto c
	}
	h = g
	d = l2 + 4
	e = l2 - l1
d:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	i = m.Env.PyObject_RichCompareBool(m, t, l0, int32(2))
	a = m.M
	switch i + 1 {
	case 0:
		c = i
		goto a
	default:
	case 2:
		goto e
	}
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto d
	}
c:
	l = 0
	if l1 == l2 {
		c = l
		goto a
	}
	f = l1
f:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = m.Env.PyObject_RichCompareBool(m, v, l0, int32(2))
	a = m.M
	if n == 0 {
		goto g
	}
	o = -1
	if n != 1 {
		c = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	w = m.G1
	x = m.G15
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+102849, b+16)
	a = m.M
	c = o
a:
	m.G0 = b + 32
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e >> 2
	c = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	A = m.G1
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+17427, b)
	a = m.M
	c = -1
	goto a
g:
	p = f + 4
	if p != l2 {
		f = p
		goto f
	}
	c = l
	goto a
}
