//go:build !arm64 && !amd64

package p148

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p147"
	"unsafe"
)

func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, g, W, h, i, c, u, X, Y, Z, v, aa, ab, w, x, y int32
	var j, ac, z, o, b, k, d, ad, ae, A, af, p, B, q, C, r int32
	var D, s, E, F, ag, ah, ai, G, H, I, J, K, L, l, n, N int32
	var O, aj, t, ak, al, P, am, Q, an, R, ao, ap, f, S, aq, T int32
	var e, U int32
	_ = Z
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		U = 0
		goto i
	}
	h = 0
	if l2 == h {
		f = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto j
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 98141
	X = m.G43
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, u+10539, g)
	a = m.M
	f = 0
b:
	Fn236(m, f)
	a = m.M
	S = 0
	Fn236(m, S)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == S {
		e = h
		goto a
	}
	T = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, T+37055, 500, T+2009)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	U = e
i:
	m.G0 = g + 16
	return U
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G11
	if v == aa {
		goto k
	}
	ab = m.G13
	if v != ab {
		goto l
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= 1073741823 {
		goto m
	}
	o = 0
	b = c
	k = 0
d:
	d = o
n:
	if k != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != ae {
		goto p
	}
	if A <= d {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B < 1073741824 {
		r = p
		D = B
		goto e
	}
	s = p
f:
	L = d + 1
	l = s
q:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	if n == 0 {
		t = l
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		t = l
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = aj
g:
	ak = m.G5
	if t == ak {
		d = L
		goto n
	}
	al = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < P {
		goto s
	}
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(am))) = P + 1
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G14
	if 1073741823 < Q {
		e = an
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	ao = m.G14
	if R != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G14
	e = ap
	goto a
l:
	y = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == y {
		f = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if z == 0 {
		f = j
		goto b
	}
	o = -1
	b = j
	k = z
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	x = 0
	o = x
	b = c
	k = x
	goto d
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		e = I
		goto a
	}
	K = m.G26
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	e = K
	goto a
o:
	E = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if E != 0 {
		L = d
		l = E
		goto q
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto c
	}
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn276(m, F, ah)
	a = m.M
	if ai != 0 {
		goto t
	}
	f = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	s = r
	goto f
p:
	if A <= d {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		s = q
		goto f
	}
	r = q
	D = C
	goto e
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, r, s, ab, t, u, ac, ad, ae int32
	var v, af, w, x, ag, ah, ai, aj, b int32
	var ak, al, y, e, am float64
	_ = X
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G25
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G25
	if d != B {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, al))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	Y = m.G27
	if f != Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G27
	if Z != aa {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ab * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G27
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(am, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G39
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G39
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G39
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G39
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	if l2 == 0 {
		goto q
	}
	P = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(P)
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, U+106731, c)
	a = m.M
	b = 0
	goto a
i:
	if l2 == 0 {
		goto r
	}
	ai = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = ai
	goto a
c:
	ah = Fn471(m, l0, l1, l2)
	a = m.M
	b = ah
	goto a
f:
	af = m.G27
	w = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ag = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ag
	goto a
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ae&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto s
	}
	b = l0
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = m.Env.PyLong_FromSsize_t(m, ac*(1-r&3)-t)
	a = m.M
	b = ad
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
r:
	aj = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aj
	goto a
}
func Fn803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn805(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn804(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn805(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn746(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn1156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, e, D, E, f, F, g, h, G, H, I, J, i, j, K int32
	var L, k, N, l, O, n, P, Q, o, R, S, T, p, q, U, r int32
	var s, V, W, X, t, Y, u, v, Z, aa, w, x, ab, y, ac, z int32
	var ad, A, ae, af, ag, ah, ai, aj, ak, al, am, an, b int32
	var B, d, ao float64
	_ = am
	C = m.G0
	c = C - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G25
	if e != D {
		goto g
	}
	E = m.G5
	if l1 == E {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = F * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	S = m.G27
	if e != S {
		goto l
	}
	T = m.G5
	if l1 == T {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = U * (1 - q&3)
	if r != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= 1073741823 {
		goto o
	}
	b = l0
	goto a
h:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	K = m.G39
	L = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if K != k {
		b = k
		goto a
	}
	N = m.G39
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < l {
		goto b
	}
	O = m.G39
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	if n != 0 {
		goto b
	}
	P = m.G39
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	Q = m.G1
	o = 0
	R = m.G5
	Fn925(m, l0, R, Q+106243, o)
	a = m.M
	b = o
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.Env.PyFloat_FromDouble(m, base.F64_sub(ao, d))
	a = m.M
	b = H
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	B = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(B, float64(-1)) != 0 {
		d = B
		goto e
	}
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	an = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = an
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ab = m.G39
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != y {
		b = y
		goto a
	}
	ac = m.G39
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < z {
		goto c
	}
	ad = m.G39
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	if A != 0 {
		goto c
	}
	ae = m.G39
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+106731, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G27
	u = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto d
	}
	Z = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X&1 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.Env.PyLong_FromSsize_t(m, V*(1-p&3)-r)
	a = m.M
	b = W
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, j, k, q, J, K, c, f, L, N, O, g, r int32
	var e, P, s, Q, t, R, h, S, T, U, u, v, V, d, l, w int32
	var x, y, z, n, A, B, C, D, i, E, F, G, o int32
	var W int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	I = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == p {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+106331, b)
	a = m.M
a:
	G = m.G1
	Fn1193(m, G+91622, 527, G+2429)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
f:
	l = 0
	if d == l {
		n = l
		goto g
	}
	w = m.Env.PyObject_Size(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn1179(m, n)
	a = m.M
	A = m.G1
	Fn1193(m, A+91622, 528, A+2429)
	a = m.M
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == B {
		o = l
		goto e
	}
	D = B
	i = C
m:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	o = D
	goto e
n:
	V = m.Env.PyObject_GetAttr(m, e, s)
	a = m.M
	d = V
	goto f
o:
	if c == 0 {
		goto a
	}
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
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, s)
	a = m.M
	d = R
	goto f
c:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	e = g
	goto b
d:
	J = m.G1
	K = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+91764)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+106331, b+32)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	z = m.Env.PyLong_FromSsize_t(m, w)
	a = m.M
	if z != 0 {
		D = z
		i = e
		goto m
	}
	n = 0
	goto g
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, k, l, p, n, G, H, d, f, I, J, K, g int32
	var q, c, r, s, L, N, e, t, u, O, v, w, x, y, h, z int32
	var A, i, P, Q, R, B, C, D, j int32
	var S int64
	_, _ = K, R
	o = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	F = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	if l3 == o {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 10142
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106331, b)
	a = m.M
a:
	D = m.G1
	Fn1659(m, D+10121, 86, D+2352)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
j:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
k:
	s = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, N, b+56, int32(-2147483646), int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	O = m.G42
	v = Fn1658(m, O, b+60, -2147483647)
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
	if v != 0 {
		h = v
		goto m
	}
l:
	y = m.G1
	Fn1659(m, y+10121, 93, y+2352)
	a = m.M
	h = 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		j = h
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = h
	goto c
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
	goto b
e:
	n = 0
	G = m.G1
	H = Fn1705(m, l3, l1+l2<<2, b+56, n, b+52, l2, k, G+10142, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H < n {
		goto j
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 10142
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, f+106331, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto e
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var d, K, r, L, s, N, j, O, P, Q, t, u, R, c, S, T int32
	var v, U, w, V, W, X, Y, f, x, y, z, g, A, B, C, k int32
	var Z int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 43262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+106331, b)
	a = m.M
a:
	C = m.G1
	Fn1914(m, C+43229, 68, C+2217)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = m.G11
	if S != T {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v <= U>>1 {
		goto m
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V+w<<2)))
	f = W
i:
	if f == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		g = f
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		g = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	c = R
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
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto n
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	c = N
	goto g
e:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	d = i
	goto b
f:
	F = m.G1
	G = Fn2001(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+43262)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 43262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn1893(m, c)
	a = m.M
	z = m.G1
	Fn1914(m, z+43229, 69, z+2217)
	a = m.M
	g = 0
	goto d
l:
	Y = Fn2009(m, c)
	a = m.M
	f = Y
	goto i
m:
	X = Fn2008(m, c)
	a = m.M
	f = X
	goto i
}
func Fn2052(m *base.Module) int32 {
	a := m.M
	var y, b, j, z, k, A, l, n, B, C, D, E, F, e, G, o int32
	var H, p, q, I, J, K, L, N, f, O, r, P, s, Q, R, S int32
	var T, U, V, g, W, t, X, u, Y, Z, aa, ab, ac, ad, h, ae int32
	var v, af, w, ag, ah, ai, aj, ak, al, c, am, i, x, d int32
	_, _, _, _, _, _, _, _, _, _ = A, F, H, N, P, U, X, ac, af, ak
	y = m.G0
	b = y - 80
	m.G0 = b
	j = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	A = m.Env.PyObject_GetOptionalAttr(m, z, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = l
		G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
		o = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
		H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+76)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if p != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = p
			O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
			P = m.Env.PyObject_GetOptionalAttr(m, O, r, b+76)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = s
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
				X = m.Env.PyObject_GetOptionalAttr(m, W, t, b+76)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = u
					ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
					af = m.Env.PyObject_GetOptionalAttr(m, ae, v, b+76)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if w != 0 {
						c = m.G1
						am = m.G11
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = am
						i = m.G9
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = w
						x = c + 923624
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = x
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = c + 923748
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = x
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = c + 923512
						d = 0
					} else {
						ag = m.Env.PyErr_Occurred(m)
						a = m.M
						if ag != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							ah = m.G1
							ai = m.G17
							aj = *(*int32)(unsafe.Add(a, uint32(ai)))
							ak = m.Env.PyErr_Format(m, aj, ah+77365, b+64)
							a = m.M
						}
						al = m.G1
						*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[21]))) = 0
						d = -1
					}
				} else {
					Y = m.Env.PyErr_Occurred(m)
					a = m.M
					if Y != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						Z = m.G1
						aa = m.G17
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = m.Env.PyErr_Format(m, ab, Z+77365, b+48)
						a = m.M
					}
					ad = m.G1
					*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[15]))) = 0
					d = -1
				}
			} else {
				Q = m.Env.PyErr_Occurred(m)
				a = m.M
				if Q != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					R = m.G1
					S = m.G17
					T = *(*int32)(unsafe.Add(a, uint32(S)))
					U = m.Env.PyErr_Format(m, T, R+77365, b+32)
					a = m.M
				}
				V = m.G1
				*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))) = 0
				d = -1
			}
		} else {
			q = -1
			I = m.Env.PyErr_Occurred(m)
			a = m.M
			if I != 0 {
				d = q
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
				J = m.G1
				K = m.G17
				L = *(*int32)(unsafe.Add(a, uint32(K)))
				N = m.Env.PyErr_Format(m, L, J+77365, b+16)
				a = m.M
				d = q
			}
		}
	} else {
		n = -1
		B = m.Env.PyErr_Occurred(m)
		a = m.M
		if B != 0 {
			d = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			C = m.G1
			D = m.G17
			E = *(*int32)(unsafe.Add(a, uint32(D)))
			F = m.Env.PyErr_Format(m, E, C+77365, b)
			a = m.M
			d = n
		}
	}
	m.G0 = b + 80
	return d
}
func Fn2246(m *base.Module) int32 {
	a := m.M
	var v, b, j, w, k, x, l, y, z, A, B, C, D, e, E, n int32
	var F, o, G, H, I, J, K, L, f, N, p, O, q, P, Q, R int32
	var S, T, U, g, V, r, W, s, X, Y, Z, aa, ab, ac, h, ad int32
	var t, ae, u, af, ag, ah, ai, aj, ak, c, i, d int32
	_, _, _, _, _, _, _, _, _, _ = x, C, F, K, O, T, W, ab, ae, aj
	v = m.G0
	b = v - 80
	m.G0 = b
	j = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	x = m.Env.PyObject_GetOptionalAttr(m, w, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = l
		E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
		n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
		F = m.Env.PyObject_GetOptionalAttr(m, E, n, b+76)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if o != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = o
			N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
			p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
			O = m.Env.PyObject_GetOptionalAttr(m, N, p, b+76)
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if q != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = q
				V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
				r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
				W = m.Env.PyObject_GetOptionalAttr(m, V, r, b+76)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if s != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))) = s
					ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
					t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
					ae = m.Env.PyObject_GetOptionalAttr(m, ad, t, b+76)
					a = m.M
					u = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if u != 0 {
						c = m.G1
						i = m.G9
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = u
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = c + 925588
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = c + 925500
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = c + 925392
						d = 0
					} else {
						af = m.Env.PyErr_Occurred(m)
						a = m.M
						if af != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
							ag = m.G1
							ah = m.G17
							ai = *(*int32)(unsafe.Add(a, uint32(ah)))
							aj = m.Env.PyErr_Format(m, ai, ag+77365, b+64)
							a = m.M
						}
						ak = m.G1
						*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39]))) = 0
						d = -1
					}
				} else {
					X = m.Env.PyErr_Occurred(m)
					a = m.M
					if X != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
						Y = m.G1
						Z = m.G17
						aa = *(*int32)(unsafe.Add(a, uint32(Z)))
						ab = m.Env.PyErr_Format(m, aa, Y+77365, b+48)
						a = m.M
					}
					ac = m.G1
					*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34]))) = 0
					d = -1
				}
			} else {
				P = m.Env.PyErr_Occurred(m)
				a = m.M
				if P != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
					Q = m.G1
					R = m.G17
					S = *(*int32)(unsafe.Add(a, uint32(R)))
					T = m.Env.PyErr_Format(m, S, Q+77365, b+32)
					a = m.M
				}
				U = m.G1
				*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32]))) = 0
				d = -1
			}
		} else {
			G = m.Env.PyErr_Occurred(m)
			a = m.M
			if G != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
				H = m.G1
				I = m.G17
				J = *(*int32)(unsafe.Add(a, uint32(I)))
				K = m.Env.PyErr_Format(m, J, H+77365, b+16)
				a = m.M
			}
			L = m.G1
			*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30]))) = 0
			d = -1
		}
	} else {
		y = m.Env.PyErr_Occurred(m)
		a = m.M
		if y != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			z = m.G1
			A = m.G17
			B = *(*int32)(unsafe.Add(a, uint32(A)))
			C = m.Env.PyErr_Format(m, B, z+77365, b)
			a = m.M
		}
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28]))) = 0
		d = -1
	}
	m.G0 = b + 80
	return d
}
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, F, b, G, l, n, r, o, H, I, e, g, J, K, L, h int32
	var s, d, N, t, O, u, P, i, Q, R, S, v, w, T, c, U int32
	var V, x, y, z, W, j, p, A, B, f, C, D, E, k int32
	var X int64
	_, _ = L, S
	q = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	G = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == q {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 18083
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+106331, b)
	a = m.M
a:
	E = m.G1
	Fn2266(m, E+18051, 207, E+777)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
g:
	if c == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = m.G13
	if U != V {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x <= 1073741823 {
		goto m
	}
	f = c
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		k = f
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = f
	goto d
n:
	T = m.Env.PyObject_GetAttr(m, d, t)
	a = m.M
	c = T
	goto g
o:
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
	N = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if u == 0 {
		goto n
	}
	P = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, t)
	a = m.M
	c = P
	goto g
e:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	d = h
	goto c
f:
	o = 0
	H = m.G1
	I = Fn2356(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, H+18083, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 18083
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, g+106331, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn2243(m, c)
	a = m.M
	B = m.G1
	Fn2266(m, B+18051, 209, B+777)
	a = m.M
	f = 0
	goto b
i:
	if 1073741823 < p {
		f = j
		goto b
	}
	A = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto b
l:
	z = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if z == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	j = z
	p = W
	goto i
m:
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	j = c
	p = y
	goto i
}
func Fn2475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2479(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2478(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2479(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2440(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2616(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn2615(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn2616(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2567(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	T = m.G16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, h+106331, b)
	a = m.M
a:
	H = m.G1
	Fn2591(m, H+91693, 418, H+2886)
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
	Fn2567(m, o)
	a = m.M
	B = m.G1
	Fn2591(m, B+91693, 420, B+2886)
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
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[46])))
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
	L = Fn2694(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, K+91764, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, f+106331, b+32)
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
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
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
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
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
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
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
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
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
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3261(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn3267(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn3261(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3213(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3839(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn3845(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn3839(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn3769(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4078(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4083(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4078(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4034(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4196(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4201(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4196(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4151(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4370(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4376(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4370(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4322(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4688(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn4694(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn4688(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn4616(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn4989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, g, W, l, h, c, s, X, Y, Z, t, aa, ab, u, v, w int32
	var i, ac, x, n, b, j, d, ad, ae, y, af, o, z, p, A, B int32
	var q, r, C, D, ag, ah, ai, E, F, G, H, I, J, K, k, L int32
	var N, aj, ak, al, am, O, an, P, ao, Q, ap, aq, f, R, ar, S int32
	var T, e, U int32
	_ = Z
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		U = 0
		goto i
	}
	l = 0
	if l2 == l {
		f = l
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c != 0 {
		goto j
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 98141
	X = m.G43
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, s+10539, g)
	a = m.M
	f = 0
b:
	Fn4616(m, f)
	a = m.M
	R = 0
	Fn4616(m, R)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ar == R {
		e = l
		goto a
	}
	S = 0
	Fn4949(m, S)
	a = m.M
	T = m.G1
	Fn4659(m, T+37055, 642, T+1823)
	a = m.M
	e = S
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	U = e
i:
	m.G0 = g + 16
	return U
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G11
	if t == aa {
		goto k
	}
	ab = m.G13
	if t != ab {
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto m
	}
	n = 0
	b = c
	j = 0
e:
	d = n
n:
	if j != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != ae {
		goto p
	}
	if y <= d {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
q:
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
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
d:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+87)))
	if al&16 != 0 {
		d = J
		goto n
	}
	am = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < O {
		goto r
	}
	an = m.G14
	*(*int32)(unsafe.Add(a, uint32(an))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = m.G14
	if 1073741823 < P {
		e = ao
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ap = m.G14
	if Q != 0 {
		e = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aq = m.G14
	e = aq
	goto a
l:
	w = 0
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == w {
		f = w
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if x == 0 {
		f = i
		goto b
	}
	n = -1
	b = i
	j = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	j = v
	goto e
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	G = m.G26
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G26
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
o:
	C = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto q
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn4694(m, D, ah)
	a = m.M
	if ai != 0 {
		goto s
	}
	f = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
p:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn5203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5199(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5204(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5199(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5160(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5417(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn5422(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn5417(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn5379(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn5580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, U, l, p, V, W, d, q, X, n, Y, g, r, s, Z int32
	var aa, ab, t, b, ac, ad, j, e, u, v, w, x, ae, y, o, af int32
	var z, f, h, i, A, B, C, D, E, F, G, H, I, J, K, L int32
	var k, N, O, P, Q, R, S int32
	T = m.G0
	c = T - 16
	m.G0 = c
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[48])))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		d = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[48])))
	d = W
j:
	q = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	n = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, X, n, Y)
	a = m.M
	if g == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	b = g
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = m.G32
	if ac != ad {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
m:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ae = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[51])))
	if y == 0 {
		goto o
	}
	f = y
	h = j
	i = e
	A = c + 8
	B = 1
p:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
q:
	D = m.Env.PyObject_Vectorcall(m, h, A, B, f)
	a = m.M
	if i == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if D == 0 {
		goto a
	}
	Q = D
r:
	if d == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	m.G0 = c + 16
	return Q
a:
	P = m.G1
	Fn5524(m, P+52640, 389, P+2186)
	a = m.M
	Q = 0
	goto r
k:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s == 0 {
		goto s
	}
	Z = m.G20
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_GivenExceptionMatches(m, s, aa)
	a = m.M
	if ab == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	t = Fn5565(m, n)
	a = m.M
	if t == 0 {
		goto a
	}
	b = t
	goto d
h:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
o:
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
	k = j
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	af = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
	if z == o {
		k = b
		goto h
	}
	f = z
	h = b
	i = o
	A = c + 12
	B = -2147483648
	goto p
}
func Fn5590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[52])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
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
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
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
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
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
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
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
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn6096(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[53])))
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
	e = Fn6102(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn6290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6286(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn6292(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn6286(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn6160(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn6348(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var e, l, n, v, w int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3390 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto f
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto e
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
f:
	return
}
func Fn6511(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, b, o, p, c, q, r, d, s, t int32
	var e, u, v, f, w, x, g, y, z, h, A, B, i, C, D, j int32
	var E, F, k, G, H, l, I, J, U, K, n, V, L, W int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+196))
	if O == 0 {
		goto a
	}
	P = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S != Q+3452 {
		goto a
	}
	T = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if T != 0 {
		goto m
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	U = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	if 7 < n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if V != 52 {
		goto n
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54]))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(L+958820+n<<2)+uint32(_consts[55]))) = l0
	return
m:
	return
n:
	W = *(*int32)(unsafe.Add(a, uint32(K)+160))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto m
}
func Fn6582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, b int32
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
	b = 0
a:
	return b
}
func Fn6597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var b int32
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
	b = 0
a:
	return b
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106331, b)
	a = m.M
a:
	D = m.G1
	Fn6255(m, D+56875, 1766, D+2714)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[58])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G5
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn6687(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+56936, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 56936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6160(m, e)
	a = m.M
	A = m.G1
	Fn6255(m, A+56875, 1768, A+2714)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn6840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 14492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106331, b)
	a = m.M
a:
	D = m.G1
	Fn6255(m, D+14463, 1770, D+2714)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G5
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn6687(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+14492, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 14492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6160(m, e)
	a = m.M
	A = m.G1
	Fn6255(m, A+14463, 1772, A+2714)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn6841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 69896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106331, b)
	a = m.M
a:
	D = m.G1
	Fn6255(m, D+69733, 1774, D+2714)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[60])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G5
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn6687(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+69896, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 69896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6160(m, e)
	a = m.M
	A = m.G1
	Fn6255(m, A+69733, 1776, A+2714)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn6842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 27611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106331, b)
	a = m.M
a:
	D = m.G1
	Fn6255(m, D+27582, 1778, D+2714)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G5
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn6687(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+27611, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 27611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6160(m, e)
	a = m.M
	A = m.G1
	Fn6255(m, A+27582, 1780, A+2714)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 9311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106331, b)
	a = m.M
a:
	D = m.G1
	Fn6255(m, D+9282, 1782, D+2714)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[62])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G5
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn6687(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+9311, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 9311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn6160(m, e)
	a = m.M
	A = m.G1
	Fn6255(m, A+9282, 1784, A+2714)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn7002(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[63])))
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
	e = Fn7012(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn7150(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[64])))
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
	e = Fn7159(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn7307(m *base.Module, l0 int32) int32 {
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
	e = Fn7310(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn7452(m *base.Module, l0 int32) int32 {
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
	e = Fn7460(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn7619(m *base.Module, l0 int32) int32 {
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
	e = Fn7624(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn7824(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[68])))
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
	e = Fn7829(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn7864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7860(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn7866(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn7860(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn7806(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8187(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn8193(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn8187(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8127(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn8262(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, b, o, p, c, q, r, d, s, t int32
	var e, u, v, f, w, x, g, y, z, h, A, B, i, C, D, j int32
	var E, F, k, G, H, l, I, J, U, K, n, V, L, W int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+196))
	if O == 0 {
		goto a
	}
	P = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S != Q+4652 {
		goto a
	}
	T = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if T != 0 {
		goto m
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	U = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	if 7 < n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if V != 52 {
		goto n
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[69]))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(L+977172+n<<2+2408))) = l0
	return
m:
	return
n:
	W = *(*int32)(unsafe.Add(a, uint32(K)+160))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto m
}
func Fn8410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, c, u, l, aa, ab, ac, f, p, ad, ae, af, ag, q, g, r int32
	var s, v, ah, ai, aj, w, x, y, z, A, d, B, n, C, ak, D int32
	var E, i, al, am, F, G, H, I, e, t, J, K, an, j, ao, ap int32
	var aq, ar, as, o, L, N, k, O, P, Q, R, S, T, h, U, V int32
	var W, X, b int32
	var Y int64
	_, _ = ac, al
	Z = m.G0
	c = Z - 32
	m.G0 = c
	if l2 < 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 43137
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 29040
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+106331, c)
	a = m.M
	b = u
a:
	m.G0 = c + 32
	return b
i:
	if l3 == 0 {
		goto e
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < f {
		b = f
		goto a
	}
	if p == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if ae&4 != 0 {
		q = p
		goto j
	}
	af = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if af == 0 {
		b = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	q = ag
j:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		b = f
		goto a
	}
	if q < 1 {
		d = g
		goto c
	}
	r = l1 + l2<<2
	s = l3 + 16
	v = q
k:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = m.Env.PyDict_SetItem(m, g, ah, ai)
	a = m.M
	if aj <= -1 {
		goto l
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = g
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto k
f:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	b = W
	goto a
c:
	B = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71])))
	if C < 1 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ak != 16 {
		goto g
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71]))) = E
	i = *(*int32)(unsafe.Add(a, uint32(D+977172+E<<2)+2588))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(i))) = Y
	al = m.Env.PyObject_Init(m, i, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	e = i
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
o:
	an = m.G2
	j = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	o = Fn8348(m, ao, an+4677, ap, e, aq, ar, as)
	a = m.M
	if o == 0 {
		k = e
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		h = o
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N == 0 {
		S = e
		T = o
		goto h
	}
	h = o
b:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		b = h
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		b = h
		goto a
	}
	W = h
	X = d
	goto f
e:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		d = A
		goto c
	}
	b = 0
	goto a
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		b = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z == 0 {
		W = f
		X = g
		goto f
	}
	b = f
	goto a
h:
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = T
	goto b
d:
	O = m.G1
	Fn8159(m, O+43103, 370, O+1010)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		h = 0
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	R = 0
	if Q != 0 {
		h = R
		goto b
	}
	S = k
	T = R
	goto h
g:
	am = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[am].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		e = F
		goto m
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		k = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	k = I
	goto d
}
func Fn8557(m *base.Module, l0 int32) int32 {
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
	e = Fn8555(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn8687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, c, f, C, d, D, E, F, g, G, h, i, H, I, J, K int32
	var j, k, L, l, n, N, o, O, p, P, q, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, r, ac, s, t, u, ad, v, w, ae int32
	var af, x, ag, y, z, ah, ai, aj, b int32
	var ak, al, A, e, am float64
	_ = Y
	B = m.G0
	c = B - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G25
	if f != C {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = m.G25
	if d != D {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	E = m.Env.PyFloat_FromDouble(m, base.F64_add(ak, al))
	a = m.M
	b = E
a:
	m.G0 = c + 16
	return b
g:
	Z = m.G27
	if f != Z {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G27
	if aa != ab {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = ac * (1 - r&3)
	if s != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 1073741823 {
		goto l
	}
	b = l1
	goto a
h:
	F = m.G27
	if d != F {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = G * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if J&1 == 0 {
		goto d
	}
	K = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto d
	}
	L = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = L
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(e, am))
	a = m.M
	b = I
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	A = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		e = A
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto b
	}
	N = m.G39
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if N != o {
		b = o
		goto a
	}
	O = m.G39
	p = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < p {
		goto b
	}
	P = m.G39
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	if q != 0 {
		goto b
	}
	Q = m.G39
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+106731, c)
	a = m.M
	b = 0
	goto a
i:
	aj = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aj
	goto a
c:
	ai = Fn8689(m, l0, l1)
	a = m.M
	b = ai
	goto a
f:
	ag = m.G27
	y = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto c
	}
	ah = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ah
	goto a
j:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af&1 == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = ad * (1 - u&3)
	if v != 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto s
	}
	b = l0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	b = l1
	goto a
r:
	ae = m.Env.PyLong_FromSsize_t(m, v+s)
	a = m.M
	b = ae
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
}
func Fn8712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, H, b, I, p, q, t, J, K, d, f, L, N, O, g, u int32
	var c, P, v, Q, w, R, h, S, T, U, x, y, V, i, j, W int32
	var z, X, A, Y, Z, k, B, l, r, C, D, n, o, E, F, G int32
	var e int32
	var aa int64
	_, _ = O, U
	s = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	I = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	if l3 == s {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46861
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 106951
	S = m.G16
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+106331, b)
	a = m.M
a:
	G = m.G1
	Fn8569(m, G+46842, 377, G+1614)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	j = 0
	if i == j {
		r = j
		goto g
	}
	W = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[80])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if A == 0 {
		goto j
	}
	Y = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	k = Y
k:
	B = 0
	if k == B {
		r = B
		goto g
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto l
	}
	r = k
g:
	Fn8540(m, i)
	a = m.M
	Fn8540(m, r)
	a = m.M
	C = m.G1
	Fn8569(m, C+46842, 382, C+1614)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		e = j
		goto b
	}
	n = j
	o = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		e = n
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if F != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto b
n:
	V = m.Env.PyObject_GetAttr(m, c, v)
	a = m.M
	i = V
	goto f
o:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if w == 0 {
		goto n
	}
	R = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	i = R
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	c = g
	goto c
e:
	J = m.G1
	K = Fn8670(m, l3, l1+l2<<2, b+64, b+76, l2, p, J+46861)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 46861
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 106951
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+106331, b+32)
	a = m.M
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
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
	Z = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	k = Z
	goto k
}
func Fn8827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, u, ad, v, q, w, ae, x, y, r, z, A, B, g int32
	var C, D, o, af, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ag, N, O, P, Q, R, S, T, U, V, W, c int32
	var ah, k, X, Y, f, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[81])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ag, l1, L)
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
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = d
a:
	if e != 0 {
		k = e
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		f = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = f
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
r:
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
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if x != 0 {
		goto v
	}
	y = 6
w:
	if x == -1 {
		goto x
	}
	r = y
y:
	if r == 0 {
		goto z
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	v = -1
	goto k
t:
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
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	E = 0
C:
	p = E
A:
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
z:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto u
	}
	n = b
	goto d
v:
	y = 0
	goto w
x:
	r = 5
	goto y
B:
	E = -1
	goto C
s:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, e, D, E, f, F, g, h, G, H, I, J, i, j, K int32
	var L, k, N, l, O, n, P, Q, o, R, S, T, p, q, U, r int32
	var s, V, W, X, t, Y, u, v, Z, aa, w, x, ab, y, ac, z int32
	var ad, A, ae, af, ag, ah, ai, aj, ak, al, am, an, b int32
	var B, d, ao float64
	_ = am
	C = m.G0
	c = C - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G25
	if e != D {
		goto g
	}
	E = m.G5
	if l1 == E {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = F * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	S = m.G27
	if e != S {
		goto l
	}
	T = m.G5
	if l1 == T {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(p) {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = U * (1 - q&3)
	if r != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= 1073741823 {
		goto o
	}
	b = l0
	goto a
h:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = *(*int32)(unsafe.Add(a, uint32(J)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto b
	}
	K = m.G39
	L = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, L)
	a = m.M
	if K != k {
		b = k
		goto a
	}
	N = m.G39
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < l {
		goto b
	}
	O = m.G39
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	if n != 0 {
		goto b
	}
	P = m.G39
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b:
	Q = m.G1
	o = 0
	R = m.G5
	Fn9066(m, l0, R, Q+106243, o)
	a = m.M
	b = o
	goto a
e:
	ao = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	H = m.Env.PyFloat_FromDouble(m, base.F64_sub(ao, d))
	a = m.M
	b = H
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	B = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(B, float64(-1)) != 0 {
		d = B
		goto e
	}
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	an = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = an
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ab = m.G39
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ab != y {
		b = y
		goto a
	}
	ac = m.G39
	z = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < z {
		goto c
	}
	ad = m.G39
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	if A != 0 {
		goto c
	}
	ae = m.G39
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+106731, c)
	a = m.M
	b = 0
	goto a
f:
	Y = m.G27
	u = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto d
	}
	Z = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if X&1 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto p
	}
	b = l0
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = m.Env.PyLong_FromSsize_t(m, V*(1-p&3)-r)
	a = m.M
	b = W
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	b = l0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
}
func Fn9073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var K, c, L, N, O, P, Q, e, q, r, f, s, R, t, S, g int32
	var u, T, v, w, h, x, U, y, z, V, i, W, X, j, Y, Z int32
	var k, A, B, aa, l, C, D, n, b, ab, ac, E, o, F, p, G int32
	var H, I, J, ad, d int32
	K = m.G0
	c = K - 16
	m.G0 = c
	if l6 == 0 {
		goto g
	}
	L = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == L {
		goto h
	}
	N = m.G1
	O = m.G6
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	m.Env.PyErr_SetString(m, P, N+49159)
	a = m.M
	d = -1
a:
	m.G0 = c + 16
	return d
b:
	d = 1
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = m.G13
	if z != V {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i < W {
		goto j
	}
	d = 0
	goto a
h:
	Q = m.Env.PyDict_Next(m, l0, l2, c+12, c+8)
	a = m.M
	if Q == 0 {
		d = 0
		goto a
	}
	if l5 == 0 {
		goto k
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto l
	}
	d = -1
	goto a
k:
	if l3 == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		v = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = T
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
m:
	w = 1
	if l4 == 0 {
		d = w
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		y = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = U
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	d = w
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
p:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		t = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = R
q:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto b
c:
	if l5 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	b = n
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0+i<<2+16)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= C {
		b = l
		goto c
	}
	D = C
	n = l
	goto d
i:
	X = m.G11
	if z != X {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < Y {
		goto t
	}
	d = 0
	goto a
s:
	B = m.Env.PyIter_Next(m, l0)
	a = m.M
	if B != 0 {
		b = B
		goto c
	}
	aa = Fn9041(m)
	a = m.M
	d = aa
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(Z+j<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A < 1073741824 {
		D = A
		n = k
		goto d
	}
	b = k
	goto c
r:
	if l3 == 0 {
		goto e
	}
	if l4 == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if ac&4 == 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 2 {
		goto v
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	goto b
e:
	if l3 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto b
u:
	ad = Fn9075(m, b, l3, l4)
	a = m.M
	if ad == 0 {
		goto b
	}
	d = -1
	goto a
v:
	J = -1
	if E < 0 {
		d = J
		goto a
	}
	Fn9074(m, b)
	a = m.M
	d = J
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	goto b
}
func Fn9089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 95783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106331, b)
	a = m.M
a:
	D = m.G1
	Fn8845(m, D+95707, 491, D+1770)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[84])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G14
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G14
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G14
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[83])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn9006(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+95783, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 95783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn8804(m, e)
	a = m.M
	A = m.G1
	Fn8845(m, A+95707, 493, A+1770)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, d, j, N, O, P, t, u, v, Q, R, w, k int32
	var x, y, z, A, S, T, U, V, B, f, C, D, g int32
	var W int64
	_, _, _ = K, P, V
	p = 0
	E = m.G0
	b = E - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	F = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 96981
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 106951
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, j+106331, b+16)
	a = m.M
a:
	z = m.G1
	Fn8845(m, z+96947, 952, z+1770)
	a = m.M
	g = 0
b:
	m.G0 = b + 96
	return g
c:
	if c == 0 {
		g = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = f
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn8804(m, d)
	a = m.M
	B = m.G1
	Fn8845(m, B+96947, 952, B+1770)
	a = m.M
	f = 0
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	S = m.G1
	T = m.G17
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, S+67398, b)
	a = m.M
	goto g
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
l:
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(s)+8))
	w = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if w != 0 {
		goto m
	}
	A = Q + 40678
	goto h
n:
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
d:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if d != 0 {
		goto k
	}
	A = L + 22233
	goto h
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto d
f:
	o = 0
	G = m.G1
	H = Fn9006(m, l3, l1+l2<<2, b+80, o, b+92, l2, l, G+96981, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h + 96981
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b+48)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	goto f
m:
	k = Fn9135(m, w, d, c)
	a = m.M
	if k == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = k
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = k
	goto c
}
func Fn9142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, g, I, J, K, h int32
	var r, c, L, s, N, t, O, i, P, Q, R, u, v, S, e, T int32
	var U, V, W, w, X, Y, x, j, y, z, A, f, B, C, D, k int32
	var Z int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 95783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, i+106331, b)
	a = m.M
a:
	D = m.G1
	Fn8845(m, D+95752, 1040, D+1770)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[84])))
	V = m.Env.PyObject_GetOptionalAttr(m, e, U, b+64)
	a = m.M
	if V != 0 {
		goto k
	}
	W = m.G14
	w = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < w {
		goto l
	}
	X = m.G14
	*(*int32)(unsafe.Add(a, uint32(X))) = w + 1
l:
	Y = m.G14
	j = Y
m:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = j
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto g
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[83])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto b
f:
	o = 0
	G = m.G1
	H = Fn9006(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+95783, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 95783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, g+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn8804(m, e)
	a = m.M
	A = m.G1
	Fn8845(m, A+95752, 1042, A+1770)
	a = m.M
	f = 0
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto h
	}
	j = x
	goto m
}
func Fn9148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 95869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106331, b)
	a = m.M
a:
	D = m.G1
	Fn8845(m, D+95833, 1122, D+1770)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[83])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn9006(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+95869, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 95869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn8804(m, d)
	a = m.M
	A = m.G1
	Fn8845(m, A+95833, 1124, A+1770)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn9149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 40678
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106331, b)
	a = m.M
a:
	D = m.G1
	Fn8845(m, D+40568, 1126, D+1770)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn9006(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+40678, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 40678
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn8804(m, d)
	a = m.M
	A = m.G1
	Fn8845(m, A+40568, 1128, A+1770)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn9187(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[88])))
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
	e = Fn9182(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn9212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9214(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn9213(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn9214(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9157(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn9278(m *base.Module, l0 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, b, o, p, c, q, r, d, s, t int32
	var e, u, v, f, w, x, g, y, z, h, A, B, i, C, D, j int32
	var E, F, k, G, H, l, I, J, U, K, n, V, L, W int32
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+196))
	if O == 0 {
		goto a
	}
	P = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if P != 0 {
		goto a
	}
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S != Q+5247 {
		goto a
	}
	T = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if T != 0 {
		goto m
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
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
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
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
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	U = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
	if 7 < n {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if V != 60 {
		goto n
	}
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[89]))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(L+985844+n<<2+1808))) = l0
	return
m:
	return
n:
	W = *(*int32)(unsafe.Add(a, uint32(K)+160))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto m
}
func Fn9554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9537(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn9555(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn9537(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9511(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn9657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, J, f, K, L, N, O, g, h, P, Q, i, R, j, S int32
	var k, T, U, V, W, l, X, n, o, p, Y, q, r, Z, aa, s int32
	var ab, t, u, ac, v, w, x, ad, y, ae, z, af, A, ag, B, C int32
	var D, ah, E, ai, aj, b, c, ak, F, al int32
	var G, d, H float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = m.G25
	if e != I {
		goto i
	}
	J = m.G5
	if l1 == J {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = base.F64_convert_i32_s(K * (1 - f&3))
f:
	H = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(H, float64(0)) != 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= 1073741823 {
		goto m
	}
	return l0
c:
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	return ak
d:
	return b
i:
	V = m.G27
	if e != V {
		goto n
	}
	W = m.G5
	if l1 == W {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(l) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = X * (1 - l&3)
	if n != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o <= 1073741823 {
		goto q
	}
	return l0
j:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	g = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 0 {
		goto a
	}
	P = m.G39
	Q = m.G5
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, Q)
	a = m.M
	if P != i {
		b = i
		goto d
	}
	R = m.G39
	j = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j {
		goto a
	}
	S = m.G39
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	if k != 0 {
		goto a
	}
	T = m.G39
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a:
	U = m.G5
	Fn9661(m, l0, U)
	a = m.M
	return 0
k:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		d = G
		goto f
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		d = float64(-1)
		goto f
	}
	return 0
n:
	aj = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = aj
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+48))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto b
	}
	ad = m.G39
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ad != y {
		b = y
		goto d
	}
	ae = m.G39
	z = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < z {
		goto b
	}
	af = m.G39
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	if A != 0 {
		goto b
	}
	ag = m.G39
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b:
	B = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if B == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(D) {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ah * (1 - D&3)
	goto c
h:
	ab = m.G27
	t = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if u == 0 {
		goto e
	}
	ac = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return ac
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aa&1 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= 1073741823 {
		goto s
	}
	return l1
p:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(p) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Y * (1 - p&3)
	if q != 0 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r <= 1073741823 {
		goto u
	}
	return l1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	return l0
t:
	Z = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(q)*base.I64_extend_i32_s(n))
	a = m.M
	return Z
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	return l1
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	return l1
g:
	Fn9661(m, l0, l1)
	a = m.M
	return 0
r:
	E = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if E != -1 {
		c = E
		goto c
	}
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		c = -1
		goto c
	}
	return 0
l:
	al = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, H))
	a = m.M
	return al
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
	return l0
}
func Fn9983(m *base.Module) int32 {
	a := m.M
	var w, b, j, x, k, y, l, z, A, B, C, D, E, e, F, n int32
	var G, o, H, I, J, K, L, N, f, O, p, P, q, Q, R, S int32
	var T, U, V, g, W, r, X, s, Y, Z, aa, ab, ac, ad, h, ae int32
	var t, af, u, v, ag, ah, ai, aj, ak, c, i, d int32
	_, _, _, _, _, _, _, _, _, _ = y, D, G, L, P, U, X, ac, af, ak
	w = m.G0
	b = w - 80
	m.G0 = b
	j = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	y = m.Env.PyObject_GetOptionalAttr(m, x, k, b+76)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))) = l
		F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
		n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
		G = m.Env.PyObject_GetOptionalAttr(m, F, n, b+76)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(b)+76))
		if o != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = o
			O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
			p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
			P = m.Env.PyObject_GetOptionalAttr(m, O, p, b+76)
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if q != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96]))) = q
				W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
				r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
				X = m.Env.PyObject_GetOptionalAttr(m, W, r, b+76)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(b)+76))
				if s != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98]))) = s
					ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
					t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
					af = m.Env.PyObject_GetOptionalAttr(m, ae, t, b+76)
					a = m.M
					u = *(*int32)(unsafe.Add(a, uint32(b)+76))
					if u != 0 {
						c = m.G1
						i = m.G9
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = i
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = u
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = c + 1012296
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = c + 1012032
						*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = c + 1011864
						d = 0
					} else {
						v = -1
						ag = m.Env.PyErr_Occurred(m)
						a = m.M
						if ag != 0 {
							d = v
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
							ah = m.G1
							ai = m.G17
							aj = *(*int32)(unsafe.Add(a, uint32(ai)))
							ak = m.Env.PyErr_Format(m, aj, ah+77365, b+64)
							a = m.M
							d = v
						}
					}
				} else {
					Y = m.Env.PyErr_Occurred(m)
					a = m.M
					if Y != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
						Z = m.G1
						aa = m.G17
						ab = *(*int32)(unsafe.Add(a, uint32(aa)))
						ac = m.Env.PyErr_Format(m, ab, Z+77365, b+48)
						a = m.M
					}
					ad = m.G1
					*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[98]))) = 0
					d = -1
				}
			} else {
				Q = m.Env.PyErr_Occurred(m)
				a = m.M
				if Q != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
					R = m.G1
					S = m.G17
					T = *(*int32)(unsafe.Add(a, uint32(S)))
					U = m.Env.PyErr_Format(m, T, R+77365, b+32)
					a = m.M
				}
				V = m.G1
				*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[96]))) = 0
				d = -1
			}
		} else {
			H = m.Env.PyErr_Occurred(m)
			a = m.M
			if H != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
				I = m.G1
				J = m.G17
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				L = m.Env.PyErr_Format(m, K, I+77365, b+16)
				a = m.M
			}
			N = m.G1
			*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[94]))) = 0
			d = -1
		}
	} else {
		z = m.Env.PyErr_Occurred(m)
		a = m.M
		if z != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			A = m.G1
			B = m.G17
			C = *(*int32)(unsafe.Add(a, uint32(B)))
			D = m.Env.PyErr_Format(m, C, A+77365, b)
			a = m.M
		}
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92]))) = 0
		d = -1
	}
	m.G0 = b + 80
	return d
}
func Fn10148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, b, r, J, k, l, s, n, K, L, t, N, u, O, v, o int32
	var P, d, Q, R, S, e, w, x, p, y, T, z, U, A, q, V int32
	var f, g, B, C, h, D, E, i, W, X, Y, j, F, G, H, c int32
	var Z int64
	_, _ = S, Y
	I = m.G0
	b = I - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	Z = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	if l3 == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 49969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 106951
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+106331, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	H = m.G1
	Fn10013(m, H+49944, 338, H+1036)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = Fn10149(m, V, q)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		c = f
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = f
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		c = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = f
	goto b
g:
	if l2 != 1 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	T = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < z {
		goto l
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = z + 1
l:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	q = A
	goto e
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	n = 0
	K = m.G1
	L = Fn10114(m, l3, l1+l2<<2, b+56, n, b+72, l2, k, K+49969, n)
	a = m.M
	if L < n {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t != 0 {
		o = t
		goto m
	}
	N = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < u {
		goto n
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = u + 1
n:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	o = v
m:
	if l2 != 0 {
		q = o
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P != 0 {
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 49969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 106951
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, d+106331, b+32)
	a = m.M
	goto c
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	goto h
}
func Fn10177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, r, s, ab, t, u, ac, ad, ae int32
	var v, af, w, x, ag, ah, ai, aj, b int32
	var ak, al, y, e, am float64
	_ = X
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G25
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G25
	if d != B {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, al))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	Y = m.G27
	if f != Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G27
	if Z != aa {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ab * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G27
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(am, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G39
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G39
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G39
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G39
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	if l2 == 0 {
		goto q
	}
	P = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(P)
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, U+106731, c)
	a = m.M
	b = 0
	goto a
i:
	if l2 == 0 {
		goto r
	}
	ai = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = ai
	goto a
c:
	ah = Fn10178(m, l0, l1, l2)
	a = m.M
	b = ah
	goto a
f:
	af = m.G27
	w = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ag = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ag
	goto a
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ae&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto s
	}
	b = l0
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = m.Env.PyLong_FromSsize_t(m, ac*(1-r&3)-t)
	a = m.M
	b = ad
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
r:
	aj = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aj
	goto a
}
func Fn10280(m *base.Module, l0 int32) int32 {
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
	e = Fn10286(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn10933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 70080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106331, b)
	a = m.M
a:
	D = m.G1
	Fn10725(m, D+70050, 227, D+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[112])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn10914(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+70080, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 70080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10682(m, d)
	a = m.M
	A = m.G1
	Fn10725(m, A+70050, 229, A+3421)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn10934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, T int32
	var w, U, x, V, W, g, y, z, A, f, B, C, D, k int32
	var X int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 29104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106331, b)
	a = m.M
a:
	D = m.G1
	Fn10725(m, D+29074, 231, D+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	T = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[113])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if x == 0 {
		goto k
	}
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	g = V
l:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
n:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto m
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn10914(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+29104, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 29104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10682(m, d)
	a = m.M
	A = m.G1
	Fn10725(m, A+29074, 233, A+3421)
	a = m.M
	f = 0
	goto d
k:
	W = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	g = W
	goto l
}
func Fn10994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, w int32
	var T, U, x, V, W, X, g, y, z, A, f, B, C, D, k int32
	var Y int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 69896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106331, b)
	a = m.M
a:
	D = m.G1
	Fn10725(m, D+69849, 558, D+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = m.G9
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[115])))
	if w == T {
		goto k
	}
	V = m.G10
	if w != V {
		goto l
	}
k:
	W = Fn10995(m, d, x)
	a = m.M
	g = W
m:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
o:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[114])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn10914(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+69896, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 69896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10682(m, d)
	a = m.M
	A = m.G1
	Fn10725(m, A+69849, 561, A+3421)
	a = m.M
	f = 0
	goto d
l:
	X = m.Env.PyObject_GetItem(m, d, x)
	a = m.M
	g = X
	goto m
}
func Fn10997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, e, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, d, w int32
	var T, U, x, V, W, X, g, y, z, A, f, B, C, D, k int32
	var Y int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	if l3 == p {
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49849
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+106331, b)
	a = m.M
a:
	D = m.G1
	Fn10725(m, D+49790, 568, D+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = m.G9
	U = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[116])))
	if w == T {
		goto k
	}
	V = m.G10
	if w != V {
		goto l
	}
k:
	W = Fn10995(m, d, x)
	a = m.M
	g = W
m:
	if g == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		f = g
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = f
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	d = S
	goto g
o:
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
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[114])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	d = O
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
f:
	o = 0
	G = m.G1
	H = Fn10914(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+49849, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 49849
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10682(m, d)
	a = m.M
	A = m.G1
	Fn10725(m, A+49790, 571, A+3421)
	a = m.M
	f = 0
	goto d
l:
	X = m.Env.PyObject_GetItem(m, d, x)
	a = m.M
	g = X
	goto m
}
func Fn11084(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[117])))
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
	e = Fn11090(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn11178(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[118])))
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
	e = Fn11188(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn11461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, ad, b, c, d, x, e, y, ae, f, h, i, z, A, B, af int32
	var C, ag, ah, ai, aj, n, D, o, E, F, p, j, G, H, I, ak int32
	var J, q, K, L, r, N, al, O, s, P, am, k, Q, an, ao, R int32
	var S, ap, aq, ar, as, at, t, T, U, V, u, W, au, l, X, Y int32
	var g, Z, aa, ab, ac, v int32
	w = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c == w {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
d:
	ae = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d != f {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != d {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		g = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		I = i
		goto e
	}
	g = i
a:
	if e == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	v = 0
h:
	m.G0 = b + 16
	return v
i:
	m.Env.PyErr_NormalizeException(m, b+12, b+8, b+4)
	a = m.M
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	if R == S {
		goto j
	}
	ap = m.Env.PyType_IsSubtype(m, R, S)
	a = m.M
	if ap != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11465(m, l0, aq, ar, as)
	a = m.M
	v = -1
	goto h
u:
	J = 1
	if h == f {
		k = J
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if q == 0 {
		goto v
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if L < 1 {
		k = K
		goto b
	}
	r = q + 16
	N = L
w:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if al == f {
		goto x
	}
	O = N + -1
	if O == 0 {
		k = K
		goto b
	}
	r = r + 4
	N = O
	goto w
r:
	ak = Fn11464(m, d, f)
	a = m.M
	if ak != 0 {
		goto i
	}
	Fn11465(m, l0, d, c, e)
	a = m.M
	v = -1
	goto h
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = I
	goto a
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ai&4 == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj < 1 {
		goto y
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D < 1073741824 {
		F = D
		p = n
		goto k
	}
	j = n
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		g = j
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		g = j
		goto a
	}
	I = j
	goto e
p:
	af = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < C {
		goto z
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = C + 1
z:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
	j = p
	goto l
y:
	o = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		j = o
		goto l
	}
	F = E
	p = o
	goto k
m:
	if Q == 0 {
		g = c
		goto a
	}
	goto i
b:
	Q = k
	goto m
v:
	s = h
A:
	if s == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if P != f {
		s = P
		goto A
	}
	k = J
	goto b
x:
	Q = 1
	goto m
B:
	am = m.G23
	k = base.B2i32(f == am)
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11425(m, at)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(V)+36))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = au
C:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto g
}
func Fn11577(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[119])))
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
	e = Fn11576(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn11652(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[120])))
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
	e = Fn11657(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn11770(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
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
	e = Fn11775(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
func Fn12165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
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
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 54776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 106951
	O = m.G16
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+106331, b)
	a = m.M
a:
	C = m.G1
	Fn11782(m, C+54752, 1423, C+1278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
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
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn11968(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+54776)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 54776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 106951
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+106331, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn11741(m, d)
	a = m.M
	z = m.G1
	Fn11782(m, z+54752, 1425, z+1278)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn12337(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[125])))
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
	e = Fn12342(m, k, i+12, -2147483647)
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
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, ah, af+70087)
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
