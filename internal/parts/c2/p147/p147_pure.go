//go:build !arm64 && !amd64

package p147

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p146"
	"unsafe"
)

func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn764(m, F+1182, 247, F+3943)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn764(m, C+1182, 248, C+3943)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn852(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+1276)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 1276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn990(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn986(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn1220(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn1226(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn1299(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn1308(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn1352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn1305(m, F+7866, 30, F+1336)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn1305(m, C+7866, 32, C+1336)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn1346(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+7992)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 7992
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn1381(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn1380(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn1476(m *base.Module) int32 {
	a := m.M
	var I, b, f, J, K, k, g, L, l, c, N, O, P, Q, n, o int32
	var R, p, d, S, T, U, q, h, V, W, r, i, X, Y, s, e int32
	var Z, aa, ab, t, u, ac, v, w, x, ad, ae, y, z, A, B, af int32
	var C, D, E, j, F, ag, G, H int32
	var ah, ai int64
	I = m.G0
	b = I - 16
	m.G0 = b
	f = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	k = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = k
	if k == 0 {
		goto a
	}
	g = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	ah = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	l = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = l
	if l == 0 {
		goto a
	}
	c = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	n = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33]))) = x
	if x == 0 {
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = m.G1
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36]))) = B
	if B == 0 {
		goto a
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	E = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37]))) = E
	if E == 0 {
		goto a
	}
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	F = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	G = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38]))) = G
	if G != 0 {
		H = 0
		goto b
	}
a:
	H = -1
b:
	m.G0 = b + 16
	return H
}
func Fn1485(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[39])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn1483(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn1608(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn1605(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn1913(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[41])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn1912(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn1991(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn1989(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn2080(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn2079(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn2310(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn2309(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn2416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, i, b, af, ag, s, ah, ai, aj, e, A, ak, al, am, j, an int32
	var ao, B, C, k, l, D, E, F, ap, f, t, d, aq, G, ar, u int32
	var H, v, I, J, w, x, as, K, L, g, y, N, O, at, au, av int32
	var h, P, Q, R, S, T, U, n, V, W, o, X, Y, aw, Z, aa int32
	var p, ab, ac, c, q, ax, ad, r, z int32
	_ = am
	ae = m.G0
	i = ae - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch af {
	case 0:
		goto m
	case 1:
		goto n
	default:
		z = 0
	}
g:
	m.G0 = i + 16
	return z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2328(m, l0)
	a = m.M
	z = r
	goto g
a:
	Fn2297(m, c)
	a = m.M
	q = 0
	Fn2297(m, q)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ax == q {
		r = q
		goto b
	}
	ad = m.G1
	Fn2422(m)
	a = m.M
	Fn2317(m, ad+35888, 79, ad+1281)
	a = m.M
	r = q
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	if o == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = m.Env.PyObject_Size(m, aw)
	a = m.M
	if Z == -1 {
		c = n
		goto a
	}
	aa = m.Env.PyLong_FromSsize_t(m, Z)
	a = m.M
	if aa == 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	z = aa
	goto g
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		r = R
		goto b
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	r = T
	goto b
j:
	N = m.T0[y].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if N != 0 {
		U = L
		n = g
		V = y
		W = N
		goto h
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		h = g
		goto c
	}
	at = m.G25
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = Fn2339(m, O, au)
	a = m.M
	if av == 0 {
		c = g
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
o:
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(as)+112))
	if K == 0 {
		c = k
		goto a
	}
	L = -1
	g = k
	y = K
	goto j
f:
	aq = m.G14
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != aq {
		goto p
	}
	if G <= f {
		h = d
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ar+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if H < 1073741824 {
		J = H
		w = u
		goto k
	}
	x = u
l:
	U = f + 1
	n = d
	V = 0
	W = x
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	if l2 == D {
		c = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		L = E
		g = l
		y = F
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = E
	t = ap
	d = l
	goto f
m:
	ag = m.G5
	if l2 == ag {
		goto q
	}
	s = 0
	if l2 == s {
		c = s
		goto a
	}
	ah = m.G1
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+36591)
	a = m.M
	c = s
	goto a
q:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(i))) = A + 117444
		ak = m.G41
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, A+9038, i)
		a = m.M
		c = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = m.G14
	if j == an {
		goto r
	}
	ao = m.G13
	if j != ao {
		goto s
	}
r:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		f = B
		t = j
		d = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	f = B
	t = j
	d = e
	goto f
s:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto o
	}
	c = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
	x = w
	goto l
p:
	if G <= f {
		h = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		x = v
		goto l
	}
	J = I
	w = v
	goto k
}
func Fn2432(m *base.Module) int32 {
	a := m.M
	var n, b, e, o, f, p, q, g, h, i, d, r, j, c, s, t int32
	var u, v, w, k, l int32
	var x, y int64
	n = m.G0
	b = n - 32
	m.G0 = b
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = f
	if f == 0 {
		goto a
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = m.G1
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	x = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	y = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	j = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = j
	if j == 0 {
		goto a
	}
	c = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	k = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = k
	if k != 0 {
		l = 0
		goto b
	}
a:
	l = -1
b:
	m.G0 = b + 32
	return l
}
func Fn2443(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[59])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn2440(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn2588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 14066
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn2451(m, F+14030, 424, F+3214)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn2451(m, C+14030, 425, C+3214)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn2537(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+14066)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 14066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn2589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 20102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn2451(m, F+20066, 427, F+3214)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn2451(m, C+20066, 428, C+3214)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn2537(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+20102)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 20102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn2590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 23007
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn2451(m, F+22971, 430, F+3214)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn2451(m, C+22971, 431, C+3214)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn2537(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+23007)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 23007
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn2639(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[65])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn2638(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn2718(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[66])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn2715(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn2855(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn2853(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn3406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, I, b, J, p, q, u, r, K, L, d, f, N, O, P, g int32
	var v, c, Q, w, R, x, S, h, T, U, V, y, z, W, i, j int32
	var X, A, Y, B, Z, aa, k, C, l, s, D, E, n, o, F, G int32
	var H, e int32
	var ab int64
	_, _ = P, V
	t = 0
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	J = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	if l3 == t {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+124861, b)
	a = m.M
a:
	H = m.G1
	Fn3199(m, H+105801, 276, H+2677)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	j = 0
	if i == j {
		s = j
		goto g
	}
	X = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if B == 0 {
		goto j
	}
	Z = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	k = Z
k:
	C = 0
	if k == C {
		s = C
		goto g
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto l
	}
	s = k
g:
	Fn3174(m, i)
	a = m.M
	Fn3174(m, s)
	a = m.M
	D = m.G1
	Fn3199(m, D+105801, 277, D+2677)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		e = j
		goto b
	}
	n = j
	o = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		e = n
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto b
n:
	W = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	i = W
	goto f
o:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	Q = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[69])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if x == 0 {
		goto n
	}
	S = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	i = S
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = g
	goto c
e:
	r = 0
	K = m.G1
	L = Fn3314(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, K+106073, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L < r {
		goto o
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, f+124861, b+32)
	a = m.M
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i
	n = l
	o = c
	goto m
j:
	aa = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	k = aa
	goto k
}
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, I, b, J, p, q, u, r, K, L, d, f, N, O, P, g int32
	var v, c, Q, w, R, x, S, h, T, U, V, y, z, W, i, j int32
	var X, A, Y, B, Z, aa, k, C, l, s, D, E, n, o, F, G int32
	var H, e int32
	var ab int64
	_, _ = P, V
	t = 0
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	J = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	if l3 == t {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+124861, b)
	a = m.M
a:
	H = m.G1
	Fn3199(m, H+105832, 307, H+2677)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	j = 0
	if i == j {
		s = j
		goto g
	}
	X = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[71])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if B == 0 {
		goto j
	}
	Z = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	k = Z
k:
	C = 0
	if k == C {
		s = C
		goto g
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto l
	}
	s = k
g:
	Fn3174(m, i)
	a = m.M
	Fn3174(m, s)
	a = m.M
	D = m.G1
	Fn3199(m, D+105832, 308, D+2677)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		e = j
		goto b
	}
	n = j
	o = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		e = n
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto b
n:
	W = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	i = W
	goto f
o:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	Q = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[69])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if x == 0 {
		goto n
	}
	S = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	i = S
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = g
	goto c
e:
	r = 0
	K = m.G1
	L = Fn3314(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, K+106073, r)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L < r {
		goto o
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	N = m.G15
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, f+124861, b+32)
	a = m.M
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i
	n = l
	o = c
	goto m
j:
	aa = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	k = aa
	goto k
}
func Fn3461(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[72])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn3468(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn3931(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[73])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn3935(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn4037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, p, I, j, k, q, l, J, K, r, L, s, N, t, n int32
	var O, d, P, Q, R, e, u, v, o, w, S, x, T, y, c, U int32
	var z, V, f, A, B, C, W, D, X, Y, g, Z, aa, ab, h, E int32
	var F, G, i int32
	var ac int64
	_, _ = R, ab
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ac = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 39613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+124861, b)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	G = m.G1
	Fn3936(m, G+39549, 59, G+2454)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
e:
	U = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < z {
		goto k
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = z + 1
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	W = m.G5
	if 1073741823 < C {
		i = W
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	X = m.G5
	if D != 0 {
		i = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = m.G5
	i = Y
	goto d
g:
	if l2 != 1 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G18
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < x {
		goto m
	}
	T = m.G18
	*(*int32)(unsafe.Add(a, uint32(T))) = x + 1
m:
	y = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	c = y
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	l = 0
	J = m.G1
	K = Fn4020(m, l3, l1+l2<<2, b+56, l, b+72, l2, j, J+39613, l)
	a = m.M
	if K < l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != 0 {
		n = r
		goto n
	}
	L = m.G18
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < s {
		goto o
	}
	N = m.G18
	*(*int32)(unsafe.Add(a, uint32(N))) = s + 1
o:
	t = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	n = t
n:
	if l2 != 0 {
		c = n
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 39613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, d+124861, b+32)
	a = m.M
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	goto h
}
func Fn4038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, p, I, j, k, q, l, J, K, r, L, s, N, t, n int32
	var O, d, P, Q, R, e, u, v, o, w, S, x, T, y, c, U int32
	var z, V, f, A, B, C, W, D, X, Y, g, Z, aa, ab, h, E int32
	var F, G, i int32
	var ac int64
	_, _ = R, ab
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ac = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+124861, b)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	G = m.G1
	Fn3936(m, G+65446, 60, G+2454)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
e:
	U = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < z {
		goto k
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = z + 1
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	W = m.G5
	if 1073741823 < C {
		i = W
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	X = m.G5
	if D != 0 {
		i = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = m.G5
	i = Y
	goto d
g:
	if l2 != 1 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G18
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < x {
		goto m
	}
	T = m.G18
	*(*int32)(unsafe.Add(a, uint32(T))) = x + 1
m:
	y = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	c = y
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	l = 0
	J = m.G1
	K = Fn4020(m, l3, l1+l2<<2, b+56, l, b+72, l2, j, J+65512, l)
	a = m.M
	if K < l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != 0 {
		n = r
		goto n
	}
	L = m.G18
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < s {
		goto o
	}
	N = m.G18
	*(*int32)(unsafe.Add(a, uint32(N))) = s + 1
o:
	t = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	n = t
n:
	if l2 != 0 {
		c = n
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 65512
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, d+124861, b+32)
	a = m.M
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	goto h
}
func Fn4124(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[76])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn4130(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn4316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, K, L, f, N, O, P, Q, g, h, R, S, i, T, j, U int32
	var k, V, W, X, l, Y, Z, n, aa, o, p, q, ab, r, s, ac int32
	var ad, t, ae, u, v, af, w, x, y, ag, z, ah, A, ai, B, aj int32
	var C, D, E, ak, F, al, am, G, an, b, c, ao, H, ap int32
	var I, d, J float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G10
	if e != K {
		goto i
	}
	L = m.G5
	if l1 == L {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = base.F64_convert_i32_s(N * (1 - f&3))
f:
	J = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(J, float64(0)) != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H <= 1073741823 {
		goto m
	}
	return l0
c:
	ao = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	return ao
d:
	return b
i:
	Y = m.G26
	if e != Y {
		goto n
	}
	Z = m.G5
	if l1 == Z {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(n) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = aa * (1 - n&3)
	if o != 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= 1073741823 {
		goto q
	}
	return l0
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 0 {
		goto a
	}
	R = m.G33
	S = m.G5
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, S)
	a = m.M
	if R != i {
		b = i
		goto d
	}
	T = m.G33
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j {
		goto a
	}
	U = m.G33
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	if k != 0 {
		goto a
	}
	V = m.G33
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a:
	W = m.G1
	X = m.G5
	l = 0
	Fn4234(m, l0, X, W+124816, l)
	a = m.M
	return l
k:
	I = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(I, float64(-1)) != 0 {
		d = I
		goto f
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		d = float64(-1)
		goto f
	}
	return 0
n:
	an = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = an
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto b
	}
	ag = m.G33
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ag != z {
		b = z
		goto d
	}
	ah = m.G33
	A = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < A {
		goto b
	}
	ai = m.G33
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	if B != 0 {
		goto b
	}
	aj = m.G33
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if C == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(E) {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ak * (1 - E&3)
	goto c
h:
	ae = m.G26
	u = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == 0 {
		goto e
	}
	af = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return af
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ad&1 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 1073741823 {
		goto s
	}
	return l1
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = ab * (1 - q&3)
	if r != 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= 1073741823 {
		goto u
	}
	return l1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	return l0
t:
	ac = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(r)*base.I64_extend_i32_s(o))
	a = m.M
	return ac
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	return l1
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	return l1
g:
	am = m.G1
	G = 0
	Fn4234(m, l0, l1, am+124816, G)
	a = m.M
	return G
r:
	F = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if F != -1 {
		c = F
		goto c
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		c = -1
		goto c
	}
	return 0
l:
	ap = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, J))
	a = m.M
	return ap
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
	return l0
}
func Fn4661(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[77])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn4659(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn4747(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn4754(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, af, o, b, v, ag, w, r, x, ah, y, z, s, A, B, C int32
	var g, D, E, p, ai, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, aj, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, c, ak, k, aa, ab, f, ac, ad, l, n int32
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[79])))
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
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = e
		goto b
	}
	if l1 == 0 {
		c = u
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, aj, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
q:
	if l2 == 3 {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
r:
	if l2 == 4 {
		c = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
s:
	if l2 == 5 {
		c = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	c = d
a:
	if e != 0 {
		k = e
		goto t
	}
	ak = m.Env.PyImport_ImportModuleLevelObject(m, l0, af, j, c, l4)
	a = m.M
	k = ak
t:
	if c == 0 {
		f = k
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		f = k
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		l = f
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
u:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		e = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		e = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto v
	}
	return 0
k:
	if l1 == 0 {
		goto w
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
x:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ah)
	a = m.M
	if y != 0 {
		goto y
	}
	z = 6
z:
	if y == -1 {
		goto A
	}
	s = z
B:
	if s == 0 {
		goto C
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto u
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
w:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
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
		goto D
	}
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai != 0 {
		goto E
	}
	F = 0
F:
	q = F
D:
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
C:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto x
	}
	n = b
	goto d
y:
	z = 0
	goto z
A:
	s = 5
	goto B
E:
	F = -1
	goto F
v:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4882(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[80])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn4889(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn5016(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[81])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn5014(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn5193(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[82])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn5202(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn5310(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[83])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn5319(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn5403(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[84])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn5407(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn5689(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[85])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn5687(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn6394(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[86])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn6392(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn6482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, b, o, H, j, k, p, I, J, q, K, r, L, s, l, N int32
	var d, O, P, Q, e, t, u, n, v, R, w, S, x, c, T, y int32
	var U, f, z, A, B, V, C, W, X, g, Y, Z, aa, h, D, E int32
	var F, i int32
	var ab int64
	_, _ = Q, aa
	G = m.G0
	b = G - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	o = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	ab = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, g+124861, b)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	F = m.G1
	Fn6399(m, F+104100, 23, F+2793)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
e:
	T = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < y {
		goto k
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = y + 1
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	V = m.G5
	if 1073741823 < B {
		i = V
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	W = m.G5
	if C != 0 {
		i = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = m.G5
	i = X
	goto d
g:
	if l2 != 1 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = v + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	R = m.G52
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < w {
		goto m
	}
	S = m.G52
	*(*int32)(unsafe.Add(a, uint32(S))) = w + 1
m:
	x = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	c = x
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	I = m.G1
	J = Fn6483(m, l3, l1+l2<<2, b+56, b+72, l2, j, I+104148)
	a = m.M
	if J < 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q != 0 {
		l = q
		goto n
	}
	K = m.G52
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < r {
		goto o
	}
	L = m.G52
	*(*int32)(unsafe.Add(a, uint32(L))) = r + 1
o:
	s = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	l = s
n:
	if l2 != 0 {
		c = l
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N != 0 {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 125320
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, d+124861, b+32)
	a = m.M
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	goto h
}
func Fn6500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, p, t, V, u, v, j, W, X, w, x, y, z, A, b, q int32
	var B, C, k, c, r, D, Y, Z, aa, e, E, ab, ac, ad, F, ae int32
	var af, ag, l, ah, ai, aj, ak, d, G, H, I, J, K, L, n, i int32
	var N, O, P, Q, f, g, R, o, h, S, T int32
	var U int64
	_ = W
	s = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90])))
	if t < 1 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if V != 16 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[90]))) = v
	j = *(*int32)(unsafe.Add(a, uint32(u+1009796+v<<2)+1088))
	U = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	W = m.Env.PyObject_Init(m, j, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	b = j
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + 1
l:
	k = 134
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		f = b
		g = k
		goto a
	}
	r = 0
	D = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	aa = m.Env.PyDict_SetItem(m, c, Y, Z)
	a = m.M
	if aa < r {
		i = r
		goto c
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		i = r
		goto c
	}
	E = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	ad = m.Env.PyDict_SetItem(m, e, ab, ac)
	a = m.M
	if ad < 0 {
		goto d
	}
	F = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	af = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	ag = m.Env.PyDict_SetItem(m, e, ae, af)
	a = m.M
	if ag < 0 {
		goto d
	}
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	d = Fn6397(m, l+864072, ah, b, ai, aj, ak)
	a = m.M
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = e
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= n {
		o = d
		h = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		o = d
		h = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		o = d
		h = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = d
	h = b
b:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	return o
a:
	R = m.G1
	Fn6399(m, R+49771, g, R+2793)
	a = m.M
	o = 0
	h = f
	goto b
e:
	X = *(*int32)(unsafe.Add(a, uint32(p)+152))
	w = m.T0[X].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if w != 0 {
		b = w
		goto j
	}
	x = 133
	y = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		f = y
		g = x
		goto a
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	f = A
	g = x
	goto a
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if i == 0 {
		f = b
		g = k
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		f = b
		g = k
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		f = b
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = b
	g = k
	goto a
d:
	i = e
	goto c
}
func Fn6507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, p, t, V, u, v, j, W, X, w, x, y, z, A, b, q int32
	var B, C, k, c, r, D, Y, Z, aa, e, E, ab, ac, ad, F, ae int32
	var af, ag, l, ah, ai, aj, ak, d, G, H, I, J, K, L, n, i int32
	var N, O, P, Q, f, g, R, o, h, S, T int32
	var U int64
	_ = W
	s = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
	if t < 1 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if V != 16 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))) = v
	j = *(*int32)(unsafe.Add(a, uint32(u+1009796+v<<2)+1160))
	U = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	W = m.Env.PyObject_Init(m, j, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	b = j
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + 1
l:
	k = 175
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		f = b
		g = k
		goto a
	}
	r = 0
	D = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	aa = m.Env.PyDict_SetItem(m, c, Y, Z)
	a = m.M
	if aa < r {
		i = r
		goto c
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		i = r
		goto c
	}
	E = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	ad = m.Env.PyDict_SetItem(m, e, ab, ac)
	a = m.M
	if ad < 0 {
		goto d
	}
	F = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	af = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	ag = m.Env.PyDict_SetItem(m, e, ae, af)
	a = m.M
	if ag < 0 {
		goto d
	}
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	d = Fn6397(m, l+864160, ah, b, ai, aj, ak)
	a = m.M
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = e
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= n {
		o = d
		h = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		o = d
		h = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		o = d
		h = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = d
	h = b
b:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	return o
a:
	R = m.G1
	Fn6399(m, R+49846, g, R+2793)
	a = m.M
	o = 0
	h = f
	goto b
e:
	X = *(*int32)(unsafe.Add(a, uint32(p)+152))
	w = m.T0[X].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if w != 0 {
		b = w
		goto j
	}
	x = 174
	y = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		f = y
		g = x
		goto a
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	f = A
	g = x
	goto a
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if i == 0 {
		f = b
		g = k
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		f = b
		g = k
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		f = b
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = b
	g = k
	goto a
d:
	i = e
	goto c
}
func Fn6514(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, p, t, V, u, v, j, W, X, w, x, y, z, A, b, q int32
	var B, C, k, c, r, D, Y, Z, aa, e, E, ab, ac, ad, F, ae int32
	var af, ag, l, ah, ai, aj, ak, d, G, H, I, J, K, L, n, i int32
	var N, O, P, Q, f, g, R, o, h, S, T int32
	var U int64
	_ = W
	s = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	if t < 1 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if V != 16 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105]))) = v
	j = *(*int32)(unsafe.Add(a, uint32(u+1009796+v<<2)+1232))
	U = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	W = m.Env.PyObject_Init(m, j, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	b = j
j:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + 1
l:
	k = 218
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		f = b
		g = k
		goto a
	}
	r = 0
	D = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[91])))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	aa = m.Env.PyDict_SetItem(m, c, Y, Z)
	a = m.M
	if aa < r {
		i = r
		goto c
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		i = r
		goto c
	}
	E = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	ad = m.Env.PyDict_SetItem(m, e, ab, ac)
	a = m.M
	if ad < 0 {
		goto d
	}
	F = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	af = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	ag = m.Env.PyDict_SetItem(m, e, ae, af)
	a = m.M
	if ag < 0 {
		goto d
	}
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	d = Fn6397(m, l+864264, ah, b, ai, aj, ak)
	a = m.M
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = e
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= n {
		o = d
		h = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		o = d
		h = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		o = d
		h = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = d
	h = b
b:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	return o
a:
	R = m.G1
	Fn6399(m, R+49699, g, R+2793)
	a = m.M
	o = 0
	h = f
	goto b
e:
	X = *(*int32)(unsafe.Add(a, uint32(p)+152))
	w = m.T0[X].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if w != 0 {
		b = w
		goto j
	}
	x = 217
	y = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		f = y
		g = x
		goto a
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	f = A
	g = x
	goto a
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if i == 0 {
		f = b
		g = k
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		f = b
		g = k
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		f = b
		g = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = b
	g = k
	goto a
d:
	i = e
	goto c
}
func Fn6538(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[108])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn6537(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn6744(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn6749(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn6880(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn6891(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn7031(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[111])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn7038(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn7098(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, i, u, v, w, b, g, n, W, X, Y, Z, aa, k, ab, ac int32
	var e, x, y, ad, ae, af, ag, ah, z, A, h, B, l, C, ai, D int32
	var o, E, aj, p, F, q, G, ak, H, r, I, d, J, al, K, L int32
	var am, j, s, N, O, c, P, Q, t, R, S, T, U, f int32
	_ = aa
	V = m.G0
	i = V - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if -1 < X {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	P = g + 1
	if P != u {
		b = c
		g = P
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Q {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	f = T
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = t
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = t
		goto a
	}
	T = t
	U = c
	goto f
e:
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		f = s
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		f = s
		goto a
	}
	T = s
	U = j
	goto f
k:
	am = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= am {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[112])))
	aa = m.Env.PyObject_GetOptionalAttr(m, n, Z, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	e = Fn7103(m, k, i+12, -2147483647)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		goto o
	}
	af = m.G1
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+65292)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ac = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ac {
		c = b
		goto b
	}
	j = b
	goto e
d:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = m.Env.PyList_SetSlice(m, d, J, J, e)
	a = m.M
	if al < 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		c = d
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		G = 0
		goto q
	}
	B = 0
	l = B
	C = B
r:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(D+16)))
	*(*int32)(unsafe.Add(a, uint32(ai+l))) = o
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
s:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(D+20)))
	*(*int32)(unsafe.Add(a, uint32(aj+l+4))) = p
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
t:
	q = C + 2
	if g&-2 != q {
		l = l + 8
		C = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	G = q
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = G << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+H)))
	*(*int32)(unsafe.Add(a, uint32(ak+H))) = r
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	d = h
	goto d
}
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, H, b, I, o, p, v, q, J, K, c, h, L, N, O, i int32
	var w, d, P, x, Q, y, R, j, S, T, U, z, A, V, k, e int32
	var f, W, B, X, Y, r, s, t, C, D, Z, l, n, E, F, G int32
	var g int32
	var aa int64
	_, _ = O, U
	u = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	I = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == u {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 125320
	S = m.G15
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, j+124861, b)
	a = m.M
a:
	G = m.G1
	Fn7353(m, G+96274, 301, G+2057)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	e = 0
	if k == e {
		s = e
		t = e
		goto g
	}
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto j
	}
	s = 0
	t = k
g:
	Fn7332(m, t)
	a = m.M
	Fn7332(m, s)
	a = m.M
	C = m.G1
	Fn7353(m, C+96274, 302, C+2057)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		g = e
		goto b
	}
	l = e
	n = D
k:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		g = l
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
	goto b
l:
	V = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	k = V
	goto f
m:
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	P = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if y == 0 {
		goto l
	}
	R = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	k = R
	goto f
d:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	d = i
	goto c
e:
	q = 0
	J = m.G1
	K = Fn7404(m, l3, l1+l2<<2, b+64, q, b+76, l2, o, J+96723, q)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < q {
		goto m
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 96723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125320
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+124861, b+32)
	a = m.M
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
p:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(Z))) = f
	l = r
	n = d
	goto k
j:
	W = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < B {
		goto q
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	r = m.Env.PyList_New(m, int32(1))
	a = m.M
	if r != 0 {
		goto p
	}
	s = f
	t = 0
	goto g
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ae, b, u, af, v, q, w, ag, x, y, r, z, A, B, g int32
	var C, D, o, ah, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ai, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, c, aj, k, Z, aa, f, ab, ac, l, n int32
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ai, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
q:
	if l2 == 5 {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	c = d
a:
	if e != 0 {
		k = e
		goto r
	}
	aj = m.Env.PyImport_ImportModuleLevelObject(m, l0, ae, j, c, int32(0))
	a = m.M
	k = aj
r:
	if c == 0 {
		f = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		f = k
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		l = f
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
s:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto t
	}
	return 0
i:
	if l1 == 0 {
		goto u
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
v:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ag)
	a = m.M
	if x != 0 {
		goto w
	}
	y = 6
x:
	if x == -1 {
		goto y
	}
	r = y
z:
	if r == 0 {
		goto A
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto s
	}
j:
	v = -1
	goto k
u:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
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
		goto B
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah != 0 {
		goto C
	}
	E = 0
D:
	p = E
B:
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
A:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto v
	}
	n = b
	goto d
w:
	y = 0
	goto x
y:
	r = 5
	goto z
C:
	E = -1
	goto D
t:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, G, l, n, p, H, I, d, f, J, K, L, g, q int32
	var c, r, s, N, O, e, t, u, v, h, w, x, i, P, Q, R int32
	var y, z, A, B, j, C, D, E, k int32
	var S int64
	_, _ = L, R
	o = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	G = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+124861, b)
	a = m.M
a:
	E = m.G1
	Fn7921(m, E+104591, 255, E+2740)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = j
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	B = m.G1
	Fn7921(m, B+104591, 256, B+2740)
	a = m.M
	j = 0
	goto g
l:
	if 1073741823 < h {
		goto b
	}
	A = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
m:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
n:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, O, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		goto b
	}
	v = m.Env.PyObject_Hash(m, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == -1 {
		goto l
	}
	if 1073741823 < h {
		goto i
	}
	w = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	x = m.Env.PyLong_FromSsize_t(m, v)
	a = m.M
	if x == 0 {
		goto b
	}
	j = x
	goto g
e:
	if l2 != 1 {
		goto k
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
f:
	H = m.G1
	I = Fn8050(m, l3, l1+l2<<2, b+56, b+52, l2, l, H+105012)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto m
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, f+124861, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
}
func Fn8130(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[118])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn8134(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn8205(m *base.Module) int32 {
	a := m.M
	var o, b, e, p, q, f, g, h, i, r, j, d, s, t, u, v int32
	var w, x, y, k, c, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var l, n int32
	var ar, as, at, au int64
	o = m.G0
	b = o - 208
	m.G0 = b
	e = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	f = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_rotl(ar, int64(32))
	h = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	k = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	as = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = as
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	at = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	au = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = au
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aq
	l = m.Env.PyTuple_FromArray(m, b, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 208
	return n
}
func Fn8302(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[179])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn8310(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, p, I, j, k, q, l, J, K, r, L, s, N, t, n int32
	var O, d, P, Q, R, e, u, v, o, w, S, x, T, y, c, U int32
	var z, V, f, A, B, C, W, D, X, Y, g, Z, aa, ab, h, E int32
	var F, G, i int32
	var ac int64
	_, _ = R, ab
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ac = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+124861, b)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	G = m.G1
	Fn8325(m, G+9457, 898, G+2515)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
e:
	U = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < z {
		goto k
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = z + 1
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	W = m.G5
	if 1073741823 < C {
		i = W
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	X = m.G5
	if D != 0 {
		i = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = m.G5
	i = Y
	goto d
g:
	if l2 != 1 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G52
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < x {
		goto m
	}
	T = m.G52
	*(*int32)(unsafe.Add(a, uint32(T))) = x + 1
m:
	y = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	c = y
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	l = 0
	J = m.G1
	K = Fn8451(m, l3, l1+l2<<2, b+56, l, b+72, l2, j, J+9573, l)
	a = m.M
	if K < l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != 0 {
		n = r
		goto n
	}
	L = m.G52
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < s {
		goto o
	}
	N = m.G52
	*(*int32)(unsafe.Add(a, uint32(N))) = s + 1
o:
	t = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	n = t
n:
	if l2 != 0 {
		c = n
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, d+124861, b+32)
	a = m.M
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	goto h
}
func Fn8524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, p, I, j, k, q, l, J, K, r, L, s, N, t, n int32
	var O, d, P, Q, R, e, u, v, o, w, S, x, T, y, c, U int32
	var z, V, f, A, B, C, W, D, X, Y, g, Z, aa, ab, h, E int32
	var F, G, i int32
	var ac int64
	_, _ = R, ab
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ac = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+124861, b)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	G = m.G1
	Fn8325(m, G+9364, 1630, G+2515)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
e:
	U = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < z {
		goto k
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = z + 1
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	W = m.G5
	if 1073741823 < C {
		i = W
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	X = m.G5
	if D != 0 {
		i = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = m.G5
	i = Y
	goto d
g:
	if l2 != 1 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G52
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < x {
		goto m
	}
	T = m.G52
	*(*int32)(unsafe.Add(a, uint32(T))) = x + 1
m:
	y = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	c = y
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	l = 0
	J = m.G1
	K = Fn8451(m, l3, l1+l2<<2, b+56, l, b+72, l2, j, J+9573, l)
	a = m.M
	if K < l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != 0 {
		n = r
		goto n
	}
	L = m.G52
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < s {
		goto o
	}
	N = m.G52
	*(*int32)(unsafe.Add(a, uint32(N))) = s + 1
o:
	t = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	n = t
n:
	if l2 != 0 {
		c = n
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, d+124861, b+32)
	a = m.M
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	goto h
}
func Fn8529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, p, I, j, k, q, l, J, K, r, L, s, N, t, n int32
	var O, d, P, Q, R, e, u, v, o, w, S, x, T, y, c, U int32
	var z, V, f, A, B, C, W, D, X, Y, g, Z, aa, ab, h, E int32
	var F, G, i int32
	var ac int64
	_, _ = R, ab
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ac = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 27838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, g+124861, b)
	a = m.M
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	G = m.G1
	Fn8325(m, G+27791, 1670, G+2515)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
e:
	U = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < z {
		goto k
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = z + 1
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	W = m.G5
	if 1073741823 < C {
		i = W
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	X = m.G5
	if D != 0 {
		i = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Y = m.G5
	i = Y
	goto d
g:
	if l2 != 1 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G17
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < x {
		goto m
	}
	T = m.G17
	*(*int32)(unsafe.Add(a, uint32(T))) = x + 1
m:
	y = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	c = y
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	l = 0
	J = m.G1
	K = Fn8451(m, l3, l1+l2<<2, b+56, l, b+72, l2, j, J+27838, l)
	a = m.M
	if K < l {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r != 0 {
		n = r
		goto n
	}
	L = m.G17
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < s {
		goto o
	}
	N = m.G17
	*(*int32)(unsafe.Add(a, uint32(N))) = s + 1
o:
	t = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	n = t
n:
	if l2 != 0 {
		c = n
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		c = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 27838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, d+124861, b+32)
	a = m.M
	goto b
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	goto h
}
func Fn9142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, af, o, b, v, ag, w, r, x, ah, y, z, s, A, B, C int32
	var g, D, E, p, ai, F, q, G, H, h, i, I, J, t, K, L int32
	var e, u, j, d, N, aj, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, c, ak, k, aa, ab, f, ac, ad, l, n int32
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[184])))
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
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = e
		goto b
	}
	if l1 == 0 {
		c = u
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, aj, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
q:
	if l2 == 3 {
		c = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
r:
	if l2 == 4 {
		c = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
s:
	if l2 == 5 {
		c = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	c = d
a:
	if e != 0 {
		k = e
		goto t
	}
	ak = m.Env.PyImport_ImportModuleLevelObject(m, l0, af, j, c, l4)
	a = m.M
	k = ak
t:
	if c == 0 {
		f = k
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		f = k
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		l = f
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
u:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		e = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		e = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto v
	}
	return 0
k:
	if l1 == 0 {
		goto w
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
x:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ah)
	a = m.M
	if y != 0 {
		goto y
	}
	z = 6
z:
	if y == -1 {
		goto A
	}
	s = z
B:
	if s == 0 {
		goto C
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto u
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
w:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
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
		goto D
	}
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai != 0 {
		goto E
	}
	F = 0
F:
	q = F
D:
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
C:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto x
	}
	n = b
	goto d
y:
	z = 0
	goto z
A:
	s = 5
	goto B
E:
	F = -1
	goto F
v:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn9155(m, F+6753, 198, F+2093)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn9155(m, C+6753, 206, C+2093)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn9212(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+6780)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 6780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn9237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 20184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn9155(m, F+20157, 232, F+2093)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn9155(m, C+20157, 237, C+2093)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn9212(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+20184)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 20184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn9239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 55172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn9155(m, F+55145, 247, F+2093)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn9155(m, C+55145, 253, C+2093)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn9212(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+55172)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 55172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn9282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 20184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn9155(m, F+20108, 419, F+2093)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn9155(m, C+20108, 424, C+2093)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn9212(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+20184)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 20184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn9284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 14240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn9155(m, F+14204, 434, F+2093)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn9155(m, C+14204, 451, C+2093)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn9212(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+14240)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 14240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn9286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, G, b, H, k, l, p, I, J, e, f, K, L, N, g, q int32
	var d, O, r, P, s, Q, h, R, S, T, t, u, U, c, v, w int32
	var V, W, x, y, n, z, A, B, C, i, D, E, F, j int32
	var X int64
	_, _ = N, T
	o = 0
	G = m.G0
	b = G - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	H = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 55172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, h+124861, b)
	a = m.M
a:
	F = m.G1
	Fn9155(m, F+55094, 460, F+2093)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
g:
	if c == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, W, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		A = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto d
	}
	A = z
l:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if x != 0 {
		i = x
		goto m
	}
j:
	C = m.G1
	Fn9155(m, C+55094, 462, C+2093)
	a = m.M
	i = 0
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		j = i
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	goto c
n:
	U = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = U
	goto g
o:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[186])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto n
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = Q
	goto g
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	d = g
	goto b
f:
	I = m.G1
	J = Fn9212(m, l3, l1+l2<<2, b+56, b+52, l2, k, I+55172)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J < 0 {
		goto o
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 55172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+124861, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn9812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, G, l, n, p, H, I, d, f, J, K, L, g, q int32
	var c, r, s, N, O, e, t, u, v, h, w, x, i, P, Q, R int32
	var y, z, A, B, j, C, D, E, k int32
	var S int64
	_, _ = L, R
	o = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	G = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+124861, b)
	a = m.M
a:
	E = m.G1
	Fn9657(m, E+104862, 1564, E+2429)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = j
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	B = m.G1
	Fn9657(m, B+104862, 1565, B+2429)
	a = m.M
	j = 0
	goto g
l:
	if 1073741823 < h {
		goto b
	}
	A = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
m:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
n:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, O, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		goto b
	}
	v = m.Env.PyObject_Hash(m, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == -1 {
		goto l
	}
	if 1073741823 < h {
		goto i
	}
	w = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	x = m.Env.PyLong_FromSsize_t(m, v)
	a = m.M
	if x == 0 {
		goto b
	}
	j = x
	goto g
e:
	if l2 != 1 {
		goto k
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
f:
	H = m.G1
	I = Fn9762(m, l3, l1+l2<<2, b+56, b+52, l2, l, H+105012)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto m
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, f+124861, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
}
func Fn9829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, G, l, n, p, H, I, d, f, J, K, L, g, q int32
	var c, r, s, N, O, e, t, u, v, h, w, x, i, P, Q, R int32
	var y, z, A, B, j, C, D, E, k int32
	var S int64
	_, _ = L, R
	o = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	G = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+124861, b)
	a = m.M
a:
	E = m.G1
	Fn9657(m, E+104522, 1885, E+2429)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = j
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	B = m.G1
	Fn9657(m, B+104522, 1886, B+2429)
	a = m.M
	j = 0
	goto g
l:
	if 1073741823 < h {
		goto b
	}
	A = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
m:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
n:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, O, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		goto b
	}
	v = m.Env.PyObject_Hash(m, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == -1 {
		goto l
	}
	if 1073741823 < h {
		goto i
	}
	w = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	x = m.Env.PyLong_FromSsize_t(m, v)
	a = m.M
	if x == 0 {
		goto b
	}
	j = x
	goto g
e:
	if l2 != 1 {
		goto k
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
f:
	H = m.G1
	I = Fn9762(m, l3, l1+l2<<2, b+56, b+52, l2, l, H+105012)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto m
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, f+124861, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
}
func Fn9833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, G, l, n, p, H, I, d, f, J, K, L, g, q int32
	var c, r, s, N, O, e, t, u, v, h, w, x, i, P, Q, R int32
	var y, z, A, B, j, C, D, E, k int32
	var S int64
	_, _ = L, R
	o = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	G = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+124861, b)
	a = m.M
a:
	E = m.G1
	Fn9657(m, E+104410, 1933, E+2429)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = j
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	B = m.G1
	Fn9657(m, B+104410, 1934, B+2429)
	a = m.M
	j = 0
	goto g
l:
	if 1073741823 < h {
		goto b
	}
	A = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
m:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
n:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, O, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		goto b
	}
	v = m.Env.PyObject_Hash(m, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == -1 {
		goto l
	}
	if 1073741823 < h {
		goto i
	}
	w = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	x = m.Env.PyLong_FromSsize_t(m, v)
	a = m.M
	if x == 0 {
		goto b
	}
	j = x
	goto g
e:
	if l2 != 1 {
		goto k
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
f:
	H = m.G1
	I = Fn9762(m, l3, l1+l2<<2, b+56, b+52, l2, l, H+105012)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto m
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, f+124861, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
}
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ae, b, u, af, v, q, w, ag, x, y, r, z, A, B, g int32
	var C, D, o, ah, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ai, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, c, aj, k, Z, aa, f, ab, ac, l, n int32
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[193])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ai, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
q:
	if l2 == 5 {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	c = d
a:
	if e != 0 {
		k = e
		goto r
	}
	aj = m.Env.PyImport_ImportModuleLevelObject(m, l0, ae, j, c, int32(0))
	a = m.M
	k = aj
r:
	if c == 0 {
		f = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		f = k
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		l = f
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
s:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto t
	}
	return 0
i:
	if l1 == 0 {
		goto u
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
v:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ag)
	a = m.M
	if x != 0 {
		goto w
	}
	y = 6
x:
	if x == -1 {
		goto y
	}
	r = y
z:
	if r == 0 {
		goto A
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto s
	}
j:
	v = -1
	goto k
u:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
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
		goto B
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah != 0 {
		goto C
	}
	E = 0
D:
	p = E
B:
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
A:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto v
	}
	n = b
	goto d
w:
	y = 0
	goto x
y:
	r = 5
	goto z
C:
	E = -1
	goto D
t:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, G, l, n, p, H, I, d, f, J, K, L, g, q int32
	var c, r, s, N, O, e, t, u, v, h, w, x, i, P, Q, R int32
	var y, z, A, B, j, C, D, E, k int32
	var S int64
	_, _ = L, R
	o = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	G = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+124861, b)
	a = m.M
a:
	E = m.G1
	Fn10282(m, E+104621, 204, E+2765)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = j
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	B = m.G1
	Fn10282(m, B+104621, 205, B+2765)
	a = m.M
	j = 0
	goto g
l:
	if 1073741823 < h {
		goto b
	}
	A = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
m:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
n:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, O, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto h
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		goto b
	}
	v = m.Env.PyObject_Hash(m, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == -1 {
		goto l
	}
	if 1073741823 < h {
		goto i
	}
	w = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	x = m.Env.PyLong_FromSsize_t(m, v)
	a = m.M
	if x == 0 {
		goto b
	}
	j = x
	goto g
e:
	if l2 != 1 {
		goto k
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
f:
	H = m.G1
	I = Fn10416(m, l3, l1+l2<<2, b+56, b+52, l2, l, H+105012)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto m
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 105012
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125320
	J = m.G15
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, f+124861, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
}
func Fn10493(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[196])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn10497(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn11016(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[197])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn10902(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn11229(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[198])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn11241(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn11360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, l, ab, n, o, h, b, A, j, B, ac, ad, ae, C, af, ag int32
	var D, E, p, ah, F, G, c, t, i, ai, aj, H, ak, u, I, v int32
	var J, K, w, x, L, N, al, am, an, O, P, Q, R, q, S, T int32
	var k, ao, ap, U, V, d, aq, y, ar, z, W, X, r, e, f, g int32
	var as, Y, s, Z int32
	_ = ae
	aa = m.G0
	l = aa - 16
	m.G0 = l
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		Z = 0
		goto i
	}
	n = 0
	if l2 == n {
		e = n
		f = n
		g = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = 0
	b = m.Env.PyList_New(m, h)
	a = m.M
	if b != 0 {
		goto j
	}
	A = 0
	e = A
	f = h
	g = A
a:
	Fn11215(m, e)
	a = m.M
	Fn11215(m, g)
	a = m.M
	Fn11215(m, f)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if as == 0 {
		goto k
	}
	Y = m.G1
	Fn11358(m)
	a = m.M
	Fn11235(m, Y+35888, 87, Y+1772)
	a = m.M
k:
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11249(m, l0)
	a = m.M
	Z = s
i:
	m.G0 = l + 16
	return Z
j:
	j = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if j == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = B + 117444
		ac = m.G41
		ad = *(*int32)(unsafe.Add(a, uint32(ac)))
		ae = m.Env.PyErr_Format(m, ad, B+9038, l)
		a = m.M
		e = b
		f = h
		g = 0
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af = m.G14
	if C == af {
		goto l
	}
	ag = m.G13
	if C != ag {
		goto m
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		E = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	E = 0
n:
	G = 0
	c = j
	t = E
o:
	i = G
p:
	if t != 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G14
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != aj {
		goto r
	}
	if H <= i {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(ak+i<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto f
	}
	x = u
g:
	Q = i + 1
	R = x
s:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	if q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ap = m.G27
	if ao != ap {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	d = k
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq <= y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ar+y<<2))) = d
	r = 0
e:
	if r == 0 {
		i = Q
		goto p
	}
	e = b
	f = d
	g = c
	goto a
m:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p == 0 {
		e = b
		f = h
		g = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	if F == 0 {
		e = b
		f = h
		g = p
		goto a
	}
	G = -1
	c = p
	t = F
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		s = b
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		s = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = b
	goto c
q:
	L = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if L != 0 {
		Q = i
		R = L
		goto s
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	al = m.G25
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn11262(m, N, am)
	a = m.M
	if an == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto g
r:
	if H <= i {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto g
	}
	K = J
	w = v
	goto f
t:
	V = m.Env.PyObject_Str(m, k)
	a = m.M
	if V == 0 {
		e = b
		f = h
		g = c
		goto a
	}
	d = V
	goto h
u:
	z = m.Env.PyList_Append(m, b, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		r = z
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		r = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = z
	goto e
}
func Fn11538(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[199])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn11533(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn11780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ae, b, u, af, v, q, w, ag, x, y, r, z, A, B, g int32
	var C, D, o, ah, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ai, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, c, aj, k, Z, aa, f, ab, ac, l, n int32
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[200])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ai, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
q:
	if l2 == 5 {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	c = d
a:
	if e != 0 {
		k = e
		goto r
	}
	aj = m.Env.PyImport_ImportModuleLevelObject(m, l0, ae, j, c, int32(0))
	a = m.M
	k = aj
r:
	if c == 0 {
		f = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		f = k
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		l = f
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
s:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto t
	}
	return 0
i:
	if l1 == 0 {
		goto u
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
v:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ag)
	a = m.M
	if x != 0 {
		goto w
	}
	y = 6
x:
	if x == -1 {
		goto y
	}
	r = y
z:
	if r == 0 {
		goto A
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto s
	}
j:
	v = -1
	goto k
u:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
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
		goto B
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah != 0 {
		goto C
	}
	E = 0
D:
	p = E
B:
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
A:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto v
	}
	n = b
	goto d
w:
	y = 0
	goto x
y:
	r = 5
	goto z
C:
	E = -1
	goto D
t:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
