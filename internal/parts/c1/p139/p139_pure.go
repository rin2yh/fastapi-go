//go:build !arm64 && !amd64

package p139

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p138"
	"unsafe"
)

func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, p, q, v, r, Y, Z, f, l, aa, ab, ac, n int32
	var w, e, x, ad, s, ae, j, y, o, af, ag, ah, z, A, B, ai int32
	var aj, ak, C, c, al, D, am, E, an, ao, d, F, G, H, I, ap int32
	var aq, ar, as, g, J, K, L, N, O, P, Q, R, t, S, h, i int32
	var T, U, V, k int32
	var at int64
	_, _ = ac, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == u {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	V = m.G1
	Fn277(m, V+68591, 403, V+2009)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
c:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		k = i
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto b
h:
	Fn236(m, Q)
	a = m.M
	Fn236(m, P)
	a = m.M
	R = m.G1
	Fn277(m, R+68591, 409, R+2009)
	a = m.M
	t = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == t {
		k = t
		goto b
	}
	h = S
	i = t
	goto c
i:
	P = 0
	Q = O
	goto h
j:
	O = 0
	goto i
d:
	al = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if E == 0 {
		goto p
	}
	an = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	d = an
q:
	if d == 0 {
		O = c
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	H = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if H == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I == 0 {
		goto k
	}
	ap = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = ap
l:
	if g == 0 {
		P = d
		Q = c
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = e
		i = g
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = e
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = e
	i = g
	goto c
r:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto s
	}
	ai = m.G20
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, B, aj)
	a = m.M
	if ak == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	C = Fn278(m, s)
	a = m.M
	if C == 0 {
		goto j
	}
	c = C
	goto d
t:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	x = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	s = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ad, s, ae)
	a = m.M
	if j == 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	c = j
	goto d
f:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	e = n
	goto e
g:
	r = 0
	Y = m.G1
	Z = Fn410(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, Y+68607, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < r {
		goto t
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+105968, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto g
p:
	ao = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	d = ao
	goto q
k:
	if G == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aq != 0 {
		ar = Fn429(m, c, d)
		a = m.M
		g = ar
		goto l
	}
w:
	as = Fn430(m, c, d)
	a = m.M
	g = as
	goto l
}
func Fn514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, u, Y, Z, e, k, aa, ab, ac, l int32
	var x, h, y, n, z, ad, A, B, c, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, f, J, aj, p, ak, al, K, am, q, L int32
	var N, i, O, P, Q, R, S, T, d, r, U, V, j int32
	var an, g int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn277(m, I+22837, 946, I+2009)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		j = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn277(m, O+22837, 946, O+2009)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
m:
	aj = m.G2
	p = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	q = Fn466(m, ak, aj+33, al, f, K, K, am)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		d = q
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N == 0 {
		S = q
		T = f
		goto h
	}
	d = q
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 52 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+902580+B<<2)+3196))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ae = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	h = l
	goto e
g:
	u = 0
	Y = m.G1
	Z = Fn410(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+22841, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < u {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 22841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn1026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, R, b, S, q, r, w, s, T, U, h, k, V, W, X, l int32
	var x, c, Y, y, Z, z, aa, n, ab, ac, ad, A, B, ae, d, o int32
	var af, ag, ah, ai, C, D, E, F, t, e, aj, G, ak, H, al, am int32
	var i, I, J, an, u, K, ao, ap, p, L, N, f, g, O, P, Q int32
	var j int32
	var aq int64
	_, _ = X, ad
	v = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	S = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == v {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44246
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106588
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+105968, b)
	a = m.M
a:
	Q = m.G1
	Fn778(m, Q+44209, 693, Q+2244)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
h:
	o = 0
	if d == o {
		p = o
		goto d
	}
	af = m.G26
	if d == af {
		goto i
	}
	ag = m.G14
	if d == ag {
		goto i
	}
	ah = m.G5
	if d != ah {
		goto m
	}
i:
	ai = m.G26
	D = base.B2i32(d == ai)
n:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if D == 0 {
		goto o
	}
	t = 0
	e = Fn945(m, c, 1, t)
	a = m.M
	if e == t {
		p = t
		goto d
	}
	aj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[14])))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if H == 0 {
		goto p
	}
	al = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	i = al
q:
	if i != 0 {
		goto r
	}
	p = e
d:
	Fn744(m, p)
	a = m.M
	L = m.G1
	Fn778(m, L+44209, 697, L+2244)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		j = o
		goto c
	}
	f = N
	g = o
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		j = g
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto c
s:
	ae = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	d = ae
	goto h
t:
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	Y = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	if z == 0 {
		goto s
	}
	aa = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	d = aa
	goto h
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto e
g:
	s = 0
	T = m.G1
	U = Fn924(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, T+44246, s)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U < s {
		goto t
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 44246
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, k+105968, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
m:
	C = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= C {
		D = C
		goto n
	}
	p = d
	goto d
o:
	an = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[13])))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		f = c
		g = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[13])))
	f = c
	g = ap
	goto b
p:
	am = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	i = am
	goto q
r:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(I <= 1073741823) {
		f = c
		g = i
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		f = c
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = i
	goto b
}
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, k, ag, o, g, f, w, ah, ai, aj, x, ak, al, y, z, l int32
	var am, A, B, b, p, d, an, ao, C, ap, q, D, r, E, s, F int32
	var t, G, H, aq, ar, as, I, J, K, L, N, u, O, n, P, Q int32
	var at, R, au, av, aw, ax, S, v, ay, T, az, aA, c, aB, aC, aD int32
	var aE, U, V, W, X, aF, Y, aG, Z, aH, aa, aI, aJ, ab, ac, h int32
	var i, j, aK, ad, e, ae int32
	_ = aj
	af = m.G0
	k = af - 16
	m.G0 = k
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ag != 0 {
		ae = 0
		goto m
	}
	o = 0
	if l2 == o {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f != 0 {
		goto n
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 97778
	ah = m.G43
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, w+10539, k)
	a = m.M
e:
	ac = 0
	h = ac
	i = 2951
	j = ac
b:
	Fn744(m, h)
	a = m.M
	Fn744(m, j)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aK == 0 {
		e = o
		goto a
	}
	ad = m.G1
	Fn937(m)
	a = m.M
	Fn778(m, ad+37049, i, ad+2244)
	a = m.M
	e = o
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn789(m, l0)
	a = m.M
	ae = e
m:
	m.G0 = k + 16
	return ae
n:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = m.G11
	if x == ak {
		goto o
	}
	al = m.G13
	if x != al {
		goto p
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		z = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	z = 0
q:
	B = 0
	b = f
	p = z
r:
	d = B
f:
	if p != 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = m.G11
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an != ao {
		goto t
	}
	if C <= d {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(ap+d<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if D < 1073741824 {
		s = q
		F = D
		goto g
	}
	t = q
h:
	u = d + 1
	O = t
u:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	if n == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	at = m.G1
	R = 0
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[15])))
	aw = m.Env.PyObject_HasAttrWithError(m, au, av)
	a = m.M
	switch aw + 1 {
	case 0:
		h = b
		i = 2952
		j = R
		goto b
	case 1:
		d = u
		goto f
	default:
	}
	ax = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if T == 0 {
		goto v
	}
	az = m.T0[T].(func(*base.Module, int32, int32) int32)(m, v, S)
	a = m.M
	c = az
w:
	if c == 0 {
		ab = R
		goto i
	}
	aB = m.G26
	if c == aB {
		goto j
	}
	aC = m.G14
	if c == aC {
		goto j
	}
	aD = m.G5
	if c != aD {
		goto x
	}
j:
	aE = m.G26
	V = base.B2i32(c == aE)
y:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if V != 0 {
		d = u
		goto f
	}
	aF = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Y {
		goto z
	}
	aG = m.G26
	*(*int32)(unsafe.Add(a, uint32(aG))) = Y + 1
z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = m.G26
	if 1073741823 < Z {
		e = aH
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aI = m.G26
	if aa != 0 {
		e = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aJ = m.G26
	e = aJ
	goto a
p:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = *(*int32)(unsafe.Add(a, uint32(am)+112))
	if A != 0 {
		B = -1
		b = l
		p = A
		goto r
	}
	h = l
	i = 2951
	j = 0
	goto b
i:
	h = b
	i = 2951
	j = ab
	goto b
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	K = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = K
		goto a
	}
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	e = N
	goto a
s:
	G = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if G != 0 {
		u = d
		O = G
		goto u
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto c
	}
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = Fn802(m, H, ar)
	a = m.M
	if as != 0 {
		goto A
	}
	ab = 0
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	t = s
	goto h
t:
	if C <= d {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		t = r
		goto h
	}
	s = r
	F = E
	goto g
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
v:
	aA = m.Env.PyObject_GetAttr(m, v, S)
	a = m.M
	c = aA
	goto w
x:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= U {
		V = U
		goto y
	}
	h = b
	i = 2951
	j = c
	goto b
}
func Fn1370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, D, al, E, F, c, am, s, an, G, d, ao, t int32
	var H, ap, f, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, i, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, e, aB, B, aC int32
	var ac, j, ad, ae, k, C, af, r, ag, ah, ai, g int32
	var l, n int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto j
	}
i:
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 44 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[16]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+913892+F<<2)+980))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	am = m.Env.PyObject_Init(m, c, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	g = c
a:
	m.G0 = b + 32
	return g
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		g = s
		goto a
	}
	g = G
	goto a
k:
	t = d + h
	if t < 6 {
		f = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if d < 1 {
		goto f
	}
	I = d & 3
	if uint32(d) < 4 {
		O = 0
		goto l
	}
	J = 0
	o = J
	K = J
m:
	p = f + o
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
	if d&2147483644 != u {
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
	v = f + P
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
	i = m.Env.PyTuple_New(m, h)
	a = m.M
	if i != 0 {
		goto o
	}
	k = 0
b:
	if h < 1 {
		goto p
	}
	C = f + d<<2
	af = d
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
	if f == b {
		g = k
		goto a
	}
	m.Env.PyMem_Free(m, f)
	a = m.M
	g = k
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = i + 16
	y = f + d<<2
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[16])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 44 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+913892+ab<<2)+980))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	aB = m.Env.PyObject_Init(m, e, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	j = e
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		j = B
		goto h
	}
	j = ac
	goto h
}
func Fn1432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 63863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29034
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, g+105968, b)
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
	Fn1329(m, S+63791, 237, S+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 63863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29034
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, j+105968, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G55
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = 0
	Fn1361(m, ai, w, w)
	a = m.M
	I = m.G1
	Fn1329(m, I+63791, 245, I+2799)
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
	ab = Fn1404(m, l3, y, b+56, s, b+72, l2, f, aa+63863, s)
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
	W = Fn1404(m, l3, y, b+56, p, b+72, l2, f, V+63863, p)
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
func Fn1622(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G25
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G25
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
	ag = m.G27
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G27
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
	N = m.G27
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
	S = m.G25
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
	U = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G39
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
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+106368, c)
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
	ar = m.G39
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G39
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G39
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G39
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
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+106368, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G25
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
	am = m.G27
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
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, P, b, Q, n, o, r, p, R, S, e, i, T, U, V, j int32
	var s, c, W, d, t, X, u, Y, v, Z, k, aa, ab, ac, w, x int32
	var ad, g, ae, af, f, y, z, A, B, C, ag, D, E, ah, ai, aj int32
	var ak, F, G, H, I, J, K, h, L, N, O, l int32
	var al int64
	_, _, _ = V, ac, ak
	q = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	Q = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	if l3 == q {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 89177
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+16)
	a = m.M
b:
	O = m.G1
	Fn1837(m, O+88484, 104, O+1324)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
g:
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	f = m.Env.PyObject_VectorcallMethod(m, af, b+72, int32(-2147483646), int32(0))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ag = m.G33
	if C != ag {
		goto o
	}
	h = f
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		l = h
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = h
	goto d
p:
	ad = m.Env.PyObject_GetAttr(m, c, u)
	a = m.M
	g = ad
	goto g
q:
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	W = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[20])))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
r:
	X = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if v == 0 {
		goto p
	}
	Z = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	g = Z
	goto g
e:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	c = j
	goto c
f:
	p = 0
	R = m.G1
	S = Fn1878(m, l3, l1+l2<<2, b+72, p, b+68, l2, n, R+89177, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S < p {
		goto q
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i + 89177
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i + 106588
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+105968, b+48)
	a = m.M
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	goto f
a:
	K = m.G1
	Fn1837(m, K+88484, 106, K+1324)
	a = m.M
	h = 0
	goto j
k:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	J = d
	goto k
o:
	D = m.G5
	if f == D {
		h = D
		goto j
	}
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, E+28805, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G == 0 {
		J = f
		goto k
	}
	goto a
	goto a
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, P, b, Q, n, o, s, R, S, e, i, T, U, V, j, t int32
	var d, f, W, X, Y, k, Z, aa, ab, u, v, w, x, y, l, p int32
	var ac, ad, ae, z, A, af, ag, c, B, C, D, E, ah, ai, F, G int32
	var q, H, I, J, K, g, L, N, O, h int32
	var aj int64
	_, _ = V, ab
	r = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == r {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 9094
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b)
	a = m.M
a:
	O = m.G1
	Fn2066(m, O+9068, 581, O+2406)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	if d == 0 {
		h = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	K = m.G1
	Fn2066(m, K+9068, 582, K+2406)
	a = m.M
	g = 0
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	x = b + 68
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	if p != ac {
		goto o
	}
	z = 24
p:
	A = *(*int32)(unsafe.Add(a, uint32(l+z)))
	if A == 0 {
		goto i
	}
	af = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, x, -2147483646, 0)
	a = m.M
	c = af
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, ai, b+64, int32(-2147483647), E)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		I = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if F != 0 {
		g = F
		goto h
	}
	goto d
t:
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
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto m
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+52740)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	d = j
	goto c
g:
	R = m.G1
	S = Fn2155(m, l3, l1+l2<<2, b+64, b+60, l2, n, R+9094)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < 0 {
		goto t
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 9094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106588
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+105968, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ag = m.Env.PyObject_VectorcallDict(m, l, x, int32(-2147483646), int32(0))
	a = m.M
	c = ag
	goto q
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+85)))
	if ad&8 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	z = ae
	goto p
}
func Fn2792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, s, t, w, u, X, Y, e, l, Z, aa, ab, n int32
	var x, h, y, o, z, ac, A, B, c, ad, p, ae, af, ag, C, D int32
	var ah, E, F, G, H, I, f, J, ai, i, aj, ak, al, am, an, q int32
	var K, L, j, N, O, P, Q, R, S, d, r, T, U, k int32
	var ao, g int64
	_, _, _ = ab, ad, ag
	v = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	W = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16784
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+105968, b)
	a = m.M
a:
	I = m.G1
	Fn2583(m, I+16761, 1074, I+2886)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		k = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn2583(m, N+16761, 1074, N+2886)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = j
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
m:
	ai = m.G2
	i = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	q = Fn2751(m, aj, ai+1298, ak, f, al, am, an)
	a = m.M
	if q == 0 {
		j = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+152))
	E = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if E != 0 {
		f = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		j = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	j = H
	goto d
n:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 60 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[29]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+923956+B<<2)+2556))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ad = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	u = 0
	X = m.G1
	Y = Fn2685(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+16784, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < u {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 16784
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn3356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var f, x, n, y, ad, z, A, g, ae, o, af, ag, ah, B, C, ai int32
	var D, E, F, G, H, c, t, I, J, aj, h, ak, al, am, an, ao int32
	var p, K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ap, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn3219(m, H+65212, 88, H+1058)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn3219(m, N+65212, 88, N+1058)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	p = Fn3224(m, ak, aj+1650, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		R = p
		S = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		c = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
o:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+929844+A<<2)+708))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	ae = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	Y = m.G1
	Z = Fn3331(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+65264)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 65264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, V, b, W, r, s, y, X, Y, f, i, Z, aa, ab, j, z int32
	var e, ac, A, ad, B, ae, k, af, ag, ah, C, D, ai, c, E, F int32
	var aj, G, ak, H, al, am, d, I, J, an, K, ao, L, ap, N, aq int32
	var ar, t, O, u, v, w, P, l, n, o, p, Q, R, g, q, S int32
	var T, U, h int32
	var as int64
	_, _ = ab, ah
	x = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	W = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == x {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 28672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+105968, b)
	a = m.M
a:
	U = m.G1
	Fn3539(m, U+28642, 120, U+3459)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	E = 122
	if c != 0 {
		goto m
	}
	F = 0
	u = F
	v = F
	w = E
h:
	Fn3516(m, u)
	a = m.M
	P = m.G1
	Fn3539(m, P+28642, w, P+3459)
	a = m.M
	l = v
	n = 0
i:
	if l == 0 {
		g = n
		goto c
	}
	o = l
	p = n
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		g = p
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		g = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		h = g
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		h = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = g
	goto b
o:
	ai = m.Env.PyObject_GetAttr(m, e, A)
	a = m.M
	c = ai
	goto g
p:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ac = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if B == 0 {
		goto o
	}
	ae = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, A)
	a = m.M
	c = ae
	goto g
e:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	e = j
	goto d
f:
	X = m.G1
	Y = Fn3636(m, l3, l1+l2<<2, b+64, b+76, l2, r, X+28672)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto p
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 28672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, i+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
m:
	aj = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if H == 0 {
		goto s
	}
	al = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = al
t:
	if d != 0 {
		goto u
	}
	u = c
	v = 0
	w = E
	goto h
s:
	am = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = am
	goto t
u:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	an = m.G5
	if d == an {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K <= 1073741823 {
		goto w
	}
	l = d
	n = d
	goto i
v:
	ao = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[46])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if N == 0 {
		goto x
	}
	aq = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	t = aq
y:
	O = m.G5
	if t == 0 {
		goto z
	}
	o = O
	p = t
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	l = d
	n = d
	goto i
x:
	ar = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	t = ar
	goto y
z:
	u = 0
	v = O
	w = 123
	goto h
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Y, b, Z, q, r, y, aa, ab, f, j, ac, ad, ae, k, z int32
	var g, af, A, ag, B, ah, l, ai, aj, ak, C, D, al, d, E, F int32
	var am, G, an, H, ao, ap, c, I, J, aq, ar, as, at, au, av, K int32
	var L, s, t, u, N, O, P, Q, R, S, T, n, h, aw, o, v int32
	var w, U, e, p, V, W, X, i int32
	var ax int64
	_, _ = ae, ak
	x = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Z = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == x {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 28601
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106588
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+105968, b)
	a = m.M
a:
	X = m.G1
	Fn3539(m, X+28571, 125, X+3459)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	E = 127
	if d != 0 {
		goto p
	}
	F = 0
	s = F
	t = F
	u = E
h:
	Fn3516(m, s)
	a = m.M
	N = m.G1
	Fn3539(m, N+28571, u, N+3459)
	a = m.M
	n = 0
	h = t
i:
	if h == 0 {
		e = n
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	o = n
	v = aw
	w = h
q:
	if 1073741823 < v {
		e = o
		goto c
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		e = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		i = e
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = e
	goto b
r:
	al = m.Env.PyObject_GetAttr(m, g, A)
	a = m.M
	d = al
	goto g
s:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	af = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[44])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if B == 0 {
		goto r
	}
	ah = m.T0[B].(func(*base.Module, int32, int32) int32)(m, g, A)
	a = m.M
	d = ah
	goto g
e:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto d
f:
	aa = m.G1
	ab = Fn3636(m, l3, l1+l2<<2, b+64, b+76, l2, q, aa+28601)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab < 0 {
		goto s
	}
	if l2 != 0 {
		g = f
		goto d
	}
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 28601
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+105968, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto f
j:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		n = R
		h = c
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	n = T
	h = c
	goto i
k:
	if O == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P <= 1073741823 {
		goto v
	}
	e = c
	goto c
p:
	am = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[47])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if H == 0 {
		goto w
	}
	ao = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ao
x:
	if c != 0 {
		goto y
	}
	s = d
	t = 0
	u = E
	goto h
w:
	ap = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = ap
	goto x
y:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ar&16 == 0 {
		goto j
	}
	as = m.G26
	if c == as {
		goto m
	}
	at = m.G14
	if c == at {
		goto m
	}
	au = m.G5
	if c != au {
		goto z
	}
m:
	av = m.G26
	O = base.B2i32(c == av)
	goto k
z:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	s = K
	t = c
	u = 128
	goto h
v:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	o = c
	v = Q
	w = c
	goto q
}
func Fn3649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Y, b, Z, q, r, y, aa, ab, f, j, ac, ad, ae, k, z int32
	var g, af, A, ag, B, ah, l, ai, aj, ak, C, D, al, d, E, F int32
	var am, G, an, H, ao, ap, c, I, J, aq, ar, as, at, K, L, s int32
	var t, u, N, O, P, Q, R, S, T, n, h, au, o, v, w, U int32
	var e, p, V, W, X, i int32
	var av int64
	_, _ = ae, ak
	x = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Z = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == x {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 28503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106588
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+105968, b)
	a = m.M
a:
	X = m.G1
	Fn3539(m, X+28473, 132, X+3459)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
g:
	E = 134
	if d != 0 {
		goto o
	}
	F = 0
	s = F
	t = F
	u = E
h:
	Fn3516(m, s)
	a = m.M
	N = m.G1
	Fn3539(m, N+28473, u, N+3459)
	a = m.M
	n = 0
	h = t
i:
	if h == 0 {
		e = n
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	o = n
	v = au
	w = h
p:
	if 1073741823 < v {
		e = o
		goto c
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		e = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = o
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		i = e
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		i = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = e
	goto b
q:
	al = m.Env.PyObject_GetAttr(m, g, A)
	a = m.M
	d = al
	goto g
r:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	af = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[44])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if B == 0 {
		goto q
	}
	ah = m.T0[B].(func(*base.Module, int32, int32) int32)(m, g, A)
	a = m.M
	d = ah
	goto g
e:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto d
f:
	aa = m.G1
	ab = Fn3636(m, l3, l1+l2<<2, b+64, b+76, l2, q, aa+28503)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab < 0 {
		goto r
	}
	if l2 != 0 {
		g = f
		goto d
	}
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 28503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+105968, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto f
j:
	if O == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P <= 1073741823 {
		goto v
	}
	e = c
	goto c
o:
	am = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[48])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if H == 0 {
		goto w
	}
	ao = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ao
x:
	if c != 0 {
		goto y
	}
	s = d
	t = 0
	u = E
	goto h
w:
	ap = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = ap
	goto x
y:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aq = m.G26
	if c == aq {
		goto l
	}
	ar = m.G14
	if c == ar {
		goto l
	}
	as = m.G5
	if c != as {
		goto z
	}
l:
	at = m.G26
	O = base.B2i32(c == at)
	goto j
z:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto j
	}
	s = K
	t = c
	u = 135
	goto h
u:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		n = R
		h = c
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	n = T
	h = c
	goto i
v:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	o = c
	v = Q
	w = c
	goto p
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, U, b, V, o, p, v, W, X, d, j, Y, Z, aa, k, w int32
	var q, x, ab, r, ac, f, y, l, ad, ae, af, z, A, B, ag, ah int32
	var ai, C, c, aj, ak, s, t, D, E, F, G, e, g, H, I, J int32
	var K, L, N, O, P, Q, h, n, R, S, T, i int32
	var al int64
	_, _ = aa, af
	u = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	V = m.G1
	al = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == u {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 27972
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106588
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+105968, b)
	a = m.M
a:
	T = m.G1
	Fn3539(m, T+27953, 476, T+3459)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	Q = m.G1
	Fn3539(m, Q+27953, 478, Q+3459)
	a = m.M
	h = 0
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = m.G32
	if aj == ak {
		goto n
	}
	e = 0
	g = c
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = 0
	K = Fn3535(m, g, H, I, J)
	a = m.M
	if e == J {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if K != 0 {
		h = K
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	ag = m.G20
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, B, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn3542(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	x = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ab, r, ac)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	q = k
	goto f
h:
	W = m.G1
	X = Fn3636(m, l3, l1+l2<<2, b+56, b+52, l2, o, W+27972)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 27972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	Y = m.G16
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+105968, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = t
	g = s
	H = b + 56
	I = 2
	goto o
}
func Fn3980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, r, s, x, t, Z, aa, e, k, ab, ac, ad, l int32
	var y, g, z, n, A, ae, B, C, f, af, o, ag, ah, ai, D, E int32
	var aj, F, G, H, I, J, c, u, K, L, ak, h, al, am, an, ao int32
	var ap, p, N, O, i, P, Q, R, S, T, U, d, q, V, W, j int32
	var aq, v int64
	_, _, _ = ad, af, ai
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == w {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 52574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+105968, b)
	a = m.M
a:
	J = m.G1
	Fn3797(m, J+52539, 1170, J+1634)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		j = d
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = T
	goto b
d:
	P = m.G1
	Fn3797(m, P+52539, 1170, P+1634)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	S = 0
	if R != 0 {
		d = S
		goto b
	}
	T = S
	U = i
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
n:
	ak = m.G2
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	p = Fn3975(m, al, ak+2000, am, c, an, ao, ap)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		d = p
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		T = p
		U = c
		goto h
	}
	d = p
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		c = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		i = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	i = I
	goto d
o:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54])))
	if A < 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ae != 28 {
		goto j
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54]))) = C
	f = *(*int32)(unsafe.Add(a, uint32(B+934196+C<<2)+2384))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(f))) = v
	af = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	t = 0
	Z = m.G1
	aa = Fn3957(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Z+52574, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < t {
		goto o
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 52574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn3986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, r, s, x, t, Z, aa, e, k, ab, ac, ad, l int32
	var y, g, z, n, A, ae, B, C, f, af, o, ag, ah, ai, D, E int32
	var aj, F, G, H, I, J, c, u, K, L, ak, h, al, am, an, ao int32
	var ap, p, N, O, i, P, Q, R, S, T, U, d, q, V, W, j int32
	var aq, v int64
	_, _, _ = ad, af, ai
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == w {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 52714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+105968, b)
	a = m.M
a:
	J = m.G1
	Fn3797(m, J+52679, 1198, J+1634)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		j = d
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	d = T
	goto b
d:
	P = m.G1
	Fn3797(m, P+52679, 1198, P+1634)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		d = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	S = 0
	if R != 0 {
		d = S
		goto b
	}
	T = S
	U = i
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
n:
	ak = m.G2
	h = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	p = Fn3975(m, al, ak+2002, am, c, an, ao, ap)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		d = p
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		T = p
		U = c
		goto h
	}
	d = p
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		c = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		i = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	i = I
	goto d
o:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
	if A < 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ae != 24 {
		goto j
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61]))) = C
	f = *(*int32)(unsafe.Add(a, uint32(B+934196+C<<2)+2456))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(f))) = v
	af = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	t = 0
	Z = m.G1
	aa = Fn3957(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Z+52714, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < t {
		goto o
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 52714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, h, ak, D, al, E, F, c, am, s, an, G, d, ao, t int32
	var H, ap, f, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, i, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, e, aB, B, aC int32
	var ac, j, ad, ae, k, C, af, r, ag, ah, ai, g int32
	var l, n int64
	_, _, _, _ = am, ao, ap, aB
	aj = m.G0
	b = aj - 32
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto j
	}
i:
	ak = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[65])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 44 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+936964+F<<2)+408))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	am = m.Env.PyObject_Init(m, c, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	g = c
a:
	m.G0 = b + 32
	return g
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d <= 536870910-h {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		g = s
		goto a
	}
	g = G
	goto a
k:
	t = d + h
	if t < 6 {
		f = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
e:
	if d < 1 {
		goto f
	}
	I = d & 3
	if uint32(d) < 4 {
		O = 0
		goto l
	}
	J = 0
	o = J
	K = J
m:
	p = f + o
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
	if d&2147483644 != u {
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
	v = f + P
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
	i = m.Env.PyTuple_New(m, h)
	a = m.M
	if i != 0 {
		goto o
	}
	k = 0
b:
	if h < 1 {
		goto p
	}
	C = f + d<<2
	af = d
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
	if f == b {
		g = k
		goto a
	}
	m.Env.PyMem_Free(m, f)
	a = m.M
	g = k
	goto a
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	av = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if av == T {
		goto r
	}
	x = i + 16
	y = f + d<<2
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[65])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 44 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[65]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+936964+ab<<2)+408))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(e))) = n
	aB = m.Env.PyObject_Init(m, e, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	j = e
h:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		k = j
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
g:
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ac = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	if ac == B {
		j = B
		goto h
	}
	j = ac
	goto h
}
func Fn4243(m *base.Module, l0 int32) {
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, b, s, t, c, u, v, d, w, x int32
	var e, y, z, f, A, B, g, C, D, h, E, F, i, G, H, j int32
	var I, J, k, K, L, l, N, O, n, P, Q, o, R, S, p, T int32
	var U, q, V, W, ag, X, r, ah, Y, ai int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+196))
	if aa == 0 {
		goto a
	}
	ab = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ab != 0 {
		goto a
	}
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae != ac+2208 {
		goto a
	}
	af = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if af != 0 {
		goto q
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ag = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[66])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[66]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+937460+r<<2+644))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn4446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, T, b, U, r, s, w, V, W, d, k, X, Y, Z, l, x int32
	var f, y, n, z, aa, A, B, g, ab, o, ac, ad, ae, C, D, af int32
	var E, F, G, H, I, e, J, ag, h, ah, ai, aj, ak, al, p, K int32
	var L, t, N, i, O, u, P, Q, c, q, R, S, j int32
	var am int64
	_, _, _ = Z, ab, ae
	v = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == v {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 64719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn4326(m, I+64646, 124, I+2051)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = c
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		j = c
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		j = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = c
	goto c
d:
	O = m.G1
	Fn4326(m, O+64646, 124, O+2051)
	a = m.M
	u = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		c = u
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		c = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = u
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
m:
	ag = m.G2
	h = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	p = Fn4433(m, ah, ag+2318, ai, e, aj, ak, al)
	a = m.M
	if p == 0 {
		i = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		c = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	c = p
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		e = E
		goto h
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
n:
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	if z < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69]))) = B
	g = *(*int32)(unsafe.Add(a, uint32(A+938852+B<<2)+836))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	ab = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	e = g
	goto h
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	V = m.G1
	W = Fn4431(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+64719)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto n
	}
	if l2 != 0 {
		f = d
		goto e
	}
	if d != 0 {
		f = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 64719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn4458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, J int32
	var K, L, N, O, P, h, n, Q, R, S, i int32
	var ak int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == u {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106588
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+105968, b)
	a = m.M
a:
	S = m.G1
	Fn4326(m, S+11146, 179, S+2051)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		i = h
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	P = m.G1
	Fn4326(m, P+11146, 186, P+2051)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G32
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	J = Fn4325(m, g, H, I)
	a = m.M
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if J != 0 {
		h = J
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	af = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn4329(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn4431(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+11169)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 11169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+105968, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = t
	g = s
	H = b + 56
	I = 2
	goto o
}
func Fn4713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+106093)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G15
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 64417
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+58562, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G63
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G35
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+11384)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn4656(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn4683(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G63
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 5348
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+67704)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G35
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn4666(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[78])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+5348, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn4666(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn4683(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[79])))
	J = 0
	Fn4664(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[78])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G23
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G23
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G23
	e = base.B2i32(f == a4)
	goto b
}
func Fn5010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, s, t, v, X, Y, e, k, Z, aa, ab, l, w int32
	var h, x, n, y, ac, z, A, c, ad, o, ae, af, ag, B, C, ah int32
	var D, E, F, G, H, f, I, ai, p, aj, ak, J, al, q, K, L int32
	var i, N, O, P, Q, R, S, d, r, T, U, j int32
	var am, g int64
	_, _, _ = ab, ad, ag
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 24289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn4640(m, H+24262, 1234, H+1823)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn4640(m, N+24262, 1234, N+1823)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
m:
	ai = m.G2
	p = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	q = Fn4923(m, aj, ai+2544, ak, f, J, J, al)
	a = m.M
	if q == 0 {
		i = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		d = q
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = q
		S = f
		goto h
	}
	d = q
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		f = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
n:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[81])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 52 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+940788+A<<2)+4076))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	ad = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	f = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	h = l
	goto e
g:
	X = m.G1
	Y = Fn4906(m, l3, l1+l2<<2, b+64, b+76, l2, s, X+24289)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto n
	}
	if l2 != 0 {
		h = e
		goto e
	}
	if e != 0 {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 24289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, S, b, T, t, u, z, U, V, g, o, W, X, Y, p, A int32
	var h, Z, aa, ab, ac, B, ad, ae, q, af, ag, ah, C, D, d, E int32
	var F, v, ai, aj, G, j, c, H, I, ak, J, al, K, am, an, e int32
	var k, L, N, l, i, ao, r, w, x, O, f, s, P, Q, R, n int32
	var ap int64
	_, _ = Y, ah
	y = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	T = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == y {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 28550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, q+105968, b)
	a = m.M
a:
	R = m.G1
	Fn4640(m, R+28523, 1572, R+1823)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		n = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Q
	if Q != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = f
	goto e
i:
	if 1073741823 < w {
		f = r
		goto b
	}
	O = w + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	if O != 0 {
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = r
	goto b
c:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	r = l
	w = ao
	x = i
	goto i
j:
	N = m.G1
	Fn4640(m, N+28523, 1574, N+1823)
	a = m.M
	l = 0
	i = L
	goto c
d:
	if j == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto n
	}
	f = c
	goto b
o:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d != 0 {
		goto p
	}
	E = m.G1
	Fn4640(m, E+28523, 1573, E+1823)
	a = m.M
	f = 0
	goto b
q:
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[88])))
	ab = m.Env.PyObject_GetOptionalAttr(m, h, aa, b+64)
	a = m.M
	if ab != 0 {
		goto o
	}
	ac = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < B {
		goto r
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = B + 1
r:
	ae = m.G5
	j = 0
	c = ae
	goto d
g:
	if l2 != 1 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	h = p
	goto f
h:
	U = m.G1
	V = Fn4906(m, l3, l1+l2<<2, b+64, b+76, l2, t, U+28550)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < 0 {
		goto q
	}
	if l2 != 0 {
		h = g
		goto f
	}
	if g != 0 {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 28550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 106588
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, o+105968, b+32)
	a = m.M
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto h
p:
	F = m.G26
	v = base.B2i32(d == F)
	if d == F {
		j = v
		c = d
		goto d
	}
	ai = m.G14
	if d == ai {
		j = v
		c = d
		goto d
	}
	aj = m.G5
	if d == aj {
		j = v
		c = d
		goto d
	}
	G = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if G < 0 {
		L = d
		goto j
	}
	j = G
	c = d
	goto d
m:
	ak = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[89])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if K == 0 {
		goto u
	}
	am = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	e = am
v:
	if e == 0 {
		L = c
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		l = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		l = e
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		l = e
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = e
	i = c
	goto c
n:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	r = c
	w = I
	x = c
	goto i
u:
	an = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	e = an
	goto v
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, j, ak, D, al, E, F, c, am, s, an, G, e, ao, t int32
	var H, ap, f, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, k, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, d, aB, B, aC int32
	var ac, l, ad, ae, n, C, af, r, ag, ah, ai, g int32
	var h, i int64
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 60 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+948356+F<<2)+352))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	am = m.Env.PyObject_Init(m, c, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	g = c
a:
	m.G0 = b + 32
	return g
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e <= 536870910-j {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		g = s
		goto a
	}
	g = G
	goto a
k:
	t = e + j
	if t < 6 {
		f = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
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
	p = f + o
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
	v = f + P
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
	C = f + e<<2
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
	if f == b {
		g = n
		goto a
	}
	m.Env.PyMem_Free(m, f)
	a = m.M
	g = n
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
	y = f + e<<2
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[90])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 60 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[90]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+948356+ab<<2)+352))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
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
func Fn5464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[91])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+4460)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn5466(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn5384(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[91])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+4460)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G59
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49344, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+106317, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[91])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+67831)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn5384(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn5400(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn5932(m *base.Module) int32 {
	a := m.M
	var r, b, f, s, t, h, u, v, i, d, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, j, c, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, k, g, aA, aB, l, e, aC, aD, aE, n, o, aF, p int32
	var q int32
	var aG, aH, aI, aJ, aK int64
	r = m.G0
	b = r - 144
	m.G0 = b
	f = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	h = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = h
	if h == 0 {
		goto a
	}
	u = m.G62
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	aH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aH
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	aI = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aI
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	j = m.Env.PyTuple_FromArray(m, b, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = j
	if j == 0 {
		goto a
	}
	c = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aJ
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aK = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aK
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = az
	k = m.Env.PyTuple_FromArray(m, b, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = k
	if k == 0 {
		goto a
	}
	g = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135]))) = p
	if p != 0 {
		q = 0
		goto b
	}
a:
	q = -1
b:
	m.G0 = b + 144
	return q
}
func Fn6221(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, c, a8, e, a9, ba, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(25))
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.Env.PyDict_SetItem(m, b, j, l)
	a = m.M
	if n < 0 {
		goto a
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	q = m.G5
	r = m.Env.PyDict_SetItem(m, b, p, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, b, t, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	G = m.G5
	H = m.Env.PyDict_SetItem(m, b, F, G)
	a = m.M
	if H < 0 {
		goto a
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143])))
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	S = m.G5
	T = m.Env.PyDict_SetItem(m, b, R, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[146])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[147])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[148])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[149])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[150])))
	am = m.G26
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[151])))
	aq = m.G14
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[152])))
	au = m.G14
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[153])))
	ay = m.G14
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[154])))
	aC = m.G26
	aD = m.Env.PyDict_SetItem(m, b, aB, aC)
	a = m.M
	if aD < 0 {
		goto a
	}
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[155])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.Env.PyDict_SetItem(m, b, aF, aH)
	a = m.M
	if aI < 0 {
		goto a
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[156])))
	aL = m.G5
	aM = m.Env.PyDict_SetItem(m, b, aK, aL)
	a = m.M
	if aM < 0 {
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[157])))
	aP = m.G5
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < 0 {
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[158])))
	aT = m.G5
	aU = m.Env.PyDict_SetItem(m, b, aS, aT)
	a = m.M
	if aU < 0 {
		goto a
	}
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[159])))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	aZ = m.Env.PyDict_SetItem(m, b, aW, aY)
	a = m.M
	if aZ < 0 {
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[160])))
	a2 = m.G5
	a3 = m.Env.PyDict_SetItem(m, b, a1, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[161])))
	a6 = m.G5
	a7 = m.Env.PyDict_SetItem(m, b, a5, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	a8 = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e {
		goto c
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	return c
b:
	h = m.G1
	Fn6231(m, h+87391, 3515, h+2714)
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
func Fn6306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, b, B, ac, ad, ae, g, af, ag, ah, ai, aj, C, D, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, E, F, au, av, aw, l, j, ax int32
	var ay, az, G, H, o, aA, aB, aC, aD, aE, aF, aG, aH, I, aI, k int32
	var aJ, aK, aL, J, K, L, h, aM, aN, aO, aP, aQ, aR, N, O, P int32
	var Q, aS, aT, aU, aV, q, aW, aX, c, i, aY, f, aZ, a0, a1, n int32
	var r, s, R, S, t, u, T, v, a2, w, U, a3, V, x, W, y int32
	var z, X, Y, A, Z, a4, e, p, a5, a6, aa, a7, a8, a9, d int32
	_ = am
	ab = m.G0
	b = ab - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B != 2 {
		goto j
	}
	ac = m.G1
	ad = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.Env.PyErr_SetString(m, ae, ac+106093)
	a = m.M
	d = 0
a:
	m.G0 = b + 32
	return d
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if af == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
		ag = m.G15
		ah = *(*int32)(unsafe.Add(a, uint32(ag)))
		m.Env.PyErr_SetNone(m, ah)
		a = m.M
		d = 0
		goto a
	}
	if B != 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+70)))
	if ai == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G1
	if aj != 0 {
		goto m
	}
	D = 64417
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+58562, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G63
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G35
	if c == i {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c == f {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if a1&64 == 0 {
		goto h
	}
	if i == 0 {
		goto o
	}
	n = 1
	if c == i {
		e = n
		goto b
	}
	if c == f {
		e = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if r != 0 {
		goto p
	}
	s = c
q:
	if s == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if R != i {
		s = R
		goto q
	}
	e = n
b:
	p = e
g:
	aa = p
s:
	if aa != 0 {
		goto d
	}
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	Q = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aS)+70)) = uint8(Q)
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+11384)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn6249(m, g, l1, b+28)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch aI {
	case 0:
		goto t
	case 1:
		h = k
		goto u
	default:
	}
e:
	h = 0
u:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = Fn6276(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G63
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 5348
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+67704)
		a = m.M
		d = 0
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+70)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F != 0 {
		goto x
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+69)) = uint8(au)
	av = m.G35
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn6259(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[162])))
	if ay != az {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H == 0 {
		P = j
		goto i
	}
	goto c
x:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+5348, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn6259(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn6276(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[163])))
	J = 0
	Fn6257(m, k, base.B2i32(aK == aL), J)
	a = m.M
	if k == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
v:
	if h == 0 {
		goto f
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[162])))
	if aQ != aR {
		d = h
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	P = h
	goto i
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a7 != 0 {
		d = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetNone(m, a9)
	a = m.M
	d = q
	goto a
h:
	a5 = m.Env.PyErr_GivenExceptionMatches(m, c, i)
	a = m.M
	if a5 != 0 {
		goto d
	}
	a6 = m.Env.PyErr_GivenExceptionMatches(m, c, f)
	a = m.M
	aa = a6
	goto s
o:
	V = 1
	if c == f {
		e = V
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if x == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= W {
		goto z
	}
	p = 0
	goto g
r:
	a2 = m.G23
	if i == a2 {
		e = n
		goto b
	}
	w = c
A:
	if w == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if U != f {
		w = U
		goto A
	}
	e = n
	goto b
p:
	S = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if !(1 <= S) {
		p = 0
		goto g
	}
	t = r + 16
	u = S + -1
C:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	v = base.B2i32(T == i) | base.B2i32(T == f)
	if v != 0 {
		e = v
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u + -1
		goto C
	}
	e = v
	goto b
B:
	a3 = m.G23
	p = base.B2i32(f == a3)
	goto g
y:
	A = c
D:
	if A == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if Z != f {
		A = Z
		goto D
	}
	e = V
	goto b
z:
	y = x + 16
	z = W + -1
F:
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = base.B2i32(X == f)
	if X == f {
		e = Y
		goto b
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto F
	}
	e = Y
	goto b
E:
	a4 = m.G23
	e = base.B2i32(f == a4)
	goto b
}
func Fn6409(m *base.Module, l0 int32) {
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, b, s, t, c, u, v, d, w, x int32
	var e, y, z, f, A, B, g, C, D, h, E, F, i, G, H, j int32
	var I, J, k, K, L, l, N, O, n, P, Q, o, R, S, p, T int32
	var U, q, V, W, ag, X, r, ah, Y, ai int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+196))
	if aa == 0 {
		goto a
	}
	ab = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ab != 0 {
		goto a
	}
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae != ac+3398 {
		goto a
	}
	af = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if af != 0 {
		goto q
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ag = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[164])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[164]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+956260+r<<2)+uint32(_consts[165]))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, y, S, i, z, p, A, q, B, r, T, U, s, C, t int32
	var D, j, V, W, X, u, Y, Z, E, v, w, F, aa, G, H, x int32
	var d, e, ab, ac, ad, ae, I, c, f, k, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94119
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn6231(m, Q+93612, 316, Q+2714)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 94119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+105968, b+32)
	a = m.M
	goto c
n:
	g = d + 2
	goto a
o:
	g = d + 3
	goto a
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = c
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		h = c
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		h = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = c
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = x
	e = b + 72 + x<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		g = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ac != 0 {
		goto s
	}
	g = d + 1
	goto a
k:
	u = 0
	Y = m.G1
	Z = Fn6662(m, l3, z, b+56, u, b+72, l2, i, Y+94119, u)
	a = m.M
	if Z < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	T = m.G1
	U = Fn6662(m, l3, z, b+56, r, b+72, l2, i, T+94119, r)
	a = m.M
	if U < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ae == 0 {
		goto o
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto r
	}
	goto b
	goto b
}
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, r, s, w, t, Y, Z, e, j, aa, ab, ac, k int32
	var x, f, y, l, z, ad, A, B, n, ae, o, af, ag, ah, C, D int32
	var ai, E, F, G, H, I, c, u, J, K, aj, g, ak, al, am, an int32
	var ao, p, L, N, h, O, P, Q, R, S, T, d, q, U, V, i int32
	var ap int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == v {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 45715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn6231(m, I+45483, 467, I+2714)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		i = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn6231(m, O+45483, 467, O+2714)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = h
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
n:
	aj = m.G2
	g = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	p = Fn6670(m, ak, aj+3495, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		h = c
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N == 0 {
		S = p
		T = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if E != 0 {
		c = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto d
o:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ad != 176 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[170]))) = B
	n = *(*int32)(unsafe.Add(a, uint32(A+956260+B<<2)+uint32(_consts[176])))
	base.MemoryFill(m, n, int32(0), int32(176))
	ae = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
	goto i
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	f = k
	goto e
g:
	t = 0
	Y = m.G1
	Z = Fn6662(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, Y+45715, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < t {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 45715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, s, t, x, u, Z, aa, f, l, ab, ac, ad, n int32
	var y, h, z, o, A, ae, B, C, c, af, p, ag, ah, ai, D, E int32
	var aj, F, G, H, I, J, d, v, K, L, ak, i, al, am, an, ao int32
	var ap, q, N, O, j, P, Q, R, S, T, U, e, r, V, W, k int32
	var aq, g int64
	_, _, _ = ad, af, ai
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == w {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 45715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 106588
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, p+105968, b)
	a = m.M
a:
	J = m.G1
	Fn6231(m, J+45523, 858, J+2714)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		k = e
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = T
	goto b
d:
	P = m.G1
	Fn6231(m, P+45523, 858, P+2714)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		e = 0
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	S = 0
	if R != 0 {
		e = S
		goto b
	}
	T = S
	U = j
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
n:
	ak = m.G2
	i = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	q = Fn6670(m, al, ak+3503, am, d, an, ao, ap)
	a = m.M
	if q == 0 {
		j = d
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		e = q
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		T = q
		U = d
		goto h
	}
	e = q
	goto b
j:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+152))
	F = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if F != 0 {
		d = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		j = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	j = I
	goto d
o:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	z = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	if A < 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ae != 56 {
		goto j
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[179]))) = C
	c = *(*int32)(unsafe.Add(a, uint32(B+956260+C<<2)+uint32(_consts[182])))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	af = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto i
f:
	if l2 != 1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	u = 0
	Z = m.G1
	aa = Fn6662(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+45715, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
		goto o
	}
	if l2 != 0 {
		h = f
		goto e
	}
	if f != 0 {
		h = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 45715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106588
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn6812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, q, V, W, e, j, X, Y, Z, k int32
	var w, c, aa, x, ab, y, ac, l, ad, ae, af, z, A, ag, g, B int32
	var C, ah, ai, n, aj, D, ak, al, d, E, am, F, an, G, ao, ap int32
	var h, H, I, aq, J, ar, as, r, s, K, L, N, O, P, f, i int32
	var Q, R, S, t int32
	var at int64
	_, _ = Z, af
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 61498
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106588
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+105968, b)
	a = m.M
a:
	S = m.G1
	Fn6231(m, S+61469, 1752, S+2714)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
g:
	if g != 0 {
		goto m
	}
	s = 1754
h:
	K = 0
	L = s
n:
	Fn6136(m, K)
	a = m.M
	N = m.G1
	Fn6231(m, N+61469, L, N+2714)
	a = m.M
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == O {
		t = 0
		goto f
	}
	f = P
	i = O
b:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	t = i
	goto f
o:
	ag = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	g = ag
	goto g
p:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	aa = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[184])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if y == 0 {
		goto o
	}
	ac = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	g = ac
	goto g
d:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto c
e:
	q = 0
	V = m.G1
	W = Fn6662(m, l3, l1+l2<<2, b+64, q, b+76, l2, o, V+61498, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < q {
		goto p
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 61498
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+105968, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(ai)+72))
	if g == ah {
		goto s
	}
	aj = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[184])))
	if n == 0 {
		goto t
	}
	ak = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = ak
u:
	E = 1755
	if d == 0 {
		s = E
		goto h
	}
	am = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[186])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if G == 0 {
		goto v
	}
	ao = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	h = ao
w:
	if h == 0 {
		K = d
		L = E
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		f = c
		i = h
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		f = c
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	i = h
	goto b
s:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[185])))
	if n == 0 {
		goto x
	}
	ar = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	r = ar
y:
	if r != 0 {
		f = c
		i = r
		goto b
	}
	s = 1756
	goto h
t:
	al = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = al
	goto u
v:
	ap = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	h = ap
	goto w
x:
	as = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	r = as
	goto y
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 6446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn6231(m, S+6414, 1910, S+2714)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 6446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn6830(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn6662(m, l3, z, b+56, u, b+72, l2, i, aa+6446, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn6662(m, l3, z, b+56, r, b+72, l2, i, V+6446, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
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
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn6832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 57439
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn6231(m, S+57364, 2006, S+2714)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 57439
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn6833(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn6662(m, l3, z, b+56, u, b+72, l2, i, aa+57439, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn6662(m, l3, z, b+56, r, b+72, l2, i, V+57439, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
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
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, y, U, i, z, p, A, q, B, r, V, W, s, C, t int32
	var D, j, X, Y, Z, u, aa, ab, E, v, w, F, ac, G, H, x int32
	var c, d, ad, ae, af, ag, I, e, f, k, J, K, L, N, g, l int32
	var ah, ai, aj, n, O, P, o, Q, R, S, h int32
	var ak int64
	_, _ = Z, aj
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	ak = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	S = m.G1
	Fn6231(m, S+143, 3323, S+2714)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn6924(m, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		h = k
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto p
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
q:
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if ac == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto q
	}
	x = G
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = x
	d = b + 72 + x<<2
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		g = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	u = 0
	aa = m.G1
	ab = Fn6662(m, l3, z, b+56, u, b+72, l2, i, aa+169, u)
	a = m.M
	if ab < u {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	V = m.G1
	W = Fn6662(m, l3, z, b+56, r, b+72, l2, i, V+169, r)
	a = m.M
	if W < r {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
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
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, d, j, X, Y, Z, k, w int32
	var q, x, aa, r, ab, f, y, l, ac, ad, ae, z, A, B, af, ag int32
	var ah, C, c, ai, aj, s, t, D, E, F, G, e, g, H, I, ak int32
	var al, J, K, L, N, O, P, h, n, Q, R, S, i int32
	var am int64
	_, _ = Z, ae
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	if l3 == u {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 68070
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106588
	ac = m.G16
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+105968, b)
	a = m.M
a:
	S = m.G1
	Fn7596(m, S+68058, 42, S+2777)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		i = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		i = h
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	P = m.G1
	Fn7596(m, P+68058, 43, P+2777)
	a = m.M
	h = 0
	goto i
d:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G32
	if ai == aj {
		goto n
	}
	e = 0
	g = c
	H = b + 68
	I = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	J = Fn7595(m, g, H, I)
	a = m.M
	if e == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if J != 0 {
		h = J
		goto i
	}
	goto c
p:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto q
	}
	af = m.G20
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn7598(m, r)
	a = m.M
	if C == 0 {
		goto c
	}
	c = C
	goto d
r:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[192])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[193])))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aa, r, ab)
	a = m.M
	if f == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	q = k
	goto f
h:
	V = m.G1
	W = Fn7636(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+68070)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		q = d
		goto f
	}
	if d != 0 {
		q = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 68070
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	X = m.G16
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+105968, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = t
	g = s
	H = b + 64
	I = 3
	goto o
}
func Fn7714(m *base.Module, l0 int32) {
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, b, s, t, c, u, v, d, w, x int32
	var e, y, z, f, A, B, g, C, D, h, E, F, i, G, H, j int32
	var I, J, k, K, L, l, N, O, n, P, Q, o, R, S, p, T int32
	var U, q, V, W, ag, X, r, ah, Y, ai int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+196))
	if aa == 0 {
		goto a
	}
	ab = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ab != 0 {
		goto a
	}
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if ae != ac+4377 {
		goto a
	}
	af = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if af != 0 {
		goto q
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto i
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	ag = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[195])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[195]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+970276+r<<2+1164))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn7958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[196])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+4460)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn7959(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn7818(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[196])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+4460)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G59
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[197])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[197])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49344, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+106317, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[196])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+67831)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn7818(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn7834(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn7977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var f, x, n, y, ad, z, A, g, ae, o, af, ag, ah, B, C, ai int32
	var D, E, F, G, H, c, t, I, J, aj, h, ak, al, am, an, ao int32
	var p, K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ap, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn7800(m, H+74648, 401, H+2662)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn7800(m, N+74648, 401, N+2662)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	p = Fn7944(m, ak, aj+4458, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		R = p
		S = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		c = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
o:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[200]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+971540+A<<2)+1948))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(g))) = V
	ae = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	f = l
	goto e
g:
	Y = m.G1
	Z = Fn7931(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+74697)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		f = e
		goto e
	}
	if e != 0 {
		f = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 74697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, e, O, j, P, Q, R, S, T, U, o, p, V, q, r, s int32
	var t, W, X, Y, Z, u, aa, ab, h, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, d, ap, k, aq, ar, as, at, au, l, v int32
	var w, av, aw, ax, ay, az, aA, n, x, y, b, aB, z, aC, aD, aE int32
	var aF, aG, aH, A, B, aI, C, D, g, E, F, aJ, G, aK, H, I int32
	var aL, aM, i, J, K, L, f, c int32
	_, _ = ao, au
	N = m.G0
	e = N - 32
	m.G0 = e
	O = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[205])))
	if j != P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Q == 0 {
		goto k
	}
	R = m.G1
	S = m.G6
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.Env.PyErr_SetString(m, T, R+4460)
	a = m.M
	c = -1
a:
	m.G0 = e + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	c = 1
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto e
	}
	W = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = W
c:
	if d != 0 {
		goto l
	}
	Fn8305(m, l1)
	a = m.M
	c = -1
	goto a
k:
	U = m.G5
	o = Fn8142(m, l1, U, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if q == 0 {
		f = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		f = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	f = l1
	goto b
d:
	aB = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[205])))
	if z != aC {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aD == 0 {
		goto o
	}
	aE = m.G1
	aF = m.G6
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	m.Env.PyErr_SetString(m, aG, aE+4460)
	a = m.M
	g = -1
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F == 0 {
		L = g
		goto g
	}
	c = g
	goto a
e:
	X = m.G59
	if j != X {
		goto h
	}
	Y = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+25)))
	if Z&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= u {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[206])))
	h = m.Env.PyObject_VectorcallMethod(m, ab, e+28, int32(-2147483647), int32(0))
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	ac = m.G4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_ExceptionMatches(m, ad)
	a = m.M
	if ae == 0 {
		d = h
		goto c
	}
	af = m.G1
	ag = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[206])))
	ai = m.Env.PyObject_HasAttr(m, l1, ah)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ag)
	a = m.M
	if ai != 0 {
		d = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ak
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+49344, e+16)
	a = m.M
	c = -1
	goto a
l:
	ap = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ap != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	ar = m.G1
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, ar+106317, e)
	a = m.M
	l = -1
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		c = l
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
p:
	av = m.G60
	aw = m.G1
	if k == av {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[205])))
	if k != ax {
		b = d
		goto d
	}
q:
	ay = m.G1
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	m.Env.PyErr_SetString(m, aA, ay+67831)
	a = m.M
	n = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = n
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = L
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+112))
	G = m.T0[aJ].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	if G == 0 {
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	if H == 0 {
		f = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	f = b
	goto b
o:
	aH = m.G5
	A = Fn8142(m, b, aH, l2)
	a = m.M
	if A != 1 {
		g = A
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	if C == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
r:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aM = Fn8158(m, aL, l2)
	a = m.M
	if aM != 0 {
		goto t
	}
	i = 0
u:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = i
		goto a
	}
	L = i
	goto g
t:
	i = -1
	goto u
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, s, t, w, Y, Z, e, k, aa, ab, ac, l, x int32
	var g, y, n, z, ad, A, B, f, ae, o, af, ag, ah, C, D, ai int32
	var E, F, G, H, I, c, u, J, K, aj, h, ak, al, am, an, ao int32
	var p, L, N, i, O, P, Q, R, S, T, d, q, U, V, j int32
	var ap, r int64
	_, _, _ = ac, ae, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	I = m.G1
	Fn8126(m, I+74863, 150, I+1010)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		j = d
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = S
	goto b
d:
	O = m.G1
	Fn8126(m, O+74863, 150, O+1010)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		d = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	R = 0
	if Q != 0 {
		d = R
		goto b
	}
	S = R
	T = i
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	p = Fn8302(m, ak, aj+4633, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = p
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N == 0 {
		S = p
		T = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		c = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
o:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[208])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[209])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[209]))) = B
	f = *(*int32)(unsafe.Add(a, uint32(A+974612+B<<2)+2012))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	ae = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	Y = m.G1
	Z = Fn8279(m, l3, l1+l2<<2, b+64, b+76, l2, s, Y+74893)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 74893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
}
func Fn8325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, r, s, v, Y, Z, e, k, aa, ab, ac, l, w int32
	var g, x, n, y, ad, z, A, f, ae, o, af, ag, ah, B, C, ai int32
	var D, E, F, G, H, c, t, I, J, aj, h, ak, al, am, an, ao int32
	var p, K, L, i, N, O, P, Q, R, S, d, q, T, U, j int32
	var ap, V int64
	_, _, _ = ac, ae, ah
	u = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	X = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == u {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+105968, b)
	a = m.M
a:
	H = m.G1
	Fn8126(m, H+74826, 197, H+1010)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = d
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		j = d
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = d
	goto c
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	d = R
	goto b
d:
	N = m.G1
	Fn8126(m, N+74826, 197, N+1010)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = 0
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	if P != 0 {
		d = Q
		goto b
	}
	R = Q
	S = i
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
n:
	aj = m.G2
	h = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	p = Fn8302(m, ak, aj+4636, al, c, am, an, ao)
	a = m.M
	if p == 0 {
		i = c
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		d = p
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L == 0 {
		R = p
		S = c
		goto h
	}
	d = p
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+152))
	D = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if D != 0 {
		c = D
		goto i
	}
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		i = E
		goto d
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	i = G
	goto d
o:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	x = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 20 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215]))) = A
	f = *(*int32)(unsafe.Add(a, uint32(z+974612+A<<2)+2084))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	ae = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
	goto i
f:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	Y = m.G1
	Z = Fn8279(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+74893)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		g = e
		goto e
	}
	if e != 0 {
		g = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 74893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
}
func Fn8719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, t, u, w, Y, Z, d, k, aa, ab, ac, l, x int32
	var c, ad, y, ae, z, af, n, ag, ah, ai, A, B, aj, e, h, f int32
	var C, D, E, ak, F, al, G, am, an, g, i, H, I, J, K, L int32
	var N, O, P, Q, o, p, q, R, S, r, s, T, U, V, j int32
	var ao int64
	_, _ = ac, ai
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	if l3 == v {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 106588
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+105968, b)
	a = m.M
a:
	V = m.G1
	Fn8515(m, V+94180, 965, V+1614)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
g:
	h = 0
	if e == h {
		o = h
		p = h
		q = h
		goto c
	}
	f = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if f != 0 {
		goto n
	}
	C = 0
	o = e
	p = C
	q = C
c:
	Fn8486(m, o)
	a = m.M
	Fn8486(m, p)
	a = m.M
	Fn8486(m, q)
	a = m.M
	R = m.G1
	Fn8515(m, R+94180, 968, R+1614)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		j = h
		goto b
	}
	r = S
	s = h
o:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		j = s
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		j = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = s
	goto b
p:
	aj = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	e = aj
	goto g
q:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	ad = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[219])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if z == 0 {
		goto p
	}
	af = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	e = af
	goto g
e:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	c = l
	goto d
f:
	Y = m.G1
	Z = Fn8615(m, l3, l1+l2<<2, b+64, b+76, l2, t, Y+94199)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto q
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 94199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b+32)
	a = m.M
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto f
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ak = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[220])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if G == 0 {
		goto t
	}
	am = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	g = am
u:
	if g != 0 {
		goto v
	}
	P = f
	Q = 0
w:
	o = 0
	p = P
	q = Q
	goto c
t:
	an = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	g = an
	goto u
v:
	i = m.Env.PyNumber_FloorDivide(m, f, g)
	a = m.M
	if i == 0 {
		o = g
		p = f
		q = 0
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	L = m.Env.PyNumber_Negative(m, i)
	a = m.M
	if L == 0 {
		P = 0
		Q = i
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	r = c
	s = L
	goto o
}
func Fn9061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, l, as, h, B, at, au, av, C, aw, ax, D, E, n, ay, F int32
	var b, r, G, d, e, az, aA, H, aB, s, I, t, J, u, K, v int32
	var L, N, aC, aD, aE, O, P, Q, R, S, T, c, w, U, V, x int32
	var y, W, aF, X, aG, Y, aH, aI, f, Z, aa, ab, aJ, ac, aK, ad int32
	var aL, ae, aM, aN, af, ag, ah, i, o, p, g, ai, aj, ak, al, am int32
	var an, ao, z, A, j, k, ap, aq, q int32
	_ = av
	ar = m.G0
	l = ar - 16
	m.G0 = l
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if h != 0 {
		goto p
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 25673
	at = m.G17
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, B+67114, l)
	a = m.M
q:
	am = 0
	an = 845
r:
	ao = m.G1
	Fn8790(m, ao+65379, an, ao+1770)
	a = m.M
	z = am
	A = 0
s:
	if z == 0 {
		q = A
		goto c
	}
	j = z
	k = A
d:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		q = k
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		q = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = k
c:
	m.G0 = l + 16
	return q
a:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if g == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	am = p
	an = o
	goto r
h:
	i = af
	o = ag
	p = ah
	g = 0
	goto a
i:
	d = G
	e = 0
j:
	if r != 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = m.G11
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != aA {
		goto u
	}
	if H <= d {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(aB+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I < 1073741824 {
		u = s
		K = I
		goto k
	}
	v = s
l:
	c = v
	w = d + 1
v:
	if e == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	x = 0
	y = 846
	W = Fn9063(m, l1, c)
	a = m.M
	if x <= W {
		goto w
	}
	i = b
	o = y
	p = c
	g = x
	goto a
x:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	if F != 0 {
		b = n
		r = F
		G = -1
		goto i
	}
	af = n
	ag = 845
	ah = 0
	goto h
p:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = m.G11
	if C == aw {
		goto y
	}
	ax = m.G13
	if C != ax {
		goto z
	}
y:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
A:
	b = h
	r = E
	G = 0
	goto i
z:
	n = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if n != 0 {
		goto x
	}
	goto q
m:
	aJ = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ac {
		goto B
	}
	aK = m.G26
	*(*int32)(unsafe.Add(a, uint32(aK))) = ac + 1
B:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = m.G26
	if 1073741823 < ad {
		j = c
		k = aL
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aM = m.G26
	if ae != 0 {
		j = c
		k = aM
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aN = m.G26
	j = c
	k = aN
	goto d
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	Q = m.G14
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		T = Q
		goto C
	}
	S = m.G14
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	T = S
C:
	z = e
	A = T
	goto s
t:
	L = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		c = L
		w = d
		goto v
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn8814(m, N, aD)
	a = m.M
	if aE != 0 {
		goto D
	}
	af = b
	ag = 845
	ah = e
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	v = u
	goto l
u:
	if H <= d {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		v = t
		goto l
	}
	u = t
	K = J
	goto k
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
w:
	if W == 0 {
		d = w
		e = c
		goto j
	}
	aF = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[221])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if Y == 0 {
		goto E
	}
	aH = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	f = aH
F:
	if f != 0 {
		goto G
	}
	i = b
	o = y
	p = c
	g = x
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	f = aI
	goto F
G:
	Z = m.Env.PySequence_Contains(m, f, l1)
	a = m.M
	if !(0 <= Z) {
		i = b
		o = y
		p = c
		g = f
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if Z != 1 {
		d = w
		e = c
		goto j
	}
	goto m
	goto m
}
func Fn9327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, F, b, G, o, p, s, H, I, e, j, J, K, L, k, t int32
	var c, f, N, O, g, P, Q, R, l, S, T, U, u, v, V, W int32
	var X, Y, Z, q, aa, ab, ac, ad, ae, w, af, ag, ah, h, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, x, y, z, A, B, n, d int32
	var C, D, E, i int32
	var at int64
	_, _ = L, U
	r = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	G = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == r {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 59590
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 106588
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, l+105968, b)
	a = m.M
b:
	E = m.G1
	Fn9133(m, E+59585, 255, E+3054)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		i = d
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = d
	goto c
g:
	if c == 0 {
		i = n
		goto c
	}
	d = n
	goto a
j:
	B = m.G1
	Fn9133(m, B+59585, A, B+3054)
	a = m.M
	n = 0
	goto g
d:
	z = m.Env.PyObject_RichCompare(m, c, g, int32(2))
	a = m.M
	if z != 0 {
		n = z
		goto g
	}
	A = 257
	goto j
n:
	ah = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[223])))
	ai = m.G5
	if h != ai {
		goto o
	}
	aj = m.G5
	ak = m.G26
	if c != aj {
		goto e
	}
	d = ak
	goto a
p:
	V = m.G25
	if f == V {
		goto d
	}
	W = m.G27
	if f != W {
		goto q
	}
	X = m.G26
	if c == g {
		d = X
		goto a
	}
	goto d
r:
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
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if N&8 == 0 {
		goto n
	}
	O = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[224])))
	P = m.G5
	if g != P {
		goto p
	}
	Q = m.G5
	R = m.G26
	if c != Q {
		goto d
	}
	d = R
	goto a
h:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	c = k
	goto f
i:
	H = m.G1
	I = Fn9283(m, l3, l1+l2<<2, b+64, b+76, l2, o, H+59590)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < 0 {
		goto r
	}
	if l2 != 0 {
		c = e
		goto f
	}
	if e != 0 {
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 59590
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, j+105968, b+32)
	a = m.M
	goto b
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
q:
	Y = m.G42
	if f != Y {
		goto d
	}
	Z = m.G26
	if c == g {
		d = Z
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != aa {
		goto k
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ab != ac {
		goto k
	}
	ad = m.G26
	if q == 1 {
		d = ad
		goto a
	}
	ae = m.G26
	w = 16
	af = m.Env.Memcmp(m, c+w, g+w, q)
	a = m.M
	if af == 0 {
		d = ae
		goto a
	}
k:
	ag = m.G14
	d = ag
	goto a
e:
	y = m.Env.PyObject_RichCompare(m, c, h, int32(2))
	a = m.M
	if y != 0 {
		n = y
		goto g
	}
	A = 259
	goto j
o:
	al = m.G25
	if f == al {
		goto e
	}
	am = m.G27
	if f != am {
		goto t
	}
	an = m.G26
	if c == h {
		d = an
		goto a
	}
	goto e
t:
	ao = m.G33
	if f != ao {
		goto e
	}
	ap = m.G26
	if c == h {
		d = ap
		goto a
	}
	aq = m.G14
	ar = m.G26
	as = m.Env.PyUnicode_Equal(m, c, h)
	a = m.M
	if as != 0 {
		goto u
	}
	x = aq
v:
	d = x
	goto a
u:
	x = ar
	goto v
}
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, v, S, f, w, n, x, o, y, T, U, p, z, q, A int32
	var g, V, W, X, Y, Z, B, r, s, C, aa, D, E, t, c, d int32
	var ab, ac, ad, ae, F, af, ag, u, G, h, H, I, i, J, K, e int32
	var j, ah, ai, aj, k, L, N, l, O, P, Q int32
	var ak int64
	_, _ = X, aj
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29034
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, g+105968, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	Q = m.G1
	Fn9133(m, Q+56117, 367, Q+3054)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 56135
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29034
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, j+105968, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	af = m.G55
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	u = 0
	Fn9168(m, ag, u, u)
	a = m.M
	G = m.G1
	Fn9133(m, G+56117, 371, G+3054)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == u {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	B = (2 - l2) & 3
	if B == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	C = B
q:
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if aa == 0 {
		e = r
		goto a
	}
	D = r + 1
	E = C + -1
	if E != 0 {
		r = D
		s = s + 4
		C = E
		goto q
	}
	t = D
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		e = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn9283(m, l3, w, b+56, b+72, l2, f, Y+56135)
	a = m.M
	if Z < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	T = m.G1
	U = Fn9283(m, l3, w, b+56, b+72, l2, f, T+56135)
	a = m.M
	if U < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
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
		goto r
	}
	goto b
	goto b
}
func Fn9361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, b, w, S, i, x, p, y, q, z, T, U, r, A, s, B int32
	var j, V, W, X, Y, Z, C, t, u, D, aa, E, F, v, c, d int32
	var ab, ac, ad, ae, G, e, f, k, H, I, J, K, g, l, af, ag int32
	var ah, n, L, N, o, O, P, Q, h int32
	var ai int64
	_, _ = X, ah
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ai = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 46233
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29034
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+105968, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Q = m.G1
	Fn9133(m, Q+46196, 495, Q+3054)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29034
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+105968, b+32)
	a = m.M
	goto c
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = Fn9359(m, l0, e, f)
	a = m.M
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		h = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		h = k
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = k
	goto e
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto p
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
q:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto q
	}
	v = E
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = v
	d = b + 72 + v<<2
r:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == 0 {
		g = c
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ac != 0 {
		goto s
	}
	g = c + 1
	goto a
k:
	Y = m.G1
	Z = Fn9283(m, l3, x, b+56, b+72, l2, i, Y+46233)
	a = m.M
	if Z < 0 {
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
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	T = m.G1
	U = Fn9283(m, l3, x, b+56, b+72, l2, i, T+46233)
	a = m.M
	if U < 0 {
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
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ad == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ae == 0 {
		goto o
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn9925(m *base.Module) int32 {
	a := m.M
	var V, b, i, W, j, k, l, X, n, o, Y, p, c, Z, aa, q int32
	var d, ab, ac, ad, r, s, ae, t, u, v, w, af, e, x, f, ag int32
	var ah, y, z, ai, A, g, aj, ak, B, al, am, C, h, an, ao, D int32
	var E, ap, F, G, aq, H, I, J, ar, K, L, as, N, O, P, Q int32
	var R, S, T, U int32
	var at, au, av int64
	V = m.G0
	b = V - 16
	m.G0 = b
	i = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	j = m.G5
	k = m.Env.PySlice_New(m, j, W, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234]))) = p
	if p == 0 {
		goto a
	}
	c = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))) = q
	if q == 0 {
		goto a
	}
	d = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	ad = m.G5
	r = m.Env.PySlice_New(m, ab, ac, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[241]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[243]))) = w
	if w == 0 {
		goto a
	}
	af = m.G1
	e = m.G5
	x = m.Env.PySlice_New(m, e, e, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[244]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[249]))) = A
	if A == 0 {
		goto a
	}
	g = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252]))) = B
	if B == 0 {
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = m.G1
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[253]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[258]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[260]))) = H
	if H == 0 {
		goto a
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[261]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[262]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[266]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[268]))) = T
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
func Fn9937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, d, F, G, H, I, J, e, o, K, p, q, f, r, L, s int32
	var t, N, g, O, P, h, Q, R, i, u, v, S, j, w, x, k int32
	var b, T, U, y, l, z, n, A, B, C, D, V, c int32
	E = m.G0
	d = E - 16
	m.G0 = d
	if l5 == 0 {
		goto g
	}
	F = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == F {
		goto h
	}
	G = m.G1
	H = m.G6
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.Env.PyErr_SetString(m, I, G+48930)
	a = m.M
	c = -1
a:
	m.G0 = d + 16
	return c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = m.G13
	if t != N {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < O {
		goto j
	}
	c = 0
	goto a
h:
	J = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if J == 0 {
		c = 0
		goto a
	}
	if l3 == 0 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = K
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
k:
	q = 1
	if l4 == 0 {
		c = q
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		s = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = L
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	c = q
	goto a
b:
	if l3 == 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if U&4 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 2 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
c:
	c = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= w {
		b = j
		goto b
	}
	x = w
	k = j
	goto f
i:
	P = m.G11
	if t != P {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < Q {
		goto s
	}
	c = 0
	goto a
r:
	v = m.Env.PyIter_Next(m, l0)
	a = m.M
	if v != 0 {
		b = v
		goto b
	}
	S = Fn9958(m)
	a = m.M
	c = S
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u < 1073741824 {
		x = u
		k = i
		goto f
	}
	b = i
	goto b
d:
	if l3 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto c
n:
	V = Fn9960(m, b, l3, l4)
	a = m.M
	if V == 0 {
		goto c
	}
	c = -1
	goto a
o:
	D = -1
	if y < 0 {
		c = D
		goto a
	}
	Fn9959(m, b)
	a = m.M
	c = D
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	goto c
}
func Fn10608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	v = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80239
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29034
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+105968, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn10542(m, P+80210, 95, P+3015)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 80239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29034
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+105968, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G71
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn10609(m, af)
	a = m.M
	F = m.G1
	Fn10542(m, F+80210, 99, F+3015)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn10598(m, l3, v, b+56, b+72, l2, f, X+80239)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G1
	T = Fn10598(m, l3, v, b+56, b+72, l2, f, S+80239)
	a = m.M
	if T < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn10610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	v = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 71995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29034
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+105968, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn10542(m, P+71967, 111, P+3015)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 71995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29034
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+105968, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G3
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn10609(m, af)
	a = m.M
	F = m.G1
	Fn10542(m, F+71967, 117, F+3015)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn10598(m, l3, v, b+56, b+72, l2, f, X+71995)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G1
	T = Fn10598(m, l3, v, b+56, b+72, l2, f, S+71995)
	a = m.M
	if T < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn10612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	v = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 73291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29034
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+105968, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn10542(m, P+73263, 132, P+3015)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 73291
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29034
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+105968, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G3
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn10609(m, af)
	a = m.M
	F = m.G1
	Fn10542(m, F+73263, 139, F+3015)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn10598(m, l3, v, b+56, b+72, l2, f, X+73291)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G1
	T = Fn10598(m, l3, v, b+56, b+72, l2, f, S+73291)
	a = m.M
	if T < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn10614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, u, R, f, v, n, w, o, x, S, T, p, y, q, z int32
	var g, U, V, W, X, Y, A, r, s, B, Z, C, D, t, c, d int32
	var aa, ab, ac, ad, E, ae, af, F, h, G, H, i, I, J, e, j int32
	var ag, ah, ai, k, K, L, l, N, O, P int32
	var aj int64
	_, _ = W, ai
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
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
	v = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 68683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29034
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+105968, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	P = m.G1
	Fn10542(m, P+68618, 163, P+3015)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 68683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 29034
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+105968, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G3
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn10609(m, af)
	a = m.M
	F = m.G1
	Fn10542(m, F+68618, 170, F+3015)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto e
j:
	A = (2 - l2) & 3
	if A == 0 {
		t = l2
		goto p
	}
	r = l2
	s = b + 72 + l2<<2
	B = A
q:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		e = r
		goto a
	}
	C = r + 1
	D = B + -1
	if D != 0 {
		r = C
		s = s + 4
		B = D
		goto q
	}
	t = C
p:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = t
	d = b + 72 + t<<2
r:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa == 0 {
		e = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab != 0 {
		goto s
	}
	e = c + 1
	goto a
k:
	X = m.G1
	Y = Fn10598(m, l3, v, b+56, b+72, l2, f, X+68683)
	a = m.M
	if Y < 0 {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	S = m.G1
	T = Fn10598(m, l3, v, b+56, b+72, l2, f, S+68683)
	a = m.M
	if T < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto i
s:
	ac = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ac == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 0 {
		goto o
	}
	E = c + 4
	if E != 2 {
		c = E
		d = d + 16
		goto r
	}
	goto b
	goto b
}
func Fn10940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, R, b, S, q, r, x, s, T, U, f, j, V, W, X, k int32
	var y, d, l, g, Y, Z, aa, ab, h, z, A, n, t, ac, o, ad int32
	var ae, af, B, C, ag, ah, D, E, ai, aj, c, F, G, ak, al, am int32
	var H, I, J, u, v, p, K, L, N, e, O, P, Q, i int32
	var an int64
	_, _ = X, af
	w = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	S = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	if l3 == w {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 26236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 106588
	ad = m.G16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+105968, b)
	a = m.M
a:
	Q = m.G1
	Fn10664(m, Q+26198, 614, Q+3421)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	if d == 0 {
		i = e
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		i = e
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto d
c:
	N = m.G1
	Fn10664(m, N+26198, 616, N+3421)
	a = m.M
	e = l
	goto b
h:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if c == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G11
	if ak != al {
		goto j
	}
	am = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if am == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto p
	}
	e = c
	goto b
k:
	aj = m.Env.PyObject_VectorcallDict(m, n, z, int32(-2147483646), int32(0))
	a = m.M
	c = aj
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(n+D)))
	if E == 0 {
		goto k
	}
	ai = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, z, -2147483646, 0)
	a = m.M
	c = ai
	goto h
q:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t)+85)))
	if ag&8 == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+28))
	D = ah
	goto l
r:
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
e:
	l = 0
	g = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[275])))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[276])))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	h = Fn10655(m, g+880144, l, Y, l, Z, aa, ab)
	a = m.M
	if h == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z = b + 68
	A = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[278])))
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[279])))
	if t != ac {
		goto q
	}
	D = 24
	goto l
f:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	d = k
	goto e
g:
	s = 0
	T = m.G1
	U = Fn10852(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, T+26236, s)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U < s {
		goto r
	}
	if l2 != 0 {
		d = f
		goto e
	}
	if f != 0 {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 26236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 106588
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+105968, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto g
t:
	if 1073741823 < u {
		goto c
	}
	L = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
m:
	if 1073741823 < v {
		e = p
		goto b
	}
	K = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		e = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = p
	goto b
j:
	J = m.Env.PySequence_List(m, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if J == 0 {
		goto t
	}
	v = u
	p = J
	goto m
p:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	v = I
	p = c
	goto m
}
func Fn11085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, Q, b, R, n, o, s, S, t, T, e, i, U, V, W, j int32
	var u, d, f, X, Y, Z, k, aa, ab, ac, v, w, x, y, z, l int32
	var p, ad, ae, af, A, B, ag, ah, c, C, D, E, F, ai, aj, G int32
	var H, q, I, J, K, L, g, N, O, P, h int32
	var ak int64
	_, _ = W, ac
	r = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	R = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == r {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 90724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+105968, b)
	a = m.M
a:
	P = m.G1
	Fn11031(m, P+90584, 87, P+1381)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	if d == 0 {
		h = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		h = g
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	L = m.G1
	Fn11031(m, L+90584, 88, L+1381)
	a = m.M
	g = 0
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	y = b + 68
	z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[282])))
	if p != ad {
		goto o
	}
	A = 24
p:
	B = *(*int32)(unsafe.Add(a, uint32(l+A)))
	if B == 0 {
		goto i
	}
	ag = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, y, -2147483646, 0)
	a = m.M
	c = ag
q:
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
	if c == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
r:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, aj, b+64, int32(-2147483647), F)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	q = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		J = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto e
	}
	J = I
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if G != 0 {
		g = G
		goto h
	}
	goto d
t:
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto m
	}
	X = m.G1
	Y = m.G6
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.Env.PyErr_SetString(m, Z, X+52740)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = j
	goto c
g:
	S = m.G1
	t = 0
	T = Fn11077(m, l3, l1+l2<<2, b+64, b+60, l2, n, S+90724, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T < t {
		goto t
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 90724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106588
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+105968, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ah = m.Env.PyObject_VectorcallDict(m, l, y, int32(-2147483646), int32(0))
	a = m.M
	c = ah
	goto q
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+85)))
	if ae&8 == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+28))
	A = af
	goto p
}
func Fn11664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, P, b, Q, n, o, s, R, S, e, i, T, U, V, j, t int32
	var d, f, W, X, Y, k, Z, aa, ab, u, v, w, x, y, l, p int32
	var ac, ad, ae, z, A, af, ag, c, B, C, D, E, ah, ai, F, G int32
	var q, H, I, J, K, g, L, N, O, h int32
	var aj int64
	_, _ = V, ab
	r = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	Q = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	if l3 == r {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 40153
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 106588
	Z = m.G16
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+105968, b)
	a = m.M
a:
	O = m.G1
	Fn11597(m, O+40117, 90, O+934)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
h:
	if d == 0 {
		h = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
	goto b
d:
	K = m.G1
	Fn11597(m, K+40117, 92, K+934)
	a = m.M
	g = 0
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	x = b + 68
	y = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[285])))
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[286])))
	if p != ac {
		goto o
	}
	z = 24
p:
	A = *(*int32)(unsafe.Add(a, uint32(l+z)))
	if A == 0 {
		goto i
	}
	af = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, x, -2147483646, 0)
	a = m.M
	c = af
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, ai, b+64, int32(-2147483647), E)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		I = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto e
	}
	I = H
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if F != 0 {
		g = F
		goto h
	}
	goto d
t:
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
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto m
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+52740)
	a = m.M
	goto d
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	d = j
	goto c
g:
	R = m.G1
	S = Fn11637(m, l3, l1+l2<<2, b+64, b+60, l2, n, R+40153)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S < 0 {
		goto t
	}
	if l2 != 0 {
		d = e
		goto c
	}
	if e != 0 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 40153
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 106588
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+105968, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto g
i:
	ag = m.Env.PyObject_VectorcallDict(m, l, x, int32(-2147483646), int32(0))
	a = m.M
	c = ag
	goto q
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p)+85)))
	if ad&8 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+28))
	z = ae
	goto p
}
func Fn12012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, u int32
	var W, g, k, X, v, l, w, x, y, z, h, A, n, o, p, Y int32
	var Z, q, B, aa, r, ab, ac, ad, C, ae, af, ag, ah, ai, aj, D int32
	var ak, al, am, E, an, F, ao, ap, aq, ar, as, G, at, au, av, aw int32
	var ax, ay, az, aA, i, H, I, aB, aC, c, J, b int32
	var aD, aE, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G25
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G25
	if s != L {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G26
	if base.F64_lt(aE, aD) == 0 {
		goto a
	}
	b = N
b:
	return b
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
d:
	aC = m.G14
	c = aC
	goto e
g:
	aB = m.G26
	if I < 0 {
		c = aB
		goto e
	}
	goto d
f:
	if i == 0 {
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
a:
	aA = m.G14
	return aA
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = ay - az
	goto f
c:
	ax = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	b = ax
	goto b
i:
	V = m.G27
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G27
	if u != W {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	if h == 0 {
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Y - Z
	if uint32(p) < 2 {
		i = q
		goto f
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto f
j:
	O = m.G27
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G26
	if base.F64_lt(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto a
	}
	b = Q
	goto b
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G26
	if base.F64_lt(d, float64(0)) == 0 {
		goto a
	}
	b = R
	goto b
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if 1 < uint32(t) {
		goto a
	}
	S = m.G26
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto b
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return U
u:
	T = m.G26
	if t == 0 {
		b = T
		goto b
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto v
n:
	ah = m.G33
	if f != ah {
		goto w
	}
	if l0 == l1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G33
	if ai != aj {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto h
	}
	return 0
o:
	aa = m.G25
	if u != aa {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.G26
	if base.F64_gt(e, base.F64_convert_i32_s(ab*(1-r&3))) != 0 {
		b = ac
		goto b
	}
	goto a
p:
	X = m.G26
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		c = X
		goto e
	}
	if uint32(l) < uint32(w) {
		goto d
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	ad = m.G26
	if base.F64_gt(e, float64(0)) == 0 {
		goto a
	}
	b = ad
	goto b
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	ae = m.G26
	if 1 < uint32(C) {
		b = ae
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	ag = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return ag
z:
	if C == 0 {
		goto a
	}
	af = m.G26
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = af
		goto b
	}
	goto A
w:
	an = m.G42
	if f != an {
		goto B
	}
	if l0 == l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G42
	if F != ao {
		goto C
	}
	ap = Fn12013(m, l0, l1)
	a = m.M
	return ap
h:
	al = m.G14
	am = m.G26
	if D < 0 {
		goto D
	}
	E = al
E:
	return E
D:
	E = am
	goto E
B:
	as = m.G38
	if f != as {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = m.G38
	if G != at {
		goto F
	}
	au = Fn12015(m, l0, l1)
	a = m.M
	return au
C:
	aq = m.G38
	if F != aq {
		goto c
	}
	ar = Fn12014(m, l0, l1)
	a = m.M
	return ar
F:
	av = m.G42
	if G != av {
		goto c
	}
	aw = Fn12016(m, l0, l1)
	a = m.M
	return aw
k:
	H = 0 - i
	goto l
}
func Fn12022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, Q, b, R, n, o, s, S, T, e, h, U, V, W, i, t int32
	var c, u, X, v, Y, w, Z, j, aa, ab, ac, x, y, ad, g, ae int32
	var af, d, z, A, B, C, ag, ah, D, E, F, p, k, q, G, H int32
	var I, J, K, L, f, N, O, P, l int32
	var ai int64
	_, _ = W, ac
	r = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	R = m.G1
	ai = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	if l3 == r {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 89177
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106588
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+105968, b)
	a = m.M
a:
	P = m.G1
	Fn11719(m, P+88524, 601, P+1278)
	a = m.M
	l = 0
e:
	m.G0 = b + 64
	return l
h:
	if g == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483646), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = m.G33
	if ag != ah {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D <= 1073741823 {
		goto q
	}
	f = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		l = f
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto e
r:
	ad = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	g = ad
	goto h
s:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
t:
	X = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[289])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if w == 0 {
		goto r
	}
	Z = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	g = Z
	goto h
f:
	if l2 != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	c = i
	goto d
g:
	S = m.G1
	T = Fn11904(m, l3, l1+l2<<2, b+56, b+52, l2, n, S+89177)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto s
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 89177
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106588
	U = m.G16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, h+105968, b+32)
	a = m.M
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
b:
	L = m.G1
	Fn11719(m, L+88524, 602, L+1278)
	a = m.M
	f = 0
	goto c
k:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
o:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto b
	}
	K = c
	goto k
v:
	if 1073741823 < p {
		goto b
	}
	H = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H == 0 {
		K = d
		goto k
	}
	goto b
l:
	if 1073741823 < q {
		f = k
		goto c
	}
	G = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = k
	goto c
p:
	F = m.Env.PyObject_Str(m, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == 0 {
		goto v
	}
	k = F
	q = p
	goto l
q:
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	k = d
	q = E
	goto l
}
func Fn12409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, b, j, ak, D, al, E, F, c, am, s, an, G, e, ao, t int32
	var H, ap, f, I, J, o, K, p, q, L, aq, N, ar, as, at, u int32
	var O, P, v, w, Q, au, R, S, k, T, av, x, y, z, U, aw int32
	var V, A, W, ax, X, Y, ay, az, Z, aA, aa, ab, d, aB, B, aC int32
	var ac, l, ad, ae, n, C, af, r, ag, ah, ai, g int32
	var h, i int64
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[291])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 60 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[291]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+1027876+F<<2)+472))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	am = m.Env.PyObject_Init(m, c, l0)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	g = c
a:
	m.G0 = b + 32
	return g
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e <= 536870910-j {
		goto k
	}
	ao = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
	goto a
d:
	s = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if G == s {
		g = s
		goto a
	}
	g = G
	goto a
k:
	t = e + j
	if t < 6 {
		f = b
		goto e
	}
	H = m.Env.PyMem_Malloc(m, t<<2)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	ap = m.Env.PyErr_NoMemory(m)
	a = m.M
	g = 0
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
	p = f + o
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
	v = f + P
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
	C = f + e<<2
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
	if f == b {
		g = n
		goto a
	}
	m.Env.PyMem_Free(m, f)
	a = m.M
	g = n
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
	y = f + e<<2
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[291])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 60 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[291]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+1027876+ab<<2)+472))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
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
