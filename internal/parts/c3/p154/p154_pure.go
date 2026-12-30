//go:build !arm64 && !amd64

package p154

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p153"
	"unsafe"
)

func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66357
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+102398, b)
	a = m.M
a:
	w = m.G1
	Fn359(m, w+66317, 175, w+2146)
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
	t = Fn506(m, l0, c)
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
	E = Fn506(m, l0, n)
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
	A = Fn490(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+66357, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 66357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+102398, b+32)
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
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn537(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn535(m, l0, D, l1)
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
	V = Fn536(m, l0, i, d+12)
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
	Z = Fn535(m, l0, F, l1)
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
func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn752(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn750(m, l0, D, l1)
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
	V = Fn751(m, l0, i, d+12)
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
	Z = Fn750(m, l0, F, l1)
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
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn778(m)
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
	U = Fn780(m, b, l3, l4)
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
	Fn779(m, b)
	a = m.M
	c = C
	goto a
}
func Fn993(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn1094(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn1092(m, l0, D, l1)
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
	V = Fn1093(m, l0, i, d+12)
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
	Z = Fn1092(m, l0, F, l1)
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
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35681
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b)
	a = m.M
a:
	v = m.G1
	Fn956(m, v+35630, 1040, v+2608)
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
	s = Fn1158(m, l0, c)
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
	D = Fn1158(m, l0, l)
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
	z = Fn1096(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+35681)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+102398, b+32)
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
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn1319(m)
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
	U = Fn1321(m, b, l3, l4)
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
	Fn1320(m, b)
	a = m.M
	c = C
	goto a
}
func Fn1308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn1324(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn1322(m, l0, D, l1)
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
	V = Fn1323(m, l0, i, d+12)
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
	Z = Fn1322(m, l0, F, l1)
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
func Fn1350(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(K+159808+o<<2)))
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
	V = m.G32
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+45944)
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
func Fn1816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn1819(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn1817(m, l0, D, l1)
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
	V = Fn1818(m, l0, i, d+12)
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
	Z = Fn1817(m, l0, F, l1)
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
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn2038(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn2036(m, l0, D, l1)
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
	V = Fn2037(m, l0, i, d+12)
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
	Z = Fn2036(m, l0, F, l1)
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
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn2047(m)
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
	U = Fn2068(m, b, l3, l4)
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
	Fn2067(m, b)
	a = m.M
	c = C
	goto a
}
func Fn2090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l0, a, l3)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return -1
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 11753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, i+102398, b)
	a = m.M
a:
	v = m.G1
	Fn1902(m, v+11637, 448, v+1577)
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
	Fn1902(m, q+11637, 453, q+1577)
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
	z = Fn2040(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, y+11753, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 11753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, g+102398, b+32)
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
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn2557(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn2710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = m.G19
	if e == u {
		goto e
	}
	v = m.G19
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
	A = m.Env.Py_EnterRecursiveCall(m, z+10679)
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
	F = m.G19
	if k == F {
		goto h
	}
	G = m.G19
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
	N = m.Env.Py_EnterRecursiveCall(m, L+10679)
	a = m.M
	if N == 0 {
		goto j
	}
	return 0
g:
	C = m.G1
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+42561)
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
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.Env.PyErr_SetString(m, R, P+42561)
	a = m.M
	return 0
c:
	if c != 0 {
		goto k
	}
	V = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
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
	Y = m.Env.Py_EnterRecursiveCall(m, X+10679)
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
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+42561)
	a = m.M
	return 0
}
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn2829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn2832(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn2830(m, l0, D, l1)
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
	V = Fn2831(m, l0, i, d+12)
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
	Z = Fn2830(m, l0, F, l1)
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
func Fn2954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn2955(m)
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
	U = Fn2957(m, b, l3, l4)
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
	Fn2956(m, b)
	a = m.M
	c = C
	goto a
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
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
	Fn2714(m, d)
	a = m.M
	Fn2714(m, e)
	a = m.M
	D = m.G1
	Fn2729(m, D+38184, 5038, D+2572)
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
	O = m.G17
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_GivenExceptionMatches(m, t, P)
	a = m.M
	if Q == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	u = Fn2745(m, l)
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
	T = m.Env.Py_EnterRecursiveCall(m, S+10679)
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
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.Env.PyErr_SetString(m, X, V+42561)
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
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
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
	Fn2714(m, d)
	a = m.M
	Fn2714(m, e)
	a = m.M
	D = m.G1
	Fn2729(m, D+37478, 5048, D+2572)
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
	O = m.G17
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_GivenExceptionMatches(m, t, P)
	a = m.M
	if Q == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	u = Fn2745(m, l)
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
	T = m.Env.Py_EnterRecursiveCall(m, S+10679)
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
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.Env.PyErr_SetString(m, X, V+42561)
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
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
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
	Fn2714(m, d)
	a = m.M
	Fn2714(m, e)
	a = m.M
	D = m.G1
	Fn2729(m, D+37712, 5060, D+2572)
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
	O = m.G17
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_GivenExceptionMatches(m, t, P)
	a = m.M
	if Q == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	u = Fn2745(m, l)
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
	T = m.Env.Py_EnterRecursiveCall(m, S+10679)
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
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.Env.PyErr_SetString(m, X, V+42561)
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
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	l = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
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
	Fn2714(m, d)
	a = m.M
	Fn2714(m, e)
	a = m.M
	D = m.G1
	Fn2729(m, D+37946, 5070, D+2572)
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
	O = m.G17
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_GivenExceptionMatches(m, t, P)
	a = m.M
	if Q == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	u = Fn2745(m, l)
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
	T = m.Env.Py_EnterRecursiveCall(m, S+10679)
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
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	m.Env.PyErr_SetString(m, X, V+42561)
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
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn3277(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn3275(m, l0, D, l1)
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
	V = Fn3276(m, l0, i, d+12)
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
	Z = Fn3275(m, l0, F, l1)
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
func Fn3321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58912
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b)
	a = m.M
a:
	v = m.G1
	Fn3161(m, v+58880, 539, v+811)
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
	s = Fn3322(m, c)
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
	D = Fn3322(m, l)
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
	z = Fn3268(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+58912)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 58912
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+102398, b+32)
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
func Fn3793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn3801(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn3799(m, l0, D, l1)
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
	V = Fn3800(m, l0, i, d+12)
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
	Z = Fn3799(m, l0, F, l1)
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
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+102398, b)
	a = m.M
a:
	t = m.G1
	Fn4131(m, t+35149, 198, t+1148)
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
	Fn4175(m, C, n)
	a = m.M
	o = m.G1
	Fn4131(m, o+35149, 201, o+1148)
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
	x = Fn4171(m, l3, l1+l2<<2, b+64, b+76, l2, h, w+35208)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	y = m.G15
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, e+102398, b+32)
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
func Fn4314(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40733
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b)
	a = m.M
a:
	v = m.G1
	Fn4278(m, v+40721, 131, v+752)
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
	s = Fn4385(m, c)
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
	D = Fn4385(m, l)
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
	z = Fn4357(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+40733)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 40733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+102398, b+32)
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
func Fn4626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn4629(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn4627(m, l0, D, l1)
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
	V = Fn4628(m, l0, i, d+12)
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
	Z = Fn4627(m, l0, F, l1)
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
func Fn4668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn4637(m)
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
	U = Fn4670(m, b, l3, l4)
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
	Fn4669(m, b)
	a = m.M
	c = C
	goto a
}
func Fn5260(m *base.Module, l0 int32) {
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
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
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
func Fn5382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn5385(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn5383(m, l0, D, l1)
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
	V = Fn5384(m, l0, i, d+12)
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
	Z = Fn5383(m, l0, F, l1)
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
func Fn5409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, o, K, p, q, h, L, N, r, s, t, u, c, i, j int32
	var d, k, O, b, v, P, w, l, x, y, e, z, A, B, C, D int32
	var E, F, G, H, I, f int32
	var J int64
	_ = L
	n = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	if o < 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K != 68 {
		goto c
	}
	p = m.G1
	q = o + -1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = q
	h = *(*int32)(unsafe.Add(a, uint32(p+909220+q<<2)+972))
	base.MemoryFill(m, h, int32(0), int32(68))
	L = m.Env.PyObject_Init(m, h, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	c = h
g:
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	k = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	b = m.Env.X_PyObject_GC_New(m, O)
	a = m.M
	if b == 0 {
		e = c
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+67)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	P = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P + 2793
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
h:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(l)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if d == l {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if j == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if k == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		f = b
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		f = b
		goto a
	}
	H = c
	I = b
k:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
a:
	return f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto d
b:
	z = m.G1
	Fn5247(m, z+33676, 101, z+1550)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		f = 0
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	C = 0
	if B != 0 {
		f = C
		goto a
	}
	H = e
	I = C
	goto k
c:
	N = *(*int32)(unsafe.Add(a, uint32(g)+152))
	r = m.T0[N].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if r != 0 {
		c = r
		goto g
	}
	s = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
		e = s
		goto b
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = t + 1
	e = u
	goto b
}
func Fn5432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn5824(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn5942(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn5940(m, l0, D, l1)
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
	V = Fn5941(m, l0, i, d+12)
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
	Z = Fn5940(m, l0, F, l1)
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
func Fn5947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn5917(m)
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
	U = Fn5949(m, b, l3, l4)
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
	Fn5948(m, b)
	a = m.M
	c = C
	goto a
}
func Fn6268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(K+441120+o<<2)))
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
	V = m.G32
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+45944)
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
func Fn6436(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn6739(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn6894(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn7049(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn7355(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn7481(m *base.Module, l0 int32) {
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
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn7754(m *base.Module, l0 int32) {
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
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn7968(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn7966(m, l0, D, l1)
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
	V = Fn7967(m, l0, i, d+12)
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
	Z = Fn7966(m, l0, F, l1)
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
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35116
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b)
	a = m.M
a:
	v = m.G1
	Fn7741(m, v+35069, 282, v+1683)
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
	s = Fn8001(m, l0, c)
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
	D = Fn8001(m, l0, l)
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
	z = Fn7951(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+35116)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+102398, b+32)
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
func Fn8148(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn8334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn8338(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn8336(m, l0, D, l1)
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
	V = Fn8337(m, l0, i, d+12)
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
	Z = Fn8336(m, l0, F, l1)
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
func Fn8335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, H, o, i, p, I, q, j, r, s, t, J, K, L, N, d int32
	var k, u, v, O, w, x, y, e, l, z, A, g, P, B, C, Q int32
	var R, S, h, T, U, D, E, V, f, n, F, G, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G12
	if c != H {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if -1 < l1 {
		i = l1
		goto g
	}
	i = o + l1
g:
	if uint32(o) <= uint32(i) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = I + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l2
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		b = r
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	if t != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	return 0
a:
	return b
b:
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto i
	}
	return -1
f:
	J = m.G9
	if c != J {
		goto j
	}
	K = m.G9
	L = *(*int32)(unsafe.Add(a, uint32(K)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if d != 0 {
		goto k
	}
	return -1
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+84))
	w = O & 96
	if w == 32 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto c
	}
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
k:
	k = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		b = k
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return k
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if g == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if P == 0 {
		goto e
	}
	if -1 < l1 {
		h = l1
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == 0 {
		h = l1
		goto d
	}
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if C < 0 {
		goto m
	}
	h = C + l1
d:
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, l2)
	a = m.M
	return U
l:
	l = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l2)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		b = l
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return l
e:
	if w != 32 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E == 0 {
		goto b
	}
	V = Fn8339(m, l0, E, l1, l2)
	a = m.M
	return V
m:
	Q = m.G32
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_ExceptionMatches(m, R)
	a = m.M
	if S == 0 {
		return -1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = l1
	goto d
i:
	n = m.Env.PyObject_SetItem(m, l0, f, l2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		b = n
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = n
	goto a
}
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 45030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+102398, b)
	a = m.M
a:
	w = m.G1
	Fn8113(m, w+45012, 116, w+2298)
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
	t = Fn8341(m, c)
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
	E = Fn8341(m, n)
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
	A = Fn8310(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+45030, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 45030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+102398, b+32)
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
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn8344(m)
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
	U = Fn8360(m, b, l3, l4)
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
	Fn8359(m, b)
	a = m.M
	c = C
	goto a
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn8732(m *base.Module, l0 int32) {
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
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn9144(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn9142(m, l0, D, l1)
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
	V = Fn9143(m, l0, i, d+12)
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
	Z = Fn9142(m, l0, F, l1)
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
func Fn9211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn9212(m)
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
	U = Fn9214(m, b, l3, l4)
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
	Fn9213(m, b)
	a = m.M
	c = C
	goto a
}
func Fn9328(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn9638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn9641(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn9639(m, l0, D, l1)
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
	V = Fn9640(m, l0, i, d+12)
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
	Z = Fn9639(m, l0, F, l1)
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
func Fn9822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn9825(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn9823(m, l0, D, l1)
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
	V = Fn9824(m, l0, i, d+12)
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
	Z = Fn9823(m, l0, F, l1)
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
func Fn9930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+102398, b)
	a = m.M
a:
	w = m.G1
	Fn9710(m, w+6487, 1112, w+2355)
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
	t = Fn9931(m, c)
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
	E = Fn9931(m, n)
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
	A = Fn9802(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+6504, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 6504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+102398, b+32)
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
func Fn9987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn9993(m)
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
	U = Fn9995(m, b, l3, l4)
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
	Fn9994(m, b)
	a = m.M
	c = C
	goto a
}
func Fn10057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10088(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10115(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn10204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn10207(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn10205(m, l0, D, l1)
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
	V = Fn10206(m, l0, i, d+12)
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
	Z = Fn10205(m, l0, F, l1)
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
func Fn10225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10252(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	m.Env.PyErr_SetString(m, H, F+38869)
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
	L = m.G29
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
	O = m.G12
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
	R = Fn10239(m)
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
	U = Fn10250(m, b, l3, l4)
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
	Fn10249(m, b)
	a = m.M
	c = C
	goto a
}
func Fn10304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10348(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn10497(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn10495(m, l0, D, l1)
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
	V = Fn10496(m, l0, i, d+12)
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
	Z = Fn10495(m, l0, F, l1)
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
func Fn10546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(K+593248+o<<2)))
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
	V = m.G32
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+45944)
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
func Fn10622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10658(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10682(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn10775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, c, F, l, n, G, g, o, H, p, q, h, r, I, J int32
	var K, L, e, j, s, t, N, O, P, Q, f, k, u, v, R, w int32
	var x, y, S, i, z, T, U, V, A, B, W, C, D, X, Y, b int32
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G12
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
	Y = Fn10778(m, l0, l1)
	a = m.M
	b = Y
	goto a
f:
	H = m.G29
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
	I = m.G9
	if c != I {
		goto h
	}
	J = m.G9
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
	S = Fn10776(m, l0, y, l1)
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
	T = Fn10777(m, l0, i, d+12)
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
	X = Fn10776(m, l0, D, l1)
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
func Fn10889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10916(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn10999(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn11150(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn11148(m, l0, D, l1)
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
	V = Fn11149(m, l0, i, d+12)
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
	Z = Fn11148(m, l0, F, l1)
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
func Fn11232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11278(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	H = m.G12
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
	aa = Fn11446(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G29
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
	K = m.G9
	if c != K {
		goto l
	}
	L = m.G9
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
	U = Fn11444(m, l0, D, l1)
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
	V = Fn11445(m, l0, i, d+12)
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
	Z = Fn11444(m, l0, F, l1)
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
func Fn11517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11453
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b)
	a = m.M
a:
	v = m.G1
	Fn11252(m, v+11431, 735, v+2891)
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
	s = Fn11512(m, l0, c)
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
	D = Fn11512(m, l0, l)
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
	z = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+11453)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 11453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+102398, b+32)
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
func Fn11573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b)
	a = m.M
a:
	v = m.G1
	Fn11252(m, v+52913, 1370, v+2891)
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
	s = Fn11574(m, l0, c)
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
	D = Fn11574(m, l0, l)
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
	z = Fn11405(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+53166)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+102398, b+32)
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
func Fn11638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11665(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11690(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn11811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11824(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn11898(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11924(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn11983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(K+664688+o<<2)))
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
	V = m.G32
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+45944)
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
func Fn11998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12018(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn12030(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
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
	O = m.Env.Py_EnterRecursiveCall(m, N+78933)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn12032(m, P, d+12)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+10072)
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
func Fn12064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12088(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn12114(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
func Fn12185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, uint32(K+668544+o<<2)))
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
	V = m.G32
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+45944)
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
func Fn12199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 33331
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 102944
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+102398, b)
	a = m.M
a:
	v = m.G1
	Fn12080(m, v+33304, 95, v+1955)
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
	s = Fn12200(m, l0, c)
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
	D = Fn12200(m, l0, l)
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
	z = Fn12170(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+33331)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 33331
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 102944
	A = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+102398, b+32)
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
func Fn12207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, D, b, o, p, h, d, E, e, j, F, G, q, H, I, i int32
	var r, J, K, k, L, N, O, l, P, c, f, s, t, Q, R, u int32
	var v, S, g, w, x, y, z, A, B, T, C int32
	_, _ = O, P
	n = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.Strrchr(m, o, int32(46))
	a = m.M
	if p != 0 {
		goto i
	}
	h = o
j:
	d = m.Env.PyUnicode_FromString(m, h)
	a = m.M
	if d == 0 {
		C = n
		goto k
	}
	E = m.G1
	e = m.Env.PyImport_AddModuleRef(m, E+95108)
	a = m.M
	if e == 0 {
		goto c
	}
	j = m.Env.PyModule_GetDict(m, e)
	a = m.M
	if j == 0 {
		goto a
	}
	F = m.Env.PyDict_GetItemRef(m, j, d, b+8)
	a = m.M
	switch F + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto l
	}
	l = m.Env.PyType_FromMetaclass(m, l0, e, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto b
	}
	P = m.Env.PyDict_SetDefaultRef(m, j, d, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == f {
		goto m
	}
	if c == 0 {
		g = f
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = Fn12233(m, c, h, Q)
	a = m.M
	if R < 0 {
		goto d
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = T
k:
	m.G0 = b + 16
	return C
i:
	h = p + 1
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto a
e:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = S
	goto e
l:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if I <= -1 {
		goto n
	}
	k = G + 10794
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, k, b)
	a = m.M
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i < 0 {
		goto o
	}
	J = m.G1
	if r == i {
		goto a
	}
	k = J + 46142
	goto h
o:
	K = m.G1
	if 0-i <= r {
		goto a
	}
	k = K + 46142
	goto h
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn12258(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	C = m.G41
	if B == C {
		g = l2
		goto b
	}
	D = m.G1
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+55931)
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
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+48811)
	a = m.M
	goto a
e:
	W = m.G1
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+37251)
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
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+94311, b)
	a = m.M
	j = d
	goto n
}
