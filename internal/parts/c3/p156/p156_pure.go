//go:build !arm64 && !amd64

package p156

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p155"
	"unsafe"
)

func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+104287, b)
	a = m.M
a:
	w = m.G1
	Fn269(m, w+67792, 175, w+2151)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn417(m, l0, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn417(m, l0, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn401(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+67832, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 67832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+104287, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn448(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn446(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn447(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn446(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn664(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn662(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn663(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn662(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn690(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn692(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn691(m, b)
	a = m.M
	c = C
	goto a
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn1007(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn1005(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn1006(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn1005(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 36304
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn868(m, v+36253, 1040, v+2649)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn1071(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn1071(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn1009(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+36304)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 36304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn1232(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn1234(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn1233(m, b)
	a = m.M
	c = C
	goto a
}
func Fn1221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn1237(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn1235(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn1236(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn1235(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+159248+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G30
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+47128)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn1553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, E, l, F, G, H, I, n, h, J, o, K, L, i, d int32
	var p, q, r, N, j, O, c, s, t, P, Q, R, u, v, w, x int32
	var k, e, y, z, b, f, S, A, g, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch C {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		B = 0
	}
j:
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	B = g
	goto j
a:
	f = 0
	Fn1174(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if S == f {
		g = f
		goto b
	}
	A = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, A+84134, b, A+1806)
	a = m.M
	g = f
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return k
i:
	if l2 != 0 {
		goto k
	}
	b = 945
	goto a
h:
	if l2 != 0 {
		goto l
	}
	b = 944
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = m.G5
	if l2 == E {
		goto m
	}
	l = 942
	if l2 == 0 {
		b = l
		goto a
	}
	F = m.G1
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+27013)
	a = m.M
	b = l
	goto a
m:
	I = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	h = *(*int32)(unsafe.Add(a, uint32(D)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if o == 0 {
		goto n
	}
	K = m.T0[o].(func(*base.Module, int32, int32) int32)(m, h, n)
	a = m.M
	i = K
o:
	if i != 0 {
		goto p
	}
	b = 944
	goto a
n:
	L = m.Env.PyObject_GetAttr(m, h, n)
	a = m.M
	i = L
	goto o
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return i
l:
	r = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[3])))
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, N, j, O)
	a = m.M
	if c == 0 {
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	k = c
	goto c
q:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto f
	}
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_GivenExceptionMatches(m, t, Q)
	a = m.M
	if R != 0 {
		goto r
	}
	b = 945
	goto a
f:
	u = Fn1225(m, j)
	a = m.M
	if u != 0 {
		k = u
		goto c
	}
	b = 945
	goto a
r:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
k:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		g = v
		goto b
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	g = x
	goto b
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, l, E, F, G, n, H, h, I, c, o, p, J, K, L int32
	var q, N, O, r, i, P, s, Q, R, j, d, t, u, v, w, x int32
	var k, e, y, z, b, f, S, A, g, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch C {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		B = 0
	}
j:
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	B = g
	goto j
a:
	f = 0
	Fn1174(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if S == f {
		g = f
		goto b
	}
	A = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, A+84134, b, A+1806)
	a = m.M
	g = f
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return k
i:
	if l2 != 0 {
		goto k
	}
	b = 1165
	goto a
h:
	if l2 != 0 {
		goto l
	}
	b = 1164
	goto a
g:
	D = m.G5
	if l2 == D {
		goto m
	}
	l = 1162
	if l2 == 0 {
		b = l
		goto a
	}
	E = m.G1
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.Env.PyErr_SetString(m, G, E+27013)
	a = m.M
	b = l
	goto a
m:
	n = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, H, h, I)
	a = m.M
	if c == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	k = c
	goto c
n:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p == 0 {
		goto f
	}
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_GivenExceptionMatches(m, p, K)
	a = m.M
	if L != 0 {
		goto o
	}
	b = 1164
	goto a
f:
	q = Fn1225(m, h)
	a = m.M
	if q != 0 {
		k = q
		goto c
	}
	b = 1164
	goto a
o:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	i = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto p
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, i, r)
	a = m.M
	j = Q
q:
	if j != 0 {
		goto r
	}
	b = 1165
	goto a
p:
	R = m.Env.PyObject_GetAttr(m, i, r)
	a = m.M
	j = R
	goto q
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return j
k:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		g = v
		goto b
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	g = x
	goto b
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, l, E, F, G, n, H, h, I, c, o, p, J, K, L int32
	var q, N, O, r, i, P, s, Q, R, j, d, t, u, v, w, x int32
	var k, e, y, z, b, f, S, A, g, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch C {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		B = 0
	}
j:
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	B = g
	goto j
a:
	f = 0
	Fn1174(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if S == f {
		g = f
		goto b
	}
	A = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, A+84134, b, A+1806)
	a = m.M
	g = f
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return k
i:
	if l2 != 0 {
		goto k
	}
	b = 1178
	goto a
h:
	if l2 != 0 {
		goto l
	}
	b = 1177
	goto a
g:
	D = m.G5
	if l2 == D {
		goto m
	}
	l = 1175
	if l2 == 0 {
		b = l
		goto a
	}
	E = m.G1
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.Env.PyErr_SetString(m, G, E+27013)
	a = m.M
	b = l
	goto a
m:
	n = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, H, h, I)
	a = m.M
	if c == 0 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	k = c
	goto c
n:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p == 0 {
		goto f
	}
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_GivenExceptionMatches(m, p, K)
	a = m.M
	if L != 0 {
		goto o
	}
	b = 1177
	goto a
f:
	q = Fn1225(m, h)
	a = m.M
	if q != 0 {
		k = q
		goto c
	}
	b = 1177
	goto a
o:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	i = *(*int32)(unsafe.Add(a, uint32(N)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto p
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, i, r)
	a = m.M
	j = Q
q:
	if j != 0 {
		goto r
	}
	b = 1178
	goto a
p:
	R = m.Env.PyObject_GetAttr(m, i, r)
	a = m.M
	j = R
	goto q
r:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return j
k:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		g = v
		goto b
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	g = x
	goto b
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn1734(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn1732(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn1733(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn1732(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn1951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn1954(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn1952(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn1953(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn1952(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn1963(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn1984(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn1983(m, b)
	a = m.M
	c = C
	goto a
}
func Fn2024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, l, y, z, d, g, A, B, C, h int32
	var p, c, e, q, r, s, i, D, E, F, t, u, v, f int32
	var G int64
	_, _ = C, F
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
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
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 12075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, i+104287, b)
	a = m.M
a:
	v = m.G1
	Fn1817(m, v+11959, 448, v+1609)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = m.Env.PySequence_List(m, c)
	a = m.M
	if e != 0 {
		goto i
	}
	q = m.G1
	Fn1817(m, q+11959, 453, q+1609)
	a = m.M
i:
	if c == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		f = e
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
d:
	if l2 != 1 {
		goto g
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
e:
	l = 0
	y = m.G1
	z = Fn1956(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, y+12075, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < l {
		goto h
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 12075
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, g+104287, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, u, v, w, f, g, h, x, i, y, z, A, j, B, C int32
	var D, E, k, F, G, H, l, n, I, o, J, K, L, N, p, O int32
	var P, Q, R, d, S, T, q, U, V, r, s, W, X, Y, t, Z int32
	var aa, ab, ac, ad, b int32
	c = l2 & 3
	if c != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G17
	if e == u {
		goto e
	}
	v = m.G17
	w = m.Env.PyType_IsSubtype(m, e, v)
	a = m.M
	if w == 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g&4 == 0 {
		goto a
	}
	h = 0
	if g&32 != 0 {
		i = h
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = m.G1
	A = m.Env.Py_EnterRecursiveCall(m, z+11065)
	a = m.M
	if A != 0 {
		b = h
		goto b
	}
	j = m.T0[y].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if j != 0 {
		b = j
		goto b
	}
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto g
	}
	return 0
b:
	return b
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if S&8 == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	if q == 0 {
		goto c
	}
	U = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, 0)
	a = m.M
	return U
d:
	if c != 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G17
	if k == F {
		goto h
	}
	G = m.G17
	H = m.Env.PyType_IsSubtype(m, k, G)
	a = m.M
	if H == 0 {
		goto a
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n&8 == 0 {
		goto a
	}
	if n&32 != 0 {
		o = 0
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = m.G1
	N = m.Env.Py_EnterRecursiveCall(m, L+11065)
	a = m.M
	if N == 0 {
		goto j
	}
	return 0
g:
	C = m.G1
	D = m.G19
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+43629)
	a = m.M
	return 0
j:
	p = m.T0[J].(func(*base.Module, int32, int32) int32)(m, o, K)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if p != 0 {
		b = p
		goto b
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O != 0 {
		return 0
	}
	P = m.G1
	Q = m.G19
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.Env.PyErr_SetString(m, R, P+43629)
	a = m.M
	return 0
c:
	if c != 0 {
		goto k
	}
	V = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	s = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if s != 0 {
		goto l
	}
	W = m.Env.PyObject_Call(m, l0, r, int32(0))
	a = m.M
	return W
k:
	ad = m.Env.PyObject_VectorcallDict(m, l0, l1, l2, int32(0))
	a = m.M
	b = ad
	goto b
l:
	X = m.G1
	Y = m.Env.Py_EnterRecursiveCall(m, X+11065)
	a = m.M
	if Y != 0 {
		return 0
	}
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if t != 0 {
		b = t
		goto b
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		return 0
	}
	aa = m.G1
	ab = m.G19
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+43629)
	a = m.M
	return 0
}
func Fn2749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn2752(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn2750(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn2751(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn2750(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn2875(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn2877(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn2876(m, b)
	a = m.M
	c = C
	goto a
}
func Fn2884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, n, I, J, K, o, p, h, q, r, L, l, N, i, s, t int32
	var O, P, Q, u, b, c, R, v, S, T, w, U, V, W, X, x int32
	var k, y, z, A, B, C, d, e, D, f, E, F, G, H, g int32
	if l2 == 0 {
		goto d
	}
	j = 0
	n = m.Env.PyDict_Size(m, l2)
	a = m.M
	if n < j {
		g = j
		goto a
	}
	if n == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&4 != 0 {
		goto j
	}
	K = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if K == 0 {
		g = j
		goto a
	}
j:
	o = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if o == 0 {
		g = j
		goto a
	}
	h = o
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
l:
	r = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, L, l, N)
	a = m.M
	if i == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		b = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	b = i
e:
	c = m.Env.PyDict_Copy(m, h)
	a = m.M
	if c != 0 {
		goto n
	}
	d = b
	e = 0
b:
	Fn2633(m, d)
	a = m.M
	Fn2633(m, e)
	a = m.M
	D = m.G1
	Fn2648(m, D+38883, 5038, D+2613)
	a = m.M
	f = 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		g = f
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		g = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = f
a:
	return g
d:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		h = p
		goto k
	}
	return 0
g:
	C = 0
	d = C
	e = C
	goto b
m:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto o
	}
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_GivenExceptionMatches(m, t, P)
	a = m.M
	if Q == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	u = Fn2664(m, l)
	a = m.M
	if u == 0 {
		goto g
	}
	b = u
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(R)+64))
	if v == 0 {
		goto p
	}
	S = m.G1
	T = m.Env.Py_EnterRecursiveCall(m, S+11065)
	a = m.M
	if T != 0 {
		d = b
		e = c
		goto b
	}
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if w != 0 {
		k = w
		goto h
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		d = b
		e = c
		goto b
	}
	V = m.G1
	W = m.G19
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.Env.PyErr_SetString(m, X, V+43629)
	a = m.M
	d = b
	e = c
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		f = k
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	goto c
p:
	x = m.Env.PyObject_Call(m, b, l1, c)
	a = m.M
	if x == 0 {
		d = b
		e = c
		goto b
	}
	k = x
	goto h
}
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, n, I, J, K, o, p, h, q, r, L, l, N, i, s, t int32
	var O, P, Q, u, b, c, R, v, S, T, w, U, V, W, X, x int32
	var k, y, z, A, B, C, d, e, D, f, E, F, G, H, g int32
	if l2 == 0 {
		goto d
	}
	j = 0
	n = m.Env.PyDict_Size(m, l2)
	a = m.M
	if n < j {
		g = j
		goto a
	}
	if n == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&4 != 0 {
		goto j
	}
	K = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if K == 0 {
		g = j
		goto a
	}
j:
	o = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if o == 0 {
		g = j
		goto a
	}
	h = o
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
l:
	r = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, L, l, N)
	a = m.M
	if i == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		b = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	b = i
e:
	c = m.Env.PyDict_Copy(m, h)
	a = m.M
	if c != 0 {
		goto n
	}
	d = b
	e = 0
b:
	Fn2633(m, d)
	a = m.M
	Fn2633(m, e)
	a = m.M
	D = m.G1
	Fn2648(m, D+38177, 5048, D+2613)
	a = m.M
	f = 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		g = f
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		g = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = f
a:
	return g
d:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		h = p
		goto k
	}
	return 0
g:
	C = 0
	d = C
	e = C
	goto b
m:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto o
	}
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_GivenExceptionMatches(m, t, P)
	a = m.M
	if Q == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	u = Fn2664(m, l)
	a = m.M
	if u == 0 {
		goto g
	}
	b = u
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(R)+64))
	if v == 0 {
		goto p
	}
	S = m.G1
	T = m.Env.Py_EnterRecursiveCall(m, S+11065)
	a = m.M
	if T != 0 {
		d = b
		e = c
		goto b
	}
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if w != 0 {
		k = w
		goto h
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		d = b
		e = c
		goto b
	}
	V = m.G1
	W = m.G19
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.Env.PyErr_SetString(m, X, V+43629)
	a = m.M
	d = b
	e = c
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		f = k
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	goto c
p:
	x = m.Env.PyObject_Call(m, b, l1, c)
	a = m.M
	if x == 0 {
		d = b
		e = c
		goto b
	}
	k = x
	goto h
}
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, n, I, J, K, o, p, h, q, r, L, l, N, i, s, t int32
	var O, P, Q, u, b, c, R, v, S, T, w, U, V, W, X, x int32
	var k, y, z, A, B, C, d, e, D, f, E, F, G, H, g int32
	if l2 == 0 {
		goto d
	}
	j = 0
	n = m.Env.PyDict_Size(m, l2)
	a = m.M
	if n < j {
		g = j
		goto a
	}
	if n == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&4 != 0 {
		goto j
	}
	K = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if K == 0 {
		g = j
		goto a
	}
j:
	o = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if o == 0 {
		g = j
		goto a
	}
	h = o
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
l:
	r = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[11])))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, L, l, N)
	a = m.M
	if i == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		b = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	b = i
e:
	c = m.Env.PyDict_Copy(m, h)
	a = m.M
	if c != 0 {
		goto n
	}
	d = b
	e = 0
b:
	Fn2633(m, d)
	a = m.M
	Fn2633(m, e)
	a = m.M
	D = m.G1
	Fn2648(m, D+38411, 5060, D+2613)
	a = m.M
	f = 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		g = f
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		g = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = f
a:
	return g
d:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		h = p
		goto k
	}
	return 0
g:
	C = 0
	d = C
	e = C
	goto b
m:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto o
	}
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_GivenExceptionMatches(m, t, P)
	a = m.M
	if Q == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	u = Fn2664(m, l)
	a = m.M
	if u == 0 {
		goto g
	}
	b = u
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(R)+64))
	if v == 0 {
		goto p
	}
	S = m.G1
	T = m.Env.Py_EnterRecursiveCall(m, S+11065)
	a = m.M
	if T != 0 {
		d = b
		e = c
		goto b
	}
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if w != 0 {
		k = w
		goto h
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		d = b
		e = c
		goto b
	}
	V = m.G1
	W = m.G19
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.Env.PyErr_SetString(m, X, V+43629)
	a = m.M
	d = b
	e = c
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		f = k
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	goto c
p:
	x = m.Env.PyObject_Call(m, b, l1, c)
	a = m.M
	if x == 0 {
		d = b
		e = c
		goto b
	}
	k = x
	goto h
}
func Fn2890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, n, I, J, K, o, p, h, q, r, L, l, N, i, s, t int32
	var O, P, Q, u, b, c, R, v, S, T, w, U, V, W, X, x int32
	var k, y, z, A, B, C, d, e, D, f, E, F, G, H, g int32
	if l2 == 0 {
		goto d
	}
	j = 0
	n = m.Env.PyDict_Size(m, l2)
	a = m.M
	if n < j {
		g = j
		goto a
	}
	if n == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if J&4 != 0 {
		goto j
	}
	K = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if K == 0 {
		g = j
		goto a
	}
j:
	o = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if o == 0 {
		g = j
		goto a
	}
	h = o
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
l:
	r = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, L, l, N)
	a = m.M
	if i == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		b = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	b = i
e:
	c = m.Env.PyDict_Copy(m, h)
	a = m.M
	if c != 0 {
		goto n
	}
	d = b
	e = 0
b:
	Fn2633(m, d)
	a = m.M
	Fn2633(m, e)
	a = m.M
	D = m.G1
	Fn2648(m, D+38645, 5070, D+2613)
	a = m.M
	f = 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		g = f
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		g = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = f
a:
	return g
d:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		h = p
		goto k
	}
	return 0
g:
	C = 0
	d = C
	e = C
	goto b
m:
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t == 0 {
		goto o
	}
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_GivenExceptionMatches(m, t, P)
	a = m.M
	if Q == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	u = Fn2664(m, l)
	a = m.M
	if u == 0 {
		goto g
	}
	b = u
	goto e
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(R)+64))
	if v == 0 {
		goto p
	}
	S = m.G1
	T = m.Env.Py_EnterRecursiveCall(m, S+11065)
	a = m.M
	if T != 0 {
		d = b
		e = c
		goto b
	}
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, b, l1, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if w != 0 {
		k = w
		goto h
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		d = b
		e = c
		goto b
	}
	V = m.G1
	W = m.G19
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.Env.PyErr_SetString(m, X, V+43629)
	a = m.M
	d = b
	e = c
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		f = k
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
	goto c
p:
	x = m.Env.PyObject_Call(m, b, l1, c)
	a = m.M
	if x == 0 {
		d = b
		e = c
		goto b
	}
	k = x
	goto h
}
func Fn3118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn3195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn3198(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn3196(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn3197(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn3196(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn3242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 60387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn3081(m, v+60355, 539, v+843)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn3243(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn3243(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn3189(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+60387)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 60387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn3432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G29
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn3431(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G28
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G9
	if b == J {
		goto f
	}
	K = m.G10
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G9
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, J, e, l, w, n, x, y int32
	var z, A, f, B, o, p, q, K, L, r, C, N, O, P, Q, g int32
	var D, h, b, R, S, T, U, V, i, E, F, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G29
	if s != H {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto i
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
f:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto j
	}
	return -1
b:
	return base.B2i32(0 < h)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto k
	}
	D = g
l:
	h = D
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = P - Q
	goto d
e:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	O = Fn3431(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G28
	if s != J {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto m
	}
	B = f<<2 + 8
	o = l0 + B
	p = l1 + B
	q = f
p:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	r = K - L
	if uint32(q) < 2 {
		g = r
		goto d
	}
	C = -4
	if r == 0 {
		o = o + C
		p = p + C
		q = q + -1
		goto p
	}
	g = r
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto q
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	return 1
q:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto r
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto f
r:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
n:
	w = 3
	n = e & w
	x = l & w
	if !(uint32(n) <= uint32(x)) {
		h = -1
		goto b
	}
	if !(uint32(x) <= uint32(n)) {
		h = 1
		goto b
	}
	y = 3
	z = int32(uint32(e) >> (uint(y) % 32))
	A = (z - int32(uint32(l)>>(uint(y)%32))) * (1 - n)
	if A != 0 {
		h = A
		goto b
	}
	f = z
	goto o
k:
	D = 0 - g
	goto l
j:
	R = m.G9
	if b == R {
		goto g
	}
	S = m.G10
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G9
	i = base.B2i32(b == U)
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = i
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
s:
	V = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = V
	goto t
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn3723(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn3721(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn3722(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn3721(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn3965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, J, e, l, w, n, x, y int32
	var z, A, f, B, o, p, q, K, L, r, C, N, O, P, Q, g int32
	var D, h, b, R, S, T, U, V, i, E, F, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G29
	if s != H {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto i
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
f:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto j
	}
	return -1
b:
	return base.B2i32(0 < h)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto k
	}
	D = g
l:
	h = D
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = P - Q
	goto d
e:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	O = Fn3938(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G28
	if s != J {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto m
	}
	B = f<<2 + 8
	o = l0 + B
	p = l1 + B
	q = f
p:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	r = K - L
	if uint32(q) < 2 {
		g = r
		goto d
	}
	C = -4
	if r == 0 {
		o = o + C
		p = p + C
		q = q + -1
		goto p
	}
	g = r
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto q
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	return 1
q:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto r
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto f
r:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
n:
	w = 3
	n = e & w
	x = l & w
	if !(uint32(n) <= uint32(x)) {
		h = -1
		goto b
	}
	if !(uint32(x) <= uint32(n)) {
		h = 1
		goto b
	}
	y = 3
	z = int32(uint32(e) >> (uint(y) % 32))
	A = (z - int32(uint32(l)>>(uint(y)%32))) * (1 - n)
	if A != 0 {
		h = A
		goto b
	}
	f = z
	goto o
k:
	D = 0 - g
	goto l
j:
	R = m.G9
	if b == R {
		goto g
	}
	S = m.G10
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G9
	i = base.B2i32(b == U)
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = i
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
s:
	V = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = V
	goto t
}
func Fn4123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, u, b, v, h, i, k, w, x, c, e, y, z, A, f, l int32
	var d, B, C, n, o, p, q, g, D, E, F, r, s, t int32
	var G int64
	_, _ = A, F
	j = 0
	u = m.G0
	b = u - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	v = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	if l3 == j {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35710
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	D = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+104287, b)
	a = m.M
a:
	t = m.G1
	Fn4053(m, t+35651, 198, t+1180)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	B = m.G60
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	n = 0
	Fn4097(m, C, n)
	a = m.M
	o = m.G1
	Fn4053(m, o+35651, 201, o+1180)
	a = m.M
	if d == n {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	w = m.G1
	x = Fn4093(m, l3, l1+l2<<2, b+64, b+76, l2, h, w+35710)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35710
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	y = m.G12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, e+104287, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn4236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn4287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G29
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return int32(uint32(j^-1) >> 31)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	T = Fn4288(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G28
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = h
		goto a
	}
	goto p
q:
	J = m.G9
	if b == J {
		goto f
	}
	K = m.G10
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G9
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 41432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn4200(m, v+41420, 131, v+784)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn4308(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn4308(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn4280(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+41432)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 41432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn4550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn4553(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn4551(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn4552(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn4551(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn4592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn4561(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn4594(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn4593(m, b)
	a = m.M
	c = C
	goto a
}
func Fn5017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, g, l, Q, n, o, h, p, q, r, i, s, t, R int32
	var j, e, c, u, S, v, w, x, y, z, A, B, C, D, E, F int32
	var G, k, H, I, d, J, K, L, N, f int32
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[16])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, Q)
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
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = N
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
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		f = d
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		f = d
		goto b
	}
	L = e
	N = d
	goto e
f:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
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
		L = b
		N = i
		goto e
	}
	f = i
	goto b
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, S, l1, u)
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
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
a:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, P, e, c, int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		d = k
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn5186(m *base.Module, l0 int32) {
	a := m.M
	var b, l, n, c, o, p, q, d, r, s, e, t, u, H, I, J int32
	var f, v, w, g, x, y, h, z, A, i, B, C, j, D, E, k int32
	var F, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	if I != J {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
			v = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < v {
			} else {
				w = v + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = w
				if w != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
				}
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		D = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	return
}
func Fn5309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn5312(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn5310(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn5311(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn5310(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, g, l, Q, n, o, h, p, q, r, i, s, t, R int32
	var j, e, c, u, S, v, w, x, y, z, A, B, C, D, E, F int32
	var G, k, H, I, d, J, K, L, N, f int32
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, Q)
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
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	f = N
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
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		f = d
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		f = d
		goto b
	}
	L = e
	N = d
	goto e
f:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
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
		L = b
		N = i
		goto e
	}
	f = i
	goto b
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, S, l1, u)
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
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
a:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, P, e, c, int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		d = k
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn5397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn5634(m *base.Module, l0 int32) {
	a := m.M
	var b, l, n, c, o, p, q, d, r, s, e, t, u, H, I, J int32
	var f, v, w, g, x, y, h, z, A, i, B, C, j, D, E, k int32
	var F, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	if I != J {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
			v = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < v {
			} else {
				w = v + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = w
				if w != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
				}
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		D = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	return
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn5856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G29
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return int32(uint32(j^-1) >> 31)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	T = Fn5857(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G28
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = h
		goto a
	}
	goto p
q:
	J = m.G9
	if b == J {
		goto f
	}
	K = m.G10
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G9
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn6051(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn6049(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn6050(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn6049(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn6026(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn6058(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn6057(m, b)
	a = m.M
	c = C
	goto a
}
func Fn6378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+442368+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G30
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+47128)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn6535(m *base.Module, l0 int32) {
	a := m.M
	var b, l, n, c, o, p, q, d, r, s, e, t, u, H, I, J int32
	var f, v, w, g, x, y, h, z, A, i, B, C, j, D, E, k int32
	var F, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	if I != J {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
			v = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < v {
			} else {
				w = v + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = w
				if w != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
				}
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		D = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	return
}
func Fn6722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35618
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn6522(m, v+35440, 119, v+2465)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn6720(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn6720(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn6692(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+35618)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35618
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn7253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn7409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn7717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn7844(m *base.Module, l0 int32) {
	a := m.M
	var b, l, n, c, o, p, q, d, r, s, e, t, u, H, I, J int32
	var f, v, w, g, x, y, h, z, A, i, B, C, j, D, E, k int32
	var F, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	if I != J {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
			v = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < v {
			} else {
				w = v + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = w
				if w != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
				}
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		D = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	return
}
func Fn7866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn8118(m *base.Module, l0 int32) {
	a := m.M
	var b, l, n, c, o, p, q, d, r, s, e, t, u, H, I, J int32
	var f, v, w, g, x, y, h, z, A, i, B, C, j, D, E, k int32
	var F, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	if I != J {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
			v = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < v {
			} else {
				w = v + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = w
				if w != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
				}
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		D = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	return
}
func Fn8141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn8333(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn8331(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn8332(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn8331(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn8369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35618
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn8105(m, v+35571, 282, v+1715)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn8366(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn8366(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn8316(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+35618)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35618
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn8631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, b int32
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	b = 0
a:
	return b
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn8704(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn8702(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn8703(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn8702(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn8706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+104287, b)
	a = m.M
a:
	w = m.G1
	Fn8478(m, w+46086, 116, w+2303)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn8707(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn8707(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn8676(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+46104, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 46104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+104287, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn8710(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn8726(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn8725(m, b)
	a = m.M
	c = C
	goto a
}
func Fn8769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, e, w, i, x, y, z, A, B, j, C, D, E, F int32
	var G, H, d, k, l, n, I, J, K, f, o, p, q, g, r, h int32
	var L, N, O, s, t, P, Q, b int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[29])))
	switch i + -128 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if i != 8 {
		goto b
	}
	x = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	q = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	if h != L {
		goto h
	}
	s = 24
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto d
	}
	P = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, -2147483646, 0)
	a = m.M
	b = P
	goto a
b:
	G = m.G1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[29]))))
	if H&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[27])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn8734(m, C+945944)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	if F == 0 {
		goto c
	}
	goto b
g:
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 1, 0)
	a = m.M
	b = z
	goto a
f:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 1)
	a = m.M
	b = y
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[29]))))
	if I&2 == 0 {
		goto l
	}
	J = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, 0)
	a = m.M
	f = J
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
	goto a
l:
	K = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	f = K
	goto m
d:
	Q = m.Env.PyObject_VectorcallDict(m, g, r, int32(-2147483646), int32(0))
	a = m.M
	b = Q
	goto a
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if N&8 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+28))
	s = O
	goto i
}
func Fn8864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn9099(m *base.Module, l0 int32) {
	a := m.M
	var b, l, n, c, o, p, q, d, r, s, e, t, u, H, I, J int32
	var f, v, w, g, x, y, h, z, A, i, B, C, j, D, E, k int32
	var F, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30])))
	if I != J {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
			v = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < v {
			} else {
				w = v + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = w
				if w != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
				}
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		D = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		F = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	return
}
func Fn9122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn9512(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn9510(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn9511(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn9510(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn9579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn9580(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn9582(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn9581(m, b)
	a = m.M
	c = C
	goto a
}
func Fn9696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn10008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn10011(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn10009(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn10010(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn10009(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn10192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn10195(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn10193(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn10194(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn10193(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn10244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G29
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn10203(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G28
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G9
	if b == J {
		goto f
	}
	K = m.G10
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G9
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn10300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+104287, b)
	a = m.M
a:
	w = m.G1
	Fn10080(m, w+6704, 1112, w+2360)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn10301(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn10301(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn10172(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+6721, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 6721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+104287, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn10357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn10363(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn10365(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn10364(m, b)
	a = m.M
	c = C
	goto a
}
func Fn10485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn10575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn10578(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn10576(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn10577(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn10576(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn10608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+39568)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G31
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G32
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn10610(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn10621(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn10620(m, b)
	a = m.M
	c = C
	goto a
}
func Fn10866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn10869(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn10867(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn10868(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn10867(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn10918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+597680+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G30
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+47128)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn11054(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn11148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, c, F, l, n, G, g, o, H, p, q, h, r, I, J int32
	var K, L, e, j, s, t, N, O, P, Q, f, k, u, v, R, w int32
	var x, y, S, i, z, T, U, V, A, B, W, C, D, X, Y, b int32
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G32
	if c != F {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = l1>>31&l + l1
	if uint32(l) <= uint32(n) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(G+n<<2)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	Y = Fn11151(m, l0, l1)
	a = m.M
	b = Y
	goto a
f:
	H = m.G31
	if c != H {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = l1>>31&p + l1
	if uint32(p) <= uint32(q) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+q<<2+16)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	b = h
	goto a
g:
	I = m.G11
	if c != I {
		goto h
	}
	J = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(J)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto i
	}
	b = 0
	goto a
h:
	N = m.G33
	if c != N {
		goto j
	}
	O = m.G33
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto k
	}
	b = 0
	goto a
i:
	j = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		b = j
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(c)+84))
	w = R & 96
	if w == 32 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto c
	}
	S = Fn11149(m, l0, y, l1)
	a = m.M
	b = S
	goto a
k:
	k = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		b = k
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == 0 {
		goto d
	}
	if -1 < l1 {
		A = l1
		B = z
		goto e
	}
	T = Fn11150(m, l0, i, d+12)
	a = m.M
	if T != -1 {
		goto l
	}
	b = 0
	goto a
d:
	if w != 32 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto b
	}
	X = Fn11149(m, l0, D, l1)
	a = m.M
	b = X
	goto a
e:
	W = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, A)
	a = m.M
	b = W
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = V
	B = U
	goto e
}
func Fn11521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn11524(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn11522(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn11523(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn11522(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn11817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G32
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn11821(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G31
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G11
	if c != K {
		goto l
	}
	L = m.G11
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G33
	if c != P {
		goto n
	}
	Q = m.G33
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn11819(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn11820(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn11819(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn11850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 69658
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn11626(m, v+69650, 345, v+2932)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn11851(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn11851(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn11780(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+69658)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 69658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn11892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11775
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn11626(m, v+11753, 735, v+2932)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn11887(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn11887(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn11780(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+11775)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 11775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn11948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn11626(m, v+54357, 1370, v+2932)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn11949(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn11949(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn11780(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+54610)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 54610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn11956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 13012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn11626(m, v+12996, 1564, v+2932)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn11957(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn11957(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn11780(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+13012)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 13012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn11991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn11626(m, v+64055, 2136, v+2932)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn11992(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn11992(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn11780(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+64071)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 64071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn12065(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn12300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn12360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+669120+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G30
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+47128)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn12407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, f, p, q, r, s, t, I, J, K, e, L, u, v, w int32
	var k, g, x, l, h, N, O, P, n, y, z, b, o, A, B, i int32
	var Q, R, S, T, U, C, D, j, E, F, G, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
a:
	m.G0 = d + 16
	return c
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto b
	}
	t = 0
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	K = m.Env.PyDict_GetItemRef(m, s, J, d+4)
	a = m.M
	if K < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	L = m.G5
	if e != L {
		goto i
	}
h:
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w != 0 {
		g = w
		goto e
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto j
	}
	c = 0
	goto a
i:
	l = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == l {
		b = l
		goto c
	}
	N = m.G1
	O = m.Env.Py_EnterRecursiveCall(m, N+80550)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn12409(m, P, d+12)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		b = n
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	i = 0
	if b == i {
		c = i
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&32 != 0 {
		goto k
	}
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+10303)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	c = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	g = k
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn12491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn12559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 69594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn12457(m, v+69577, 32, v+1960)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn12560(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn12560(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn12548(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+69594)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 69594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn12563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, u, o, L, b, d, v, w, N, i, j, p, e, c, q, x int32
	var O, y, z, r, P, f, g, s, A, Q, B, C, R, D, k, h int32
	var l, t, E, S, F, G, T, H, U, V, W, I, J, n int32
	K = m.G1
	u = 4
	if l2 < u {
		goto h
	}
	o = u
i:
	L = *(*int32)(unsafe.Add(a, uint32(K+672976+o<<2)))
	b = m.Env.PyUnicode_New(m, l1, L)
	a = m.M
	if b == 0 {
		goto b
	}
	d = o >> 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v&32 == 0 {
		goto j
	}
	if v&64 != 0 {
		goto k
	}
	w = 28
l:
	i = b + w
m:
	j = int32(base.Ui32(int32(2147483647)) >> (uint(d) % 32))
	if j < l1 {
		goto a
	}
	p = int32(1) << (uint(d) % 32)
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto c
	}
	if j < c {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q&32 == 0 {
		goto n
	}
	if q&64 != 0 {
		goto o
	}
	x = 28
p:
	y = e + x
q:
	if int32(uint32(q)>>2)&7 != p {
		goto r
	}
	z = c << (uint(d) % 32)
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, i, y, z)
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		k = c
		goto g
	}
	if j-g < c {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s&32 == 0 {
		goto s
	}
	if s&64 != 0 {
		goto t
	}
	A = 28
u:
	B = f + A
v:
	if int32(uint32(s)>>2)&7 == p {
		goto w
	}
	C = 0
	R = m.Env.PyUnicode_CopyCharacters(m, b, c, f, C, g)
	a = m.M
	if C <= R {
		goto d
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	n = 0
f:
	return n
h:
	o = l2
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = N
	goto m
k:
	w = 20
	goto l
a:
	U = m.G1
	V = m.G30
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+47128)
	a = m.M
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	y = O
	goto q
o:
	x = 20
	goto p
r:
	r = 0
	P = m.Env.PyUnicode_CopyCharacters(m, b, r, e, r, c)
	a = m.M
	if P < r {
		goto e
	}
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l == 0 {
		n = b
		goto f
	}
	if j-l < k {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t&32 == 0 {
		goto x
	}
	if t&64 != 0 {
		goto y
	}
	E = 28
z:
	F = h + E
A:
	if int32(uint32(t)>>2)&7 == p {
		goto B
	}
	G = 0
	T = m.Env.PyUnicode_CopyCharacters(m, b, k, h, G, l)
	a = m.M
	if T < G {
		goto e
	}
	n = b
	goto f
s:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+28))
	B = Q
	goto v
t:
	A = 20
	goto u
d:
	k = g + c
	goto g
w:
	D = g << (uint(d) % 32)
	if D == 0 {
		goto d
	}
	base.MemoryCopy(m, int32(int64(i)+int64(c<<(uint(d)%32))), B, D)
	goto d
x:
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	F = S
	goto A
y:
	E = 20
	goto z
B:
	H = l << (uint(d) % 32)
	if H == 0 {
		n = b
		goto f
	}
	base.MemoryCopy(m, int32(int64(i)+int64(k<<(uint(d)%32))), F, H)
	return b
}
func Fn12577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 33690
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn12457(m, v+33663, 95, v+1960)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn12578(m, l0, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn12578(m, l0, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn12548(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+33690)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 33690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
func Fn12636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, n, B, C, D, E, F, g, G, k, o, p, H, I int32
	var J, K, h, q, r, L, N, O, P, s, t, Q, l, c, d, u int32
	var v, w, R, S, T, U, V, W, X, Y, e, f, i, Z, j, x int32
	var y int32
	_, _ = V, Z
	z = m.G0
	b = z - 32
	m.G0 = b
	A = m.G5
	if l2 == A {
		g = 0
		goto b
	}
	n = 0
	if l2 == n {
		g = n
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = m.G25
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	G = m.G5
	if l1 == G {
		goto i
	}
	k = l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if p&1073741824 == 0 {
		goto k
	}
	if k != 0 {
		goto l
	}
	e = l0
	f = 0
	i = o
c:
	m.Env.PyErr_SetObject(m, i, e)
	a = m.M
	if g == 0 {
		goto m
	}
	Z = m.Env.PyException_SetTraceback(m, e, g)
	a = m.M
m:
	if f == 0 {
		goto a
	}
	j = f
n:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	k = 0
	goto j
k:
	if -1 < p {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if K&64 == 0 {
		goto e
	}
	if k == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if q&1073741824 == 0 {
		s = q
		goto f
	}
	r = 0
	if h != l0 {
		goto p
	}
	e = l1
	f = r
	i = l0
	goto c
l:
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+50114)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37950)
	a = m.M
	goto a
d:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if R&64 == 0 {
		goto q
	}
	e = d
	f = d
	i = l0
	goto c
h:
	if l == 0 {
		goto a
	}
	c = l
	goto d
f:
	if s&67108864 == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		c = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	c = l1
	goto d
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	s = P
	goto f
o:
	N = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	l = N
	goto h
p:
	L = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch L + 1 {
	case 0:
		goto a
	case 1:
		goto s
	default:
		e = l1
		f = r
		i = h
		goto c
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Q = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	l = Q
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	S = m.G1
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+96148, b)
	a = m.M
	j = d
	goto n
}
func Fn12712(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, a, c int32
	b = m.Env.PySet_Contains(m, l1, l0)
	if -1 < b {
		a = b
	} else {
		d = Fn12720(m, l1, l0)
		a = d
	}
	if a < 0 {
		c = a
	} else {
		c = base.B2i32(a == 1)
	}
	return c
}
func Fn12725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104833
	E = m.G12
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+104287, b)
	a = m.M
a:
	v = m.G1
	Fn12602(m, v+3207, 143, v+2276)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn12721(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn12721(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn12693(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+3244)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 3244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 104833
	A = m.G12
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+104287, b+32)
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
	goto d
}
