//go:build !arm64 && !amd64

package p151

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p150"
	"unsafe"
)

func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 95100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn246(m, w+94991, 52, w+1928)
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
	Fn246(m, t+94991, 52, t+1928)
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
	A = Fn287(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+95100)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 95100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94924
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn246(m, w+94841, 64, w+1928)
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
	Fn246(m, t+94841, 64, t+1928)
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
	A = Fn287(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+94924)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 94924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 95666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn359(m, x+95626, 283, x+2146)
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
	Fn359(m, u+95626, 283, u+2146)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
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
	B = Fn490(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+95666, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 95666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, y, b, z, e, p, j, q, k, A, B, l, C, D, E, f int32
	var F, G, H, n, r, c, s, g, t, u, h, I, J, K, i, v int32
	var w, x, d int32
	var L int64
	_, _ = H, K
	o = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == o {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 12164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn632(m, x+12089, 383, x+1605)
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
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto i
	}
	s = m.G1
	Fn632(m, s+12089, 385, s+1605)
	a = m.M
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto d
f:
	l = 0
	C = m.G1
	D = Fn760(m, l3, p, b+64, l, b+76, l2, e, C+12164, l)
	a = m.M
	if D < l {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 12164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+102398, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	k = 0
	A = m.G1
	B = Fn760(m, l3, p, b+64, k, b+76, l2, e, A+12164, k)
	a = m.M
	if k <= B {
		goto d
	}
	goto c
	goto c
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, g, k, C, l, n, c, D, E, o, p, q, r, b, s, t int32
	var F, d, G, H, I, J, K, h, u, v, e, w, x, y, z, A int32
	var B, f int32
	var i int64
	_ = D
	j = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if k < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if C != 32 {
		goto c
	}
	l = m.G1
	n = k + -1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7]))) = n
	c = *(*int32)(unsafe.Add(a, uint32(l+866948+n<<2)+2428))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	D = m.Env.PyObject_Init(m, c, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	b = c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
g:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	h = Fn1149(m, G, F+414, H, b, I, J, K)
	a = m.M
	if h == 0 {
		e = b
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		f = h
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		A = h
		B = b
		goto d
	}
	f = h
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	f = A
	goto a
b:
	w = m.G1
	Fn956(m, w+24910, 1057, w+2608)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = z
	B = e
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)+152))
	o = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = p
		goto b
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = r
	goto b
}
func Fn1217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn1309(m, u+65777, 136, u+1774)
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
	A = Fn1520(m, l3, l, b+64, b+76, l2, d, z+65795)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 65795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn1520(m, l3, l, b+64, b+76, l2, d, x+65795)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn1309(m, u+65777, 141, u+1774)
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
	A = Fn1520(m, l3, l, b+64, b+76, l2, d, z+65795)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 65795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn1520(m, l3, l, b+64, b+76, l2, d, x+65795)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 48393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn1309(m, u+48363, 878, u+1774)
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
	A = Fn1520(m, l3, l, b+64, b+76, l2, d, z+48393)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 48393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn1520(m, l3, l, b+64, b+76, l2, d, x+48393)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 48393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn1309(m, w+48318, 923, w+1774)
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
	Fn1309(m, t+48318, 924, t+1774)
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
	A = Fn1520(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+48393)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 48393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn1645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 48393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn1309(m, w+48271, 967, w+1774)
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
	Fn1309(m, t+48271, 968, t+1774)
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
	A = Fn1520(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+48393)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 48393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn1309(m, w+84026, 982, w+1774)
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
	Fn1309(m, t+84026, 983, t+1774)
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
	A = Fn1520(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+84154)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn1779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, z, b, A, j, k, p, l, B, C, d, f, D, E, F, g int32
	var q, c, G, H, r, h, I, J, K, s, t, u, v, w, L, n int32
	var i, x, y, e int32
	var N int64
	_, _ = F, K
	o = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	A = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == o {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	y = m.G1
	Fn1902(m, y+84849, 357, y+1577)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	if 1073741823 < n {
		e = i
		goto b
	}
	x = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto b
i:
	v = m.Env.PyObject_Str(m, c)
	a = m.M
	if v != 0 {
		goto j
	}
	w = m.G1
	Fn1902(m, w+84849, 358, w+1577)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	n = L
	i = v
	goto f
k:
	u = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	n = u
	i = c
	goto f
l:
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
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = m.G11
	if G != H {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= 1073741823 {
		goto k
	}
	e = c
	goto b
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
	goto c
e:
	l = 0
	B = m.G1
	C = Fn2040(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, B+86199, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C < l {
		goto l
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, f+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, y, b, z, e, p, j, q, k, A, B, l, C, D, E, f int32
	var F, G, H, n, r, c, s, g, t, u, h, I, J, K, i, v int32
	var w, x, d int32
	var L int64
	_, _ = H, K
	o = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == o {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11494
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn1902(m, x+11465, 442, x+1577)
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
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	c = m.Env.PySet_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto i
	}
	s = m.G1
	Fn1902(m, s+11465, 446, s+1577)
	a = m.M
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto d
f:
	l = 0
	C = m.G1
	D = Fn2040(m, l3, p, b+64, l, b+76, l2, e, C+11494, l)
	a = m.M
	if D < l {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 11494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+102398, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	k = 0
	A = m.G1
	B = Fn2040(m, l3, p, b+64, k, b+76, l2, e, A+11494, k)
	a = m.M
	if k <= B {
		goto d
	}
	goto c
	goto c
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2508(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, h, p, N, q, r, d, O, P, s, t, u, v, c, w, e int32
	var i, j, k, l, Q, b, R, x, n, y, z, A, B, C, D, f int32
	var E, F, G, H, I, J, g int32
	var K, L int64
	_ = O
	o = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if p < 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != 20 {
		goto c
	}
	q = m.G1
	r = p + -1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19]))) = r
	d = *(*int32)(unsafe.Add(a, uint32(q+881684+r<<2)+364))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	O = m.Env.PyObject_Init(m, d, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
j:
	e = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	b = m.Env.X_PyObject_GC_New(m, Q)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	R = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 1297
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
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
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if k == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if i == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if l == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = b
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		I = b
		J = c
		goto h
	}
	g = b
a:
	return g
h:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = I
	goto a
b:
	E = m.G1
	Fn2427(m, E+25010, 38, E+2116)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		g = 0
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	if G != 0 {
		g = H
		goto a
	}
	I = H
	J = f
	goto h
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)+152))
	s = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if s != 0 {
		c = s
		goto i
	}
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		f = t
		goto b
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	f = v
	goto b
}
func Fn2573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2604(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, h, p, N, q, r, d, O, P, s, t, u, v, c, w, e int32
	var i, j, k, l, Q, b, R, x, n, y, z, A, B, C, D, f int32
	var E, F, G, H, I, J, g int32
	var K, L int64
	_ = O
	o = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	if p < 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != 20 {
		goto c
	}
	q = m.G1
	r = p + -1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26]))) = r
	d = *(*int32)(unsafe.Add(a, uint32(q+882132+r<<2)+624))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	O = m.Env.PyObject_Init(m, d, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
j:
	e = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	b = m.Env.X_PyObject_GC_New(m, Q)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	R = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 1350
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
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
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if k == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if i == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if l == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = b
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		I = b
		J = c
		goto h
	}
	g = b
a:
	return g
h:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = I
	goto a
b:
	E = m.G1
	Fn2524(m, E+24972, 74, E+2089)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		g = 0
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	if G != 0 {
		g = H
		goto a
	}
	I = H
	J = f
	goto h
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)+152))
	s = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if s != 0 {
		c = s
		goto i
	}
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		f = t
		goto b
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	f = v
	goto b
}
func Fn2653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 57654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+102398, b)
	a = m.M
a:
	w = m.G1
	Fn2729(m, w+57526, 238, w+2572)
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
	C = Fn2834(m, l3, o, b+64, k, b+76, l2, d, B+57654, k)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 57654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+102398, b+32)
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
	A = Fn2834(m, l3, o, b+64, j, b+76, l2, d, z+57654, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[33])))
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
func Fn3016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+57621, 359, w+811)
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
	Fn3161(m, t+57621, 362, t+811)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+57654)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 57654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 55006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+54973, 373, w+811)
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
	Fn3161(m, t+54973, 376, t+811)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+55006)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 55006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+57578, 459, w+811)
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
	Fn3161(m, t+57578, 464, t+811)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+57654)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 57654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57310
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+57278, 466, w+811)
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
	Fn3161(m, t+57278, 469, t+811)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+57310)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 57310
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+57229, 471, w+811)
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
	Fn3161(m, t+57229, 476, t+811)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+57261)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 57261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10578
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+10546, 478, w+811)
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
	Fn3161(m, t+10546, 484, t+811)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+10578)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 10578
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 47112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+47080, 486, w+811)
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
	Fn3161(m, t+47080, 491, t+811)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+47112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 47112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+372, 493, w+811)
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
	Fn3161(m, t+372, 498, t+811)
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+404)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 55006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn3161(m, w+54928, 500, w+811)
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
	Fn3161(m, t+54928, 503, t+811)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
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
	A = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+55006)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 55006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn3161(m, u+52536, 722, u+811)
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
	A = Fn3268(m, l3, l, b+64, b+76, l2, d, z+53166)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn3268(m, l3, l, b+64, b+76, l2, d, x+53166)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn3352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn3161(m, u+47324, 725, u+811)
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
	A = Fn3268(m, l3, l, b+64, b+76, l2, d, z+47552)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn3268(m, l3, l, b+64, b+76, l2, d, x+47552)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn3396(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, h, q, N, r, s, d, O, P, t, u, v, w, c, x, e int32
	var i, j, k, l, Q, b, R, y, n, z, A, B, C, D, E, f int32
	var F, G, H, I, J, K, g int32
	var o, L int64
	_ = O
	p = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	if q < 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != 28 {
		goto c
	}
	r = m.G1
	s = q + -1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44]))) = s
	d = *(*int32)(unsafe.Add(a, uint32(r+889956+s<<2)+3424))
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
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	b = m.Env.X_PyObject_GC_New(m, Q)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	R = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 1729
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
	Fn3161(m, F+25366, 1424, F+811)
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
func Fn3445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[50])))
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
func Fn3475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17436)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn3572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[51])))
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
func Fn4119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[52])))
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
func Fn4194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn4131(m, u+52428, 177, u+1148)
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
	A = Fn4171(m, l3, l, b+64, b+76, l2, d, z+53166)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn4171(m, l3, l, b+64, b+76, l2, d, x+53166)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn4221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 35208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn4131(m, w+35180, 276, w+1148)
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
	Fn4131(m, t+35180, 277, t+1148)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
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
	A = Fn4171(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+35208)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 35208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn4362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 15026
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn4278(m, w+15014, 66, w+752)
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
	Fn4278(m, t+15014, 68, t+752)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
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
	A = Fn4357(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+15026)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 15026
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn4836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[57])))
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
func Fn5006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 61502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn4841(m, w+61486, 797, w+890)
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
	Fn4841(m, t+61486, 799, t+890)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59])))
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
	A = Fn4920(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+61502)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 61502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59908
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn5247(m, u+59891, 53, u+1550)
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
	A = Fn5387(m, l3, l, b+64, b+76, l2, d, z+59908)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 59908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn5387(m, l3, l, b+64, b+76, l2, d, x+59908)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn5394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59908
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn5247(m, u+59891, 57, u+1550)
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
	A = Fn5387(m, l3, l, b+64, b+76, l2, d, z+59908)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 59908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn5387(m, l3, l, b+64, b+76, l2, d, x+59908)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5260(m, l0)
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
	Fn5399(m, 0)
	a = m.M
	C = m.G1
	Fn5247(m, C+72842, d, C+1550)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 97
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 96
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+56199)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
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
	h = 97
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
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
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
	v = Fn5405(m, l0, e, c+12)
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
func Fn5550(m *base.Module) int32 {
	a := m.M
	var x, b, l, c, h, y, z, A, B, C, n, f, D, E, F, G int32
	var H, I, o, e, J, K, L, N, O, P, Q, R, p, g, S, T int32
	var U, V, W, X, q, d, Y, Z, aa, ab, ac, ad, ae, af, ag, r int32
	var s, t, j, u, k, v, w, i int32
	x = m.G0
	b = x - 64
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	h = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	n = Fn5564(m, b+28, b+32, A, B, C, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68]))) = n
	if n == 0 {
		goto b
	}
	f = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	o = Fn5564(m, b+24, b+32, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = o
	if o == 0 {
		goto b
	}
	e = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	p = Fn5564(m, b+20, b+32, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))) = p
	if p == 0 {
		goto b
	}
	g = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	q = Fn5564(m, b+16, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82]))) = q
	if q == 0 {
		goto b
	}
	d = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	r = Fn5564(m, b+12, b+32, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = r
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		i = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	j = 0
	if t == j {
		w = j
		goto c
	}
	i = j
a:
	m.G0 = b + 64
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = l
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = k
		goto a
	}
	w = k
	goto c
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn5790(m, x+84107, 185, x+1713)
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
	Fn5790(m, u+84107, 186, u+1713)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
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
	B = Fn5908(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+84154, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn5790(m, x+83526, 242, x+1713)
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
	Fn5790(m, u+83526, 243, u+1713)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[89])))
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
	B = Fn5908(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+84154, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn6050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 4074
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn5790(m, x+3997, 651, x+1713)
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
	Fn5790(m, u+3997, 653, u+1713)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[90])))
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
	B = Fn5908(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+4074, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 4074
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64237
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn6151(m, u+64120, 230, u+1275)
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
	A = Fn6255(m, l3, l, b+64, b+76, l2, d, z+64237)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 64237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn6255(m, l3, l, b+64, b+76, l2, d, x+64237)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn7434(m *base.Module) int32 {
	a := m.M
	var B, b, d, C, D, j, k, E, l, n, F, o, e, G, H, p int32
	var I, q, J, r, f, K, s, c, L, N, O, t, g, P, Q, u int32
	var h, R, S, v, w, x, i, T, U, y, V, W, z, A int32
	var X, Y int64
	B = m.G0
	b = B - 16
	m.G0 = b
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = p
	if p == 0 {
		goto a
	}
	I = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	q = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	X = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	s = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119]))) = y
	if y == 0 {
		goto a
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = m.G1
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[120]))) = z
	if z != 0 {
		A = 0
		goto b
	}
a:
	A = -1
b:
	m.G0 = b + 16
	return A
}
func Fn7678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 48078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn7453(m, x+47946, 231, x+996)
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
	Fn7453(m, u+47946, 233, u+996)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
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
	B = Fn7638(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+48078, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 48078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn7706(m *base.Module) int32 {
	a := m.M
	var s, b, i, t, j, u, k, v, w, x, y, z, A, e, B, l int32
	var C, n, D, E, F, G, H, I, f, J, o, K, p, L, N, O int32
	var P, Q, R, g, S, q, T, r, U, V, W, X, Y, Z, c, h int32
	var d int32
	_, _, _, _, _, _, _, _ = u, z, C, H, K, Q, T, Y
	s = m.G0
	b = s - 64
	m.G0 = b
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	u = m.Env.PyObject_GetOptionalAttr(m, t, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = k
		B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
		C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = n
			J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
			K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[129]))) = p
				S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
				T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					h = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = r
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = c + 929128
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = c + 928804
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = c + 928660
					d = 0
				} else {
					U = m.Env.PyErr_Occurred(m)
					a = m.M
					if U != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						V = m.G1
						W = m.G18
						X = *(*int32)(unsafe.Add(a, uint32(W)))
						Y = m.Env.PyErr_Format(m, X, V+66012, b+48)
						a = m.M
					}
					Z = m.G1
					*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[134]))) = 0
					d = -1
				}
			} else {
				L = m.Env.PyErr_Occurred(m)
				a = m.M
				if L != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					N = m.G1
					O = m.G18
					P = *(*int32)(unsafe.Add(a, uint32(O)))
					Q = m.Env.PyErr_Format(m, P, N+66012, b+32)
					a = m.M
				}
				R = m.G1
				*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129]))) = 0
				d = -1
			}
		} else {
			D = m.Env.PyErr_Occurred(m)
			a = m.M
			if D != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				E = m.G1
				F = m.G18
				G = *(*int32)(unsafe.Add(a, uint32(F)))
				H = m.Env.PyErr_Format(m, G, E+66012, b+16)
				a = m.M
			}
			I = m.G1
			*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[127]))) = 0
			d = -1
		}
	} else {
		v = m.Env.PyErr_Occurred(m)
		a = m.M
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			w = m.G1
			x = m.G18
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = m.Env.PyErr_Format(m, y, w+66012, b)
			a = m.M
		}
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn8446(m *base.Module) int32 {
	a := m.M
	var C, b, d, D, E, h, i, F, j, k, G, l, n, H, o, p int32
	var I, q, e, J, K, r, f, L, N, s, O, t, P, u, g, Q int32
	var R, v, c, S, T, U, V, w, x, y, z, W, A, B int32
	var X, Y int64
	C = m.G0
	b = C - 32
	m.G0 = b
	d = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	h = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147]))) = q
	if q == 0 {
		goto a
	}
	e = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))) = s
	if s == 0 {
		goto a
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	t = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155]))) = v
	if v == 0 {
		goto a
	}
	c = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	w = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[163]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165]))) = A
	if A != 0 {
		B = 0
		goto b
	}
a:
	B = -1
b:
	m.G0 = b + 32
	return B
}
func Fn9529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 87112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn9284(m, w+86865, 1046, w+2460)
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
	Fn9284(m, t+86865, 1047, t+2460)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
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
	A = Fn9409(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+87112)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 87112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn9706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[168])))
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
func Fn9801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, j, k, o, l, C, D, d, g, E, F, G, h int32
	var p, c, q, H, I, J, r, i, K, L, N, s, t, u, v, w int32
	var e, x, y, z, f int32
	var O int64
	_, _ = G, N
	n = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	B = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 58372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, i+102398, b)
	a = m.M
a:
	z = m.G1
	Fn9710(m, z+58362, 77, z+2355)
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		f = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
i:
	u = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		e = u
		goto d
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	e = w
	goto d
j:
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
c:
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	I = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170])))
	J = m.Env.PyDict_SetItem(m, H, I, c)
	a = m.M
	if -1 < J {
		goto i
	}
	r = m.G1
	Fn9710(m, r+58362, 84, r+2355)
	a = m.M
	e = 0
	goto d
e:
	if l2 != 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
f:
	l = 0
	C = m.G1
	D = Fn9802(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, C+58372, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < l {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 58372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto f
}
func Fn9810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, j, k, o, l, C, D, d, g, E, F, G, h int32
	var p, c, q, H, I, J, r, i, K, L, N, s, t, u, v, w int32
	var e, x, y, z, f int32
	var O int64
	_, _ = G, N
	n = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	B = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 61976
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, i+102398, b)
	a = m.M
a:
	z = m.G1
	Fn9710(m, z+61966, 100, z+2355)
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		f = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
i:
	u = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		e = u
		goto d
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	e = w
	goto d
j:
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
c:
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	I = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	J = m.Env.PyDict_SetItem(m, H, I, c)
	a = m.M
	if -1 < J {
		goto i
	}
	r = m.G1
	Fn9710(m, r+61966, 107, r+2355)
	a = m.M
	e = 0
	goto d
e:
	if l2 != 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
f:
	l = 0
	C = m.G1
	D = Fn9802(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, C+61976, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < l {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 61976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto f
}
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn9710(m, x+9483, 610, x+2355)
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
	Fn9710(m, u+9483, 612, u+2355)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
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
	B = Fn9802(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+9499, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 9499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn9907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 20008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn9710(m, x+19990, 823, x+2355)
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
	Fn9710(m, u+19990, 826, u+2355)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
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
	B = Fn9802(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+20008, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 20008
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn10215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn10078(m, w+83850, 366, w+1982)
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
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[176])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[176])))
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
	C = Fn10180(m, l3, o, b+64, b+76, l2, e, B+84154)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+102398, b+32)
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
	A = Fn10180(m, l3, o, b+64, b+76, l2, e, z+84154)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn10078(m, w+85588, 369, w+1982)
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
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[177])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[177])))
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
	C = Fn10180(m, l3, o, b+64, b+76, l2, e, B+86199)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+102398, b+32)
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
	A = Fn10180(m, l3, o, b+64, b+76, l2, e, z+86199)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10623(m *base.Module) int32 {
	a := m.M
	var s, b, i, t, j, u, k, v, w, x, y, z, A, f, B, l int32
	var C, n, D, E, F, G, H, I, g, J, o, K, p, L, N, O int32
	var P, Q, R, h, S, q, T, r, U, V, W, X, Y, Z, c, e int32
	var d int32
	_, _, _, _, _, _, _, _ = u, z, C, H, K, Q, T, Y
	s = m.G0
	b = s - 64
	m.G0 = b
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
	u = m.Env.PyObject_GetOptionalAttr(m, t, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))) = k
		B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
		l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
		C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182]))) = n
			J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
			o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
			K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184]))) = p
				S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
				q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
				T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					e = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = e
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = e
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = e
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = e
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = r
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = c + 957640
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = c + 957392
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = c + 957272
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = c + 957264
					d = 0
				} else {
					U = m.Env.PyErr_Occurred(m)
					a = m.M
					if U != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						V = m.G1
						W = m.G18
						X = *(*int32)(unsafe.Add(a, uint32(W)))
						Y = m.Env.PyErr_Format(m, X, V+66012, b+48)
						a = m.M
					}
					Z = m.G1
					*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[190]))) = 0
					d = -1
				}
			} else {
				L = m.Env.PyErr_Occurred(m)
				a = m.M
				if L != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					N = m.G1
					O = m.G18
					P = *(*int32)(unsafe.Add(a, uint32(O)))
					Q = m.Env.PyErr_Format(m, P, N+66012, b+32)
					a = m.M
				}
				R = m.G1
				*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184]))) = 0
				d = -1
			}
		} else {
			D = m.Env.PyErr_Occurred(m)
			a = m.M
			if D != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				E = m.G1
				F = m.G18
				G = *(*int32)(unsafe.Add(a, uint32(F)))
				H = m.Env.PyErr_Format(m, G, E+66012, b+16)
				a = m.M
			}
			I = m.G1
			*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[182]))) = 0
			d = -1
		}
	} else {
		v = m.Env.PyErr_Occurred(m)
		a = m.M
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			w = m.G1
			x = m.G18
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = m.Env.PyErr_Format(m, y, w+66012, b)
			a = m.M
		}
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn10631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[195])))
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
func Fn10814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 72521
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn10645(m, w+72511, 322, w+2510)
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
	Fn10645(m, t+72511, 323, t+2510)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[197])))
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
	A = Fn10745(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+72521)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 72521
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn10854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94655
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn10645(m, w+94637, 604, w+2510)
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
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[199])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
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
	C = Fn10745(m, l3, o, b+64, b+76, l2, e, B+94655)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 94655
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+102398, b+32)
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
	A = Fn10745(m, l3, o, b+64, b+76, l2, e, z+94655)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn10645(m, w+94496, 624, w+2510)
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
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[200])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200])))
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
	C = Fn10745(m, l3, o, b+64, b+76, l2, e, B+94518)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 94518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+102398, b+32)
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
	A = Fn10745(m, l3, o, b+64, b+76, l2, e, z+94518)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10964(m *base.Module) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	v = m.Env.PyObject_GetOptionalAttr(m, u, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203]))) = k
		C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
		D = m.Env.PyObject_GetOptionalAttr(m, C, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205]))) = n
			K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
			L = m.Env.PyObject_GetOptionalAttr(m, K, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))) = p
				T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
				U = m.Env.PyObject_GetOptionalAttr(m, T, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					ab = m.G12
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209]))) = ab
					h = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213]))) = r
					s = c + 960136
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))) = s
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215]))) = c + 960228
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216]))) = s
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))) = c + 960056
					d = 0
				} else {
					V = m.Env.PyErr_Occurred(m)
					a = m.M
					if V != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						W = m.G1
						X = m.G18
						Y = *(*int32)(unsafe.Add(a, uint32(X)))
						Z = m.Env.PyErr_Format(m, Y, W+66012, b+48)
						a = m.M
					}
					aa = m.G1
					*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[213]))) = 0
					d = -1
				}
			} else {
				N = m.Env.PyErr_Occurred(m)
				a = m.M
				if N != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					O = m.G1
					P = m.G18
					Q = *(*int32)(unsafe.Add(a, uint32(P)))
					R = m.Env.PyErr_Format(m, Q, O+66012, b+32)
					a = m.M
				}
				S = m.G1
				*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[207]))) = 0
				d = -1
			}
		} else {
			E = m.Env.PyErr_Occurred(m)
			a = m.M
			if E != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				F = m.G1
				G = m.G18
				H = *(*int32)(unsafe.Add(a, uint32(G)))
				I = m.Env.PyErr_Format(m, H, F+66012, b+16)
				a = m.M
			}
			J = m.G1
			*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[205]))) = 0
			d = -1
		}
	} else {
		w = m.Env.PyErr_Occurred(m)
		a = m.M
		if w != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			x = m.G1
			y = m.G18
			z = *(*int32)(unsafe.Add(a, uint32(y)))
			A = m.Env.PyErr_Format(m, z, x+66012, b)
			a = m.M
		}
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn11248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[218])))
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
func Fn11484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 42731
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn11252(m, w+42715, 488, w+2891)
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
	Fn11252(m, t+42715, 490, t+2891)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[220])))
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
	A = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+42731)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 42731
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn11532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 42405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn11252(m, w+42362, 910, w+2891)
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
	Fn11252(m, t+42362, 911, t+2891)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[221])))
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
	A = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+42405)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 42405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn11538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 42405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn11252(m, w+42387, 954, w+2891)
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
	Fn11252(m, t+42387, 955, t+2891)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[222])))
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
	A = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+42405)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 42405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn11569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 61502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn11252(m, w+61459, 1344, w+2891)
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
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[223])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[223])))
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
	C = Fn11405(m, l3, o, b+64, b+76, l2, e, B+61502)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 61502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+102398, b+32)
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
	A = Fn11405(m, l3, o, b+64, b+76, l2, e, z+61502)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn11570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+102398, b)
	a = m.M
a:
	u = m.G1
	Fn11252(m, u+59704, 1348, u+2891)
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
	F = m.G23
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G23
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G23
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G23
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G23
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G23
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
	A = Fn11405(m, l3, l, b+64, b+76, l2, d, z+59751)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 59751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+102398, b+32)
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
	y = Fn11405(m, l3, l, b+64, b+76, l2, d, x+59751)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 95666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn11252(m, w+95545, 1638, w+2891)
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
	Fn11252(m, t+95545, 1638, t+2891)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225])))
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
	A = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+95666)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 95666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn11586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5346
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn11252(m, w+5330, 1646, w+2891)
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
	Fn11252(m, t+5330, 1649, t+2891)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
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
	A = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+5346)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 5346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn11591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7389
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+102398, b)
	a = m.M
a:
	w = m.G1
	Fn11252(m, w+7373, 1694, w+2891)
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
	Fn11252(m, t+7373, 1697, t+2891)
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
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[227])))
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
	A = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+7389)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 7389
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+102398, b+32)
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
func Fn11645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[228])))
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
func Fn11767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn11657(m, x+5500, 182, x+2701)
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
	Fn11657(m, u+5500, 183, u+2701)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[230])))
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
	B = Fn11740(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+5550, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 5550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn11769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9590
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 102944
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+102398, b)
	a = m.M
a:
	x = m.G1
	Fn11657(m, x+9565, 189, x+2701)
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
	Fn11657(m, u+9565, 190, u+2701)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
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
	B = Fn11740(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+9590, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 9590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+102398, b+32)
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
func Fn12208(m *base.Module) int32 {
	a := m.M
	var s, b, i, t, j, u, k, v, w, x, y, z, A, e, B, l int32
	var C, n, D, E, F, G, H, I, f, J, o, K, p, L, N, O int32
	var P, Q, R, g, S, q, T, r, U, V, W, X, Y, Z, c, h int32
	var d int32
	_, _, _, _, _, _, _, _ = u, z, C, H, K, Q, T, Y
	s = m.G0
	b = s - 64
	m.G0 = b
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
	u = m.Env.PyObject_GetOptionalAttr(m, t, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234]))) = k
		B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
		C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))) = n
			J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237])))
			K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238]))) = p
				S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
				T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					h = m.G9
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243]))) = r
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244]))) = c + 970924
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = c + 970788
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246]))) = c + 970724
					d = 0
				} else {
					U = m.Env.PyErr_Occurred(m)
					a = m.M
					if U != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						V = m.G1
						W = m.G18
						X = *(*int32)(unsafe.Add(a, uint32(W)))
						Y = m.Env.PyErr_Format(m, X, V+66012, b+48)
						a = m.M
					}
					Z = m.G1
					*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[243]))) = 0
					d = -1
				}
			} else {
				L = m.Env.PyErr_Occurred(m)
				a = m.M
				if L != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					N = m.G1
					O = m.G18
					P = *(*int32)(unsafe.Add(a, uint32(O)))
					Q = m.Env.PyErr_Format(m, P, N+66012, b+32)
					a = m.M
				}
				R = m.G1
				*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[238]))) = 0
				d = -1
			}
		} else {
			D = m.Env.PyErr_Occurred(m)
			a = m.M
			if D != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				E = m.G1
				F = m.G18
				G = *(*int32)(unsafe.Add(a, uint32(F)))
				H = m.Env.PyErr_Format(m, G, E+66012, b+16)
				a = m.M
			}
			I = m.G1
			*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[236]))) = 0
			d = -1
		}
	} else {
		v = m.Env.PyErr_Occurred(m)
		a = m.M
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			w = m.G1
			x = m.G18
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = m.Env.PyErr_Format(m, y, w+66012, b)
			a = m.M
		}
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
