//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p130"
	"unsafe"
)

func Fn684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+98397, b)
	a = m.M
a:
	V = m.G1
	Fn508(m, V+60861, 403, V+2099)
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
	Fn467(m, Q)
	a = m.M
	Fn467(m, P)
	a = m.M
	R = m.G1
	Fn508(m, R+60861, 409, R+2099)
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
	ai = m.G8
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, B, aj)
	a = m.M
	if ak == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	C = Fn509(m, s)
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
	Z = Fn641(m, l3, l1+l2<<2, b+64, r, b+76, l2, p, Y+60877, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 60877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+98397, b+32)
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
		ar = Fn660(m, c, d)
		a = m.M
		g = ar
		goto l
	}
w:
	as = Fn661(m, c, d)
	a = m.M
	g = as
	goto l
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 20935
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+98397, b)
	a = m.M
a:
	I = m.G1
	Fn508(m, I+20931, 946, I+2099)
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
	Fn508(m, O+20931, 946, O+2099)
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
	q = Fn697(m, ak, aj+134, al, f, K, K, am)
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
	c = *(*int32)(unsafe.Add(a, uint32(A+878996+B<<2)+3196))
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
	Z = Fn641(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Y+20935, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 20935
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+98397, b+32)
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
func Fn1390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 89567
	ah = m.G50
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, w+9653, k)
	a = m.M
e:
	ac = 0
	h = ac
	i = 2951
	j = ac
b:
	Fn975(m, h)
	a = m.M
	Fn975(m, j)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aK == 0 {
		e = o
		goto a
	}
	ad = m.G1
	Fn1168(m)
	a = m.M
	Fn1009(m, ad+34517, i, ad+2354)
	a = m.M
	e = o
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1020(m, l0)
	a = m.M
	ae = e
m:
	m.G0 = k + 16
	return ae
n:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = m.G22
	if x == ak {
		goto o
	}
	al = m.G16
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
	ao = m.G22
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
	av = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[11])))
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
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[11])))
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
	aB = m.G33
	if c == aB {
		goto j
	}
	aC = m.G34
	if c == aC {
		goto j
	}
	aD = m.G5
	if c != aD {
		goto x
	}
j:
	aE = m.G33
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
	aF = m.G33
	Y = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Y {
		goto z
	}
	aG = m.G33
	*(*int32)(unsafe.Add(a, uint32(aG))) = Y + 1
z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = m.G33
	if 1073741823 < Z {
		e = aH
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aI = m.G33
	if aa != 0 {
		e = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aJ = m.G33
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
	K = m.G34
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = K
		goto a
	}
	N = m.G34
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
	aq = m.G37
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = Fn1033(m, H, ar)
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
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 44 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+890308+F<<2)+980))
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[12])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 44 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+890308+ab<<2)+980))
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
func Fn1853(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = m.G12
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G12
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
	ag = m.G11
	if h != ag {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G11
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
	N = m.G11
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
	S = m.G12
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
	U = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G43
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
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, ac+98797, c)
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
	ar = m.G43
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ar != D {
		b = D
		goto a
	}
	as = m.G43
	E = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < E {
		goto c
	}
	at = m.G43
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	if F != 0 {
		goto c
	}
	au = m.G43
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
	aA = m.G26
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, az+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	ao = m.G12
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
	am = m.G11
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
func Fn3023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14995
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 99017
	ae = m.G26
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, p+98397, b)
	a = m.M
a:
	I = m.G1
	Fn2814(m, I+14972, 1074, I+3024)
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
	Fn2814(m, N+14972, 1074, N+3024)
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
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	q = Fn2982(m, aj, ai+1399, ak, f, al, am, an)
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
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	if z < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ac != 60 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15]))) = B
	c = *(*int32)(unsafe.Add(a, uint32(A+900372+B<<2)+2556))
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
	Y = Fn2916(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, X+14995, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 14995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+98397, b+32)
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
func Fn3514(m *base.Module, l0 int32) {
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
	if L != J+1742 {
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
	k = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	if 7 < k {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if P != 44 {
		goto l
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21]))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(F+906260+k<<2+636))) = l0
	return
k:
	return
l:
	Q = *(*int32)(unsafe.Add(a, uint32(E)+160))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto k
}
func Fn3587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+98397, b)
	a = m.M
a:
	H = m.G1
	Fn3450(m, H+57673, 88, H+1139)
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
	Fn3450(m, N+57673, 88, N+1139)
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
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	p = Fn3455(m, ak, aj+1751, al, c, am, an, ao)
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+906260+A<<2)+708))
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
	Z = Fn3562(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+57725)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+98397, b+32)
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
func Fn3915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	al = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 25242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 99017
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+98397, b)
	a = m.M
a:
	T = m.G1
	Fn3770(m, T+25223, 476, T+3699)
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
	Fn3770(m, Q+25223, 478, Q+3699)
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
	K = Fn3766(m, g, H, I, J)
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
	ag = m.G8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, B, ah)
	a = m.M
	if ai == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn3773(m, r)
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
	ab = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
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
	X = Fn3867(m, l3, l1+l2<<2, b+56, b+52, l2, o, W+25242)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 25242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 99017
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+98397, b+32)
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
func Fn4056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[33])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 44 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[33]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+910612+F<<2)+408))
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 44 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[33]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+910612+ab<<2)+408))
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
func Fn4189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ae, ac+98522)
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
		ag = m.G37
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
	D = 57271
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+52035, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G65
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G48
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
	m.Env.PyErr_SetString(m, aV, aT+10491)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn4134(m, g, l1, b+28)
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
	aO = Fn4160(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G65
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 5447
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+60006)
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
	av = m.G48
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn4144(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[34])))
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
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+5447, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn4144(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn4160(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35])))
	J = 0
	Fn4142(m, k, base.B2i32(aK == aL), J)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[34])))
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
	a8 = m.G37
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
	a2 = m.G30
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
	a3 = m.G30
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
	a4 = m.G30
	e = base.B2i32(f == a4)
	goto b
}
func Fn4210(m *base.Module, l0 int32) {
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
	if ae != ac+2129 {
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
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+911108+r<<2+644))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn4413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, o+98397, b)
	a = m.M
a:
	I = m.G1
	Fn4293(m, I+57500, 124, I+2141)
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
	Fn4293(m, O+57500, 124, O+2141)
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
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	p = Fn4400(m, ah, ag+2239, ai, e, aj, ak, al)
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	if z < 1 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aa != 12 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39]))) = B
	g = *(*int32)(unsafe.Add(a, uint32(A+912500+B<<2)+836))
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
	W = Fn4398(m, l3, l1+l2<<2, b+64, b+76, l2, r, V+57573)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+98397, b+32)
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
func Fn4425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 10276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 99017
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+98397, b)
	a = m.M
a:
	S = m.G1
	Fn4293(m, S+10253, 179, S+2141)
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
	Fn4293(m, P+10253, 186, P+2141)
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
	J = Fn4292(m, g, H, I)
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
	af = m.G8
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn4296(m, r)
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
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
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
	W = Fn4398(m, l3, l1+l2<<2, b+56, b+52, l2, o, V+10276)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 10276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 99017
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+98397, b+32)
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
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, ae, ac+98522)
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
		ag = m.G37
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
	D = 57271
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + D
	ak = m.G6
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, C+52035, b+16)
	a = m.M
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aW)+70)) = uint8(q)
	aX = m.G65
	c = m.Env.PyErr_Occurred(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = m.G48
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
	m.Env.PyErr_SetString(m, aV, aT+10491)
	a = m.M
	d = Q
	goto a
i:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aI = Fn4623(m, g, l1, b+28)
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
	aO = Fn4650(m, aN, h, l2)
	a = m.M
	d = aO
	goto a
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+69)))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ao = m.G65
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetNone(m, ap)
	a = m.M
	d = 0
	goto a
m:
	D = 5447
	goto n
w:
	aq = m.G5
	if l1 != aq {
		ar = m.G1
		as = m.G6
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		m.Env.PyErr_SetString(m, at, ar+60006)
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
	av = m.G48
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = 0
	j = Fn4633(m, g, aw, l, l, l, l)
	a = m.M
	if j == l {
		goto f
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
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
	aB = m.Env.PyArg_UnpackTuple(m, F, aA+5447, int32(1), int32(3), b)
	a = m.M
	if aB == o {
		d = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = Fn4633(m, g, aC, aD, aE, aF, 0)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = Fn4650(m, aH, aG, l2)
	a = m.M
	if I != 0 {
		d = I
		goto a
	}
	goto f
t:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[49])))
	J = 0
	Fn4631(m, k, base.B2i32(aK == aL), J)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[48])))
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
	a8 = m.G37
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
	a2 = m.G30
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
	a3 = m.G30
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
	a4 = m.G30
	e = base.B2i32(f == a4)
	goto b
}
func Fn4977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22363
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	ae = m.G26
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+98397, b)
	a = m.M
a:
	H = m.G1
	Fn4607(m, H+22336, 1234, H+1913)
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
	Fn4607(m, N+22336, 1234, N+1913)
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
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	q = Fn4890(m, aj, ai+2465, ak, f, J, J, al)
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[51])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	if y < 1 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != 52 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52]))) = A
	c = *(*int32)(unsafe.Add(a, uint32(z+914436+A<<2)+4076))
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
	Y = Fn4873(m, l3, l1+l2<<2, b+64, b+76, l2, s, X+22363)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 22363
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+98397, b+32)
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
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[57])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 25796
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 99017
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, q+98397, b)
	a = m.M
a:
	R = m.G1
	Fn4607(m, R+25769, 1572, R+1913)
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
	Fn4607(m, N+25769, 1574, N+1913)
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
	Fn4607(m, E+25769, 1573, E+1913)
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
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[58])))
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
	V = Fn4873(m, l3, l1+l2<<2, b+64, b+76, l2, t, U+25796)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 25796
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 99017
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, o+98397, b+32)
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
	F = m.G33
	v = base.B2i32(d == F)
	if d == F {
		j = v
		c = d
		goto d
	}
	ai = m.G34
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
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[59])))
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
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[60])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 60 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[60]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+922004+F<<2)+352))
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[60])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 60 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[60]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+922004+ab<<2)+352))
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
func Fn6787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 60372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 99017
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+98397, b)
	a = m.M
a:
	S = m.G1
	Fn6741(m, S+60360, 42, S+2879)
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
	Fn6741(m, P+60360, 43, P+2879)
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	J = Fn6740(m, g, H, I)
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
	af = m.G8
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn6743(m, r)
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
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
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
	W = Fn6781(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+60372)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 60372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 99017
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+98397, b+32)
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
func Fn6859(m *base.Module, l0 int32) {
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
	if ae != ac+3679 {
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
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[65])))
	if 7 < r {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if ah != 68 {
		goto r
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[65]))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(Y+934468+r<<2+1164))) = l0
	return
q:
	return
r:
	ai = *(*int32)(unsafe.Add(a, uint32(X)+160))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto q
}
func Fn7122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66555
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+98397, b)
	a = m.M
a:
	H = m.G1
	Fn6945(m, H+66506, 401, H+2772)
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
	Fn6945(m, N+66506, 401, N+2772)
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
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	p = Fn7089(m, ak, aj+3760, al, c, am, an, ao)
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 16 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68]))) = A
	g = *(*int32)(unsafe.Add(a, uint32(z+935732+A<<2)+1948))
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
	Z = Fn7076(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+66555)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 66555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+98397, b+32)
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
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+98397, b)
	a = m.M
a:
	I = m.G1
	Fn7271(m, I+66721, 150, I+1091)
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
	Fn7271(m, O+66721, 150, O+1091)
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
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	p = Fn7447(m, ak, aj+3935, al, c, am, an, ao)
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
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[76])))
	if z < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 32 {
		goto j
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76]))) = B
	f = *(*int32)(unsafe.Add(a, uint32(A+938804+B<<2)+2012))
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
	Z = Fn7424(m, l3, l1+l2<<2, b+64, b+76, l2, s, Y+66751)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 66751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+98397, b+32)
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
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[74])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+98397, b)
	a = m.M
a:
	H = m.G1
	Fn7271(m, H+66684, 197, H+1091)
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
	Fn7271(m, N+66684, 197, N+1091)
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
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	p = Fn7447(m, ak, aj+3938, al, c, am, an, ao)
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
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	if y < 1 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ad != 20 {
		goto j
	}
	z = m.G1
	A = y + -1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83]))) = A
	f = *(*int32)(unsafe.Add(a, uint32(z+938804+A<<2)+2084))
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
	Z = Fn7424(m, l3, l1+l2<<2, b+64, b+76, l2, r, Y+66751)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 66751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+98397, b+32)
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
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 53289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 99017
	S = m.G26
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, l+98397, b)
	a = m.M
b:
	E = m.G1
	Fn8278(m, E+53284, 255, E+3209)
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
	Fn8278(m, B+53284, A, B+3209)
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
	h = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[87])))
	ai = m.G5
	if h != ai {
		goto o
	}
	aj = m.G5
	ak = m.G33
	if c != aj {
		goto e
	}
	d = ak
	goto a
p:
	V = m.G12
	if f == V {
		goto d
	}
	W = m.G11
	if f != W {
		goto q
	}
	X = m.G33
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
	g = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	P = m.G5
	if g != P {
		goto p
	}
	Q = m.G5
	R = m.G33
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
	I = Fn8428(m, l3, l1+l2<<2, b+64, b+76, l2, o, H+53289)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 53289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 99017
	J = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, j+98397, b+32)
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
	Y = m.G17
	if f != Y {
		goto d
	}
	Z = m.G33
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
	ad = m.G33
	if q == 1 {
		d = ad
		goto a
	}
	ae = m.G33
	w = 16
	af = m.Env.Memcmp(m, c+w, g+w, q)
	a = m.M
	if af == 0 {
		d = ae
		goto a
	}
k:
	ag = m.G34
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
	al = m.G12
	if f == al {
		goto e
	}
	am = m.G11
	if f != am {
		goto t
	}
	an = m.G33
	if c == h {
		d = an
		goto a
	}
	goto e
t:
	ao = m.G15
	if f != ao {
		goto e
	}
	ap = m.G33
	if c == h {
		d = ap
		goto a
	}
	aq = m.G34
	ar = m.G33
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
func Fn9070(m *base.Module) int32 {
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
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	j = m.G5
	k = m.Env.PySlice_New(m, j, W, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94]))) = p
	if p == 0 {
		goto a
	}
	c = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = q
	if q == 0 {
		goto a
	}
	d = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	ad = m.G5
	r = m.Env.PySlice_New(m, ab, ac, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103]))) = w
	if w == 0 {
		goto a
	}
	af = m.G1
	e = m.G5
	x = m.Env.PySlice_New(m, e, e, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[104]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[109]))) = A
	if A == 0 {
		goto a
	}
	g = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))) = B
	if B == 0 {
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	am = m.G1
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[113]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[118]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[120]))) = H
	if H == 0 {
		goto a
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[128]))) = T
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
func Fn9753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 71862
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn9687(m, P+71833, 95, P+3170)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 71862
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G74
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn9754(m, af)
	a = m.M
	F = m.G1
	Fn9687(m, F+71833, 99, F+3170)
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
	Y = Fn9743(m, l3, v, b+56, b+72, l2, f, X+71862)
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
	T = Fn9743(m, l3, v, b+56, b+72, l2, f, S+71862)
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
func Fn9755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn9687(m, P+64030, 111, P+3170)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 64058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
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
	Fn9754(m, af)
	a = m.M
	F = m.G1
	Fn9687(m, F+64030, 117, F+3170)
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
	Y = Fn9743(m, l3, v, b+56, b+72, l2, f, X+64058)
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
	T = Fn9743(m, l3, v, b+56, b+72, l2, f, S+64058)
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
func Fn9757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65254
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn9687(m, P+65226, 132, P+3170)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 65254
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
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
	Fn9754(m, af)
	a = m.M
	F = m.G1
	Fn9687(m, F+65226, 139, F+3170)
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
	Y = Fn9743(m, l3, v, b+56, b+72, l2, f, X+65254)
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
	T = Fn9743(m, l3, v, b+56, b+72, l2, f, S+65254)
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
func Fn9759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 60953
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn9687(m, P+60888, 163, P+3170)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 60953
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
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
	Fn9754(m, af)
	a = m.M
	F = m.G1
	Fn9687(m, F+60888, 170, F+3170)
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
	Y = Fn9743(m, l3, v, b+56, b+72, l2, f, X+60953)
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
	T = Fn9743(m, l3, v, b+56, b+72, l2, f, S+60953)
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
func Fn9996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, P, b, Q, q, r, y, s, R, S, e, i, T, U, V, j int32
	var z, f, W, A, X, B, Y, k, Z, aa, ab, C, D, ac, c, l int32
	var t, ad, E, F, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, n int32
	var ap, o, u, G, d, aq, ar, H, v, w, I, J, K, g, p, L int32
	var N, O, h int32
	var as int64
	_, _ = V, ab
	x = 0
	P = m.G0
	b = P - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Q = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 99017
	Z = m.G26
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+98397, b)
	a = m.M
a:
	O = m.G1
	Fn9809(m, O+80241, 62, O+3661)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	l = 0
	if c == l {
		v = l
		w = l
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = m.G15
	if t != ad {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto o
	}
	d = c
c:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[136])))
	H = m.Env.PyUnicode_Concat(m, ar, d)
	a = m.M
	if H != 0 {
		goto p
	}
	v = d
	w = 0
h:
	Fn9766(m, w)
	a = m.M
	Fn9766(m, v)
	a = m.M
	I = m.G1
	Fn9809(m, I+80241, 63, I+3661)
	a = m.M
	g = l
q:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		h = g
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		h = g
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = g
	goto b
r:
	ac = m.Env.PyObject_GetAttr(m, f, A)
	a = m.M
	c = ac
	goto g
s:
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
d:
	W = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[134])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if B == 0 {
		goto r
	}
	Y = m.T0[B].(func(*base.Module, int32, int32) int32)(m, f, A)
	a = m.M
	c = Y
	goto g
e:
	if l2 != 1 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	f = j
	goto d
f:
	s = 0
	R = m.G1
	S = Fn9997(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, R+80712, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S < s {
		goto s
	}
	if l2 != 0 {
		f = e
		goto d
	}
	if e != 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 99017
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, i+98397, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto f
p:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	g = H
	goto q
j:
	if 1073741823 < u {
		d = o
		goto c
	}
	G = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		d = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto c
n:
	ae = m.G11
	if t != ae {
		goto v
	}
	af = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(af)+44))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	n = ah
k:
	if n != 0 {
		goto w
	}
	v = 0
	w = c
	goto h
o:
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	o = c
	u = F
	goto j
v:
	ai = m.G12
	if t == ai {
		aj = m.G12
		ak = *(*int32)(unsafe.Add(a, uint32(aj)+44))
		al = m.T0[ak].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		n = al
		goto k
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[135])))
	ao = m.Env.PyObject_Format(m, c, an)
	a = m.M
	n = ao
	goto k
w:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	o = n
	u = ap
	goto j
}
func Fn10085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 24073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, o+98397, b)
	a = m.M
a:
	Q = m.G1
	Fn9809(m, Q+24035, 614, Q+3661)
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
	Fn9809(m, N+24035, 616, N+3661)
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
	al = m.G22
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
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	h = Fn9800(m, g+844944, l, Y, l, Z, aa, ab)
	a = m.M
	if h == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z = b + 68
	A = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[143])))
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
	U = Fn9997(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, T+24073, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 24073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 99017
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, j+98397, b+32)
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
func Fn11157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, u int32
	var W, g, k, X, v, l, w, x, y, z, h, A, n, o, p, Y int32
	var Z, q, B, aa, r, ab, ac, ad, C, ae, af, ag, ah, ai, aj, D int32
	var ak, al, am, E, an, F, ao, ap, aq, ar, as, G, at, au, av, aw int32
	var ax, ay, az, aA, i, H, I, aB, aC, c, J, b int32
	var aD, aE, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G12
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G12
	if s != L {
		goto j
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G33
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
	aC = m.G34
	c = aC
	goto e
g:
	aB = m.G33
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
	aA = m.G34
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
	V = m.G11
	if f != V {
		goto n
	}
	if l0 == l1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = m.G11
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
	O = m.G11
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G33
	if base.F64_lt(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto a
	}
	b = Q
	goto b
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G33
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
	S = m.G33
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto b
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return U
u:
	T = m.G33
	if t == 0 {
		b = T
		goto b
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto v
n:
	ah = m.G15
	if f != ah {
		goto w
	}
	if l0 == l1 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = m.G15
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
	aa = m.G12
	if u != aa {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.G33
	if base.F64_gt(e, base.F64_convert_i32_s(ab*(1-r&3))) != 0 {
		b = ac
		goto b
	}
	goto a
p:
	X = m.G33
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
	ad = m.G33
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
	ae = m.G33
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
	af = m.G33
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = af
		goto b
	}
	goto A
w:
	an = m.G17
	if f != an {
		goto B
	}
	if l0 == l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G17
	if F != ao {
		goto C
	}
	ap = Fn11158(m, l0, l1)
	a = m.M
	return ap
h:
	al = m.G34
	am = m.G33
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
	as = m.G25
	if f != as {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = m.G25
	if G != at {
		goto F
	}
	au = Fn11160(m, l0, l1)
	a = m.M
	return au
C:
	aq = m.G25
	if F != aq {
		goto c
	}
	ar = Fn11159(m, l0, l1)
	a = m.M
	return ar
F:
	av = m.G17
	if G != av {
		goto c
	}
	aw = Fn11161(m, l0, l1)
	a = m.M
	return aw
k:
	H = 0 - i
	goto l
}
func Fn11167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+98397, b)
	a = m.M
a:
	P = m.G1
	Fn10864(m, P+80059, 601, P+1359)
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
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[146])))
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
	ah = m.G15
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
	v = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[145])))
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
	T = Fn11049(m, l3, l1+l2<<2, b+56, b+52, l2, n, S+80712)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 80712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, h+98397, b+32)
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
	Fn10864(m, L+80059, 602, L+1359)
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
func Fn11554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[147])))
	if D < 1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al != 60 {
		goto d
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147]))) = F
	c = *(*int32)(unsafe.Add(a, uint32(E+992068+F<<2)+472))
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
	Z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[147])))
	if Z < 1 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aA != 60 {
		goto g
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[147]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+992068+ab<<2)+472))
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
func Fn11782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[148])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 99017
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+98397, b)
	a = m.M
a:
	S = m.G1
	Fn11639(m, S+26602, 302, S+3007)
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
	Fn11639(m, P+26602, 304, P+3007)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	J = Fn11643(m, g, H, I)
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
	af = m.G8
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, B, ag)
	a = m.M
	if ah == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	C = Fn11659(m, r)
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
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[149])))
	r = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150])))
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
	W = Fn11735(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+26609)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 99017
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+98397, b+32)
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
func Fn11795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, o, p, y, ad, ae, d, af, q, z, ag, r, A int32
	var e, ah, B, C, ai, aj, ak, D, E, s, F, t, l, g, G, H int32
	var al, u, am, h, I, J, an, ao, ap, K, c, aq, ar, v, w, L int32
	var N, O, P, f, i, Q, R, S, T, U, V, W, X, j, n, Y int32
	var Z, aa, k int32
	var as int64
	_ = ak
	x = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	ac = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	if l3 == x {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o <= -1 {
		goto a
	}
	if o == 0 {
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
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 63178
	ah = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if -1 < l2 {
		goto o
	}
	B = e + 7679
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if -1 < l2 {
		goto q
	}
	C = e + 26280
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, e+98397, b)
	a = m.M
a:
	aa = m.G1
	Fn11639(m, aa+63171, 538, aa+3007)
	a = m.M
	k = 0
b:
	m.G0 = b + 32
	return k
h:
	H = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149])))
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[154])))
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, u, am)
	a = m.M
	if h == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		c = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	c = h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G32
	if aq == ar {
		goto t
	}
	f = 0
	i = c
	Q = b + 28
	R = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	S = Fn11643(m, i, Q, R)
	a = m.M
	if f == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if S != 0 {
		j = S
		goto v
	}
k:
	X = m.G1
	Fn11639(m, X+63171, 562, X+3007)
	a = m.M
	j = 0
v:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 0 {
		k = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		k = j
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	k = j
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	G = g
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	g = l
	goto c
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= F {
		g = s
		goto c
	}
	t = F
	l = s
	goto e
x:
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	switch l2 {
	case 0:
		goto y
	case 1:
		goto w
	default:
		goto n
	}
g:
	ad = m.G1
	ae = Fn11735(m, l3, l1+l2<<2, b+24, b+20, l2, o, ad+63178)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ae < 0 {
		goto x
	}
	if d != 0 {
		G = d
		goto h
	}
	af = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[153])))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z < 1073741824 {
		t = z
		l = q
		goto e
	}
	g = q
	goto c
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	goto g
y:
	ag = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[153])))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A < 1073741824 {
		t = A
		l = r
		goto e
	}
	g = r
	goto c
o:
	B = e + 7019
	goto p
q:
	C = e + 99017
	goto r
s:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto A
	}
	an = m.G8
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, J, ao)
	a = m.M
	if ap == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	K = Fn11659(m, u)
	a = m.M
	if K == 0 {
		goto k
	}
	c = K
	goto i
t:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
B:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
C:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = w
	i = v
	Q = b + 24
	R = 2
	goto u
}
func Fn12046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87748
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+87626, 96, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+87626, 99, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+87748)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+87748)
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
func Fn12047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87579
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+87563, 101, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87579
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+87563, 104, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+87579)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+87579)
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
func Fn12053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 83789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+83773, 124, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 83789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+83773, 127, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+83789)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+83789)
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
func Fn12054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 83764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+83748, 129, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 83764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+83748, 132, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+83764)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+83764)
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
func Fn12055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 73117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+73053, 134, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 73117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+73053, 137, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+73117)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+73117)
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
func Fn12056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 73040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+73024, 139, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 73040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+73024, 142, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+73040)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+73040)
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
func Fn12057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+72620, 144, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 72688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+72620, 147, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+72688)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+72688)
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
func Fn12058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+72567, 149, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 72611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+72567, 152, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+72611)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+72611)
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
func Fn12061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+82362, 164, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 82867
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+82362, 167, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+82867)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+82867)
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
func Fn12069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 73011
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+72998, 238, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 73011
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+72998, 241, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+73011)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+73011)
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
func Fn12070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+72971, 243, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 72984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+72971, 246, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+72984)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+72984)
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
func Fn12071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+87294, 248, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+87294, 251, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+87307)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+87307)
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
func Fn12072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+87272, 253, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+87272, 256, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+87285)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+87285)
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
func Fn12073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 73563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+73385, 258, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 73563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+73385, 263, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+73563)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+73563)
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
func Fn12074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86856
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+86813, 265, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86856
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+86813, 268, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+86856)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+86856)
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
func Fn12090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 78071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+78054, 357, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 78071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+78054, 360, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+78071)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+78071)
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
func Fn12091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 78042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+78025, 362, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 78042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+78025, 365, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+78042)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+78042)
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
func Fn12092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 78014
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+77997, 367, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 78014
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+77997, 370, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+78014)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+78014)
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
func Fn12093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 77985
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+77968, 372, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 77985
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+77968, 375, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+77985)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+77985)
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
func Fn12094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+87490, 377, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+87490, 380, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+87507)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+87507)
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
func Fn12095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 87481
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+87464, 382, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87481
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+87464, 385, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+87481)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+87481)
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
func Fn12096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81605
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+81588, 387, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81605
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+81588, 390, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+81605)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+81605)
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
func Fn12097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81579
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+81562, 392, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81579
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+81562, 395, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+81579)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+81579)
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
func Fn12098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+81718, 397, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+81718, 400, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+81735)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+81735)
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
func Fn12099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	aj = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81630
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 26280
	U = m.G26
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, g+98397, b)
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
	Fn11997(m, P+81613, 402, P+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 81630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 26280
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+98397, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ae = m.G58
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn12044(m, af)
	a = m.M
	F = m.G1
	Fn11997(m, F+81613, 405, F+1590)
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
	Y = Fn12037(m, l3, v, b+56, b+72, l2, f, X+81630)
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
	T = Fn12037(m, l3, v, b+56, b+72, l2, f, S+81630)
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
