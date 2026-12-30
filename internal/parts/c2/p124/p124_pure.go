//go:build !arm64 && !amd64

package p124

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p123"
	"unsafe"
)

func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, I, b, J, j, k, r, l, K, L, c, f, N, O, P, g int32
	var s, e, Q, t, R, u, S, h, T, U, V, v, w, W, d, n int32
	var x, y, z, A, o, B, C, D, E, i, F, G, H, p int32
	var X int64
	_, _ = P, V
	q = 0
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	J = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == q {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104795
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+104387, b)
	a = m.M
a:
	H = m.G1
	Fn225(m, H+83642, 63, H+2828)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
f:
	n = 0
	if d == n {
		o = n
		goto g
	}
	x = m.Env.PyObject_Size(m, d)
	a = m.M
	if x != -1 {
		goto l
	}
	o = d
g:
	Fn206(m, o)
	a = m.M
	B = m.G1
	Fn225(m, B+83642, 64, B+2828)
	a = m.M
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == C {
		p = n
		goto e
	}
	E = C
	i = D
m:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	p = E
	goto e
n:
	W = m.Env.PyObject_GetAttr(m, e, t)
	a = m.M
	d = W
	goto f
o:
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	Q = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if u == 0 {
		goto n
	}
	S = m.T0[u].(func(*base.Module, int32, int32) int32)(m, e, t)
	a = m.M
	d = S
	goto f
c:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	e = g
	goto b
d:
	l = 0
	K = m.G1
	L = Fn351(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, K+83929, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L < l {
		goto o
	}
	if l2 != 0 {
		e = c
		goto b
	}
	if c != 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, f+104387, b+32)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
l:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	A = m.Env.PyLong_FromSsize_t(m, x)
	a = m.M
	if A != 0 {
		E = A
		i = e
		goto m
	}
	o = 0
	goto g
}
func Fn423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, U, b, V, t, u, y, v, W, X, f, j, Y, Z, aa, k int32
	var z, c, ab, ac, A, ad, ae, l, af, ag, ah, B, C, n, D, ai int32
	var d, w, aj, E, F, ak, al, e, G, am, H, an, I, ao, ap, g int32
	var J, K, aq, ar, o, L, N, O, P, p, q, r, Q, h, s, R int32
	var S, T, i int32
	var as int64
	_, _ = aa, ah
	x = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	V = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == x {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 3536
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	af = m.G13
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+104387, b)
	a = m.M
a:
	T = m.G1
	Fn225(m, T+3519, 328, T+2828)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = h
	goto b
d:
	Fn206(m, q)
	a = m.M
	Fn206(m, p)
	a = m.M
	Fn206(m, r)
	a = m.M
	Q = m.G1
	Fn225(m, Q+3519, 331, Q+2828)
	a = m.M
	h = 0
	goto c
e:
	aj = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	F = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if F == 0 {
		goto m
	}
	ak = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	e = ak
n:
	G = 0
	if e != 0 {
		goto o
	}
	p = 0
	q = d
	r = G
	goto d
p:
	n = 0
	D = m.Env.PyObject_Str(m, c)
	a = m.M
	if D == n {
		p = n
		q = n
		r = n
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = D
	w = ai
	goto e
q:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G25
	if ab != ac {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = m.G25
	if 1073741823 < A {
		d = c
		w = ad
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	ae = m.G25
	d = c
	w = ae
	goto e
g:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto f
h:
	v = 0
	W = m.G1
	X = Fn351(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, W+3536, v)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < v {
		goto q
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 3536
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+104387, b+32)
	a = m.M
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto h
m:
	al = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	e = al
	goto n
o:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if I == 0 {
		goto t
	}
	ao = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	g = ao
u:
	if g != 0 {
		goto v
	}
	p = e
	q = d
	r = G
	goto d
t:
	ap = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	g = ap
	goto u
v:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	o = m.Env.PyUnicode_Replace(m, d, g, ar, int32(-1))
	a = m.M
	if o == 0 {
		p = 0
		q = d
		r = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		h = o
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	goto c
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, o, p, u, q, T, U, f, j, V, W, X, k int32
	var v, e, w, Y, r, Z, g, x, l, aa, ab, ac, y, z, A, ad int32
	var ae, af, B, d, ag, C, ah, D, ai, aj, c, n, E, F, ak, al int32
	var G, H, s, I, J, K, L, N, h, O, P, Q, i int32
	var am int64
	_, _ = X, ac
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == t {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104387, b)
	a = m.M
a:
	Q = m.G1
	Fn225(m, Q+5384, 896, Q+2828)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if e == 0 {
		i = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		i = h
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
	goto c
b:
	N = m.G1
	Fn225(m, N+5384, 900, N+2828)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if D == 0 {
		goto m
	}
	ai = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = ai
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto o
	}
	if 1073741823 < n {
		goto j
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		J = s
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if G == 0 {
		goto b
	}
	h = G
	goto i
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto s
	}
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn244(m, r)
	a = m.M
	if B == 0 {
		goto b
	}
	d = B
	goto e
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	w = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, Y, r, Z)
	a = m.M
	if g == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	e = k
	goto d
h:
	q = 0
	T = m.G1
	U = Fn351(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+5397, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < q {
		goto t
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 5397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+104387, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
m:
	aj = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = aj
	goto n
o:
	if 1073741823 < n {
		goto b
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, o, p, u, q, T, U, f, j, V, W, X, k int32
	var v, e, w, Y, r, Z, g, x, l, aa, ab, ac, y, z, A, ad int32
	var ae, af, B, d, ag, C, ah, D, ai, aj, c, n, E, F, ak, al int32
	var G, H, s, I, J, K, L, N, h, O, P, Q, i int32
	var am int64
	_, _ = X, ac
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == t {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 41395
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104387, b)
	a = m.M
a:
	Q = m.G1
	Fn225(m, Q+41382, 902, Q+2828)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if e == 0 {
		i = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		i = h
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
	goto c
b:
	N = m.G1
	Fn225(m, N+41382, 906, N+2828)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if D == 0 {
		goto m
	}
	ai = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = ai
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto o
	}
	if 1073741823 < n {
		goto j
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		J = s
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if G == 0 {
		goto b
	}
	h = G
	goto i
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto s
	}
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn244(m, r)
	a = m.M
	if B == 0 {
		goto b
	}
	d = B
	goto e
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	w = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, Y, r, Z)
	a = m.M
	if g == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	e = k
	goto d
h:
	q = 0
	T = m.G1
	U = Fn351(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+41395, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < q {
		goto t
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 41395
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+104387, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
m:
	aj = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = aj
	goto n
o:
	if 1073741823 < n {
		goto b
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, R, b, S, o, p, u, q, T, U, f, j, V, W, X, k int32
	var v, e, w, Y, r, Z, g, x, l, aa, ab, ac, y, z, A, ad int32
	var ae, af, B, d, ag, C, ah, D, ai, aj, c, n, E, F, ak, al int32
	var G, H, s, I, J, K, L, N, h, O, P, Q, i int32
	var am int64
	_, _ = X, ac
	t = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	S = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == t {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37709
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+104387, b)
	a = m.M
a:
	Q = m.G1
	Fn225(m, Q+37696, 908, Q+2828)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if e == 0 {
		i = h
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		i = h
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
	goto c
b:
	N = m.G1
	Fn225(m, N+37696, 912, N+2828)
	a = m.M
	h = 0
	goto i
e:
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if D == 0 {
		goto m
	}
	ai = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = ai
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto o
	}
	if 1073741823 < n {
		goto j
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, al, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		J = s
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	J = I
q:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if G == 0 {
		goto b
	}
	h = G
	goto i
r:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto s
	}
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_GivenExceptionMatches(m, A, ae)
	a = m.M
	if af == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	B = Fn244(m, r)
	a = m.M
	if B == 0 {
		goto b
	}
	d = B
	goto e
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	w = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	r = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[6])))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, Y, r, Z)
	a = m.M
	if g == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	e = k
	goto d
h:
	q = 0
	T = m.G1
	U = Fn351(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, T+37709, q)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < q {
		goto t
	}
	if l2 != 0 {
		e = f
		goto d
	}
	if f != 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 37709
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+104387, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
m:
	aj = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = aj
	goto n
o:
	if 1073741823 < n {
		goto b
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn702(m, S+7173, 48, S+1578)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 7199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn785(m, l3, y, b+56, t, b+72, l2, g, aa+7199, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn785(m, l3, y, b+56, q, b+72, l2, g, V+7199, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 4291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn702(m, S+4265, 49, S+1578)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 4291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn785(m, l3, y, b+56, t, b+72, l2, g, aa+4291, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn785(m, l3, y, b+56, q, b+72, l2, g, V+4291, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 48646
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn702(m, S+48620, 50, S+1578)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn785(m, l3, y, b+56, t, b+72, l2, g, aa+48646, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn785(m, l3, y, b+56, q, b+72, l2, g, V+48646, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, f, y, n, z, o, A, p, V, W, q, B, r int32
	var C, g, X, Y, Z, s, aa, ab, D, t, u, E, ac, F, G, v int32
	var c, d, ad, ae, af, ag, H, ah, ai, w, I, h, J, K, i, L int32
	var N, e, j, aj, ak, al, k, O, P, l, Q, R, S int32
	var am int64
	_, _ = Z, al
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 82725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, g+104387, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	S = m.G1
	Fn702(m, S+82697, 423, S+1578)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 82725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 21106
	aj = m.G13
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G9
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = 0
	Fn735(m, ai, w, w)
	a = m.M
	I = m.G1
	Fn702(m, I+82697, 429, I+1578)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == w {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	E = D
q:
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if ac == 0 {
		e = t
		goto a
	}
	F = t + 1
	G = E + -1
	if G != 0 {
		t = F
		u = u + 4
		E = G
		goto q
	}
	v = F
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	s = 0
	aa = m.G1
	ab = Fn785(m, l3, y, b+56, s, b+72, l2, f, aa+82725, s)
	a = m.M
	if ab < s {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	p = 0
	V = m.G1
	W = Fn785(m, l3, y, b+56, p, b+72, l2, f, V+82725, p)
	a = m.M
	if W < p {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn1012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, e, ah, t, u, ai, v, w, aj, ak, al, x int32
	var am, y, z, an, ao, A, ap, aq, B, C, ar, D, as, E, at, F int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b int32
	var aF, aG, G, f, aH, H, g, aI float64
	_, _ = af, aC
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G23
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G23
	if d != K {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aF, aG))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ag = m.G24
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G24
	if e != ah {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ai * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G24
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G23
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aH, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G34
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G34
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G34
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104640, c)
	a = m.M
	b = 0
	goto a
f:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aI))
	a = m.M
	b = aE
	goto a
k:
	aD = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aD
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	ar = m.G34
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G34
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G34
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G34
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104640, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G23
	if e != ao {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(ap * (1 - A&3))
	goto f
h:
	am = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	an = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = an
	goto a
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto u
	}
	b = l0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = m.Env.PyLong_FromSsize_t(m, aj*(1-t&3)-v)
	a = m.M
	b = ak
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
t:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn886(m, Q+56413, 636, Q+2447)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn978(m, l3, w, b+56, b+72, l2, g, Y+56429)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn978(m, l3, w, b+56, b+72, l2, g, T+56429)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, P, b, Q, o, p, r, R, S, e, h, T, U, V, i, s int32
	var c, t, u, W, X, d, v, w, x, j, Y, Z, aa, y, z, ab int32
	var ac, A, k, B, ad, ae, af, C, l, D, E, ag, F, G, H, I int32
	var g, J, K, f, L, N, O, n int32
	var ah int64
	_, _ = V, aa
	q = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	Q = m.G1
	ah = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104795
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+104387, b)
	a = m.M
a:
	O = m.G1
	Fn886(m, O+5011, 1606, O+2447)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
b:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		n = f
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = f
	goto e
n:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G37
	if ab != ac {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A <= k {
		goto h
	}
	if k <= A>>1 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ad+k<<2))) = d
c:
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		g = G
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	g = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		f = g
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
	goto b
q:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, X, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d != 0 {
		goto n
	}
	x = m.G1
	Fn886(m, x+5011, 1607, x+2447)
	a = m.M
	f = 0
	goto b
f:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto d
g:
	R = m.G1
	S = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, o, R+5029)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S < 0 {
		goto q
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	T = m.G13
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+104387, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
k:
	F = m.G1
	Fn886(m, F+5011, 1608, F+2447)
	a = m.M
	g = 0
	goto i
h:
	ag = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= ag {
		goto c
	}
	goto k
o:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	C = 0
	l = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483646), C)
	a = m.M
	if l == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, U, b, V, s, t, w, W, X, e, k, Y, Z, aa, l, x int32
	var c, ab, y, ac, z, ad, n, ae, af, ag, A, B, ah, f, g, d int32
	var C, D, ai, aj, E, o, F, ak, G, al, am, an, u, p, H, I int32
	var J, K, L, N, O, q, r, P, Q, h, i, R, S, T, j int32
	var ao int64
	_, _ = aa, ag
	v = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	V = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 35129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	ae = m.G13
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+104387, b)
	a = m.M
a:
	T = m.G1
	Fn886(m, T+35111, 1746, T+2447)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
h:
	g = 0
	if f == g {
		q = g
		r = g
		goto d
	}
	d = Fn896(m, f, -1, 1)
	a = m.M
	if d != 0 {
		goto o
	}
	q = 0
	r = f
d:
	Fn871(m, r)
	a = m.M
	Fn871(m, q)
	a = m.M
	P = m.G1
	Fn886(m, P+35111, 1747, P+2447)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		j = g
		goto c
	}
	h = Q
	i = g
i:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		j = i
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = i
	goto c
p:
	ah = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	f = ah
	goto h
q:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	ab = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[20])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if z == 0 {
		goto p
	}
	ad = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	f = ad
	goto h
f:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto e
g:
	W = m.G1
	X = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, s, W+35129)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto q
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 35129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	Y = m.G13
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+104387, b+32)
	a = m.M
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G37
	if ai != aj {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= o {
		goto k
	}
	if o <= E>>1 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ak+o<<2))) = d
b:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		h = c
		i = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	h = c
	i = O
	goto i
t:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = 0
	p = m.Env.PyObject_VectorcallMethod(m, an, b+56, int32(-2147483646), u)
	a = m.M
	if p == u {
		q = d
		r = u
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	G = 0
	al = m.Env.PyList_Append(m, c, d)
	a = m.M
	if al < G {
		q = d
		r = G
		goto d
	}
	goto b
	goto b
}
func Fn1499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, e, l, s, af, ag, ah, t, u, h, v, w, x, ai, o, aj int32
	var i, y, z, ak, al, am, A, b, an, B, ao, ap, aq, c, p, ar int32
	var C, as, at, D, au, av, aw, ax, E, j, F, G, ay, az, q, r int32
	var H, I, J, K, k, L, g, N, O, P, Q, R, S, T, U, d int32
	var V, W, X, Y, Z, n, aa, ab, ac, ad, f int32
	_ = aq
	ae = m.G0
	e = ae - 16
	m.G0 = e
	if l2 == 0 {
		goto e
	}
	l = 0
	s = m.Env.PyDict_Size(m, l2)
	a = m.M
	if s < l {
		f = l
		goto a
	}
	if s == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if ag&4 != 0 {
		goto n
	}
	ah = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if ah == 0 {
		f = l
		goto a
	}
n:
	t = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if t == 0 {
		f = l
		goto a
	}
	h = t
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
p:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ai, o, aj)
	a = m.M
	if i == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		b = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	b = i
f:
	an = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if an != 0 {
		goto r
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 58176
	ao = m.G14
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, B+50000, e)
	a = m.M
	d = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	Z = m.G1
	Fn1429(m, Z+33579, 82, Z+2519)
	a = m.M
	n = 0
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		f = n
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = n
a:
	m.G0 = e + 16
	return f
e:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		h = u
		goto o
	}
	f = 0
	goto a
q:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto t
	}
	ak = m.G17
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_GivenExceptionMatches(m, z, al)
	a = m.M
	if am == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	A = Fn1431(m, o)
	a = m.M
	if A == 0 {
		goto b
	}
	b = A
	goto f
r:
	c = m.Env.PyDict_Copy(m, h)
	a = m.M
	if c == 0 {
		d = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	if C == 0 {
		goto u
	}
	as = m.G1
	at = m.Env.Py_EnterRecursiveCall(m, as+8445)
	a = m.M
	if at != 0 {
		d = c
		goto c
	}
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, p, l1, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if D != 0 {
		j = D
		goto i
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au != 0 {
		d = c
		goto c
	}
	av = m.G1
	aw = m.G18
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+40250)
	a = m.M
	d = c
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = m.G22
	if ay == az {
		goto v
	}
	k = b
	L = e + 12
	g = 0
	N = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	O = Fn1422(m, k, L, N)
	a = m.M
	if g == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if O != 0 {
		n = O
		goto s
	}
	goto b
u:
	E = m.Env.PyObject_Call(m, p, l1, c)
	a = m.M
	if E == 0 {
		d = c
		goto c
	}
	j = E
	goto i
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
y:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	k = q
	L = e + 8
	g = r
	N = 2
	goto w
}
func Fn1639(m *base.Module) int32 {
	a := m.M
	var E, b, o, e, f, F, G, H, I, J, K, L, N, O, p, d int32
	var P, Q, R, q, r, S, T, U, V, W, X, Y, s, i, Z, aa int32
	var ab, ac, ad, t, g, ae, af, ag, ah, ai, aj, ak, al, am, u, c int32
	var an, ao, ap, aq, ar, as, v, at, au, av, aw, ax, ay, az, aA, aB int32
	var w, j, aC, aD, aE, aF, aG, x, h, aH, aI, aJ, aK, aL, aM, y int32
	var z, A, l, B, n, C, D, k int32
	var aN, aO int64
	E = m.G0
	b = E - 96
	m.G0 = b
	o = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		k = o
		goto b
	}
	f = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	p = Fn1654(m, b+28, b+32, L, N, O, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	aN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aN
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	aO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(aO, int64(32))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	s = Fn1654(m, b+24, b+32, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	t = Fn1654(m, b+20, b+32, ab, ac, ad, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	u = Fn1654(m, b+16, b+32, ak, al, am, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))) = u
	if u == 0 {
		goto a
	}
	c = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	w = Fn1654(m, b+12, b+32, az, aA, aB, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	x = Fn1654(m, b+8, b+32, aE, aF, aG, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	y = Fn1654(m, b+4, b+32, aK, aL, aM, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = y
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		k = 0
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	l = 0
	if A == l {
		D = l
		goto c
	}
	k = l
b:
	m.G0 = b + 96
	return k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = D
	goto b
a:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		k = o
		goto b
	}
	n = -1
	C = B + n
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		k = n
		goto b
	}
	D = n
	goto c
}
func Fn1696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, j, ak, D, al, E, F, c, am, s, an, G, e, ao, t int32
	var H, ap, h, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, k, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, d, aB, B, aC int32
	var ac, l, ad, ae, n, C, af, r, ag, ah, ai, i int32
	var f, g int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 0 {
		goto j
	}
i:
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 64 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+798372+F<<2)+996))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	am = m.Env.PyObject_Init(m, c, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	i = c
a:
	m.G0 = b + 32
	return i
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e <= 536870910-j {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	i = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		i = s
		goto a
	}
	i = G
	goto a
k:
	t = e + j
	if t < 6 {
		h = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		h = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	i = 0
	goto a
e:
	if e < 1 {
		goto f
	}
	I = e & 3
	if uint32(e) < 4 {
		O = 0
		goto l
	}
	J = 0
	o = J
	K = J
m:
	p = h + o
	q = l1 + o
	L = 16
	aq = *(*int32)(unsafe.Add(a, uint32(q+L)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	N = 4
	ar = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*int32)(unsafe.Add(a, uint32(p+N))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*int32)(unsafe.Add(a, uint32(p+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = at
	u = K + N
	if e&2147483644 != u {
		o = o + L
		K = u
		goto m
	}
	if I == 0 {
		goto f
	}
	O = u
l:
	P = O << 2
	v = h + P
	w = P + l1 + 16
	Q = I
n:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	R = 4
	S = Q + -1
	if S != 0 {
		v = v + R
		w = w + R
		Q = S
		goto n
	}
f:
	k = m.Env.PyTuple_New(m, j)
	a = m.M
	if k != 0 {
		goto o
	}
	n = 0
b:
	if j < 1 {
		goto p
	}
	C = h + e<<2
	af = e
q:
	r = *(*int32)(unsafe.Add(a, uint32(C)))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	ai = af + 1
	if ai < t {
		C = C + 4
		af = ai
		goto q
	}
p:
	if h == b {
		i = n
		goto a
	}
	m.Env.PyMem_Free(m, h)
	a = m.M
	i = n
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = k + 16
	y = h + e<<2
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		V = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = aw
t:
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		X = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = ax
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	Y = 4
	ay = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ay != 0 {
		x = x + Y
		y = y + Y
		goto s
	}
r:
	az = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 64 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[79]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+798372+ab<<2)+996))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	aB = m.Env.PyObject_Init(m, d, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	l = d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		n = l
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = l
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		l = B
		goto h
	}
	l = ac
	goto h
}
func Fn1763(m *base.Module) int32 {
	a := m.M
	var B, b, l, C, n, D, o, E, F, G, H, I, J, e, K, p int32
	var L, q, N, O, P, Q, R, S, f, T, r, U, s, V, W, X int32
	var Y, Z, aa, g, ab, t, ac, u, ad, ae, af, ag, ah, ai, h, aj int32
	var v, ak, w, al, am, an, ao, ap, aq, i, ar, x, as, y, at, au int32
	var av, aw, ax, ay, j, az, z, aA, A, aB, aC, aD, aE, aF, aG, c int32
	var k, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, I, L, R, U, Z, ac, ah, ak, ap, as, ax, aA, aF
	B = m.G0
	b = B - 112
	m.G0 = b
	l = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	D = m.Env.PyObject_GetOptionalAttr(m, C, n, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))) = o
		K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
		p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
		L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+108)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+108))
		if q != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))) = q
			T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
			U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+108)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+108))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = s
				ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
				ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+108)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+108))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88]))) = u
					aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
					ak = m.Env.PyObject_GetOptionalAttr(m, aj, v, b+108)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+108))
					if w != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))) = w
						ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
						x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
						as = m.Env.PyObject_GetOptionalAttr(m, ar, x, b+108)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+108))
						if y != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))) = y
							az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
							z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
							aA = m.Env.PyObject_GetOptionalAttr(m, az, z, b+108)
							a = m.M
							A = *(*int32)(unsafe.Add(a, uint32(b)+108))
							if A != 0 {
								c = m.G1
								k = m.G10
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = A
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = c + 801152
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = c + 800968
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = c + 800868
								d = 0
							} else {
								aB = m.Env.PyErr_Occurred(m)
								a = m.M
								if aB != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
									aC = m.G1
									aD = m.G14
									aE = *(*int32)(unsafe.Add(a, uint32(aD)))
									aF = m.Env.PyErr_Format(m, aE, aC+56908, b+96)
									a = m.M
								}
								aG = m.G1
								*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[97]))) = 0
								d = -1
							}
						} else {
							at = m.Env.PyErr_Occurred(m)
							a = m.M
							if at != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								au = m.G1
								av = m.G14
								aw = *(*int32)(unsafe.Add(a, uint32(av)))
								ax = m.Env.PyErr_Format(m, aw, au+56908, b+80)
								a = m.M
							}
							ay = m.G1
							*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92]))) = 0
							d = -1
						}
					} else {
						al = m.Env.PyErr_Occurred(m)
						a = m.M
						if al != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							am = m.G1
							an = m.G14
							ao = *(*int32)(unsafe.Add(a, uint32(an)))
							ap = m.Env.PyErr_Format(m, ao, am+56908, b+64)
							a = m.M
						}
						aq = m.G1
						*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[90]))) = 0
						d = -1
					}
				} else {
					ad = m.Env.PyErr_Occurred(m)
					a = m.M
					if ad != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						ae = m.G1
						af = m.G14
						ag = *(*int32)(unsafe.Add(a, uint32(af)))
						ah = m.Env.PyErr_Format(m, ag, ae+56908, b+48)
						a = m.M
					}
					ai = m.G1
					*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[88]))) = 0
					d = -1
				}
			} else {
				V = m.Env.PyErr_Occurred(m)
				a = m.M
				if V != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					W = m.G1
					X = m.G14
					Y = *(*int32)(unsafe.Add(a, uint32(X)))
					Z = m.Env.PyErr_Format(m, Y, W+56908, b+32)
					a = m.M
				}
				aa = m.G1
				*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[86]))) = 0
				d = -1
			}
		} else {
			N = m.Env.PyErr_Occurred(m)
			a = m.M
			if N != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
				O = m.G1
				P = m.G14
				Q = *(*int32)(unsafe.Add(a, uint32(P)))
				R = m.Env.PyErr_Format(m, Q, O+56908, b+16)
				a = m.M
			}
			S = m.G1
			*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[84]))) = 0
			d = -1
		}
	} else {
		E = m.Env.PyErr_Occurred(m)
		a = m.M
		if E != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			F = m.G1
			G = m.G14
			H = *(*int32)(unsafe.Add(a, uint32(G)))
			I = m.Env.PyErr_Format(m, H, F+56908, b)
			a = m.M
		}
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82]))) = 0
		d = -1
	}
	m.G0 = b + 112
	return d
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 45918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn2077(m, Q+45865, 41, Q+2055)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 45918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn2118(m, l3, w, b+56, b+72, l2, g, Y+45918)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn2118(m, l3, w, b+56, b+72, l2, g, T+45918)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn2077(m, Q+46009, 44, Q+2055)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 46062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn2118(m, l3, w, b+56, b+72, l2, g, Y+46062)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn2118(m, l3, w, b+56, b+72, l2, g, T+46062)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 45986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn2077(m, Q+45933, 47, Q+2055)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 45986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn2118(m, l3, w, b+56, b+72, l2, g, Y+45986)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn2118(m, l3, w, b+56, b+72, l2, g, T+45986)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, z, o, an, ao, ap, f, q, aq, ar, as, at, r, g, s int32
	var t, A, au, av, aw, B, C, D, E, F, h, G, ax, u, ay, k int32
	var H, I, az, aA, aB, J, d, aC, aD, v, w, K, L, N, O, l int32
	var P, Q, i, R, e, S, T, U, V, aE, aF, x, y, W, X, Y int32
	var Z, j, n, aa, ab, ac, ad, ae, af, ag, ah, p, ai, aj, ak, al int32
	var c int32
	_ = ap
	am = m.G0
	b = am - 32
	m.G0 = b
	if l2 < 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59183
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+104387, b)
	a = m.M
	c = z
a:
	m.G0 = b + 32
	return c
m:
	if l3 == 0 {
		goto f
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < f {
		c = f
		goto a
	}
	if q == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ar&4 != 0 {
		r = q
		goto n
	}
	as = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if as == 0 {
		c = f
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = at
n:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		c = f
		goto a
	}
	if r < 1 {
		h = g
		goto b
	}
	s = l1 + l2<<2
	t = l3 + 16
	A = r
o:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = m.Env.PyDict_SetItem(m, g, au, av)
	a = m.M
	if aw <= -1 {
		goto p
	}
	B = 4
	C = A + -1
	if C == 0 {
		h = g
		goto b
	}
	s = s + B
	t = t + B
	A = C
	goto o
g:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c = ak
	goto a
b:
	G = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[103])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ax, u, ay)
	a = m.M
	if k == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	d = k
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G22
	if aC == aD {
		goto r
	}
	l = d
	P = b + 28
	Q = -2147483648
	i = 0
s:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn2168(m, l, P, Q)
	a = m.M
	if i == R {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if e == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = m.G22
	if aE == aF {
		goto t
	}
	j = 0
	n = e
	aa = -2147483647
	ab = b + 28
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ac = Fn2168(m, n, ab, aa)
	a = m.M
	if j == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if ac != 0 {
		p = ac
		goto v
	}
d:
	ah = m.G1
	Fn2171(m, ah+59156, 92, ah+1602)
	a = m.M
	p = 0
v:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		c = p
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		c = p
		goto a
	}
	ak = p
	al = h
	goto g
f:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		h = F
		goto b
	}
	c = 0
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		c = f
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E == 0 {
		ak = f
		al = g
		goto g
	}
	c = f
	goto a
q:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto w
	}
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, I, aA)
	a = m.M
	if aB == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	J = Fn2174(m, u)
	a = m.M
	if J == 0 {
		goto d
	}
	d = J
	goto h
r:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
x:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
y:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	l = v
	P = b + 24
	Q = 1
	i = w
	goto s
t:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
z:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
A:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	j = y
	n = x
	aa = 2
	ab = b + 24
	goto u
}
func Fn2802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 17129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn2460(m, Q+17078, 1112, Q+2690)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 17129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn2662(m, l3, w, b+56, b+72, l2, g, Y+17129)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn2662(m, l3, w, b+56, b+72, l2, g, T+17129)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2988(m *base.Module) int32 {
	a := m.M
	var V, b, i, W, j, k, X, l, e, Y, Z, n, o, aa, p, f int32
	var ab, ac, q, c, ad, ae, af, ag, r, s, ah, t, u, ai, v, w int32
	var aj, x, d, ak, al, am, y, z, an, A, g, ao, ap, B, C, aq int32
	var D, h, ar, as, E, F, at, G, H, au, I, J, av, K, L, aw int32
	var N, O, ax, P, Q, ay, R, S, az, T, U int32
	V = m.G0
	b = V - 16
	m.G0 = b
	i = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))) = q
	if q == 0 {
		goto a
	}
	c = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	r = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135]))) = A
	if A == 0 {
		goto a
	}
	g = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140]))) = D
	if D == 0 {
		goto a
	}
	h = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[147]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[149]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[151]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[155]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[157]))) = T
	if T != 0 {
		U = 0
		goto b
	}
a:
	U = -1
b:
	m.G0 = b + 16
	return U
}
func Fn3846(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, h, G, H, I, J, K, L, N, r, i, O, P int32
	var Q, R, S, T, s, d, U, V, W, X, Y, Z, aa, ab, t, e int32
	var ac, ad, ae, af, ag, ah, ai, aj, u, f, ak, al, am, an, ao, ap int32
	var aq, ar, v, k, as, at, au, av, aw, w, j, ax, ay, az, aA, aB int32
	var aC, x, l, aD, aE, aF, aG, aH, y, g, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, z, A, B, o, C, p, D, E, n int32
	F = m.G0
	b = F - 64
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	h = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	r = Fn3860(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	s = Fn3860(m, b+40, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	t = Fn3860(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	u = Fn3860(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	v = Fn3860(m, b+28, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	w = Fn3860(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	x = Fn3860(m, b+20, b+48, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	y = Fn3860(m, b+16, b+48, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	z = Fn3860(m, b+12, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 64
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 47313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn4108(m, S+47287, 307, S+1242)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn4159(m, l3, y, b+56, t, b+72, l2, g, aa+47313, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn4159(m, l3, y, b+56, q, b+72, l2, g, V+47313, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn4215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, B, aa, j, C, q, D, r, E, s, ab, ac, t, F, u int32
	var G, k, ad, ae, af, v, ag, ah, H, w, x, I, ai, J, K, y int32
	var f, g, aj, ak, al, am, L, an, d, c, N, O, P, z, A, l int32
	var Q, R, e, S, T, h, n, ao, ap, aq, o, U, V, p, W, X int32
	var Y, i int32
	var ar int64
	_, _ = af, aq
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ar = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 50136
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	Y = m.G1
	Fn4108(m, Y+50110, 373, Y+1242)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 50136
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b+32)
	a = m.M
	goto b
o:
	h = f + 2
	goto a
p:
	h = f + 3
	goto a
e:
	an = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == c {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N < 1073741824 {
		P = N
		z = c
		goto j
	}
	A = c
r:
	if c == 0 {
		e = A
		goto g
	}
	l = A
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = l
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
g:
	if d == 0 {
		i = e
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		i = e
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto d
k:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto t
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
u:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if ai == 0 {
		h = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto u
	}
	y = J
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = y
	g = b + 72 + y<<2
v:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == 0 {
		h = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ak != 0 {
		goto w
	}
	h = f + 1
	goto a
l:
	v = 0
	ag = m.G1
	ah = Fn4159(m, l3, C, b+56, v, b+72, l2, j, ag+50136, v)
	a = m.M
	if ah < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	ab = m.G1
	ac = Fn4159(m, l3, C, b+56, s, b+72, l2, j, ab+50136, s)
	a = m.M
	if ac < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
w:
	al = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if al == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if am == 0 {
		goto p
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto v
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	A = z
	goto r
q:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		l = d
		goto s
	}
	P = O
	z = d
	goto j
}
func Fn4398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, e, ah, t, u, ai, v, w, aj, ak, al, x int32
	var am, y, z, an, ao, A, ap, aq, B, C, ar, D, as, E, at, F int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b int32
	var aF, aG, G, f, aH, H, g, aI float64
	_, _ = af, aC
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G23
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G23
	if d != K {
		goto j
	}
	aF = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aF, aG))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ag = m.G24
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G24
	if e != ah {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ai * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G24
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G23
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aH = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aH, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G34
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G34
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G34
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G34
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+104640, c)
	a = m.M
	b = 0
	goto a
f:
	aI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aI))
	a = m.M
	b = aE
	goto a
k:
	aD = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aD
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	ar = m.G34
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G34
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G34
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G34
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aw
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+104640, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G23
	if e != ao {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(ap * (1 - A&3))
	goto f
h:
	am = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(am)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	an = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = an
	goto a
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if al&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto u
	}
	b = l0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = m.Env.PyLong_FromSsize_t(m, aj*(1-t&3)-v)
	a = m.M
	b = ak
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
t:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
}
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, g, b, aj, ak, q, al, am, an, e, C, ao, ap, aq, D, E int32
	var ar, as, F, G, r, k, at, H, I, s, au, av, l, c, h, f int32
	var aw, ax, J, ay, t, K, u, L, N, v, w, O, P, az, aA, aB int32
	var Q, R, S, T, U, x, V, n, W, X, aC, d, Y, aD, aE, aF int32
	var Z, aG, aa, ab, ac, y, ad, aH, ae, o, af, ag, z, i, j, A int32
	var aI, ah, p, B int32
	_, _ = aq, aF
	ai = m.G0
	g = ai - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aj {
	case 0:
		goto m
	case 1:
		goto n
	default:
		B = 0
	}
h:
	m.G0 = g + 32
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4253(m, l0)
	a = m.M
	B = p
	goto h
a:
	Fn4225(m, j)
	a = m.M
	Fn4225(m, i)
	a = m.M
	A = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == A {
		p = A
		goto b
	}
	ah = m.G1
	Fn4409(m)
	a = m.M
	Fn4242(m, ah+29050, 489, ah+919)
	a = m.M
	p = A
	goto b
e:
	i = z
	j = 0
	goto a
c:
	f = l
o:
	if h != 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G37
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != ax {
		goto q
	}
	if J <= f {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ay+f<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K < 1073741824 {
		N = K
		v = t
		goto i
	}
	w = t
j:
	x = f + 1
	V = w
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if n == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if d != 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y + 36843
	aD = m.G14
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, Y+50000, g+16)
	a = m.M
t:
	i = 0
	j = c
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if l2 == s {
		i = s
		j = I
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = av
	c = I
	h = au
	goto c
m:
	ak = m.G5
	if l2 == ak {
		goto u
	}
	q = 0
	if l2 == q {
		z = q
		goto e
	}
	al = m.G1
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+29677)
	a = m.M
	z = q
	goto e
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = C + 99464
		ao = m.G35
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, C+5851, g)
		a = m.M
		D = 0
		i = D
		j = D
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = m.G37
	if E == ar {
		goto v
	}
	as = m.G32
	if E != as {
		goto w
	}
v:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F <= 1073741823 {
		goto x
	}
	l = 0
	c = e
	h = 0
	goto c
w:
	r = 0
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == r {
		z = r
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if H == 0 {
		i = r
		j = k
		goto a
	}
	l = -1
	c = k
	h = H
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	G = 0
	l = G
	c = e
	h = G
	goto c
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		ae = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = aH
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ae
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
A:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = m.Env.PyObject_IsInstance(m, aG, d)
	a = m.M
	if aa == -1 {
		i = d
		j = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if aa == 0 {
		f = x
		goto o
	}
	goto y
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		p = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	p = U
	goto b
p:
	O = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if O != 0 {
		x = f
		V = O
		goto r
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto d
	}
	az = m.G27
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn4264(m, P, aA)
	a = m.M
	if aB == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	w = v
	goto j
q:
	if J <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		w = u
		goto j
	}
	N = L
	v = u
	goto i
}
func Fn4848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, e, d, aa, ab, ac, ad, ae, g, v, af, ag, ah, w, x, o int32
	var y, ai, b, h, aj, ak, p, z, k, A, B, c, C, al, am, D int32
	var q, E, F, G, an, ao, ap, aq, ar, as, at, au, i, f, H, av int32
	var I, aw, ax, r, ay, az, J, aA, K, aB, aC, aD, aE, s, L, N int32
	var l, O, P, Q, R, S, T, U, j, V, W, t, aF, X, n, u int32
	var Y float64
	_ = ah
	Z = m.G0
	e = Z - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aa {
	case 0:
		goto m
	case 1:
		goto n
	default:
		u = 0
	}
h:
	m.G0 = e + 16
	return u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4691(m, l0)
	a = m.M
	u = n
	goto h
a:
	t = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == t {
		n = t
		goto b
	}
	X = m.G1
	Fn4823(m)
	a = m.M
	Fn4675(m, X+29050, 312, X+1805)
	a = m.M
	n = t
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj <= h {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(ak+h<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
p:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	if k == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G24
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[209])))
	if C != al {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&1 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	f = c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	I = e + 8
	aw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[211])))
	ax = m.G24
	r = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if aw != r {
		goto s
	}
	J = 24
t:
	aA = m.G24
	K = *(*int32)(unsafe.Add(a, uint32(aA+J)))
	if K == 0 {
		goto j
	}
	aB = m.G24
	aC = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, I, -2147483646, 0)
	a = m.M
	s = aC
u:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if s == 0 {
		j = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	u = s
	goto h
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if l2 == y {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = o
	h = ai
	goto e
m:
	ab = m.G5
	if l2 == ab {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	ac = m.G1
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+29677)
	a = m.M
	goto a
w:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = v + 99464
		af = m.G35
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		ah = m.Env.PyErr_Format(m, ag, v+5851, e)
		a = m.M
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		b = g
		h = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	b = g
	h = w
	goto e
v:
	if o == 0 {
		goto a
	}
	j = o
	goto d
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		n = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	n = U
	goto b
c:
	if i == 0 {
		j = b
		goto d
	}
	f = i
	goto i
q:
	as = m.G23
	if C != as {
		goto x
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	at = m.Env.PyFloat_FromDouble(m, base.F64_add(Y, Y))
	a = m.M
	i = at
	goto c
r:
	if q&-8 != 8 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q&2 != 0 {
		goto z
	}
	G = F
A:
	an = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(G)<<1)
	a = m.M
	i = an
	goto c
y:
	ao = m.G24
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	i = ar
	goto c
z:
	G = 0 - F
	goto A
x:
	au = m.Env.PyNumber_Multiply(m, c, D)
	a = m.M
	i = au
	goto c
j:
	aD = m.G24
	aE = m.Env.PyObject_VectorcallDict(m, aD, I, int32(-2147483646), int32(0))
	a = m.M
	s = aE
	goto u
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if ay&8 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+28))
	J = az
	goto t
}
func Fn4867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, p, q, v, S, T, f, j, U, V, W, k, w int32
	var c, x, X, Y, y, r, z, l, Z, aa, ab, A, B, C, D, ac int32
	var ad, ae, af, ag, ah, ai, aj, h, g, ak, al, d, E, F, am, an int32
	var G, H, I, s, t, n, J, K, L, e, o, N, O, P, i int32
	var ao int64
	var ap float64
	_, _ = W, ab
	u = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	R = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == u {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+104387, b)
	a = m.M
a:
	P = m.G1
	Fn4675(m, P+94890, 440, P+1805)
	a = m.M
	i = 0
d:
	m.G0 = b + 64
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		i = e
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		i = e
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = e
	goto d
c:
	L = m.G1
	Fn4675(m, L+94890, 452, L+1805)
	a = m.M
	e = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	d = Fn4668(m, al, b+60, -2147483647)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = m.G24
	if am != an {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= 1073741823 {
		goto o
	}
	e = d
	goto b
e:
	if h == 0 {
		goto c
	}
	g = h
	goto f
p:
	ah = m.G23
	if x != ah {
		goto q
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ai = m.Env.PyFloat_FromDouble(m, base.F64_mul(ap, float64(255)))
	a = m.M
	h = ai
	goto e
r:
	if r&-8 != 8 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r&2 != 0 {
		goto t
	}
	D = C
u:
	ac = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(D)*255)
	a = m.M
	h = ac
	goto e
v:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = m.G24
	Y = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[213])))
	if x != X {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&1 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	g = c
	goto f
h:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = k
	goto g
i:
	S = m.G1
	T = Fn4803(m, l3, l1+l2<<2, b+56, b+52, l2, p, S+94936)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 94936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+104387, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
s:
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	h = ag
	goto e
t:
	D = 0 - C
	goto u
q:
	aj = m.Env.PyNumber_Multiply(m, c, y)
	a = m.M
	h = aj
	goto e
y:
	if 1073741823 < s {
		goto c
	}
	K = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
k:
	if 1073741823 < t {
		e = n
		goto b
	}
	J = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
	goto b
n:
	I = m.Env.PyNumber_Long(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto y
	}
	t = s
	n = I
	goto k
o:
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	t = H
	n = d
	goto k
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, b int32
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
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
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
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
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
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
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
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
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag == 0 {
		goto C
	}
	ah = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ag, l2)
	a = m.M
	if ah != 0 {
		b = ah
		goto a
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ai == 0 {
		goto D
	}
	aj = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ai, l2)
	a = m.M
	if aj != 0 {
		b = aj
		goto a
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ak == 0 {
		goto E
	}
	al = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ak, l2)
	a = m.M
	if al != 0 {
		b = al
		goto a
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if am == 0 {
		goto F
	}
	an = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, am, l2)
	a = m.M
	if an != 0 {
		b = an
		goto a
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ao == 0 {
		goto G
	}
	ap = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ao, l2)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aq == 0 {
		goto H
	}
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aq, l2)
	a = m.M
	if ar != 0 {
		b = ar
		goto a
	}
H:
	b = 0
a:
	return b
}
func Fn5168(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, o, ag, p, q, c, r, s, ah, t, u, d, v, w, ai int32
	var x, y, e, z, A, aj, B, C, f, D, E, ak, F, G, g, H int32
	var I, al, J, K, h, L, N, am, O, P, i, Q, R, an, S, T int32
	var j, U, V, ao, W, X, k, Y, Z, ap, aa, ab, l, ac, ad, aq int32
	var ae, af int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		ag = m.G5
		*(*int32)(unsafe.Add(a, uint32(ag))) = o + 1
	}
	if b == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < s {
	} else {
		ah = m.G5
		*(*int32)(unsafe.Add(a, uint32(ah))) = s + 1
	}
	if c == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
	} else {
		ai = m.G5
		*(*int32)(unsafe.Add(a, uint32(ai))) = w + 1
	}
	if d == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
	} else {
		aj = m.G5
		*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	}
	if e == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
	} else {
		ak = m.G5
		*(*int32)(unsafe.Add(a, uint32(ak))) = E + 1
	}
	if f == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
	} else {
		al = m.G5
		*(*int32)(unsafe.Add(a, uint32(al))) = I + 1
	}
	if g == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = K
			if K != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
	} else {
		am = m.G5
		*(*int32)(unsafe.Add(a, uint32(am))) = N + 1
	}
	if h == 0 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = P
			if P != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
	} else {
		an = m.G5
		*(*int32)(unsafe.Add(a, uint32(an))) = R + 1
	}
	if i == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < S {
		} else {
			T = S + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = T
			if T != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
	} else {
		ao = m.G5
		*(*int32)(unsafe.Add(a, uint32(ao))) = V + 1
	}
	if j == 0 {
	} else {
		W = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = X
			if X != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
	} else {
		ap = m.G5
		*(*int32)(unsafe.Add(a, uint32(ap))) = Z + 1
	}
	if k == 0 {
	} else {
		aa = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ab
			if ab != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
	} else {
		aq = m.G5
		*(*int32)(unsafe.Add(a, uint32(aq))) = ad + 1
	}
	if l == 0 {
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ae {
		} else {
			af = ae + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = af
			if af != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, X, b, z, A, r, s, B, t, C, u, Y, Z, D, d, E int32
	var e, aa, v, ab, w, F, x, G, f, H, g, ac, ad, ae, h, af int32
	var ag, i, j, I, J, k, K, L, l, N, O, P, n, ah, ai, aj int32
	var o, Q, R, p, S, T, q, U, V, W, c int32
	var ak, al int64
	_, _ = ae, aj
	y = 0
	X = m.G0
	b = X - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == y {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 47262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, g+104387, b)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	W = m.G1
	Fn5078(m, W+47236, 550, W+1639)
	a = m.M
	c = 0
b:
	m.G0 = b + 96
	return c
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+104387, b+32)
	a = m.M
	goto d
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = Fn5226(m, af, ag, h)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		c = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		c = i
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		c = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = i
	goto b
i:
	if l2 != 2 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	h = f
	goto c
j:
	u = 0
	Y = m.G1
	Z = Fn5203(m, l3, l1+l2<<2, b+64, u, b+80, l2, r, Y+47262, u)
	a = m.M
	if Z < u {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		e = D
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(A)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	e = d
r:
	if 1 < uint32(l2) {
		h = e
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aa == 0 {
		P = l2
		goto l
	}
	v = l2 + 1
	if v == 2 {
		h = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ab == 0 {
		P = v
		goto l
	}
	h = e
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto j
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, X, b, s, t, c, u, Y, o, p, v, w, Z, aa, x, ab int32
	var y, ac, z, q, ad, ae, A, af, ag, r, B, ah, f, ai, C, aj int32
	var D, g, ak, al, am, h, E, F, i, G, H, j, I, J, K, L int32
	var N, d, an, O, ao, k, P, Q, R, S, l, T, U, V, ap, W int32
	var aq, ar, e int32
	var as int64
	_ = am
	n = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	s = 1
	if s < l2 {
		goto m
	}
	t = s
n:
	c = m.Env.PyTuple_FromArray(m, l1+4, t+-1)
	a = m.M
	if c == 0 {
		e = n
		goto b
	}
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	as = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	if l3 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o <= -1 {
		goto a
	}
	if o == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	w = 0
	Z = m.G1
	aa = Fn5429(m, l3, l1+l2<<2, b+32, b+48|4, w, o, Z+31740)
	a = m.M
	if aa < w {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x != 0 {
		q = x
		goto q
	}
	ab = m.G49
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < y {
		goto r
	}
	ac = m.G49
	*(*int32)(unsafe.Add(a, uint32(ac))) = y + 1
r:
	z = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	q = z
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad != 0 {
		d = q
		goto i
	}
	ae = m.G49
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < A {
		goto s
	}
	af = m.G49
	*(*int32)(unsafe.Add(a, uint32(af))) = A + 1
s:
	ag = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	d = q
i:
	an = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < O {
		goto t
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = O + 1
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = m.G5
	if 1073741824 <= V {
		e = ap
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	aq = m.G5
	if W != 0 {
		e = aq
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = m.G5
	e = ar
b:
	m.G0 = b + 64
	return e
m:
	t = l2
	goto n
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if i == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if j == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	N = m.G1
	Fn5325(m, N+31709, 400, N+878)
	a = m.M
	e = n
	goto b
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if h == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 31740
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 104795
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, g+104387, b)
	a = m.M
	goto a
g:
	if l2 < 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	ah = m.G49
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	if f < 1073741824 {
		goto v
	}
	ai = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
l:
	D = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	d = D
	goto i
v:
	C = m.G49
	*(*int32)(unsafe.Add(a, uint32(C))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	if f == 1073741823 {
		goto l
	}
	aj = m.G49
	*(*int32)(unsafe.Add(a, uint32(aj))) = f + 2
	goto l
}
func Fn5717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, w, T, h, x, p, y, q, z, U, V, r, A, s, B int32
	var i, W, X, Y, Z, aa, C, t, u, D, ab, E, F, v, c, d int32
	var ac, ad, ae, af, G, e, H, j, I, J, k, K, L, f, l, ag int32
	var ah, ai, n, N, O, o, P, Q, R, g int32
	var aj int64
	_, _ = Y, ai
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	if l3 == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto c
	}
	if h == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 59971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	R = m.G1
	Fn5516(m, R+59931, 630, R+2659)
	a = m.M
	g = 0
e:
	m.G0 = b + 80
	return g
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 59971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+104387, b+32)
	a = m.M
	goto c
n:
	f = c + 2
	goto a
o:
	f = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	H = m.G1
	Fn5516(m, H+59931, 639, H+2659)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		g = e
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		g = e
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		g = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = e
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto q
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
r:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab == 0 {
		f = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto r
	}
	v = E
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 0 {
		goto t
	}
	f = c + 1
	goto a
k:
	Z = m.G1
	aa = Fn5653(m, l3, x, b+56, b+72, l2, h, Z+59971)
	a = m.M
	if aa < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	U = m.G1
	V = Fn5653(m, l3, x, b+56, b+72, l2, h, U+59971)
	a = m.M
	if V < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if af == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 37015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn5516(m, Q+36975, 759, Q+2659)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 37015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn5653(m, l3, w, b+56, b+72, l2, g, Y+37015)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn5653(m, l3, w, b+56, b+72, l2, g, T+37015)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn5744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, w, T, h, x, p, y, q, z, U, V, r, A, s, B int32
	var i, W, X, Y, Z, aa, C, t, u, D, ab, E, F, v, c, d int32
	var ac, ad, ae, af, G, e, H, j, I, J, k, K, L, f, l, ag int32
	var ah, ai, n, N, O, o, P, Q, R, g int32
	var aj int64
	_, _ = Y, ai
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aj = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	if l3 == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto c
	}
	if h == 0 {
		goto h
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 61911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+104387, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	R = m.G1
	Fn5516(m, R+61871, 1015, R+2659)
	a = m.M
	g = 0
e:
	m.G0 = b + 80
	return g
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+104387, b+32)
	a = m.M
	goto c
n:
	f = c + 2
	goto a
o:
	f = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	H = m.G1
	Fn5516(m, H+61871, 1027, H+2659)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		g = e
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		g = e
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		g = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = e
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto q
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
r:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab == 0 {
		f = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto r
	}
	v = E
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 0 {
		goto t
	}
	f = c + 1
	goto a
k:
	Z = m.G1
	aa = Fn5653(m, l3, x, b+56, b+72, l2, h, Z+61911)
	a = m.M
	if aa < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	U = m.G1
	V = Fn5653(m, l3, x, b+56, b+72, l2, h, U+61911)
	a = m.M
	if V < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
t:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if af == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn6094(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, f, C, D, E, F, G, H, I, J, K, p, h int32
	var L, N, O, P, Q, R, q, i, S, T, U, V, W, X, r, j int32
	var Y, Z, aa, ab, ac, ad, s, d, ae, af, ag, ah, ai, aj, ak, al int32
	var am, t, e, an, ao, ap, aq, ar, as, at, au, av, aw, u, g, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, v, w, x, l, y, n, z, A int32
	var k int32
	var aG, aH, aI, aJ, aK int64
	B = m.G0
	b = B - 80
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = o
		goto b
	}
	f = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	aG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	p = Fn6106(m, b+28, b+32, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))) = p
	if p == 0 {
		goto a
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	q = Fn6106(m, b+24, b+32, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236]))) = q
	if q == 0 {
		goto a
	}
	i = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	r = Fn6106(m, b+20, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	s = Fn6106(m, b+16, b+32, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	aH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aH
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aI
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	t = Fn6106(m, b+12, b+32, al, ak, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	u = Fn6106(m, b+8, b+32, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aK = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aK
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	v = Fn6106(m, b+4, b+32, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 80
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn6156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11397
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn6105(m, Q+11353, 82, Q+2765)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 11397
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn6151(m, l3, w, b+56, b+72, l2, g, Y+11397)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn6151(m, l3, w, b+56, b+72, l2, g, T+11397)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 32107
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn6105(m, Q+32063, 90, Q+2765)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 32107
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn6151(m, l3, w, b+56, b+72, l2, g, Y+32107)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn6151(m, l3, w, b+56, b+72, l2, g, T+32107)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 37463
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn6105(m, Q+37419, 98, Q+2765)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 37463
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn6151(m, l3, w, b+56, b+72, l2, g, Y+37463)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn6151(m, l3, w, b+56, b+72, l2, g, T+37463)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn6551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, w, T, g, x, p, y, q, z, U, V, r, A, s, B int32
	var h, W, X, Y, Z, aa, C, t, u, D, ab, E, F, v, c, d int32
	var ac, ad, ae, af, G, i, ag, j, ah, ai, aj, e, H, I, J, K int32
	var L, f, k, ak, al, am, l, N, O, n, P, Q, R, o int32
	var an int64
	_, _ = Y, am
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto b
	}
	if g == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto h
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, h+104387, b)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	R = m.G1
	Fn6406(m, R+83294, 1539, R+1553)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	ak = m.G13
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+104387, b+32)
	a = m.M
	goto b
n:
	f = c + 2
	goto a
o:
	f = c + 3
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = m.G11
	aj = m.G12
	if ah == ag {
		goto p
	}
	e = ai
q:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
r:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		o = e
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		o = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = e
	goto f
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto s
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
t:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab == 0 {
		f = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto t
	}
	v = E
s:
	if uint32(l2+1) < 3 {
		goto d
	}
	c = v
	d = b + 72 + v<<2
u:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		f = c
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ad != 0 {
		goto v
	}
	f = c + 1
	goto a
k:
	Z = m.G1
	aa = Fn6510(m, l3, x, b+56, b+72, l2, g, Z+83556)
	a = m.M
	if aa < 0 {
		goto b
	}
	goto j
g:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	U = m.G1
	V = Fn6510(m, l3, x, b+56, b+72, l2, g, U+83556)
	a = m.M
	if V < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
v:
	ae = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ae == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if af == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto u
	}
	goto d
p:
	e = aj
	goto q
}
func Fn6636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn6406(m, Q+53631, 2405, Q+1553)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 53662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn6510(m, l3, w, b+56, b+72, l2, g, Y+53662)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn6510(m, l3, w, b+56, b+72, l2, g, T+53662)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn6637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, g, w, o, x, p, y, T, U, q, z, r, A int32
	var h, V, W, X, Y, Z, B, s, t, C, aa, D, E, u, c, d int32
	var ab, ac, ad, ae, F, af, G, ag, i, H, I, ah, j, J, ai, K int32
	var aj, ak, e, k, al, am, an, l, L, N, n, O, P, Q, f int32
	var ao int64
	_, _ = X, an
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ao = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53409
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	V = m.G13
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Q = m.G1
	Fn6406(m, Q+53378, 2417, Q+1553)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 53409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	al = m.G13
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < G {
		goto p
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = G + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ah = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = ah
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = m.G5
	if 1073741823 < J {
		f = ai
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aj = m.G5
	if K != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ak = m.G5
	f = ak
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if aa == 0 {
		e = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn6510(m, l3, w, b+56, b+72, l2, g, Y+53409)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G1
	U = Fn6510(m, l3, w, b+56, b+72, l2, g, T+53409)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, e, d, aa, ab, ac, ad, ae, g, v, af, ag, ah, w, x, o int32
	var y, ai, b, h, aj, ak, p, z, k, A, B, c, C, al, am, D int32
	var q, E, F, G, an, ao, ap, aq, ar, as, at, au, i, f, H, av int32
	var I, aw, ax, r, ay, az, J, aA, K, aB, aC, aD, aE, s, L, N int32
	var l, O, P, Q, R, S, T, U, j, V, W, t, aF, X, n, u int32
	var Y float64
	_ = ah
	Z = m.G0
	e = Z - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aa {
	case 0:
		goto m
	case 1:
		goto n
	default:
		u = 0
	}
h:
	m.G0 = e + 16
	return u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7044(m, l0)
	a = m.M
	u = n
	goto h
a:
	t = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == t {
		n = t
		goto b
	}
	X = m.G1
	Fn7181(m)
	a = m.M
	Fn7028(m, X+29050, 242, X+1830)
	a = m.M
	n = t
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj <= h {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(ak+h<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
p:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	if k == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G24
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[275])))
	if C != al {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q&1 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	f = c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = av
	I = e + 8
	aw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[277])))
	ax = m.G24
	r = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if aw != r {
		goto s
	}
	J = 24
t:
	aA = m.G24
	K = *(*int32)(unsafe.Add(a, uint32(aA+J)))
	if K == 0 {
		goto j
	}
	aB = m.G24
	aC = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, aB, I, -2147483646, 0)
	a = m.M
	s = aC
u:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if s == 0 {
		j = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	u = s
	goto h
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if l2 == y {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b = o
	h = ai
	goto e
m:
	ab = m.G5
	if l2 == ab {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	ac = m.G1
	ad = m.G13
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+29677)
	a = m.M
	goto a
w:
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = v + 99464
		af = m.G35
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		ah = m.Env.PyErr_Format(m, ag, v+5851, e)
		a = m.M
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		b = g
		h = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	b = g
	h = w
	goto e
v:
	if o == 0 {
		goto a
	}
	j = o
	goto d
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		n = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	n = U
	goto b
c:
	if i == 0 {
		j = b
		goto d
	}
	f = i
	goto i
q:
	as = m.G23
	if C != as {
		goto x
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	at = m.Env.PyFloat_FromDouble(m, base.F64_add(Y, Y))
	a = m.M
	i = at
	goto c
r:
	if q&-8 != 8 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q&2 != 0 {
		goto z
	}
	G = F
A:
	an = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(G)<<1)
	a = m.M
	i = an
	goto c
y:
	ao = m.G24
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	i = ar
	goto c
z:
	G = 0 - F
	goto A
x:
	au = m.Env.PyNumber_Multiply(m, c, D)
	a = m.M
	i = au
	goto c
j:
	aD = m.G24
	aE = m.Env.PyObject_VectorcallDict(m, aD, I, int32(-2147483646), int32(0))
	a = m.M
	s = aE
	goto u
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if ay&8 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+28))
	J = az
	goto t
}
func Fn7225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, p, q, v, S, T, f, j, U, V, W, k, w int32
	var c, x, X, Y, y, r, z, l, Z, aa, ab, A, B, C, D, ac int32
	var ad, ae, af, ag, ah, ai, aj, h, g, ak, al, d, E, F, am, an int32
	var G, H, I, s, t, n, J, K, L, e, o, N, O, P, i int32
	var ao int64
	var ap float64
	_, _ = W, ab
	u = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	R = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == u {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 104795
	Z = m.G13
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+104387, b)
	a = m.M
a:
	P = m.G1
	Fn7028(m, P+94918, 340, P+1830)
	a = m.M
	i = 0
d:
	m.G0 = b + 64
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		i = e
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		i = e
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = e
	goto d
c:
	L = m.G1
	Fn7028(m, L+94918, 341, L+1830)
	a = m.M
	e = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	d = Fn7021(m, al, b+60, -2147483647)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = m.G24
	if am != an {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= 1073741823 {
		goto o
	}
	e = d
	goto b
e:
	if h == 0 {
		goto c
	}
	g = h
	goto f
p:
	ah = m.G23
	if x != ah {
		goto q
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ai = m.Env.PyFloat_FromDouble(m, base.F64_mul(ap, float64(255)))
	a = m.M
	h = ai
	goto e
r:
	if r&-8 != 8 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r&2 != 0 {
		goto t
	}
	D = C
u:
	ac = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(D)*255)
	a = m.M
	h = ac
	goto e
v:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = m.G24
	Y = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[279])))
	if x != X {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&1 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	g = c
	goto f
h:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = k
	goto g
i:
	S = m.G1
	T = Fn7161(m, l3, l1+l2<<2, b+56, b+52, l2, p, S+94936)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto g
	}
	if f != 0 {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 94936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104795
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+104387, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
s:
	ad = m.G24
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	h = ag
	goto e
t:
	D = 0 - C
	goto u
q:
	aj = m.Env.PyNumber_Multiply(m, c, y)
	a = m.M
	h = aj
	goto e
y:
	if 1073741823 < s {
		goto c
	}
	K = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
k:
	if 1073741823 < t {
		e = n
		goto b
	}
	J = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
	goto b
n:
	I = m.Env.PyNumber_Long(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto y
	}
	t = s
	n = I
	goto k
o:
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	t = H
	n = d
	goto k
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 86042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn7247(m, S+85515, 20, S+2271)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 86042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn7289(m, l3, y, b+56, t, b+72, l2, g, aa+86042, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn7289(m, l3, y, b+56, q, b+72, l2, g, V+86042, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn7302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56103
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn7247(m, S+56027, 142, S+2271)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56103
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn7289(m, l3, y, b+56, t, b+72, l2, g, aa+56103, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn7289(m, l3, y, b+56, q, b+72, l2, g, V+56103, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn7469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 87293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn7346(m, S+87259, 87, S+1454)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 87293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn7464(m, l3, y, b+56, t, b+72, l2, g, aa+87293, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn7464(m, l3, y, b+56, q, b+72, l2, g, V+87293, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+104387, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn7346(m, S+118, 429, S+1454)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	an = m.G13
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+104387, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G11
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G11
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G11
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G11
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G11
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn7464(m, l3, y, b+56, t, b+72, l2, g, aa+142, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn7464(m, l3, y, b+56, q, b+72, l2, g, V+142, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn7524(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, i, C, D, E, F, G, H, p, j, I, J, K int32
	var L, N, O, q, h, P, Q, R, S, T, U, r, g, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, s, d, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, t, e, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, u, f, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var v, w, x, l, y, n, z, A, k int32
	var aO int64
	B = m.G0
	b = B - 64
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = o
		goto b
	}
	i = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	p = Fn7536(m, b+28, b+32, F, G, H, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295]))) = p
	if p == 0 {
		goto a
	}
	j = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[292])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[300])))
	q = Fn7536(m, b+24, b+32, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(aO, int64(32))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[305])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	r = Fn7536(m, b+20, b+32, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	s = Fn7536(m, b+16, b+32, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	t = Fn7536(m, b+12, b+32, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	u = Fn7536(m, b+8, b+32, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[328])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[329])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	v = Fn7536(m, b+4, b+32, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[331]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 64
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn7921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, y, X, i, z, p, A, q, B, r, Y, Z, s, C, t int32
	var D, j, aa, ab, ac, u, ad, ae, E, v, w, F, af, G, H, x int32
	var c, d, ag, ah, ai, aj, I, ak, J, e, al, K, am, an, f, L int32
	var N, O, k, P, Q, g, l, ao, ap, aq, n, R, S, o, T, U int32
	var V, h int32
	var ar int64
	_, _ = ac, aq
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	ar = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto g
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto h
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 86042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	aa = m.G13
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+104387, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	V = m.G1
	Fn7795(m, V+85615, 144, V+1337)
	a = m.M
	h = 0
d:
	m.G0 = b + 80
	return h
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21106
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+104387, b+32)
	a = m.M
	goto b
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
e:
	ak = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[334])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if K == 0 {
		goto p
	}
	am = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	f = am
q:
	if f != 0 {
		goto r
	}
	L = m.G1
	Fn7795(m, L+85615, 145, L+1337)
	a = m.M
r:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		h = f
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = f
	goto d
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto s
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
t:
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if af == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto t
	}
	x = G
s:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		g = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto v
	}
	g = c + 1
	goto a
k:
	u = 0
	ad = m.G1
	ae = Fn7900(m, l3, z, b+56, u, b+72, l2, i, ad+86042, u)
	a = m.M
	if ae < u {
		goto b
	}
	goto j
g:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	Y = m.G1
	Z = Fn7900(m, l3, z, b+56, r, b+72, l2, i, Y+86042, r)
	a = m.M
	if Z < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto u
	}
	goto e
p:
	an = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	f = an
	goto q
}
func Fn7941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, d, aj, j, g, v, ak, al, am, w, an, ao, x, y, k, ap int32
	var z, b, o, A, e, aq, ar, B, as, p, C, q, D, r, E, s int32
	var F, G, at, au, av, H, I, J, K, L, N, O, l, P, Q, h int32
	var R, S, aw, ax, c, T, U, ay, az, aA, aB, V, W, X, Y, aC int32
	var Z, aD, aa, aE, ab, aF, aG, t, i, n, ac, ad, ae, af, u, aH int32
	var ag, f, ah int32
	_ = am
	ai = m.G0
	d = ai - 16
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aj != 0 {
		ah = 0
		goto n
	}
	if l2 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g != 0 {
		goto o
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 99464
	ak = m.G35
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+5851, d)
	a = m.M
a:
	u = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH == u {
		f = u
		goto b
	}
	ag = m.G1
	Fn7916(m)
	a = m.M
	Fn7795(m, ag+29050, 240, ag+1337)
	a = m.M
	f = u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7808(m, l0)
	a = m.M
	ah = f
n:
	m.G0 = d + 16
	return ah
o:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = m.G37
	if w == an {
		goto p
	}
	ao = m.G32
	if w != ao {
		goto q
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		y = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	y = 0
r:
	b = g
	o = y
	A = 0
s:
	e = A
t:
	if o != 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = m.G37
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != ar {
		goto v
	}
	if B <= e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(as+e<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C < 1073741824 {
		r = p
		E = C
		goto f
	}
	s = p
g:
	N = s
	O = e + 1
w:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	if l == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
x:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	c = m.Env.PyObject_VectorcallMethod(m, ax, d+8, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if c == 0 {
		t = b
		goto e
	}
	ay = m.G12
	if c == ay {
		goto i
	}
	az = m.G11
	if c == az {
		goto i
	}
	aA = m.G5
	if c != aA {
		goto y
	}
i:
	aB = m.G12
	W = base.B2i32(c == aB)
z:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if W == 0 {
		e = O
		goto t
	}
	aC = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Z {
		goto A
	}
	aD = m.G12
	*(*int32)(unsafe.Add(a, uint32(aD))) = Z + 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = m.G12
	if 1073741823 < aa {
		f = aE
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aF = m.G12
	if ab != 0 {
		f = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aG = m.G12
	f = aG
	goto b
k:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if i == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	i = 0
	n = t
	goto k
q:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	if z == 0 {
		t = k
		goto e
	}
	b = k
	o = z
	A = -1
	goto s
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	J = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		f = J
		goto b
	}
	L = m.G11
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	f = L
	goto b
u:
	F = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if F != 0 {
		N = F
		O = e
		goto w
	}
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto c
	}
	at = m.G27
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = Fn7819(m, G, au)
	a = m.M
	if av == 0 {
		t = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
	s = r
	goto g
v:
	if B <= e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		s = q
		goto g
	}
	r = q
	E = D
	goto f
y:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if V < 0 {
		i = c
		n = b
		goto k
	}
	W = V
	goto z
}
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, l, ap, n, A, c, h, B, aq, ar, as, C, at, au, D, E int32
	var F, o, G, av, H, b, p, r, d, aw, ax, I, ay, s, J, t int32
	var K, L, u, v, N, O, az, aA, aB, P, Q, w, R, q, S, T int32
	var aC, U, x, aD, V, aE, aF, i, W, j, X, Y, aG, y, aH, aI int32
	var Z, aa, ab, ac, ad, e, f, g, ae, af, ag, ah, ai, aj, ak, al int32
	var z, aJ, am, k, an int32
	_ = as
	ao = m.G0
	l = ao - 16
	m.G0 = l
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ap != 0 {
		an = 0
		goto o
	}
	if l2 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	c = m.Env.PyList_New(m, A)
	a = m.M
	if c == A {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h != 0 {
		goto p
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 99464
	aq = m.G35
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, B+5851, l)
	a = m.M
	ab = 0
q:
	ac = ab
	ad = 0
r:
	e = ac
	f = ad
	g = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	z = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aJ == z {
		k = z
		goto c
	}
	am = m.G1
	Fn8229(m)
	a = m.M
	Fn8134(m, am+29050, 238, am+986)
	a = m.M
	k = z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8146(m, l0)
	a = m.M
	an = k
o:
	m.G0 = l + 16
	return an
p:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = m.G37
	if C == at {
		goto s
	}
	au = m.G32
	if C != au {
		goto t
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D <= 1073741823 {
		goto u
	}
	b = h
	p = 0
	r = 0
i:
	d = r
j:
	if p != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = m.G37
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw != ax {
		goto w
	}
	if I <= d {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ay+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J < 1073741824 {
		L = J
		u = s
		goto k
	}
	v = s
l:
	w = d + 1
	R = v
x:
	q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
	if q == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aC = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[336])))
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if V == 0 {
		goto y
	}
	aE = m.T0[V].(func(*base.Module, int32, int32) int32)(m, x, U)
	a = m.M
	i = aE
z:
	W = 0
	if i != 0 {
		goto A
	}
	e = b
	f = 0
	g = W
	goto b
t:
	F = 0
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o != 0 {
		goto B
	}
	ac = 0
	ad = F
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
	b = h
	p = E
	r = E
	goto i
B:
	G = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	H = *(*int32)(unsafe.Add(a, uint32(av)+112))
	if H == G {
		e = o
		f = F
		g = G
		goto b
	}
	b = o
	p = H
	r = -1
	goto i
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		k = c
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	k = c
	goto c
v:
	N = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if N != 0 {
		w = d
		R = N
		goto x
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto d
	}
	az = m.G27
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn8157(m, O, aA)
	a = m.M
	if aB == 0 {
		ab = b
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	v = u
	goto l
w:
	if I <= d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		v = t
		goto l
	}
	L = K
	u = t
	goto k
y:
	aF = m.Env.PyObject_GetAttr(m, x, U)
	a = m.M
	i = aF
	goto z
A:
	j = m.Env.PyObject_Repr(m, i)
	a = m.M
	if j == 0 {
		e = b
		f = 0
		g = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(aG <= y) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + 1
		aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(aH+y<<2))) = j
		d = w
		goto j
	}
	aI = m.Env.PyList_Append(m, c, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if aI == 0 {
		d = w
		goto j
	}
	e = b
	f = j
	g = W
	goto b
}
func Fn8282(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[338])))
	w = m.G5
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[339])))
	A = m.G5
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[340])))
	E = m.G5
	F = m.Env.PyDict_SetItem(m, b, D, E)
	a = m.M
	if F < 0 {
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[341])))
	I = m.G5
	J = m.Env.PyDict_SetItem(m, b, H, I)
	a = m.M
	if J < 0 {
		goto a
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[342])))
	N = m.G5
	O = m.Env.PyDict_SetItem(m, b, L, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[343])))
	R = m.G5
	S = m.Env.PyDict_SetItem(m, b, Q, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[344])))
	V = m.G5
	W = m.Env.PyDict_SetItem(m, b, U, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[345])))
	Z = m.G5
	aa = m.Env.PyDict_SetItem(m, b, Y, Z)
	a = m.M
	if aa < 0 {
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[346])))
	ad = m.G5
	ae = m.Env.PyDict_SetItem(m, b, ac, ad)
	a = m.M
	if ae < 0 {
		goto a
	}
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[347])))
	ah = m.G5
	ai = m.Env.PyDict_SetItem(m, b, ag, ah)
	a = m.M
	if ai < 0 {
		goto a
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[348])))
	al = m.G5
	am = m.Env.PyDict_SetItem(m, b, ak, al)
	a = m.M
	if am < 0 {
		goto a
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[349])))
	ap = m.G5
	aq = m.Env.PyDict_SetItem(m, b, ao, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[350])))
	at = m.G5
	au = m.Env.PyDict_SetItem(m, b, as, at)
	a = m.M
	if au < 0 {
		goto a
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[351])))
	ax = m.G5
	ay = m.Env.PyDict_SetItem(m, b, aw, ax)
	a = m.M
	if ay < 0 {
		goto a
	}
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[352])))
	aB = m.G5
	aC = m.Env.PyDict_SetItem(m, b, aA, aB)
	a = m.M
	if aC < 0 {
		goto a
	}
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[353])))
	aF = m.G5
	aG = m.Env.PyDict_SetItem(m, b, aE, aF)
	a = m.M
	if aG < 0 {
		goto a
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[354])))
	aJ = m.G5
	aK = m.Env.PyDict_SetItem(m, b, aI, aJ)
	a = m.M
	if aK < 0 {
		goto a
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[355])))
	aN = m.G5
	aO = m.Env.PyDict_SetItem(m, b, aM, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[356])))
	aR = m.G5
	aS = m.Env.PyDict_SetItem(m, b, aQ, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[357])))
	aV = m.G12
	aW = m.Env.PyDict_SetItem(m, b, aU, aV)
	a = m.M
	if aW < 0 {
		goto a
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[358])))
	aZ = m.G5
	a0 = m.Env.PyDict_SetItem(m, b, aY, aZ)
	a = m.M
	if a0 < 0 {
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[359])))
	a3 = m.G5
	a4 = m.Env.PyDict_SetItem(m, b, a2, a3)
	a = m.M
	if a4 < 0 {
		goto a
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[360])))
	a7 = m.G12
	a8 = m.Env.PyDict_SetItem(m, b, a6, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn8287(m, l+77783, 221, l+1665)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn8518(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, g, G, H, I, J, K, r, h, L, N, O, P int32
	var Q, s, i, R, S, T, U, V, t, j, W, X, Y, Z, aa, u int32
	var k, ab, ac, ad, ae, af, v, l, ag, ah, ai, aj, ak, w, d, al int32
	var am, an, ao, ap, aq, ar, as, at, au, x, e, av, aw, ax, ay, az int32
	var aA, aB, aC, y, f, aD, aE, aF, aG, aH, aI, aJ, aK, z, A, B int32
	var o, C, p, D, E, n int32
	F = m.G0
	b = F - 80
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	g = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[365])))
	r = Fn8525(m, b+44, b+48, I, J, K, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[366]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[363])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[369])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[370])))
	s = Fn8525(m, b+40, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[363])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[373])))
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[374])))
	t = Fn8525(m, b+36, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[375]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[363])))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[373])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[378])))
	u = Fn8525(m, b+32, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[379]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[363])))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[381])))
	v = Fn8525(m, b+28, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[382]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[363])))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[373])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[384])))
	w = Fn8525(m, b+24, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[385]))) = w
	if w == 0 {
		goto a
	}
	d = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[393])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[394])))
	x = Fn8525(m, b+20, b+48, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[395]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[363])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[398])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[399])))
	y = Fn8525(m, b+16, b+48, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[400]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[363])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[405])))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[406])))
	z = Fn8525(m, b+12, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[407]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 80
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn8775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, p, q, w, r, V, W, g, k, X, Y, Z, l int32
	var x, c, d, y, aa, ab, ac, z, ad, ae, af, h, s, ag, ah, ai int32
	var aj, e, i, ak, al, am, an, n, ao, ap, aq, A, B, C, D, E int32
	var F, G, H, I, J, K, L, N, O, t, ar, o, u, P, f, Q int32
	var R, S, j int32
	var as int64
	_, _ = Z, aq
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == v {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 37925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 104795
	ao = m.G13
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+104387, b)
	a = m.M
a:
	S = m.G1
	Fn8637(m, S+37908, 103, S+2181)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	if c == 0 {
		j = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		j = f
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	goto c
k:
	if 1073741823 < u {
		f = o
		goto b
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		f = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = o
	goto b
f:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	o = t
	u = ar
	goto k
p:
	O = m.G1
	Fn8637(m, O+37908, 107, O+2181)
	a = m.M
	t = C
	goto f
d:
	N = m.G1
	Fn8637(m, N+37908, 104, N+2181)
	a = m.M
	f = 0
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
l:
	if E == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F <= 1073741823 {
		goto r
	}
	f = e
	goto b
s:
	C = 0
	D = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if D < C {
		goto p
	}
	E = D
	goto l
t:
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	y = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[409])))
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[410])))
	ac = m.Env.PyDict_SetItem(m, d, aa, ab)
	a = m.M
	if ac < 0 {
		goto g
	}
	z = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[411])))
	ae = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[412])))
	af = m.Env.PyDict_SetItem(m, d, ad, ae)
	a = m.M
	if af < 0 {
		goto g
	}
	h = m.G1
	s = 0
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[413])))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[414])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[415])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[416])))
	e = Fn8624(m, h+772800, s, ag, s, ah, ai, aj)
	a = m.M
	if e == s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	if i == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ak = m.G12
	if c == ak {
		goto m
	}
	al = m.G11
	if c == al {
		goto m
	}
	am = m.G5
	if c != am {
		goto s
	}
m:
	an = m.G12
	E = base.B2i32(c == an)
	goto l
i:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = l
	goto e
j:
	r = 0
	V = m.G1
	W = Fn8768(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, V+37925, r)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < r {
		goto t
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 37925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+104387, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
q:
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		t = H
		goto f
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	t = J
	goto f
r:
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	o = e
	u = G
	goto k
}
func Fn9099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, d, ae, af, x, ag, ah, ai, y, aj, o, ak, f, z, A, al int32
	var am, an, B, ao, ap, C, p, aq, D, ar, as, q, i, E, F, G int32
	var H, I, c, at, au, r, s, J, K, L, N, e, g, O, P, t int32
	var j, Q, R, S, T, U, V, W, av, u, aw, h, X, Y, ax, ay int32
	var az, Z, v, k, aa, ab, b, w, aA, ac, l, n int32
	ad = m.G0
	d = ad - 16
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ae {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		n = 0
	}
c:
	m.G0 = d + 16
	return n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8923(m, l0)
	a = m.M
	n = l
	goto c
a:
	w = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aA == w {
		l = w
		goto b
	}
	ac = m.G1
	Fn9065(m)
	a = m.M
	Fn8910(m, ac+78973, b, ac+1306)
	a = m.M
	l = w
	goto b
d:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G22
	if at == au {
		goto q
	}
	e = 0
	g = c
	O = d + 12
	P = -2147483648
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	j = Fn8906(m, g, O, P, t)
	a = m.M
	if e == t {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if j != 0 {
		goto s
	}
	b = 591
	goto a
p:
	if l2 != 0 {
		goto t
	}
	b = 594
	goto a
o:
	if l2 != 0 {
		goto u
	}
	b = 593
	goto a
n:
	af = m.G5
	if l2 == af {
		goto v
	}
	x = 588
	if l2 == 0 {
		b = x
		goto a
	}
	ag = m.G1
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+29677)
	a = m.M
	b = x
	goto a
v:
	y = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[417])))
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[418])))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aj, o, ak)
	a = m.M
	if f == 0 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	c = f
	goto d
w:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto i
	}
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, A, am)
	a = m.M
	if an != 0 {
		goto x
	}
	b = 591
	goto a
i:
	B = Fn8913(m, o)
	a = m.M
	if B != 0 {
		c = B
		goto d
	}
	b = 591
	goto a
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[420])))
	p = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if D == 0 {
		goto y
	}
	ar = m.T0[D].(func(*base.Module, int32, int32) int32)(m, p, C)
	a = m.M
	q = ar
z:
	if q != 0 {
		goto A
	}
	b = 594
	goto a
y:
	as = m.Env.PyObject_GetAttr(m, p, C)
	a = m.M
	q = as
	goto z
A:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	n = q
	goto c
t:
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		l = G
		goto b
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	l = I
	goto b
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
B:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
C:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	e = s
	g = r
	O = d + 8
	P = 1
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	W = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[417])))
	u = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[419])))
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, u, aw)
	a = m.M
	if h == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		v = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	v = h
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	n = v
	goto c
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto m
	}
	ax = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, Y, ay)
	a = m.M
	if az != 0 {
		goto E
	}
	b = 593
	goto a
m:
	Z = Fn8913(m, u)
	a = m.M
	if Z != 0 {
		v = Z
		goto l
	}
	b = 593
	goto a
E:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
}
func Fn9448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, g, b, aj, ak, q, al, am, an, e, C, ao, ap, aq, D, E int32
	var ar, as, F, G, r, k, at, H, I, s, au, av, l, c, h, f int32
	var aw, ax, J, ay, t, K, u, L, N, v, w, O, P, az, aA, aB int32
	var Q, R, S, T, U, x, V, n, W, X, aC, d, Y, aD, aE, aF int32
	var Z, aG, aa, ab, ac, y, ad, aH, ae, o, af, ag, z, i, j, A int32
	var aI, ah, p, B int32
	_, _ = aq, aF
	ai = m.G0
	g = ai - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aj {
	case 0:
		goto m
	case 1:
		goto n
	default:
		B = 0
	}
h:
	m.G0 = g + 32
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9248(m, l0)
	a = m.M
	B = p
	goto h
a:
	Fn9202(m, j)
	a = m.M
	Fn9202(m, i)
	a = m.M
	A = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == A {
		p = A
		goto b
	}
	ah = m.G1
	Fn9428(m)
	a = m.M
	Fn9234(m, ah+29050, 1132, ah+2736)
	a = m.M
	p = A
	goto b
e:
	i = z
	j = 0
	goto a
c:
	f = l
o:
	if h != 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G37
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aw != ax {
		goto q
	}
	if J <= f {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(ay+f<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K < 1073741824 {
		N = K
		v = t
		goto i
	}
	w = t
j:
	x = f + 1
	V = w
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if n == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if d != 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y + 71208
	aD = m.G14
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, Y+50000, g+16)
	a = m.M
t:
	i = 0
	j = c
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	if l2 == s {
		i = s
		j = I
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = av
	c = I
	h = au
	goto c
m:
	ak = m.G5
	if l2 == ak {
		goto u
	}
	q = 0
	if l2 == q {
		z = q
		goto e
	}
	al = m.G1
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+29677)
	a = m.M
	z = q
	goto e
u:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		C = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = C + 99464
		ao = m.G35
		ap = *(*int32)(unsafe.Add(a, uint32(ao)))
		aq = m.Env.PyErr_Format(m, ap, C+5851, g)
		a = m.M
		D = 0
		i = D
		j = D
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = m.G37
	if E == ar {
		goto v
	}
	as = m.G32
	if E != as {
		goto w
	}
v:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F <= 1073741823 {
		goto x
	}
	l = 0
	c = e
	h = 0
	goto c
w:
	r = 0
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == r {
		z = r
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if H == 0 {
		i = r
		j = k
		goto a
	}
	l = -1
	c = k
	h = H
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	G = 0
	l = G
	c = e
	h = G
	goto c
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		ae = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = aH
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ae
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
A:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = m.Env.PyObject_IsSubclass(m, d, aG)
	a = m.M
	if aa == -1 {
		i = d
		j = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if aa == 0 {
		f = x
		goto o
	}
	goto y
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		p = S
		goto b
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	p = U
	goto b
p:
	O = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if O != 0 {
		x = f
		V = O
		goto r
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto d
	}
	az = m.G27
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn9259(m, P, aA)
	a = m.M
	if aB == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	w = v
	goto j
q:
	if J <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		w = u
		goto j
	}
	N = L
	v = u
	goto i
}
