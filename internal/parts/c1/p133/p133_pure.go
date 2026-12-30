//go:build !arm64 && !amd64

package p133

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p132"
	"unsafe"
)

func Fn245(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn248(m *base.Module) int32 {
	a := m.M
	var p, b, q, r, c, d, s, e, f, t, g, h, i, j, u, k int32
	var v, w, l, x, y, n, o int32
	var z int64
	p = m.G0
	b = p - 16
	m.G0 = b
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	r = m.G1
	c = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0]))) = c
	if c == 0 {
		goto a
	}
	d = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	z = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	i = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	k = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = k
	if k == 0 {
		goto a
	}
	v = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = m.G1
	l = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))) = l
	if l == 0 {
		goto a
	}
	x = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	y = m.G1
	n = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))) = n
	if n != 0 {
		o = 0
		goto b
	}
a:
	o = -1
b:
	m.G0 = b + 16
	return o
}
func Fn329(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = c + 815928
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = c + 815840
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = c + 815768
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn348(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn339(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn483(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn479(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+111232+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn587(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn579(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn465(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn465(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn465(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, B, k, b, C, l, n, o, p, q, g, r, s, D, h, f int32
	var d, E, i, t, j, u, v, e, w, x, y, z, c int32
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	if l2 != 0 {
		goto e
	}
	k = l0
f:
	b = m.Env.PyImport_GetModule(m, k)
	a = m.M
	if b == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = m.Env.PyObject_HasAttrWithError(m, b, C)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 6
i:
	if l == -1 {
		goto j
	}
	o = n
k:
	switch o {
	default:
		c = b
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto o
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = e
		goto a
	}
	y = f
	z = e
	goto d
g:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D != 0 {
		c = 0
		goto a
	}
	goto b
e:
	k = l2
	goto f
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 0
	if q == g {
		y = b
		z = g
		goto d
	}
	c = g
	goto a
h:
	n = 0
	goto i
j:
	o = 5
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
p:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, B, f, d, l3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = j
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn651(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn679(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn758(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn759(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn632(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn632(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn632(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, k, b, C, l, n, o, p, q, g, r, s, D, h, f int32
	var d, E, i, t, j, u, v, e, w, x, y, z, c int32
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	if l2 != 0 {
		goto e
	}
	k = l0
f:
	b = m.Env.PyImport_GetModule(m, k)
	a = m.M
	if b == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = m.Env.PyObject_HasAttrWithError(m, b, C)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 6
i:
	if l == -1 {
		goto j
	}
	o = n
k:
	switch o {
	default:
		c = b
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto o
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = e
		goto a
	}
	y = f
	z = e
	goto d
g:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D != 0 {
		c = 0
		goto a
	}
	goto b
e:
	k = l2
	goto f
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 0
	if q == g {
		y = b
		z = g
		goto d
	}
	c = g
	goto a
h:
	n = 0
	goto i
j:
	o = 5
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
p:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, B, f, d, int32(1))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = j
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn816(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn811(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn912(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn913(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn796(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn796(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn796(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn949(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = c + 821556
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = c + 821308
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = c + 821180
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn971(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn965(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1094(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn1083(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn946(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn946(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn946(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn946(m, b)
	a = m.M
	Fn946(m, i)
	a = m.M
	Fn946(m, j)
	a = m.M
	Fn946(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn1096(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn1099(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn1196(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1319(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn1395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, e, x, f, y, z, A, B, g, C int32
	var h, i, j, d, D, E, c, F, G, H, k, l, n, o, I, p int32
	var q int32
	_ = A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch s {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l1
	d = t
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+70)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = Fn1333(m, d, j, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch E {
	case 0:
		goto f
	case 1:
		o = c
		goto g
	default:
	}
a:
	o = 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = Fn1359(m, I, o, l2)
	a = m.M
	if p != 0 {
		q = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
b:
	q = 0
h:
	m.G0 = b + 16
	return q
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+70)))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6926
	y = m.G6
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, f+50497, b)
	a = m.M
	goto b
d:
	u = m.G1
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+94969)
	a = m.M
	goto b
i:
	if l1 == 0 {
		goto j
	}
	B = m.G5
	if l1 != B {
		i = l1
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G5
	if g != 0 {
		goto l
	}
	h = C
m:
	i = h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	j = i
	d = e
	goto e
l:
	h = g
	goto m
f:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	k = 0
	Fn1341(m, c, base.B2i32(G == H), k)
	a = m.M
	if c == k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1494(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn1514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn1491(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1605(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn1607(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1471(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1471(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn1471(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn1631(m *base.Module) int32 {
	a := m.M
	var s, b, c, t, u, d, e, v, f, g, h, i, w, j, k, x int32
	var l, n, y, o, p, z, q, r int32
	var A int64
	s = m.G0
	b = s - 16
	m.G0 = b
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	f = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	j = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	l = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	o = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	q = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49]))) = q
	if q != 0 {
		r = 0
		goto b
	}
a:
	r = -1
b:
	m.G0 = b + 16
	return r
}
func Fn1647(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn1643(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1805(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, c, H, d, I, J, e int32
	var f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	p = m.G5
	q = m.Env.PyDict_SetItem(m, b, o, p)
	a = m.M
	if q < 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	t = m.G5
	u = m.Env.PyDict_SetItem(m, b, s, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[53])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	B = m.G5
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	F = m.G5
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	H = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d {
		goto c
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	return c
b:
	g = m.G1
	Fn1806(m, g+75417, 742, g+2056)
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
func Fn1808(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, e, x, f, y, z, A, B, g, C int32
	var h, i, j, d, D, E, c, F, G, H, k, l, n, o, I, p int32
	var q int32
	_ = A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch s {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l1
	d = t
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+70)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = Fn1822(m, d, j, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch E {
	case 0:
		goto f
	case 1:
		o = c
		goto g
	default:
	}
a:
	o = 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = Fn1849(m, I, o, l2)
	a = m.M
	if p != 0 {
		q = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
b:
	q = 0
h:
	m.G0 = b + 16
	return q
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+70)))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6926
	y = m.G6
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, f+50497, b)
	a = m.M
	goto b
d:
	u = m.G1
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+94969)
	a = m.M
	goto b
i:
	if l1 == 0 {
		goto j
	}
	B = m.G5
	if l1 != B {
		i = l1
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G5
	if g != 0 {
		goto l
	}
	h = C
m:
	i = h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	j = i
	d = e
	goto e
l:
	h = g
	goto m
f:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	k = 0
	Fn1830(m, c, base.B2i32(G == H), k)
	a = m.M
	if c == k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn1763(m, b)
	a = m.M
	Fn1763(m, i)
	a = m.M
	Fn1763(m, j)
	a = m.M
	Fn1763(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn2077(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn2080(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+151120+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2320(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2344(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2425(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn2426(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2306(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn2306(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn2306(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+160432+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2528(m *base.Module) int32 {
	a := m.M
	var r, b, i, d, c, s, t, u, v, w, x, y, z, A, j, e int32
	var B, C, D, E, F, G, H, k, l, n, g, o, h, p, q, f int32
	r = m.G0
	b = r - 48
	m.G0 = b
	i = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		f = i
		goto a
	}
	c = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	j = Fn2537(m, b+12, b+16, y, z, A, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = j
	if j == 0 {
		goto b
	}
	e = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	k = Fn2537(m, b+8, b+16, F, G, H, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = k
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		f = 0
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	g = 0
	if n == g {
		q = g
		goto c
	}
	f = g
a:
	m.G0 = b + 48
	return f
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		f = i
		goto a
	}
	h = -1
	p = o + h
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		f = h
		goto a
	}
	q = h
	goto c
}
func Fn2556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2561(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+167792+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn2751(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, h, v, w, x, y, i, f, z, j, A, B, g, b int32
	var k, l, n, o, p, c, d, C, q, e, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch s {
	case 0:
		goto d
	case 1:
		goto e
	default:
		r = 0
	}
f:
	return r
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2765(m, l0)
	a = m.M
	r = e
	goto f
b:
	d = 0
	Fn2727(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if C == d {
		e = d
		goto a
	}
	q = m.G1
	Fn2834(m)
	a = m.M
	Fn2738(m, q+76137, c, q+2209)
	a = m.M
	e = d
	goto a
e:
	if l2 != 0 {
		goto g
	}
	c = 24
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = m.G5
	if l2 == u {
		goto h
	}
	h = 22
	if l2 == 0 {
		c = h
		goto b
	}
	v = m.G1
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+32934)
	a = m.M
	c = h
	goto b
h:
	y = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if j == 0 {
		goto i
	}
	A = m.T0[j].(func(*base.Module, int32, int32) int32)(m, f, i)
	a = m.M
	g = A
j:
	if g != 0 {
		goto k
	}
	c = 24
	goto b
i:
	B = m.Env.PyObject_GetAttr(m, f, i)
	a = m.M
	g = B
	goto j
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return g
g:
	n = m.G5
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
		e = n
		goto a
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = o + 1
	e = p
	goto a
}
func Fn2834(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn2739(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2727(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn2727(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn2727(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn2865(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn2880(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2861(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2972(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn2973(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2844(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn2844(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn2844(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn2978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn2844(m, b)
	a = m.M
	Fn2844(m, i)
	a = m.M
	Fn2844(m, j)
	a = m.M
	Fn2844(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn2964(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn2961(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn3026(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn3125(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, p, c, h, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l2 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+192464+g<<2)))
	b = m.Env.PyUnicode_New(m, l1, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l1 {
		goto c
	}
	p = 0
	c = p
	h = p
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = h + 4
	if v != 16 {
		c = u
		h = v
		goto k
	}
	return b
a:
	return 0
e:
	g = l2
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, k, b, C, l, n, o, p, q, g, r, s, D, h, f int32
	var d, E, i, t, j, u, v, e, w, x, y, z, c int32
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74])))
	if l2 != 0 {
		goto e
	}
	k = l0
f:
	b = m.Env.PyImport_GetModule(m, k)
	a = m.M
	if b == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = m.Env.PyObject_HasAttrWithError(m, b, C)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 6
i:
	if l == -1 {
		goto j
	}
	o = n
k:
	switch o {
	default:
		c = b
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto o
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = e
		goto a
	}
	y = f
	z = e
	goto d
g:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D != 0 {
		c = 0
		goto a
	}
	goto b
e:
	k = l2
	goto f
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 0
	if q == g {
		y = b
		z = g
		goto d
	}
	c = g
	goto a
h:
	n = 0
	goto i
j:
	o = 5
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
p:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, B, f, d, int32(1))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = j
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn3329(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3331(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3438(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn3439(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3308(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3308(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3308(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn3475(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn3496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3477(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3590(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn3591(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3455(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3455(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3455(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn3631(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3627(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3745(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn3746(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3607(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3607(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3607(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn3795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3776(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, k, b, C, l, n, o, p, q, g, r, s, D, h, f int32
	var d, E, i, t, j, u, v, e, w, x, y, z, c int32
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[75])))
	if l2 != 0 {
		goto e
	}
	k = l0
f:
	b = m.Env.PyImport_GetModule(m, k)
	a = m.M
	if b == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = m.Env.PyObject_HasAttrWithError(m, b, C)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 6
i:
	if l == -1 {
		goto j
	}
	o = n
k:
	switch o {
	default:
		c = b
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto o
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = e
		goto a
	}
	y = f
	z = e
	goto d
g:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D != 0 {
		c = 0
		goto a
	}
	goto b
e:
	k = l2
	goto f
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 0
	if q == g {
		y = b
		z = g
		goto d
	}
	c = g
	goto a
h:
	n = 0
	goto i
j:
	o = 5
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
p:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, B, f, d, int32(1))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = j
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn4034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn4012(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4146(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn4169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn4143(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4289(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn4290(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn4120(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn4120(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn4120(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn4443(m *base.Module) int32 {
	a := m.M
	var n, b, g, o, h, p, i, q, r, s, t, u, v, e, w, j int32
	var x, k, l, y, z, A, B, C, c, f, d int32
	_, _, _, _ = p, u, x, C
	n = m.G0
	b = n - 32
	m.G0 = b
	g = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	p = m.Env.PyObject_GetOptionalAttr(m, o, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))) = i
		w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
		j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
		x = m.Env.PyObject_GetOptionalAttr(m, w, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			f = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = f
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = f
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = f
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = c + 852164
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = c + 851860
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = c + 851700
			d = 0
		} else {
			l = -1
			y = m.Env.PyErr_Occurred(m)
			a = m.M
			if y != 0 {
				d = l
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				z = m.G1
				A = m.G16
				B = *(*int32)(unsafe.Add(a, uint32(A)))
				C = m.Env.PyErr_Format(m, B, z+64208, b+16)
				a = m.M
				d = l
			}
		}
	} else {
		q = m.Env.PyErr_Occurred(m)
		a = m.M
		if q != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			r = m.G1
			s = m.G16
			t = *(*int32)(unsafe.Add(a, uint32(s)))
			u = m.Env.PyErr_Format(m, t, r+64208, b)
			a = m.M
		}
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78]))) = 0
		d = -1
	}
	m.G0 = b + 32
	return d
}
func Fn4472(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn4493(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn4463(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	b = 0
a:
	return b
}
func Fn4648(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn4633(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn4440(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn4440(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn4440(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn4440(m, b)
	a = m.M
	Fn4440(m, i)
	a = m.M
	Fn4440(m, j)
	a = m.M
	Fn4440(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn4656(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn4653(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn4737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn4720(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4861(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn4876(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn4845(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+247808+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn5036(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn4962(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn4830(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn4830(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn4830(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn5136(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn5153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn5122(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn5188(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, u, v, w, x, b, g, h, c, i, j, d, k, l int32
	var e, n, o, f, p, q, y, z int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+196))
	if s == 0 {
		goto a
	}
	t = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if t != 0 {
		goto a
	}
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if w != u+2736 {
		goto a
	}
	x = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if x != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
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
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto f
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
g:
	return
}
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+266544+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn5093(m, b)
	a = m.M
	Fn5093(m, i)
	a = m.M
	Fn5093(m, j)
	a = m.M
	Fn5093(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn5329(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn5327(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn5368(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn5345(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5093(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn5093(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn5093(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn5479(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn5470(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn5566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	b = 0
a:
	return b
}
func Fn5644(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn5650(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5445(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn5445(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn5445(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn5675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+277456+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn5717(m *base.Module) int32 {
	a := m.M
	var o, b, e, p, f, c, q, r, g, d, s, t, u, v, h, i int32
	var w, j, k, x, l, n int32
	var y, z, A, B, C, D int64
	o = m.G0
	b = o - 64
	m.G0 = b
	e = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))) = f
	if f == 0 {
		goto a
	}
	c = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	y = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = z
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	A = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	g = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	h = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 64
	return n
}
func Fn5731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+282768+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn5835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn5815(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn5982(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn6002(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn5976(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn6070(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn5972(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5957(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn5957(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn5957(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn6082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+294992+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn6253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, n, A, c, f, B, o, g, p, q, r, s, d, C, t int32
	var h, i, j, D, E, k, u, F, G, H, I, J, e, K, v, w int32
	var L, N, b, x, l int32
	y = m.G5
	if l0 == y {
		goto c
	}
	z = m.G12
	if l0 == l1 {
		l = z
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G34
	if n != A {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != f {
		goto f
	}
	d = int32(uint32(c) >> 3)
g:
	C = m.G12
	if d == 0 {
		b = C
		goto a
	}
	if d == 1 {
		goto h
	}
	t = d<<2 + 8
	h = l1 + t
	i = l0 + t
	j = d
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	k = D - E
	if uint32(j) < 2 {
		e = k
		goto d
	}
	u = -4
	if k == 0 {
		h = h + u
		i = i + u
		j = j + -1
		goto i
	}
	e = k
d:
	K = m.G12
	if e == 0 {
		b = K
		goto a
	}
	if c&2 != 0 {
		goto j
	}
	v = e
k:
	w = v
l:
	L = m.G12
	if w < 1 {
		b = L
		goto a
	}
m:
	N = m.G11
	b = N
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		l = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	return b
b:
	return l
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = I - J
	goto d
c:
	H = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	l = H
	goto b
e:
	F = m.G33
	if n != F {
		goto c
	}
	G = Fn6255(m, l0, l1)
	a = m.M
	return G
f:
	B = m.G12
	o = 3
	g = c & o
	p = f & o
	if uint32(p) < uint32(g) {
		b = B
		goto a
	}
	if uint32(g) < uint32(p) {
		goto m
	}
	q = 3
	r = int32(uint32(c) >> (uint(q) % 32))
	s = (r - int32(uint32(f)>>(uint(q)%32))) * (1 - g)
	if s != 0 {
		w = s
		goto l
	}
	d = r
	goto g
j:
	v = 0 - e
	goto k
}
func Fn6300(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn6265(m, b)
	a = m.M
	Fn6265(m, i)
	a = m.M
	Fn6265(m, j)
	a = m.M
	Fn6265(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn6302(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn6396(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn6321(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn6282(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn6401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+351216+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn6510(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn6399(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn6265(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn6265(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn6265(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn6580(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn6596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn6570(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+367616+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn6707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn6552(m, b)
	a = m.M
	Fn6552(m, i)
	a = m.M
	Fn6552(m, j)
	a = m.M
	Fn6552(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn6689(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn6684(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn6878(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = c + 889064
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = c + 889028
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = c + 888992
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn7010(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn7025(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn7000(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn7208(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn7209(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn6965(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn6965(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn6965(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+389616+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn7453(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = c + 894480
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = c + 894440
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = c + 894420
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn7542(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn7633(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn7724(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn7738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn7744(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn7825(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn7826(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn7707(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn7707(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn7707(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn8065(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn8080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn8056(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn8270(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn8261(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8022(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn8022(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn8022(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+435104+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn8629(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn8851(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn8870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn8842(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn8957(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn8839(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8822(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn8822(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn8822(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn8822(m, b)
	a = m.M
	Fn8822(m, i)
	a = m.M
	Fn8822(m, j)
	a = m.M
	Fn8822(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn8845(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn8846(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn9012(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = c + 915752
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = c + 915600
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = c + 915524
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn9037(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn9056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn9033(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn9009(m, b)
	a = m.M
	Fn9009(m, i)
	a = m.M
	Fn9009(m, j)
	a = m.M
	Fn9009(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn9134(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn9137(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn9167(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn9024(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9009(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9009(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn9009(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn9335(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = c + 918404
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = c + 918348
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = c + 918300
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[147]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn9353(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn9344(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn9485(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))) = c + 919076
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = c + 919016
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = c + 918976
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[158]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn9584(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn9599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn9572(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn9693(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn9695(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9557(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9557(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn9557(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn9723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn9557(m, b)
	a = m.M
	Fn9557(m, i)
	a = m.M
	Fn9557(m, j)
	a = m.M
	Fn9557(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn9710(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn9711(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn9957(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = c + 922832
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = c + 922744
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = c + 922676
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[169]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn10181(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = c + 925948
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))) = c + 925876
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183]))) = c + 925824
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[175]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn10202(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn10219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn10190(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn10293(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn10294(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn10178(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn10178(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn10178(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn10651(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = c + 929312
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = c + 929196
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = c + 929100
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[186]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn10679(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn10696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn10663(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn10806(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn10804(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn10648(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn10648(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn10648(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn10883(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203]))) = c + 930528
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))) = c + 930416
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205]))) = c + 930376
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G16
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+64208, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G16
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+64208, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn10902(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn10917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn10892(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn11004(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn11005(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn10880(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn10880(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn10880(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn11023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+611808+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn11035(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn11052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn11022(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn11272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn11273(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn11274(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+95334, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn11307(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn11322(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn11296(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn11412(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn11413(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11283(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11283(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn11283(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn11443(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn11465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn11433(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn11549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn11554(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn11555(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+95334, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn11665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn11667(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn11668(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+95334, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn11780(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+55451, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+55490, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn11798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G25
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn11805(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn11978(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G25
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn11979(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11753(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11753(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42710
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24961, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn11753(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G18
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G18
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
