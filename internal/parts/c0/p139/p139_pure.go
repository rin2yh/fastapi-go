//go:build !arm64 && !amd64

package p139

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p138"
	"unsafe"
)

func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn238(m, w+74407, 88, w+2900)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn238(m, t+74407, 93, t+2900)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn278(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+74427)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 74427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 74387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn238(m, w+74367, 95, w+2900)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn238(m, t+74367, 101, t+2900)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn278(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+74387)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 74387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, g, j, C, k, l, c, D, E, n, o, p, q, b, r, s int32
	var F, d, G, H, I, J, K, h, t, u, e, v, w, x, y, z int32
	var A, f int32
	var B int64
	_ = D
	i = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if j < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 20 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))) = l
	c = *(*int32)(unsafe.Add(a, uint32(k+888548+l<<2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	D = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
g:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	h = Fn793(m, G, F+86, H, b, I, J, K)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		f = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u == 0 {
		z = h
		A = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = z
	goto a
b:
	v = m.G1
	Fn388(m, v+33037, 3994, v+2351)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		f = 0
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = 0
	if x != 0 {
		f = y
		goto a
	}
	z = y
	A = e
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	n = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		e = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	e = q
	goto b
}
func Fn1832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, g, b, L, N, k, O, P, Q, d, r, R, S, T, s, t int32
	var u, v, U, e, c, V, W, l, w, h, x, y, X, z, n, Y int32
	var A, Z, aa, o, i, B, C, D, E, F, G, H, f, p, ab, I int32
	var J, j, q int32
	_ = T
	K = m.G0
	g = K - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch L {
	case 0:
		goto h
	case 1:
		goto i
	default:
		q = 0
	}
f:
	m.G0 = g + 16
	return q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1644(m, l0)
	a = m.M
	q = j
	goto f
a:
	Fn1608(m, f)
	a = m.M
	p = 0
	Fn1608(m, p)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ab == p {
		j = p
		goto b
	}
	I = 0
	Fn1816(m, I)
	a = m.M
	J = m.G1
	Fn1633(m, J+33230, 93, J+1515)
	a = m.M
	j = I
	goto b
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V <= e {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(W+e<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	X = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if A == 0 {
		goto l
	}
	Z = m.T0[A].(func(*base.Module, int32, int32) int32)(m, n, z)
	a = m.M
	o = Z
m:
	if o == 0 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	q = o
	goto f
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if l2 == v {
		f = u
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = U
	c = u
	goto c
h:
	N = m.G5
	if l2 == N {
		goto n
	}
	k = 0
	if l2 == k {
		f = k
		goto a
	}
	O = m.G1
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	m.Env.PyErr_SetString(m, Q, O+34003)
	a = m.M
	f = k
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = r + 115550
		R = m.G27
		S = *(*int32)(unsafe.Add(a, uint32(R)))
		T = m.Env.PyErr_Format(m, S, r+10998, g)
		a = m.M
		f = 0
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = s
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	e = s
	c = d
	goto c
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		j = F
		goto b
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	j = H
	goto b
l:
	aa = m.Env.PyObject_GetAttr(m, n, z)
	a = m.M
	o = aa
	goto m
}
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 110137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn1878(m, u+110024, 14, u+1152)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn1978(m, l3, l, b+64, b+76, l2, d, z+110137)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 110137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn1978(m, l3, l, b+64, b+76, l2, d, x+110137)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 110000
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn1878(m, u+109872, 18, u+1152)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn1978(m, l3, l, b+64, b+76, l2, d, z+110000)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 110000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn1978(m, l3, l, b+64, b+76, l2, d, x+110000)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 110137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn1878(m, u+110088, 94, u+1152)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn1978(m, l3, l, b+64, b+76, l2, d, z+110137)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 110137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn1978(m, l3, l, b+64, b+76, l2, d, x+110137)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 110000
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn1878(m, u+109946, 186, u+1152)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn1978(m, l3, l, b+64, b+76, l2, d, z+110000)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 110000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn1978(m, l3, l, b+64, b+76, l2, d, x+110000)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36926
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn2373(m, w+36896, 99, w+2228)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2373(m, t+36896, 102, t+2228)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2868(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+36926)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 88492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn2373(m, w+88462, 104, w+2228)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2373(m, t+88462, 107, t+2228)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2868(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+88492)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 88492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36926
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn2373(m, w+36863, 423, w+2228)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2373(m, t+36863, 426, t+2228)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2868(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+36926)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn3806(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, S, T, d, U, V, W, X, Y, Z, aa, e, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, f, aq, ar, as, c int32
	var at, g, au, av, h, i, j int32
	b = m.Env.X_PyDict_NewPresized(m, int32(15))
	a = m.M
	if b == 0 {
		goto b
	}
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	n = m.G5
	o = m.Env.PyDict_SetItem(m, b, l, n)
	a = m.M
	if o < 0 {
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	r = m.G5
	s = m.Env.PyDict_SetItem(m, b, q, r)
	a = m.M
	if s < 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = m.Env.PyDict_SetItem(m, b, u, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.Env.PyDict_SetItem(m, b, z, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	F = m.G31
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	J = m.G5
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[23])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	W = m.Env.PyDict_SetItem(m, b, U, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[27])))
	Z = m.G30
	aa = m.Env.PyDict_SetItem(m, b, Y, Z)
	a = m.M
	if aa < 0 {
		goto a
	}
	e = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	ad = m.Env.PyDict_SetItem(m, b, ab, ac)
	a = m.M
	if ad < 0 {
		goto a
	}
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[30])))
	ag = m.G5
	ah = m.Env.PyDict_SetItem(m, b, af, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	f = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	as = m.Env.PyDict_SetItem(m, b, aq, ar)
	a = m.M
	if as < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	at = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g {
		goto c
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av
	return c
b:
	j = m.G1
	Fn3808(m, j+103504, 16, j+1758)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ab, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	c = f
d:
	if d != 0 {
		k = d
		goto p
	}
	ac = m.Env.PyImport_ImportModuleLevelObject(m, l0, X, j, c, l4)
	a = m.M
	k = ac
p:
	if c == 0 {
		e = k
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = k
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
q:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto r
	}
	return 0
k:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	x = l2
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, Z)
	a = m.M
	if y != 0 {
		goto u
	}
	z = 6
v:
	if y == -1 {
		goto w
	}
	s = z
x:
	if s == 0 {
		goto y
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto q
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
s:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto z
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto A
	}
	F = 0
B:
	q = F
z:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
y:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto t
	}
	n = b
	goto c
u:
	z = 0
	goto v
w:
	s = 5
	goto x
A:
	F = -1
	goto B
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, C+14236, d, C+2258)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 152
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 151
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 152
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4229(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, C+108381, d, C+2258)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 231
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 230
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 231
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4229(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, C+75847, d, C+2258)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 244
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 242
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 244
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4229(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, C+75847, d, C+2258)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 303
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 301
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 303
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4229(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, C+75847, d, C+2258)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 510
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 509
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 510
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4229(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 68981
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn3995(m, w+68886, 525, w+2258)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn3995(m, t+68886, 527, t+2258)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn4207(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+68981)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 68981
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn4333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, C+108381, d, C+2258)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 674
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 673
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 674
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4229(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4006(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4220(m)
	a = m.M
	Fn3995(m, C+75847, d, C+2258)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 725
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 724
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 725
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4229(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, C+97209, d, C+2539)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 118
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 112
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+16))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 118
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4677(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, C+97209, d, C+2539)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 218
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 212
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+16))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 218
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn4677(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 50430
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn4778(m, u+50400, 48, u+2419)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G30
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G30
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G30
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G30
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G30
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G30
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn4864(m, l3, l, b+64, b+76, l2, d, z+50430)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 50430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn4864(m, l3, l, b+64, b+76, l2, d, x+50430)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, b, y, d, l, i, n, z, o, A, B, p, C, D, e int32
	var E, F, G, j, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	k = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10748
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122397, b)
	a = m.M
a:
	w = m.G1
	Fn5024(m, w+10714, 176, w+2153)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	B = m.G1
	p = 0
	C = Fn5240(m, l3, l, b+64, b+76, l2, d, B+10748, p)
	a = m.M
	if C < p {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 10748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	z = m.G1
	o = 0
	A = Fn5240(m, l3, l, b+64, b+76, l2, d, z+10748, o)
	a = m.M
	if o <= A {
		goto d
	}
	goto c
	goto c
}
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, b, y, d, l, i, n, z, o, A, B, p, C, D, e int32
	var E, F, G, j, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	k = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 88703
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122397, b)
	a = m.M
a:
	w = m.G1
	Fn5024(m, w+88635, 213, w+2153)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	B = m.G1
	p = 0
	C = Fn5240(m, l3, l, b+64, b+76, l2, d, B+88703, p)
	a = m.M
	if C < p {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 88703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	z = m.G1
	o = 0
	A = Fn5240(m, l3, l, b+64, b+76, l2, d, z+88703, o)
	a = m.M
	if o <= A {
		goto d
	}
	goto c
	goto c
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, b, y, d, l, i, n, z, o, A, B, p, C, D, e int32
	var E, F, G, j, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	k = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 36771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122397, b)
	a = m.M
a:
	w = m.G1
	Fn5024(m, w+36690, 413, w+2153)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	B = m.G1
	p = 0
	C = Fn5240(m, l3, l, b+64, b+76, l2, d, B+36771, p)
	a = m.M
	if C < p {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 36771
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	z = m.G1
	o = 0
	A = Fn5240(m, l3, l, b+64, b+76, l2, d, z+36771, o)
	a = m.M
	if o <= A {
		goto d
	}
	goto c
	goto c
}
func Fn5321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, b, y, d, l, i, n, z, o, A, B, p, C, D, e int32
	var E, F, G, j, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	k = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 57255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122397, b)
	a = m.M
a:
	w = m.G1
	Fn5024(m, w+57221, 425, w+2153)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	B = m.G1
	p = 0
	C = Fn5240(m, l3, l, b+64, b+76, l2, d, B+57255, p)
	a = m.M
	if C < p {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 57255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	z = m.G1
	o = 0
	A = Fn5240(m, l3, l, b+64, b+76, l2, d, z+57255, o)
	a = m.M
	if o <= A {
		goto d
	}
	goto c
	goto c
}
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, b, y, d, l, i, n, z, o, A, B, p, C, D, e int32
	var E, F, G, j, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	k = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 25883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122397, b)
	a = m.M
a:
	w = m.G1
	Fn5024(m, w+25849, 430, w+2153)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	B = m.G1
	p = 0
	C = Fn5240(m, l3, l, b+64, b+76, l2, d, B+25883, p)
	a = m.M
	if C < p {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 25883
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	z = m.G1
	o = 0
	A = Fn5240(m, l3, l, b+64, b+76, l2, d, z+25883, o)
	a = m.M
	if o <= A {
		goto d
	}
	goto c
	goto c
}
func Fn5337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 14890
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn5495(m, u+14855, 174, u+1007)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn5665(m, l3, l, b+64, b+76, l2, d, z+14890)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 14890
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn5665(m, l3, l, b+64, b+76, l2, d, x+14890)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 70864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn5949(m, u+70832, 24, u+1794)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn6034(m, l3, l, b+64, b+76, l2, d, z+70864)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 70864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn6034(m, l3, l, b+64, b+76, l2, d, x+70864)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53904
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn5949(m, u+53872, 35, u+1794)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn6034(m, l3, l, b+64, b+76, l2, d, z+53904)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn6034(m, l3, l, b+64, b+76, l2, d, x+53904)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn5949(m, u+86046, 56, u+1794)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn6034(m, l3, l, b+64, b+76, l2, d, z+86078)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 86078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn6034(m, l3, l, b+64, b+76, l2, d, x+86078)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 82195
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn5949(m, u+82163, 61, u+1794)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn6034(m, l3, l, b+64, b+76, l2, d, z+82195)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 82195
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn6034(m, l3, l, b+64, b+76, l2, d, x+82195)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 50836
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn5949(m, u+50804, 69, u+1794)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn6034(m, l3, l, b+64, b+76, l2, d, z+50836)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 50836
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn6034(m, l3, l, b+64, b+76, l2, d, x+50836)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn5949(m, u+6108, 74, u+1794)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn6034(m, l3, l, b+64, b+76, l2, d, z+6140)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 6140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn6034(m, l3, l, b+64, b+76, l2, d, x+6140)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 30246
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn5949(m, u+30214, 79, u+1794)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn6034(m, l3, l, b+64, b+76, l2, d, z+30246)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 30246
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn6034(m, l3, l, b+64, b+76, l2, d, x+30246)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 62925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn6236(m, u+62802, 73, u+2450)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn6276(m, l3, l, b+64, b+76, l2, d, z+62925)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 62925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn6276(m, l3, l, b+64, b+76, l2, d, x+62925)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn6514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6332(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn6495(m)
	a = m.M
	Fn6319(m, C+88442, d, C+2662)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 224
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 222
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 224
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn6494(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn6791(m *base.Module) int32 {
	a := m.M
	var x, b, d, y, e, f, z, g, c, A, B, C, D, E, F, G int32
	var H, I, J, K, L, N, O, h, i, j, k, P, l, n, Q, o int32
	var p, q, R, S, r, s, T, t, u, U, v, w int32
	var V, W, X, Y, Z, aa int64
	x = m.G0
	b = x - 80
	m.G0 = b
	d = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	V = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	e = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	W = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = W
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	X = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	Y = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = Y
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	h = m.Env.PyTuple_FromArray(m, b, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85]))) = q
	if q == 0 {
		goto a
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = m.G1
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90]))) = v
	if v != 0 {
		w = 0
		goto b
	}
a:
	w = -1
b:
	m.G0 = b + 80
	return w
}
func Fn7139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn6832(m, u+3969, 336, u+1435)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn7084(m, l3, l, b+64, b+76, l2, d, z+3985)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 3985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn7084(m, l3, l, b+64, b+76, l2, d, x+3985)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn7341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 18031
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn7208(m, u+17942, 163, u+2326)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn7328(m, l3, l, b+64, b+76, l2, d, z+18031)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 18031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn7328(m, l3, l, b+64, b+76, l2, d, x+18031)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn7526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7386(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn7503(m)
	a = m.M
	Fn7375(m, C+65556, d, C+2571)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 184
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 182
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[93])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 184
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn7502(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn7890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, l, H, I, n, J, K, L, N, o, g, O, p, P int32
	var Q, b, h, q, R, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch H {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7752(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn7886(m)
	a = m.M
	Fn7739(m, C+85589, d, C+2604)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 50
	goto a
h:
	I = m.G5
	if l2 == I {
		goto k
	}
	n = 49
	if l2 == 0 {
		d = n
		goto a
	}
	J = m.G1
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+77816)
	a = m.M
	d = n
	goto a
k:
	N = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	g = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if p == 0 {
		goto l
	}
	P = m.T0[p].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	b = P
m:
	h = 50
	if b == 0 {
		d = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
n:
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483646), int32(0))
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn7885(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	Q = m.Env.PyObject_GetAttr(m, g, o)
	a = m.M
	b = Q
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7752(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn7886(m)
	a = m.M
	Fn7739(m, C+65556, d, C+2604)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 53
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 52
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 53
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn7885(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn7909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7752(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn7886(m)
	a = m.M
	Fn7739(m, C+65556, d, C+2604)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 99
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 98
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 99
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn7885(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	C = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, C+72676, d, C+1407)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 397
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 396
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[98])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 397
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn8133(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 2967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn8197(m, u+2938, 151, u+2042)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn8286(m, l3, l, b+64, b+76, l2, d, z+2967)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 2967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn8286(m, l3, l, b+64, b+76, l2, d, x+2967)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn8501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[101])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ab, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	c = f
d:
	if d != 0 {
		k = d
		goto p
	}
	ac = m.Env.PyImport_ImportModuleLevelObject(m, l0, X, j, c, l4)
	a = m.M
	k = ac
p:
	if c == 0 {
		e = k
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = k
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
q:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto r
	}
	return 0
k:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	x = l2
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, Z)
	a = m.M
	if y != 0 {
		goto u
	}
	z = 6
v:
	if y == -1 {
		goto w
	}
	s = z
x:
	if s == 0 {
		goto y
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto q
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
s:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto z
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto A
	}
	F = 0
B:
	q = F
z:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
y:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto t
	}
	n = b
	goto c
u:
	z = 0
	goto v
w:
	s = 5
	goto x
A:
	F = -1
	goto B
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, b int32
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	b = 0
a:
	return b
}
func Fn9305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 42909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn8947(m, x+42850, 326, x+918)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn8947(m, u+42850, 327, u+918)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[103])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9245(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+42909, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 42909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 61276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn8947(m, x+61249, 329, x+918)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn8947(m, u+61249, 330, u+918)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9245(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+61276, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 61276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn8947(m, x+164, 499, x+918)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn8947(m, u+164, 501, u+918)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9245(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+198, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 88055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn8947(m, x+88021, 757, x+918)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn8947(m, u+88021, 759, u+918)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9245(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+88055, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 88055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 39421
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn8947(m, x+39387, 1829, x+918)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn8947(m, u+39387, 1832, u+918)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[107])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9245(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+39421, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 39421
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 60802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn8947(m, x+60768, 2091, x+918)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn8947(m, u+60768, 2092, u+918)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9245(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+60802, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 60802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn9575(m, x+53180, 93, x+1036)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn9575(m, u+53180, 94, u+1036)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9685(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+53495, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 53495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 62465
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn9575(m, x+62160, 96, x+1036)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn9575(m, u+62160, 97, u+1036)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9685(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+62465, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 62465
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn9575(m, x+85943, 137, x+1036)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn9575(m, u+85943, 138, u+1036)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9685(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+86038, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 82110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn9575(m, x+82008, 140, x+1036)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn9575(m, u+82008, 141, u+1036)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9685(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+82110, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 82110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9768(m *base.Module) int32 {
	a := m.M
	var v, b, k, d, f, w, x, y, z, A, B, C, l, g, D, E int32
	var F, G, H, I, n, e, J, K, L, N, O, P, Q, R, S, o int32
	var c, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, p, q, r, i, s, j, t, u, h int32
	v = m.G0
	b = v - 64
	m.G0 = b
	k = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		h = k
		goto a
	}
	f = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	l = Fn9776(m, b+12, b+16, A, B, C, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = l
	if l == 0 {
		goto b
	}
	g = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	n = Fn9776(m, b+8, b+16, G, H, I, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))) = n
	if n == 0 {
		goto b
	}
	e = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	o = Fn9776(m, b+4, b+16, Q, R, S, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))) = o
	if o == 0 {
		goto b
	}
	c = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	p = Fn9776(m, b, b+16, ag, ah, ai, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 64
	return h
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
func Fn10210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 89721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn10022(m, w+89630, 86, w+1667)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10022(m, t+89630, 88, t+1667)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn10194(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+89721)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 89721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 14655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn10022(m, w+14544, 178, w+1667)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10022(m, t+14544, 180, t+1667)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn10194(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+14655)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 14655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 28609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn10022(m, w+28587, 602, w+1667)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10022(m, t+28587, 605, t+1667)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn10194(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+28609)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 28609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 61763
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn10373(m, u+61689, 37, u+1487)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn10414(m, l3, l, b+64, b+76, l2, d, z+61763)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 61763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn10414(m, l3, l, b+64, b+76, l2, d, x+61763)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn10421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 61977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn10373(m, u+61902, 59, u+1487)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn10414(m, l3, l, b+64, b+76, l2, d, z+61977)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 61977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn10414(m, l3, l, b+64, b+76, l2, d, x+61977)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn10423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86691
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn10373(m, u+86664, 100, u+1487)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn10414(m, l3, l, b+64, b+76, l2, d, z+86691)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 86691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn10414(m, l3, l, b+64, b+76, l2, d, x+86691)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn10426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86691
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn10373(m, u+86574, 153, u+1487)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn10414(m, l3, l, b+64, b+76, l2, d, z+86691)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 86691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn10414(m, l3, l, b+64, b+76, l2, d, x+86691)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn10431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn10373(m, u+87310, 196, u+1487)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn10414(m, l3, l, b+64, b+76, l2, d, z+87406)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 87406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn10414(m, l3, l, b+64, b+76, l2, d, x+87406)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn10581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 66365
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	w = m.G1
	Fn10459(m, w+66344, 105, w+1733)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10459(m, t+66344, 108, t+1733)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn10565(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+66365)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 66365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn10781(m, u+64566, 1217, u+884)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G31
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G31
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G31
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G31
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G31
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G31
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn10947(m, l3, l, b+64, b+76, l2, d, z+64774)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 64774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn10947(m, l3, l, b+64, b+76, l2, d, x+64774)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122397, b)
	a = m.M
a:
	u = m.G1
	Fn11106(m, u+64629, 239, u+2201)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G30
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G30
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G30
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G30
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G30
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G30
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn11177(m, l3, l, b+64, b+76, l2, d, z+64774)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 64774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn11177(m, l3, l, b+64, b+76, l2, d, x+64774)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn11698(m, x+46606, 140, x+1643)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn11698(m, u+46606, 141, u+1643)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[157])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn11866(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+46625, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 46625
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn11698(m, x+4997, 143, x+1643)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn11698(m, u+4997, 144, u+1643)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn11866(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+5016, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 5016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 78828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn11698(m, x+78763, 146, x+1643)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn11698(m, u+78763, 147, u+1643)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn11866(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+78828, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 78828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 63174
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn11698(m, x+63155, 234, x+1643)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn11698(m, u+63155, 240, u+1643)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn11866(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+63174, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 63174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, z, b, A, e, q, j, r, k, B, C, l, D, E, F, f int32
	var G, H, I, n, s, J, o, t, K, L, c, g, u, v, h, N int32
	var O, P, i, w, x, y, d int32
	var Q int64
	_, _ = I, P
	p = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	A = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	if l3 == p {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	q = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+122397, b)
	a = m.M
a:
	y = m.G1
	Fn12346(m, y+5846, 91, y+2372)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	J = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[162])))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		c = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[162])))
	c = L
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = c
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto d
f:
	l = 0
	D = m.G1
	E = Fn12386(m, l3, q, b+64, l, b+76, l2, e, D+5877, l)
	a = m.M
	if E < l {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 5877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	G = m.G10
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, f+122397, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	k = 0
	B = m.G1
	C = Fn12386(m, l3, q, b+64, k, b+76, l2, e, B+5877, k)
	a = m.M
	if k <= C {
		goto d
	}
	goto c
	goto c
}
func Fn12650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn12445(m, x+53452, 585, x+854)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn12445(m, u+53452, 586, u+854)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn12564(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+53495, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 53495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 62465
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn12445(m, x+62422, 588, x+854)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn12445(m, u+62422, 589, u+854)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[165])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn12564(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+62465, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 62465
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn12445(m, x+53395, 796, x+854)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn12445(m, u+53395, 797, u+854)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn12564(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+53495, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 53495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn12674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 62465
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn12445(m, x+62367, 799, x+854)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn12445(m, u+62367, 800, u+854)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[165])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn12564(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+62465, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 62465
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn13059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, C, D, E, F, G, b, H, f, I, g, h, i, J, j int32
	var k, K, L, l, N, n, o, O, P, p, Q, R, q, r, S, s int32
	var T, t, U, u, V, v, w, x, W, y, X, Y, Z, z, c, aa int32
	var ab int32
	var ac, ad, A, d, ae float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = m.G35
	if e != B {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G35
	if C != D {
		goto i
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_mul(ac, ad))
	a = m.M
	return E
h:
	G = m.G36
	if e != G {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = m.G36
	if b != H {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(f) {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = I * (1 - f&3)
	if g != 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto n
	}
	return l0
i:
	F = Fn13029(m, l0, l1)
	a = m.M
	return F
b:
	ae = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ab = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, ae))
	a = m.M
	return ab
c:
	aa = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	return aa
e:
	return z
j:
	Z = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	z = Z
	goto e
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r == 0 {
		goto a
	}
	S = m.G41
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if S != s {
		z = s
		goto e
	}
	T = m.G41
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < t {
		goto a
	}
	U = m.G41
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = u
	if u != 0 {
		goto a
	}
	V = m.G41
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(x) {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = W * (1 - x&3)
	goto c
k:
	P = m.G35
	if b != P {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = base.F64_convert_i32_s(Q * (1 - p&3))
	goto b
g:
	N = m.G36
	n = *(*int32)(unsafe.Add(a, uint32(N)+48))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto d
	}
	O = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return O
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L&1 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l <= 1073741823 {
		goto q
	}
	return l1
m:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = J * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k <= 1073741823 {
		goto s
	}
	return l1
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	return l0
r:
	K = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(j)*base.I64_extend_i32_s(g))
	a = m.M
	return K
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	return l1
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	return l1
p:
	A = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		d = A
		goto b
	}
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		d = float64(-1)
		goto b
	}
	return 0
f:
	Y = m.G1
	Fn13036(m, l0, l1, Y+122356)
	a = m.M
	return 0
o:
	y = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if y != -1 {
		c = y
		goto c
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		c = -1
		goto c
	}
	return 0
}
func Fn13171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 54207
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn13086(m, x+54078, 160, x+1308)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn13086(m, u+54078, 162, u+1308)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn13133(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+54207, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 54207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn13535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86180
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn13446(m, x+86103, 172, x+2762)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn13446(m, u+86103, 174, u+2762)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn13492(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+86180, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86180
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn13642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[170])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ab, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	c = f
d:
	if d != 0 {
		k = d
		goto p
	}
	ac = m.Env.PyImport_ImportModuleLevelObject(m, l0, X, j, c, l4)
	a = m.M
	k = ac
p:
	if c == 0 {
		e = k
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = k
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
q:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto r
	}
	return 0
k:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	x = l2
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, Z)
	a = m.M
	if y != 0 {
		goto u
	}
	z = 6
v:
	if y == -1 {
		goto w
	}
	s = z
x:
	if s == 0 {
		goto y
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto q
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
s:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto z
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto A
	}
	F = 0
B:
	q = F
z:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
y:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto t
	}
	n = b
	goto c
u:
	z = 0
	goto v
w:
	s = 5
	goto x
A:
	F = -1
	goto B
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn14080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, P, Q, R, o, p, c, q, r, h, s, S, t, u, i int32
	var T, U, v, w, x, y, b, l, z, A, B, V, j, W, X, Y int32
	var Z, k, C, D, f, E, F, G, H, I, J, d, K, L, N, O int32
	var e int32
	_ = T
	if l2 == 0 {
		goto d
	}
	g = 0
	n = m.Env.PyDict_Size(m, l2)
	a = m.M
	if n < g {
		e = g
		goto a
	}
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if Q&4 != 0 {
		goto h
	}
	R = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if R == 0 {
		e = g
		goto a
	}
h:
	o = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if o == 0 {
		e = g
		goto a
	}
	c = o
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
j:
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[172])))
	if s < 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if S != 76 {
		goto e
	}
	t = m.G1
	u = s + -1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[172]))) = u
	i = *(*int32)(unsafe.Add(a, uint32(t+989924+u<<2)+2032))
	base.MemoryFill(m, i, int32(0), int32(76))
	T = m.Env.PyObject_Init(m, i, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
n:
	V = m.G2
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	k = Fn14082(m, V+8429, W, b, X, Y, Z)
	a = m.M
	if k == 0 {
		f = b
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = k
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		I = b
		J = k
		goto f
	}
	d = k
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = d
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = d
a:
	return e
d:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		c = p
		goto i
	}
	return 0
f:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = J
	goto b
c:
	E = m.G1
	Fn13806(m, E+38397, 91, E+2690)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		d = 0
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	if G != 0 {
		d = H
		goto b
	}
	I = f
	J = H
	goto f
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)+152))
	v = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if v != 0 {
		b = v
		goto k
	}
	w = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		f = w
		goto c
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	f = y
	goto c
}
func Fn14095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, P, Q, R, o, p, c, q, r, h, s, S, t, u, i int32
	var T, U, v, w, x, y, b, l, z, A, B, V, j, W, X, Y int32
	var Z, k, C, D, f, E, F, G, H, I, J, d, K, L, N, O int32
	var e int32
	_ = T
	if l2 == 0 {
		goto d
	}
	g = 0
	n = m.Env.PyDict_Size(m, l2)
	a = m.M
	if n < g {
		e = g
		goto a
	}
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if Q&4 != 0 {
		goto h
	}
	R = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if R == 0 {
		e = g
		goto a
	}
h:
	o = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if o == 0 {
		e = g
		goto a
	}
	c = o
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
j:
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	if s < 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if S != 76 {
		goto e
	}
	t = m.G1
	u = s + -1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178]))) = u
	i = *(*int32)(unsafe.Add(a, uint32(t+989924+u<<2)+2176))
	base.MemoryFill(m, i, int32(0), int32(76))
	T = m.Env.PyObject_Init(m, i, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
n:
	V = m.G2
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	k = Fn14082(m, V+8432, W, b, X, Y, Z)
	a = m.M
	if k == 0 {
		f = b
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = k
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		I = b
		J = k
		goto f
	}
	d = k
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = d
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = d
a:
	return e
d:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		c = p
		goto i
	}
	return 0
f:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = J
	goto b
c:
	E = m.G1
	Fn13806(m, E+38340, 133, E+2690)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		d = 0
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	if G != 0 {
		d = H
		goto b
	}
	I = f
	J = H
	goto f
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)+152))
	v = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if v != 0 {
		b = v
		goto k
	}
	w = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		f = w
		goto c
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	f = y
	goto c
}
func Fn14099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, P, Q, R, o, p, c, q, r, h, s, S, t, u, i int32
	var T, U, v, w, x, y, b, l, z, A, B, V, j, W, X, Y int32
	var Z, k, C, D, f, E, F, G, H, I, J, d, K, L, N, O int32
	var e int32
	_ = T
	if l2 == 0 {
		goto d
	}
	g = 0
	n = m.Env.PyDict_Size(m, l2)
	a = m.M
	if n < g {
		e = g
		goto a
	}
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if Q&4 != 0 {
		goto h
	}
	R = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if R == 0 {
		e = g
		goto a
	}
h:
	o = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if o == 0 {
		e = g
		goto a
	}
	c = o
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
j:
	r = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[181])))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	if s < 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if S != 72 {
		goto e
	}
	t = m.G1
	u = s + -1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182]))) = u
	i = *(*int32)(unsafe.Add(a, uint32(t+989924+u<<2)+2248))
	base.MemoryFill(m, i, int32(0), int32(72))
	T = m.Env.PyObject_Init(m, i, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	b = i
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
n:
	V = m.G2
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	k = Fn14082(m, V+8434, W, b, X, Y, Z)
	a = m.M
	if k == 0 {
		f = b
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = k
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D == 0 {
		I = b
		J = k
		goto f
	}
	d = k
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = d
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = d
a:
	return e
d:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		c = p
		goto i
	}
	return 0
f:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = J
	goto b
c:
	E = m.G1
	Fn13806(m, E+38533, 151, E+2690)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		d = 0
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	if G != 0 {
		d = H
		goto b
	}
	I = f
	J = H
	goto f
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)+152))
	v = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if v != 0 {
		b = v
		goto k
	}
	w = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		f = w
		goto c
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	f = y
	goto c
}
func Fn14122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn13806(m, x+109160, 423, x+2690)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn13806(m, u+109160, 424, u+2690)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[187])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn14062(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+109232, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn14128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13817(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	Fn14073(m, 0)
	a = m.M
	C = m.G1
	Fn13806(m, C+97209, d, C+2690)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 452
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 451
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+77816)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[187])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 452
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn14083(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn14174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn13806(m, x+108392, 834, x+2690)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn13806(m, u+108392, 835, u+2690)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn14062(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+109232, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 109232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
