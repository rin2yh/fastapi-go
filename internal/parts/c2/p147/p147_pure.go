//go:build !arm64 && !amd64

package p147

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p146"
	"unsafe"
)

func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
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
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, z, b, A, j, k, n, B, C, d, g, D, E, F, h, o int32
	var c, p, G, H, I, q, i, J, K, L, r, s, t, u, v, e int32
	var w, x, y, f int32
	var N int64
	_, _ = F, L
	l = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	A = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == l {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 44967
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 122704
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, i+122245, b)
	a = m.M
a:
	y = m.G1
	Fn1097(m, y+44943, 167, y+4038)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
d:
	if c == 0 {
		f = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		f = e
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
i:
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		e = t
		goto d
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	e = v
	goto d
j:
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
c:
	p = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	H = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	I = m.Env.PyDict_SetItem(m, G, H, c)
	a = m.M
	if -1 < I {
		goto i
	}
	q = m.G1
	Fn1097(m, q+44943, 171, q+4038)
	a = m.M
	e = 0
	goto d
e:
	if l2 != 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	c = h
	goto c
f:
	B = m.G1
	C = Fn1145(m, l3, l1+l2<<2, b+64, b+76, l2, j, B+44967)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C < 0 {
		goto j
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 44967
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 122704
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+122245, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto f
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 26556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122245, b)
	a = m.M
a:
	u = m.G1
	Fn1256(m, u+26334, 170, u+2682)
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
	A = Fn1307(m, l3, l, b+64, b+76, l2, d, z+26556)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 26556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122245, b+32)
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
	y = Fn1307(m, l3, l, b+64, b+76, l2, d, x+26556)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1417(m *base.Module, l0 int32) {
	a := m.M
	var G, H, I, J, K, L, N, b, l, n, c, o, p, d, q, r int32
	var e, s, t, f, u, v, g, w, x, h, y, z, i, A, B, j int32
	var C, D, O, E, k, P, F, Q int32
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+196))
	if H == 0 {
		goto a
	}
	I = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if I != 0 {
		goto a
	}
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if L != J+639 {
		goto a
	}
	N = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if N != 0 {
		goto k
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	O = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if 7 < k {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if P != 44 {
		goto l
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5]))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(F+908596+k<<2+1336))) = l0
	return
k:
	return
l:
	Q = *(*int32)(unsafe.Add(a, uint32(E)+160))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto k
}
func Fn1460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 23675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122245, b)
	a = m.M
a:
	w = m.G1
	Fn1351(m, w+23645, 116, w+4081)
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
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn1453(m, l3, o, b+64, k, b+76, l2, d, B+23675, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 23675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122245, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn1453(m, l3, o, b+64, j, b+76, l2, d, z+23675, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 23675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122245, b)
	a = m.M
a:
	x = m.G1
	Fn1351(m, x+23609, 138, x+4081)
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
	Fn1351(m, u+23609, 140, u+4081)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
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
	B = Fn1453(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+23675, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 23675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122245, b+32)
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
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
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
func Fn1662(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, h, q, N, r, s, d, O, P, t, u, v, w, c, x, e int32
	var i, j, k, l, Q, b, R, y, n, z, A, B, C, D, E, f int32
	var F, G, H, I, J, K, g int32
	var o, L int64
	_ = O
	p = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if q < 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != 28 {
		goto c
	}
	r = m.G1
	s = q + -1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))) = s
	d = *(*int32)(unsafe.Add(a, uint32(r+910324+s<<2)+644))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	O = m.Env.PyObject_Init(m, d, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
j:
	e = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	b = m.Env.X_PyObject_GC_New(m, Q)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	R = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 772
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if j == n {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if k == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if i == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if l == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		g = b
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		J = b
		K = c
		goto h
	}
	g = b
a:
	return g
h:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = J
	goto a
b:
	F = m.G1
	Fn1574(m, F+32468, 79, F+1087)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		g = 0
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = 0
	if H != 0 {
		g = I
		goto a
	}
	J = I
	K = f
	goto h
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)+152))
	t = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if t != 0 {
		c = t
		goto i
	}
	u = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		f = u
		goto b
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	f = w
	goto b
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5892
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122245, b)
	a = m.M
a:
	u = m.G1
	Fn1707(m, u+5862, 73, u+3009)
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
	A = Fn1792(m, l3, l, b+64, b+76, l2, d, z+5892)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 5892
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122245, b+32)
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
	y = Fn1792(m, l3, l, b+64, b+76, l2, d, x+5892)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 55356
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122245, b)
	a = m.M
a:
	u = m.G1
	Fn1707(m, u+55326, 153, u+3009)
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
	A = Fn1792(m, l3, l, b+64, b+76, l2, d, z+55356)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 55356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122245, b+32)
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
	y = Fn1792(m, l3, l, b+64, b+76, l2, d, x+55356)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 55356
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122245, b)
	a = m.M
a:
	u = m.G1
	Fn1707(m, u+55271, 535, u+3009)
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
	F = m.G21
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G21
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G21
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G21
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G21
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G21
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
	A = Fn1792(m, l3, l, b+64, b+76, l2, d, z+55356)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 55356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122245, b+32)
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
	y = Fn1792(m, l3, l, b+64, b+76, l2, d, x+55356)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[17])))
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
func Fn3036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[18])))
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
func Fn3171(m *base.Module) int32 {
	a := m.M
	var t, b, i, u, j, v, k, w, x, y, z, A, B, e, C, l int32
	var D, n, E, F, G, H, I, J, f, K, o, L, p, N, O, P int32
	var Q, R, S, g, T, q, U, r, V, W, X, Y, Z, aa, c, ab int32
	var h, s, d int32
	_, _, _, _, _, _, _, _ = v, A, D, I, L, R, U, Z
	t = m.G0
	b = t - 64
	m.G0 = b
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	v = m.Env.PyObject_GetOptionalAttr(m, u, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = k
		C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
		D = m.Env.PyObject_GetOptionalAttr(m, C, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = n
			K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
			L = m.Env.PyObject_GetOptionalAttr(m, K, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = p
				T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
				U = m.Env.PyObject_GetOptionalAttr(m, T, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					ab = m.G28
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = ab
					h = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = r
					s = c + 923444
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = s
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = c + 923632
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = s
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = c + 923336
					d = 0
				} else {
					V = m.Env.PyErr_Occurred(m)
					a = m.M
					if V != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						W = m.G1
						X = m.G11
						Y = *(*int32)(unsafe.Add(a, uint32(X)))
						Z = m.Env.PyErr_Format(m, Y, W+70190, b+48)
						a = m.M
					}
					aa = m.G1
					*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31]))) = 0
					d = -1
				}
			} else {
				N = m.Env.PyErr_Occurred(m)
				a = m.M
				if N != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					O = m.G1
					P = m.G11
					Q = *(*int32)(unsafe.Add(a, uint32(P)))
					R = m.Env.PyErr_Format(m, Q, O+70190, b+32)
					a = m.M
				}
				S = m.G1
				*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[25]))) = 0
				d = -1
			}
		} else {
			E = m.Env.PyErr_Occurred(m)
			a = m.M
			if E != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				F = m.G1
				G = m.G11
				H = *(*int32)(unsafe.Add(a, uint32(G)))
				I = m.Env.PyErr_Format(m, H, F+70190, b+16)
				a = m.M
			}
			J = m.G1
			*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[23]))) = 0
			d = -1
		}
	} else {
		w = m.Env.PyErr_Occurred(m)
		a = m.M
		if w != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			x = m.G1
			y = m.G11
			z = *(*int32)(unsafe.Add(a, uint32(y)))
			A = m.Env.PyErr_Format(m, z, x+70190, b)
			a = m.M
		}
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn3288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 52171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122245, b)
	a = m.M
a:
	w = m.G1
	Fn3186(m, w+52099, 61, w+2222)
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
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn3269(m, l3, o, b+64, k, b+76, l2, d, B+52171, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 52171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122245, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn3269(m, l3, o, b+64, j, b+76, l2, d, z+52171, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn3531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, p, D, h, E, F, G, q, H, I, J, K, e, i, r int32
	var j, s, L, t, u, v, f, N, w, k, l, n, O, P, o, x int32
	var Q, R, S, g, T, y, z, U, V, b, A, c, W int32
	var d float64
	B = m.G5
	if l1 == B {
		goto e
	}
	C = m.G22
	if l0 == l1 {
		c = C
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G25
	if p != D {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G22
	if base.F64_ge(d, base.F64_convert_i32_s(E*(1-h&3))) != 0 {
		c = F
		goto a
	}
c:
	W = m.G21
	return W
a:
	return c
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	return b
f:
	V = m.G21
	b = V
	goto b
g:
	U = m.G22
	if -1 < z {
		b = U
		goto b
	}
	goto f
d:
	T = m.G22
	if g == 0 {
		b = T
		goto b
	}
	if e&2 != 0 {
		goto j
	}
	y = g
k:
	z = y
	goto g
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = R - S
	goto d
e:
	Q = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	c = Q
	goto a
h:
	K = m.G24
	if p != K {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != i {
		goto m
	}
	f = int32(uint32(e) >> 3)
n:
	N = m.G22
	if f == 0 {
		b = N
		goto b
	}
	if f == 1 {
		goto l
	}
	w = f<<2 + 8
	k = l0 + w
	l = l1 + w
	n = f
o:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	o = O - P
	if uint32(n) < 2 {
		g = o
		goto d
	}
	x = -4
	if o == 0 {
		k = k + x
		l = l + x
		n = n + -1
		goto o
	}
	g = o
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto p
	}
	G = m.G22
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = G
	goto a
p:
	q = h & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto q
	}
	H = m.G22
	if 1 < uint32(q) {
		c = H
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
r:
	J = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	return J
q:
	if q == 0 {
		goto c
	}
	I = m.G22
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = I
		goto a
	}
	goto r
m:
	r = 3
	j = e & r
	s = i & r
	if uint32(s) < uint32(j) {
		goto f
	}
	L = m.G22
	if uint32(j) < uint32(s) {
		b = L
		goto b
	}
	t = 3
	u = int32(uint32(e) >> (uint(t) % 32))
	v = (u - int32(uint32(i)>>(uint(t)%32))) * (1 - j)
	if v != 0 {
		z = v
		goto g
	}
	f = u
	goto n
j:
	y = 0 - g
	goto k
}
func Fn3900(m *base.Module) int32 {
	a := m.M
	var y, b, l, c, e, z, A, B, C, D, E, n, f, F, G, H int32
	var I, J, K, o, g, L, N, O, P, Q, R, p, d, S, T, U int32
	var V, W, X, Y, Z, aa, ab, q, h, ac, r, ad, ae, af, ag, s int32
	var t, u, j, v, k, w, x, i int32
	y = m.G0
	b = y - 64
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	n = Fn3914(m, b+28, b+32, C, D, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = n
	if n == 0 {
		goto b
	}
	f = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	o = Fn3914(m, b+24, b+32, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = o
	if o == 0 {
		goto b
	}
	g = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	p = Fn3914(m, b+20, b+32, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))) = p
	if p == 0 {
		goto b
	}
	d = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	q = Fn3914(m, b+16, b+32, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))) = q
	if q == 0 {
		goto b
	}
	h = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	s = Fn3914(m, b+12, b+32, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67]))) = s
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		i = 0
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	j = 0
	if u == j {
		x = j
		goto c
	}
	i = j
a:
	m.G0 = b + 64
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = x
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = l
		goto a
	}
	k = -1
	w = v + k
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = k
		goto a
	}
	x = k
	goto c
}
func Fn4213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 103065
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122245, b)
	a = m.M
a:
	w = m.G1
	Fn4137(m, w+103015, 61, w+2021)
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
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn4214(m, l3, o, b+64, k, b+76, l2, d, B+103065, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 103065
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122245, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn4214(m, l3, o, b+64, j, b+76, l2, d, z+103065, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn4732(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn4850(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122245, b)
	a = m.M
a:
	u = m.G1
	Fn4840(m, u+101432, 14, u+3136)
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
	A = Fn4880(m, l3, l, b+64, b+76, l2, d, z+102021)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122245, b+32)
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
	y = Fn4880(m, l3, l, b+64, b+76, l2, d, x+102021)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn5111(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn5435(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn5546(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn5692(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn5859(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6038(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6197(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6285(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6355(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[70])))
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
func Fn6430(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn6420(m, w+97632, 20, w+3261)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn6460(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn6460(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn6518(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6610(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6787(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6924(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn6981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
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
func Fn6998(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn7080(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn7252(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn7391(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn7470(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn7657(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn7883(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn8101(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, f, p, U, V, q, r, s, t, j, u, v, h, W, w, x int32
	var y, z, A, X, g, B, Y, Z, e, aa, ab, ac, C, D, ad, ae int32
	var E, af, c, F, G, k, l, i, H, I, J, K, L, N, O, n int32
	var o, b, P, Q, R, S, d int32
	T = m.G0
	f = T - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = m.G9
	if p == U {
		goto f
	}
	V = m.G33
	if p != V {
		goto g
	}
f:
	q = m.Env.PyDict_Size(m, l0)
	a = m.M
	if 0 < q {
		goto h
	}
	r = -1
	if q == r {
		goto i
	}
	s = 0
j:
	d = s
a:
	m.G0 = f + 16
	return d
g:
	y = m.Env.PyObject_Size(m, l0)
	a = m.M
	if 0 < y {
		goto k
	}
	z = -1
	if y == z {
		goto l
	}
	A = 0
m:
	d = A
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j != 0 {
		goto n
	}
	u = m.Env.PyDict_Contains(m, l0, t)
	a = m.M
	if 0 < u {
		goto c
	}
	d = u
	goto a
i:
	s = r
	goto j
c:
	d = 1
	goto a
n:
	v = m.Env.PyDict_GetItemRef(m, l0, t, f+4)
	a = m.M
	if v != 1 {
		d = v
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if h == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
k:
	X = m.G15
	g = m.Env.PyObject_CallObject(m, X, int32(0))
	a = m.M
	if g != 0 {
		goto o
	}
	d = -1
	goto a
l:
	A = z
	goto m
o:
	B = -1
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	e = m.Env.PyObject_GetAttr(m, l0, Z)
	a = m.M
	if e == 0 {
		b = B
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = m.G27
	if aa == ab {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = ac
q:
	af = Fn8301(m, e, E, g)
	a = m.M
	c = af
r:
	if c == 0 {
		b = B
		goto b
	}
	if c != g {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F <= 1073741823 {
		goto t
	}
	b = 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if e == 0 {
		d = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		d = b
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = b
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == 0 {
		E = C
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad
	ae = m.Env.PyObject_Vectorcall(m, D, f+4, int32(3), int32(0))
	a = m.M
	c = ae
	goto r
d:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b = o
	goto b
s:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	H = 1
	if i == 0 {
		b = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		b = H
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = 1
	if J == 0 {
		n = i
		o = K
		goto d
	}
	b = K
	goto b
t:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	k = 0
	if G == k {
		n = c
		o = k
		goto d
	}
	b = k
	goto b
u:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(L <= 1073741823) {
		b = 1
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = 1
	if N != 0 {
		b = O
		goto b
	}
	n = c
	o = O
	goto d
}
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, g, b, N, O, o, P, Q, R, e, s, S, T, U, t, u int32
	var v, w, V, h, c, p, q, W, f, x, i, y, z, X, d, A int32
	var Y, B, Z, C, j, D, E, F, G, H, I, J, k, l, aa, K int32
	var n, r int32
	_ = U
	L = m.G0
	g = L - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch N {
	case 0:
		goto h
	case 1:
		goto i
	default:
		r = 0
	}
e:
	m.G0 = g + 16
	return r
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8013(m, l0)
	a = m.M
	r = n
	goto e
b:
	Fn7968(m, k)
	a = m.M
	l = 0
	Fn7968(m, l)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aa == l {
		n = l
		goto a
	}
	K = m.G1
	Fn8151(m)
	a = m.M
	Fn8000(m, K+35496, 2966, K+3548)
	a = m.M
	n = l
	goto a
c:
	p = h<<2 + c + 16
	q = h
j:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W <= q {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
l:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if i == 0 {
		d = f
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		d = f
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = X
f:
	A = q + 1
	Y = m.G5
	if d == Y {
		p = p + 4
		q = A
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		C = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = Z
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	r = C
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if l2 == w {
		k = v
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = V
	c = v
	goto c
h:
	O = m.G5
	if l2 == O {
		goto o
	}
	o = 0
	if l2 == o {
		k = o
		goto b
	}
	P = m.G1
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.Env.PyErr_SetString(m, R, P+36199)
	a = m.M
	k = o
	goto b
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = s + 115234
		S = m.G41
		T = *(*int32)(unsafe.Add(a, uint32(S)))
		U = m.Env.PyErr_Format(m, T, s+8717, g)
		a = m.M
		k = 0
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		h = t
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	h = t
	c = e
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		n = H
		goto a
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	n = J
	goto a
}
func Fn8416(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn8560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, c, s, b, o, t, u, f, v, L, p, N, O, i, P, Q int32
	var R, w, g, h, x, y, q, r, z, A, d, e, j, k, l, B int32
	var C, D, E, F, G, H, I, J, n int32
	_ = R
	K = m.G0
	c = K - 32
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto d
	}
	Fn8550(m, l3)
	a = m.M
e:
	w = m.G1
	Fn8389(m, w+59556, 1257, w+1881)
	a = m.M
	n = 0
b:
	m.G0 = c + 32
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	l = Fn8382(m, e, j, k)
	a = m.M
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if l != 0 {
		goto h
	}
	F = m.G1
	Fn8389(m, F+59556, 1259, F+1881)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		n = l
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = l
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
j:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
k:
	q = 2
	r = c + 24
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		d = h
		e = g
		j = r
		k = q
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		d = h
		e = g
		j = r
		k = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = h
	e = g
	j = r
	k = q
	goto a
d:
	if l2 != 2 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		u = o
		goto m
	}
	t = o + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = t
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		p = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	p = L
n:
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = m.G27
	if N == O {
		goto i
	}
	d = 0
	e = b
	j = c + 28
	k = -2147483647
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 59909
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 27185
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+122245, c)
	a = m.M
	goto e
}
func Fn8564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, c, s, b, o, t, u, f, v, L, p, N, O, i, P, Q int32
	var R, w, g, h, x, y, q, r, z, A, d, e, j, k, l, B int32
	var C, D, E, F, G, H, I, J, n int32
	_ = R
	K = m.G0
	c = K - 32
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto d
	}
	Fn8550(m, l3)
	a = m.M
e:
	w = m.G1
	Fn8389(m, w+59875, 1296, w+1881)
	a = m.M
	n = 0
b:
	m.G0 = c + 32
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	l = Fn8382(m, e, j, k)
	a = m.M
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if l != 0 {
		goto h
	}
	F = m.G1
	Fn8389(m, F+59875, 1298, F+1881)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		n = l
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = l
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
j:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
k:
	q = 2
	r = c + 24
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		d = h
		e = g
		j = r
		k = q
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		d = h
		e = g
		j = r
		k = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = h
	e = g
	j = r
	k = q
	goto a
d:
	if l2 != 2 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		u = o
		goto m
	}
	t = o + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = t
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		p = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	p = L
n:
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = m.G27
	if N == O {
		goto i
	}
	d = 0
	e = b
	j = c + 28
	k = -2147483647
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 59909
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 27185
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+122245, c)
	a = m.M
	goto e
}
func Fn8568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, c, s, b, o, t, u, f, v, L, p, N, O, i, P, Q int32
	var R, w, g, h, x, y, q, r, z, A, d, e, j, k, l, B int32
	var C, D, E, F, G, H, I, J, n int32
	_ = R
	K = m.G0
	c = K - 32
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto d
	}
	Fn8550(m, l3)
	a = m.M
e:
	w = m.G1
	Fn8389(m, w+59799, 1337, w+1881)
	a = m.M
	n = 0
b:
	m.G0 = c + 32
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	l = Fn8382(m, e, j, k)
	a = m.M
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if l != 0 {
		goto h
	}
	F = m.G1
	Fn8389(m, F+59799, 1339, F+1881)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		n = l
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = l
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
j:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
k:
	q = 2
	r = c + 24
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		d = h
		e = g
		j = r
		k = q
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		d = h
		e = g
		j = r
		k = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = h
	e = g
	j = r
	k = q
	goto a
d:
	if l2 != 2 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		u = o
		goto m
	}
	t = o + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = t
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		p = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	p = L
n:
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = m.G27
	if N == O {
		goto i
	}
	d = 0
	e = b
	j = c + 28
	k = -2147483647
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 59909
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 27185
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+122245, c)
	a = m.M
	goto e
}
func Fn8602(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn8654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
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
func Fn8667(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn8803(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn8964(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+97091, 1046, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+96790, 1533, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+97173, 2262, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[79])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+97206, 2281, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+97433, 2338, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+97356, 2357, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[82])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+97319, 2376, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[83])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+97394, 2395, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[84])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[84])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+97689)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+97689)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 13534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122245, b)
	a = m.M
a:
	u = m.G1
	Fn8890(m, u+13503, 2429, u+2197)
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
	A = Fn8994(m, l3, l, b+64, b+76, l2, d, z+13534)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 13534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122245, b+32)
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
	y = Fn8994(m, l3, l, b+64, b+76, l2, d, x+13534)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn9125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 13534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+13458, 2469, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[86])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+13534)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 13534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+13534)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 13534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+122245, b)
	a = m.M
a:
	w = m.G1
	Fn8890(m, w+13410, 2520, w+2197)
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
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn8994(m, l3, o, b+64, b+76, l2, e, B+13534)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 13534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+122245, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn8994(m, l3, o, b+64, b+76, l2, e, z+13534)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9165(m *base.Module) int32 {
	a := m.M
	var y, b, l, c, f, z, A, B, C, D, n, g, E, F, G, H int32
	var I, o, h, J, K, L, N, O, p, d, P, Q, R, S, q, T int32
	var U, V, W, r, e, X, Y, Z, aa, ab, ac, ad, s, t, u, j int32
	var v, k, w, x, i int32
	var ae, af, ag int64
	y = m.G0
	b = y - 64
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	f = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	n = Fn9174(m, b+28, b+32, B, C, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	o = Fn9174(m, b+24, b+32, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))) = o
	if o == 0 {
		goto b
	}
	h = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	p = Fn9174(m, b+20, b+32, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102]))) = p
	if p == 0 {
		goto b
	}
	d = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	ae = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	r = Fn9174(m, b+16, b+32, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110]))) = r
	if r == 0 {
		goto b
	}
	e = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	af = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = af
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	ag = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ag
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	s = Fn9174(m, b+12, b+32, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))) = s
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		i = 0
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	j = 0
	if u == j {
		x = j
		goto c
	}
	i = j
a:
	m.G0 = b + 64
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = x
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = l
		goto a
	}
	k = -1
	w = v + k
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = k
		goto a
	}
	x = k
	goto c
}
func Fn9219(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11901
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122245, b)
	a = m.M
a:
	w = m.G1
	Fn9173(m, w+11873, 18, w+2124)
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
	H = m.G21
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G21
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G21
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G21
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G21
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G21
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn9249(m, l3, o, b+64, k, b+76, l2, d, B+11901, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 11901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122245, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn9249(m, l3, o, b+64, j, b+76, l2, d, z+11901, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9381(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn9425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 36560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+122245, b)
	a = m.M
a:
	u = m.G1
	Fn9291(m, u+36531, 107, u+1402)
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
	A = Fn9411(m, l3, l, b+64, b+76, l2, d, z+36560)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 36560
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122245, b+32)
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
	y = Fn9411(m, l3, l, b+64, b+76, l2, d, x+36560)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn9610(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn9743(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn9911(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn9952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 93961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122245, b)
	a = m.M
a:
	w = m.G1
	Fn9830(m, w+93838, 83, w+2063)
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
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn9948(m, l3, o, b+64, k, b+76, l2, d, B+93961, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 93961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122245, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn9948(m, l3, o, b+64, j, b+76, l2, d, z+93961, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10031(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn10166(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn10206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 14630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 122704
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+122245, b)
	a = m.M
a:
	w = m.G1
	Fn10133(m, w+14608, 25, w+2413)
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
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn10199(m, l3, o, b+64, k, b+76, l2, d, B+14630, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 14630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122704
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+122245, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn10199(m, l3, o, b+64, j, b+76, l2, d, z+14630, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10351(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn10530(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn10609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, T, b, g, l, U, n, o, h, p, q, r, i, s, t, V int32
	var j, e, c, u, W, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, k, L, N, d, O, P, Q, R, f int32
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[121])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, U)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
b:
	return f
e:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = R
	goto b
c:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto b
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		f = d
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		f = d
		goto b
	}
	Q = e
	R = d
	goto e
f:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto c
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		Q = b
		R = i
		goto e
	}
	f = i
	goto b
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, W, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
u:
	if l2 == 4 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
v:
	if l2 == 5 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
w:
	if l2 == 6 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
x:
	if l2 == 7 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
a:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, T, e, c, int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = k
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn10671(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn10859(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn10888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+122245, b)
	a = m.M
a:
	y = m.G1
	Fn10771(m, y+97277, 70, y+2309)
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
	o = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		c = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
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
	E = Fn10889(m, l3, q, b+64, l, b+76, l2, e, D+97689, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	G = m.G10
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, f+122245, b+32)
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
	C = Fn10889(m, l3, q, b+64, k, b+76, l2, e, B+97689, k)
	a = m.M
	if k <= C {
		goto d
	}
	goto c
	goto c
}
func Fn10896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 104061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+122245, b)
	a = m.M
a:
	y = m.G1
	Fn10771(m, y+104028, 76, y+2309)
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
	o = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		c = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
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
	E = Fn10889(m, l3, q, b+64, l, b+76, l2, e, D+104061, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 104061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	G = m.G10
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, f+122245, b+32)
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
	C = Fn10889(m, l3, q, b+64, k, b+76, l2, e, B+104061, k)
	a = m.M
	if k <= C {
		goto d
	}
	goto c
	goto c
}
func Fn11018(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn11222(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn11294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[125])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 114231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122704
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122245, b)
	a = m.M
a:
	x = m.G1
	Fn11121(m, x+114191, 283, x+2982)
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
	Fn11121(m, u+114191, 283, u+2982)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[126])))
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
	B = Fn11252(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+114231, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 114231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122704
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122245, b+32)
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
func Fn11342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11132(m, l0)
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
	Fn11292(m)
	a = m.M
	Fn11121(m, C+98573, d, C+2982)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 843
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 839
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+36199)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[127])))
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
	h = 843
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
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[128])))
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
	v = Fn11343(m, l0, e, c+12)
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
