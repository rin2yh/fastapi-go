//go:build !arm64 && !amd64

package p163

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p162"
	"unsafe"
)

func Fn261(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn280(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn252(m, c, d+12, -2147483647)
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
func Fn367(m *base.Module) {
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
	Fn249(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn232(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn232(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn232(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn232(m, b)
	a = m.M
	Fn232(m, i)
	a = m.M
	Fn232(m, j)
	a = m.M
	Fn232(m, h)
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
	w = Fn255(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn256(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn422(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = c + 951240
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = c + 951088
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = c + 951012
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn447(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn443(m, c, d+12, -2147483647)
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
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn419(m, b)
	a = m.M
	Fn419(m, i)
	a = m.M
	Fn419(m, j)
	a = m.M
	Fn419(m, h)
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
	w = Fn544(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn547(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn577(m *base.Module) {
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
	Fn434(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn419(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn419(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn419(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn745(m *base.Module) int32 {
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
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = c + 953892
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = c + 953836
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = c + 953788
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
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
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn763(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn754(m, c, d+12, -2147483647)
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
func Fn895(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = c + 954564
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = c + 954504
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = c + 954464
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn994(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn982(m, c, d+12, -2147483647)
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
func Fn1103(m *base.Module) {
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
	Fn1105(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn967(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn967(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn967(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn1133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn967(m, b)
	a = m.M
	Fn967(m, i)
	a = m.M
	Fn967(m, j)
	a = m.M
	Fn967(m, h)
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
	w = Fn1120(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn1121(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn1367(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = c + 958320
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = c + 958232
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = c + 958164
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[40]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn1591(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = c + 961436
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = c + 961364
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = c + 961312
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn1612(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn1600(m, c, d+12, -2147483647, f)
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
func Fn1703(m *base.Module) {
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
	Fn1704(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1588(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1588(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn1588(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn2061(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = c + 964800
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = c + 964684
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = c + 964588
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn2089(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn2106(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn2073(m, c, d+12, -2147483647)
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
func Fn2216(m *base.Module) {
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
	Fn2214(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2058(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn2058(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn2058(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn2293(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = c + 966016
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = c + 965904
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = c + 965864
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn2312(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn2302(m, c, d+12, -2147483647)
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
func Fn2414(m *base.Module) {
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
	Fn2415(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2290(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn2290(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn2290(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+255632+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn2445(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn2432(m, c, d+12, -2147483647)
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
func Fn2566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2420(m, b)
	a = m.M
	Fn2420(m, i)
	a = m.M
	Fn2420(m, j)
	a = m.M
	Fn2420(m, h)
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
	w = Fn2558(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn2557(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn2717(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn2706(m, c, d+12, -2147483647)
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
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+266288+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn2821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2693(m, b)
	a = m.M
	Fn2693(m, i)
	a = m.M
	Fn2693(m, j)
	a = m.M
	Fn2693(m, h)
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
	w = Fn2819(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn2824(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn2822(m *base.Module) {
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
	Fn2823(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2693(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn2693(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn2693(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn2853(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn2843(m, c, d+12, -2147483647)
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
func Fn3190(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn3208(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn3215(m, c, d+12, -2147483647, f)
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
func Fn3388(m *base.Module) {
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
	Fn3389(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3163(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3163(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3163(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+275952+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn3461(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn3456(m, c, d+12, -2147483647, f)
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
func Fn3586(m *base.Module) {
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
	Fn3446(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3426(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3426(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3426(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn3662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+291616+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn3799(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn3807(m, c, d+12, -2147483647)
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
func Fn3895(m *base.Module) {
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
	Fn3778(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3764(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3764(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3764(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn3924(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn3921(m, c, d+12, -2147483647, f)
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
func Fn3970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4029(m *base.Module) {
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
	Fn4030(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3904(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3904(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3904(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+310608+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn4139(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn4115(m, c, d+12, -2147483647)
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
func Fn4245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+328704+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn4249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4091(m, b)
	a = m.M
	Fn4091(m, i)
	a = m.M
	Fn4091(m, j)
	a = m.M
	Fn4091(m, h)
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
	w = Fn4247(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn4252(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn4289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, n, o, y, z, A, b, f, p, g, q, r, s, t, c, u int32
	var h, i, j, B, C, k, v, D, E, l, F, G, d, w, e int32
	x = m.G5
	if l1 == x {
		goto d
	}
	n = 1
	if l0 == l1 {
		l = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G10
	if o != y {
		goto e
	}
	z = Fn4270(m, l0, l1)
	a = m.M
	return z
a:
	return base.B2i32(e < 1)
c:
	if d != 0 {
		goto f
	}
	return 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = F - G
	goto c
b:
	return l
d:
	D = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	E = Fn4208(m, D)
	a = m.M
	l = E
	goto b
e:
	A = m.G26
	if o != A {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto h
	}
	c = int32(uint32(b) >> 3)
i:
	if c == 0 {
		l = n
		goto b
	}
	if c == 1 {
		goto g
	}
	u = c<<2 + 8
	h = l0 + u
	i = l1 + u
	j = c
j:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	k = B - C
	if uint32(j) < 2 {
		d = k
		goto c
	}
	v = -4
	if k == 0 {
		h = h + v
		i = i + v
		j = j + -1
		goto j
	}
	d = k
	goto c
h:
	p = 3
	g = b & p
	q = f & p
	if !(uint32(g) <= uint32(q)) {
		e = -1
		goto a
	}
	if !(uint32(q) <= uint32(g)) {
		e = 1
		goto a
	}
	r = 3
	s = int32(uint32(b) >> (uint(r) % 32))
	t = (s - int32(uint32(f)>>(uint(r)%32))) * (1 - g)
	if t != 0 {
		e = t
		goto a
	}
	c = s
	goto i
f:
	if b&2 != 0 {
		goto k
	}
	w = d
l:
	e = w
	goto a
k:
	w = 0 - d
	goto l
}
func Fn4476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4419(m, b)
	a = m.M
	Fn4419(m, i)
	a = m.M
	Fn4419(m, j)
	a = m.M
	Fn4419(m, h)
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
	w = Fn4474(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn4473(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn4504(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn4519(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn4501(m, c, d+12, -2147483647)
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
func Fn4614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+342480+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn4615(m *base.Module) {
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
	Fn4596(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn4485(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn4485(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn4485(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn4776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, w, j, e, f, k, g, x, l, y, c, n, o, d, z int32
	var p, q, h, r, A, s, t, B, u, C, D, E, F, i int32
	_ = E
	v = m.G0
	b = v - 32
	m.G0 = b
	w = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if w == 0 {
		i = -1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto d
	}
	e = l2
	f = l1 + 4
	k = j
	g = 0
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	l = m.Env.PyDict_GetItemRef(m, l0, x, b+28)
	a = m.M
	if l == 0 {
		c = g
		goto f
	}
	if l <= -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	c = g + 1
f:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto g
	}
	o = 4
	if c < l3 {
		e = e + o
		f = f + o
		k = n
		g = c
		goto e
	}
g:
	if l3 <= c {
		i = 0
		goto b
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	z = m.Env.PyDict_Next(m, l0, b+28, b+24, d)
	a = m.M
	if z == d {
		goto a
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto i
	}
	h = l1 + 4
	r = q
j:
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A == p {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s != 0 {
		h = h + 4
		r = s
		goto j
	}
i:
	t = Fn4775(m, p, l1, l1, b+20)
	a = m.M
	if t == 1 {
		goto c
	}
	if t != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 74455
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, u+124813, b)
	a = m.M
a:
	i = -1
b:
	m.G0 = b + 32
	return i
c:
	F = m.Env.PyDict_Next(m, l0, b+28, b+24, int32(0))
	a = m.M
	if F != 0 {
		goto h
	}
	goto a
	goto a
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn4872(m, c, d+12, -2147483647)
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
func Fn4977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4855(m, b)
	a = m.M
	Fn4855(m, i)
	a = m.M
	Fn4855(m, j)
	a = m.M
	Fn4855(m, h)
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
	w = Fn4975(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn4973(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn5004(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn5021(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn4996(m, c, d+12, -2147483647)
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
func Fn5126(m *base.Module) {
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
	Fn5112(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn4980(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn4980(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn4980(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn5129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+367536+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn5139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4980(m, b)
	a = m.M
	Fn4980(m, i)
	a = m.M
	Fn4980(m, j)
	a = m.M
	Fn4980(m, h)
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
	w = Fn5134(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn5133(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn5259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+381104+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, t, u, v, w, x, e, k, y, l, n, z, f, A, B int32
	var g, C, D, h, o, p, E, i, q, j, r, d, c int32
	s = m.G0
	b = s - 16
	m.G0 = b
	if l4 == 0 {
		goto e
	}
	t = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == t {
		goto f
	}
	u = m.G1
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+48484)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
c:
	c = 1
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = m.G13
	if n != z {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f < A {
		goto h
	}
	c = 0
	goto a
f:
	x = m.Env.PyDict_Next(m, l0, l2, b+12, b+8)
	a = m.M
	if x == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		l = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = y
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	d = j
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0+f<<2+16)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= q {
		d = i
		goto b
	}
	j = i
	r = q
	goto d
g:
	B = m.G14
	if n != B {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < C {
		goto k
	}
	c = 0
	goto a
j:
	p = m.Env.PyIter_Next(m, l0)
	a = m.M
	if p != 0 {
		d = p
		goto b
	}
	E = Fn5263(m)
	a = m.M
	c = E
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(D+g<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o < 1073741824 {
		j = h
		r = o
		goto d
	}
	d = h
	goto b
}
func Fn5393(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn5388(m, c, d+12, -2147483647)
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
func Fn5506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+394288+g<<2)))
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn5516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5368(m, b)
	a = m.M
	Fn5368(m, i)
	a = m.M
	Fn5368(m, j)
	a = m.M
	Fn5368(m, h)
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
	w = Fn5514(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn5518(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn5533(m *base.Module) {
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
	Fn5534(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5368(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn5368(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn5368(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn5682(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn5699(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn5667(m, c, d+12, -2147483647)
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
func Fn5900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5630(m, b)
	a = m.M
	Fn5630(m, i)
	a = m.M
	Fn5630(m, j)
	a = m.M
	Fn5630(m, h)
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
	w = Fn5898(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn5901(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn6013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, A, g, h, k, B, l, i, n, o, C, D, p, j, q int32
	var E, e, F, G, H, I, b, r, s, t, u, J, f, v, w, x int32
	var y, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = m.G55
	if d == z {
		goto b
	}
	A = m.G48
	if d == A {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto e
	}
	h = d
f:
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+128))
	B = m.G55
	if k != B {
		h = k
		goto f
	}
b:
	e = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F == e {
		c = e
		goto c
	}
	G = m.G55
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	I = *(*int32)(unsafe.Add(a, uint32(H)+112))
	b = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if b != l0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = e
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		y = b
		goto d
	}
	c = e
c:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = 0
	goto c
a:
	J = m.G1
	f = Fn6015(m, J+995712, l0, l1)
	a = m.M
	if f != 0 {
		goto i
	}
	return -1
g:
	j = d
j:
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	E = m.G48
	if q != E {
		j = q
		goto j
	}
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l < 1 {
		goto a
	}
	i = g + 16
	n = l
k:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	C = m.G55
	if o == C {
		goto b
	}
	D = m.G48
	if o == D {
		goto b
	}
	p = n + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	n = p
	goto k
h:
	if b == 0 {
		return -1
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
i:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = v
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = v
		goto c
	}
	y = f
	goto d
}
func Fn6027(m *base.Module) {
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
	Fn5990(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5630(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn5630(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn5630(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn6216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, A, g, h, k, B, l, i, n, o, C, D, p, j, q int32
	var E, e, F, G, H, I, b, r, s, t, u, J, f, v, w, x int32
	var y, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = m.G55
	if d == z {
		goto b
	}
	A = m.G48
	if d == A {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto e
	}
	h = d
f:
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+128))
	B = m.G55
	if k != B {
		h = k
		goto f
	}
b:
	e = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F == e {
		c = e
		goto c
	}
	G = m.G55
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	I = *(*int32)(unsafe.Add(a, uint32(H)+112))
	b = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if b != l0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = e
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		y = b
		goto d
	}
	c = e
c:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = 0
	goto c
a:
	J = m.G1
	f = Fn6228(m, J+1003832, l0, l1)
	a = m.M
	if f != 0 {
		goto i
	}
	return -1
g:
	j = d
j:
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+128))
	E = m.G48
	if q != E {
		j = q
		goto j
	}
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if l < 1 {
		goto a
	}
	i = g + 16
	n = l
k:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	C = m.G55
	if o == C {
		goto b
	}
	D = m.G48
	if o == D {
		goto b
	}
	p = n + -1
	if p == 0 {
		goto a
	}
	i = i + 4
	n = p
	goto k
h:
	if b == 0 {
		return -1
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
i:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = v
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = v
		goto c
	}
	y = f
	goto d
}
func Fn6226(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn6217(m, c, d+12, -2147483647, f)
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
func Fn6379(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn6526(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn6515(m, c, d+12, -2147483647, f)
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
func Fn6654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6500(m, b)
	a = m.M
	Fn6500(m, i)
	a = m.M
	Fn6500(m, j)
	a = m.M
	Fn6500(m, h)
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
	w = Fn6645(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn6635(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn6655(m *base.Module) {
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
	Fn6656(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn6500(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn6500(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn6500(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn6726(m, c, d+12, -2147483647)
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
func Fn6834(m *base.Module) {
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
	Fn6812(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn6709(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn6709(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn6709(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn6843(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = c + 1010456
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = c + 1010380
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = c + 1010340
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[84]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn6863(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn6867(m, c, d+12, -2147483647)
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
func Fn6976(m *base.Module) {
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
	Fn6977(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn6840(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn6840(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn6840(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn7464(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn7479(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn7459(m, c, d+12, -2147483647)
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
func Fn7629(m *base.Module) {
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
	Fn7560(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn7445(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn7445(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn7445(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn7786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+506688+g<<2)))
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
	if v != 28 {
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn7897(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7861(m, b)
	a = m.M
	Fn7861(m, i)
	a = m.M
	Fn7861(m, j)
	a = m.M
	Fn7861(m, h)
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
	w = Fn7905(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn8047(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn7917(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn7888(m, c, d+12, -2147483647)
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
func Fn8043(m *base.Module) {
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
	Fn8034(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn7861(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn7861(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn7861(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn8093(m *base.Module) int32 {
	a := m.M
	var p, b, f, q, g, d, r, s, h, e, t, u, i, c, v, w int32
	var x, j, k, y, l, z, A, n, o int32
	p = m.G0
	b = p - 16
	m.G0 = b
	f = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	g = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	h = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))) = h
	if h == 0 {
		goto a
	}
	e = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	i = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))) = i
	if i == 0 {
		goto a
	}
	c = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	j = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	l = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101]))) = l
	if l == 0 {
		goto a
	}
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = m.G1
	n = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102]))) = n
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
func Fn8300(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn8283(m, c, d+12, -2147483647, f)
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
func Fn8387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8254(m, b)
	a = m.M
	Fn8254(m, i)
	a = m.M
	Fn8254(m, j)
	a = m.M
	Fn8254(m, h)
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
	w = Fn8433(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn8437(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn8475(m *base.Module) {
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
	Fn8443(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8254(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn8254(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn8254(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn8547(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn8564(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn8538(m, c, d+12, -2147483647)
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
func Fn8677(m *base.Module) {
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
	Fn8678(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8518(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn8518(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn8518(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn8733(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, d, A, B, C, D, E, F, G, H, c, I, e, J, K int32
	var f, g, h int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	k = m.G5
	l = m.Env.PyDict_SetItem(m, b, j, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	p = m.G5
	q = m.Env.PyDict_SetItem(m, b, o, p)
	a = m.M
	if q < 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	t = m.G5
	u = m.Env.PyDict_SetItem(m, b, s, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.Env.PyDict_SetItem(m, b, w, y)
	a = m.M
	if z < 0 {
		goto a
	}
	d = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	I = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e {
		goto c
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	return c
b:
	h = m.G1
	Fn8736(m, h+95132, 2776, h+3760)
	a = m.M
	return 0
a:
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
	goto b
}
func Fn8738(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn8729(m, c, d+12, -2147483647)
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
func Fn8887(m *base.Module) {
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
	Fn8888(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8704(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn8704(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn8704(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn8898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8704(m, b)
	a = m.M
	Fn8704(m, i)
	a = m.M
	Fn8704(m, j)
	a = m.M
	Fn8704(m, h)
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
	w = Fn8896(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn8900(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn9106(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = c + 1036836
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = c + 1036624
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = c + 1036500
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[117]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn9127(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn9182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn9183(m, g, l2, d, b+12, l6)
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
	F = Fn9184(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+124813, b)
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
func Fn9371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn9372(m, g, l2, d, b+12, l6)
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
	F = Fn9373(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+124813, b)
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
func Fn9440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y+659792+g<<2)))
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
	if v != 20 {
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
	E = m.G34
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55153)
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
func Fn9470(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn9463(m, c, d+12, -2147483647)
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
func Fn9572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn9573(m, g, l2, d, b+12, l6)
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
	F = Fn9574(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+124813, b)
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
func Fn9593(m *base.Module) {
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
	Fn9581(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9448(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9448(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn9448(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn9628(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn9651(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn9612(m, c, d+12, -2147483647)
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
func Fn9730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn9731(m, g, l2, d, b+12, l6)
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
	F = Fn9732(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+124813, b)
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
func Fn9925(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn9933(m, c, d+12, -2147483647, f)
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
func Fn10006(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = c + 1045916
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = c + 1045768
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = c + 1045712
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn10029(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn10046(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn10026(m, c, d+12, -2147483647)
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
func Fn10147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10148(m, g, l2, d, b+12, l6)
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
	F = Fn10149(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+124813, b)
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
func Fn10158(m *base.Module) {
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
	Fn10159(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn10003(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn10003(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn10003(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn10250(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn10260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10214(m, b)
	a = m.M
	Fn10214(m, i)
	a = m.M
	Fn10214(m, j)
	a = m.M
	Fn10214(m, h)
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
	w = Fn10258(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn10405(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn10270(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn10241(m, c, d+12, -2147483647)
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
func Fn10381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10382(m, g, l2, d, b+12, l6)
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
	F = Fn10383(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+124813, b)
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
func Fn10401(m *base.Module) {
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
	Fn10392(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn10214(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn10214(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn10214(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn10568(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn10588(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn10563(m, c, d+12, -2147483647, f)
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
func Fn10701(m *base.Module) {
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
	Fn10700(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn10537(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn10537(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn10537(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn10719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10537(m, b)
	a = m.M
	Fn10537(m, i)
	a = m.M
	Fn10537(m, j)
	a = m.M
	Fn10537(m, h)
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
	w = Fn10717(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 27538
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G9
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+52812, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn10720(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 124857
	goto k
}
func Fn10724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10582(m, l0)
	a = m.M
	r = e
	goto f
b:
	d = 0
	Fn10537(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if C == d {
		e = d
		goto a
	}
	q = m.G1
	Fn10701(m)
	a = m.M
	Fn10566(m, q+17191, c, q+2275)
	a = m.M
	e = d
	goto a
e:
	if l2 != 0 {
		goto g
	}
	c = 367
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = m.G5
	if l2 == u {
		goto h
	}
	h = 366
	if l2 == 0 {
		c = h
		goto b
	}
	v = m.G1
	w = m.G15
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+36494)
	a = m.M
	c = h
	goto b
h:
	y = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[132])))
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
	c = 367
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
func Fn10802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn10810(m, g, l2, d, b+12, l6)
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
	F = Fn10811(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+124813, b)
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
func Fn10854(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = c + 1054160
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = c + 1054020
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = c + 1053960
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn10871(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn11017(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn11034(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn11003(m, c, d+12, -2147483647)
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
func Fn11136(m *base.Module) {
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
	Fn11137(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn10989(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn10989(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn10989(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn11200(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn11218(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn11204(m, c, d+12, -2147483647, f)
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
func Fn11299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	s = Fn11300(m, g, l2, d, b+12, l6)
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
	F = Fn11301(m, l0, l2, l3, l4, l5, l6)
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
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+124813, b)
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
func Fn11320(m *base.Module) {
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
	Fn11309(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11178(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11178(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn11178(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn11339(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G16
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = c + 1058860
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = c + 1058788
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = c + 1058736
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G11
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+71259, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G11
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+71259, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn11356(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn11372(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn11362(m, c, d+12, -2147483647)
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
func Fn11449(m *base.Module) {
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
	Fn11450(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11336(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11336(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn11336(m, O)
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
	Z = m.G24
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
	af = m.G24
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
func Fn11503(m *base.Module, l0 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	j = m.G5
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	x = m.G17
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	B = m.G5
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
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
	Fn11507(m, g+94829, 393, g+2541)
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
func Fn11509(m *base.Module, l0 int32) int32 {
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
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+62148, b)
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
		E = m.G15
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+62187, b+16)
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
func Fn11526(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b = Fn11494(m, c, d+12, -2147483647, f)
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
func Fn11652(m *base.Module) {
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
	Fn11653(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn11476(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11476(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 48525
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+27538, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn11476(m, O)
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
	Z = m.G24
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
	af = m.G24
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
