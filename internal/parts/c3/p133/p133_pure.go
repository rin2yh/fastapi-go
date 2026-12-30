//go:build !arm64 && !amd64

package p133

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p132"
	"unsafe"
)

func Fn264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+50237)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn265(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G16
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+7223)
	a = m.M
	return 0
}
func Fn1155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn970(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn1150(m)
	a = m.M
	Fn956(m, az+26275, 990, az+2608)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G28
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn966(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G30
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn981(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+26685)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 95682
		aG = m.G43
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+7274, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G12
	if p == aJ {
		goto z
	}
	aK = m.G29
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn959(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn1526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ad, b, ae, s, t, y, af, ag, e, l, ah, ai, aj, n, z int32
	var f, A, ak, u, al, i, B, o, am, an, ao, C, D, E, ap, aq int32
	var ar, F, c, as, G, at, H, au, av, d, p, I, aw, ax, v, w int32
	var J, K, L, N, j, g, O, P, Q, q, R, S, T, U, V, W int32
	var X, Y, Z, h, r, aa, ab, ac, k int32
	var ay int64
	_, _ = aj, ao
	x = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ae = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65795
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+102398, b)
	a = m.M
a:
	ac = m.G1
	Fn1309(m, ac+65777, 146, ac+1774)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		k = h
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		k = h
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		k = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = h
	goto c
b:
	Z = m.G1
	Fn1309(m, Z+65777, 153, Z+1774)
	a = m.M
	h = 0
	goto d
e:
	as = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if H == 0 {
		goto p
	}
	au = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = au
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < p {
		goto j
	}
	I = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G28
	if aw == ax {
		goto s
	}
	j = d
	g = 0
	O = b + 60
	P = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	Q = 0
	q = Fn1298(m, j, O, P, Q)
	a = m.M
	if g == Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if q == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		h = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	h = f
	goto d
u:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto v
	}
	ap = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, E, aq)
	a = m.M
	if ar == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	F = Fn1312(m, u)
	a = m.M
	if F == 0 {
		goto b
	}
	c = F
	goto e
w:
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
g:
	A = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	al = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, u, al)
	a = m.M
	if i == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	c = i
	goto e
h:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	f = n
	goto g
i:
	af = m.G1
	ag = Fn1520(m, l3, l1+l2<<2, b+56, b+52, l2, s, af+65795)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto w
	}
	if l2 != 0 {
		f = e
		goto g
	}
	if e != 0 {
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 65795
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+102398, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto i
p:
	av = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = av
	goto q
r:
	if 1073741823 < p {
		goto b
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
A:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	j = v
	g = w
	O = b + 56
	P = 2
	goto t
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn1902(m, ab+66455, 506, ab+1577)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 66484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+102398, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[8])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if O < 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = m.G24
	av = m.G23
	if O == 1 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn2040(m, l3, B, b+56, w, b+72, l2, l, aj+66484, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn2040(m, l3, B, b+56, t, b+72, l2, l, ae+66484, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn1872(m, c)
	a = m.M
	S = m.G1
	Fn1902(m, S+66455, 512, S+1577)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn2307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, ag, r, s, C, ah, ai, g, l, aj, ak, al, n, D int32
	var c, t, am, E, o, an, ao, ap, F, G, H, aq, ar, as, at, I int32
	var h, au, av, d, aw, J, ax, K, ay, az, e, p, L, aA, aB, u int32
	var v, N, O, P, Q, j, R, w, S, k, T, U, V, W, X, Y int32
	var Z, f, aa, x, ab, ac, y, aC, z, q, A, ad, ae, i int32
	var aD int64
	_, _ = al, ap
	B = 0
	af = m.G0
	b = af - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ag = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == B {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 27926
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+102398, b)
	a = m.M
b:
	ae = m.G1
	Fn2173(m, ae+27903, 94, ae+1168)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
g:
	if 1073741823 < z {
		i = q
		goto c
	}
	ad = z + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	if ad != 0 {
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = q
	goto c
n:
	aq = m.G26
	if t == aq {
		goto o
	}
	ar = m.G26
	as = m.Env.PyType_IsSubtype(m, t, ar)
	a = m.M
	if as == 0 {
		goto p
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	at = m.G10
	I = Fn2169(m, at, b+60, -2147483647)
	a = m.M
	if I != 0 {
		ac = I
		y = c
		goto q
	}
	f = 98
a:
	aa = m.G1
	Fn2173(m, aa+27903, f, aa+1168)
	a = m.M
	x = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == x {
		i = x
		goto c
	}
	ac = x
	y = ab
q:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aC
	q = ac
	A = y
	goto g
r:
	H = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	z = H
	q = c
	A = c
	goto g
s:
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if am&8 == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto r
	}
	i = c
	goto c
e:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	c = n
	goto d
f:
	ah = m.G1
	ai = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, r, ah+27926)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai < 0 {
		goto s
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 27926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+102398, b+32)
	a = m.M
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto f
p:
	h = 100
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	d = Fn2166(m, av)
	a = m.M
	if d == 0 {
		f = h
		goto a
	}
	aw = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[11])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if K == 0 {
		goto v
	}
	ay = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	e = ay
w:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto x
	}
	if 1073741823 < p {
		goto h
	}
	L = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G28
	if aA == aB {
		goto y
	}
	j = e
	R = b + 60
	w = 0
	S = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	k = Fn2169(m, j, R, S)
	a = m.M
	Fn2149(m, w)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		f = h
		goto a
	}
	V = 0
	Fn2210(m, k, V, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		f = h
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X == 0 {
		Z = k
		goto j
	}
	f = h
	goto a
v:
	az = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	e = az
	goto w
j:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	f = h
	goto a
x:
	if 1073741823 < p {
		f = h
		goto a
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		f = h
		goto a
	}
	Z = d
	goto j
y:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
A:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
B:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	j = u
	R = b + 56
	w = v
	S = 1
	goto z
}
func Fn2392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aj, b, ak, q, r, B, al, am, e, k, an, ao, ap, l, C int32
	var s, aq, D, E, t, F, n, ar, as, at, G, H, I, au, u, av int32
	var h, J, K, aw, ax, ay, L, c, az, N, aA, O, aB, aC, d, o int32
	var P, aD, aE, v, w, Q, R, S, T, f, i, U, V, W, j, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, x, aF, y, z, p, ah, ai int32
	var g int32
	var aG int64
	_, _ = ap, at
	A = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	ak = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == A {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 29294
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+102398, b)
	a = m.M
b:
	ai = m.G1
	Fn2173(m, ai+29271, 574, ai+1168)
	a = m.M
	g = 0
c:
	m.G0 = b + 64
	return g
h:
	if 1073741823 < y {
		g = p
		goto c
	}
	ah = y + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		g = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = p
	goto c
p:
	I = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, au, u, av)
	a = m.M
	if h == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		c = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	c = h
i:
	az = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[13])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if O == 0 {
		goto r
	}
	aB = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aB
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto t
	}
	if 1073741823 < o {
		goto j
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G28
	if aD == aE {
		goto u
	}
	f = 0
	i = d
	U = b + 60
	V = -2147483648
v:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	j = Fn2169(m, i, U, V)
	a = m.M
	if f == W {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		goto a
	}
	ab = 0
	Fn2210(m, j, ab, ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad == 0 {
		af = j
		goto l
	}
a:
	ag = m.G1
	Fn2173(m, ag+29271, 577, ag+1168)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x != 0 {
		goto w
	}
	g = 0
	goto c
x:
	if e == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	aq = m.G5
	if s != aq {
		goto p
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		g = D
		goto c
	}
	t = m.G5
	F = E + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	y = F
	z = t
	p = t
	goto h
f:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	s = l
	goto e
g:
	al = m.G1
	am = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, q, al+29294)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < 0 {
		goto x
	}
	if l2 != 0 {
		s = e
		goto e
	}
	if e != 0 {
		s = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 29294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+102398, b+32)
	a = m.M
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto g
q:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto A
	}
	aw = m.G17
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, K, ax)
	a = m.M
	if ay == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	L = Fn2176(m, u)
	a = m.M
	if L == 0 {
		goto a
	}
	c = L
	goto i
r:
	aC = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aC
	goto s
l:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto a
t:
	if 1073741823 < o {
		goto a
	}
	ae = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	af = c
	goto l
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	f = w
	i = v
	U = b + 56
	V = 1
	goto v
w:
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	y = aF
	z = x
	p = 0
	goto h
}
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, t, u, z, v, ai, aj, d, l, ak, al, am, n int32
	var A, o, B, an, w, ao, g, C, p, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, aw, q, e, H, I, J, K, ax, L, x, ay int32
	var N, h, f, i, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var r, aa, ab, ac, j, s, ad, ae, af, k int32
	var az int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 69828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+102398, b)
	a = m.M
a:
	af = m.G1
	Fn2729(m, af+69802, 281, af+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		k = j
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		k = j
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = j
	goto c
b:
	ac = m.G1
	Fn2729(m, ac+69802, 291, ac+2572)
	a = m.M
	j = 0
	goto i
d:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G28
	if av != aw {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
r:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ax = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
	if L == 0 {
		goto t
	}
	h = q
	f = L
	i = e
	O = b + 56
	P = 1
u:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
v:
	R = m.Env.PyObject_Vectorcall(m, h, O, P, f)
	a = m.M
	if i == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if R == 0 {
		goto b
	}
	j = R
	goto i
w:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto x
	}
	as = m.G17
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	G = Fn2745(m, w)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto d
y:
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
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	w = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	ao = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, an, w, ao)
	a = m.M
	if g == 0 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	c = g
	goto d
g:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	o = n
	goto f
h:
	v = 0
	ai = m.G1
	aj = Fn2834(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ai+69828, v)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < v {
		goto y
	}
	if l2 != 0 {
		o = d
		goto f
	}
	if d != 0 {
		o = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 69828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+102398, b+32)
	a = m.M
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
m:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	r = q
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	if N == x {
		r = c
		goto m
	}
	h = c
	f = N
	i = x
	O = b + 60
	P = -2147483648
	goto u
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, af, b, ag, v, w, A, x, ah, ai, f, l, aj, ak, al, n int32
	var B, i, C, o, D, am, E, F, g, an, p, ao, ap, aq, G, H int32
	var ar, I, J, K, L, N, d, O, q, r, h, s, as, c, at, P int32
	var t, Q, R, j, S, T, U, V, W, X, Y, Z, aa, ab, e, u int32
	var ac, ad, k int32
	var au, y, ae int64
	_, _, _ = al, an, aq
	z = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ag = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == z {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 20580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+102398, b)
	a = m.M
a:
	N = m.G1
	Fn2729(m, N+20554, 5017, N+2572)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		k = e
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	if ad != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto c
i:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	e = ab
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if r == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if s == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = X + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		e = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		e = c
		goto b
	}
	aa = d
	ab = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	S = m.G1
	Fn2729(m, S+20554, 5017, S+2572)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	V = 0
	if U != 0 {
		e = V
		goto b
	}
	aa = j
	ab = V
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
q:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	c = m.Env.X_PyObject_GC_New(m, as)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 1454
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if h == t {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	goto d
m:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+152))
	I = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if I != 0 {
		d = I
		goto l
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		j = J
		goto e
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	j = L
	goto e
t:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	C = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	if D < 1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != 28 {
		goto m
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20]))) = F
	g = *(*int32)(unsafe.Add(a, uint32(E+883892+F<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = y
	an = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	d = g
	goto l
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	i = n
	goto f
h:
	x = 0
	ah = m.G1
	ai = Fn2834(m, l3, l1+l2<<2, b+64, x, b+76, l2, v, ah+20580, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < x {
		goto t
	}
	if l2 != 0 {
		i = f
		goto f
	}
	if f != 0 {
		i = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 20580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+102398, b+32)
	a = m.M
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
}
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, w, ag, j, x, p, y, q, z, ah, ai, r, A, s, B int32
	var k, aj, ak, al, am, an, C, t, u, D, ao, E, F, v, d, e int32
	var ap, aq, ar, as, G, H, I, J, f, c, at, K, au, av, L, N int32
	var aw, O, ax, P, ay, az, Q, R, S, T, U, V, g, W, X, Y int32
	var Z, h, l, aA, aB, aC, n, aa, ab, o, ac, ad, ae, i int32
	var aD int64
	_, _ = al, aC
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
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
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+102398, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ae = m.G1
	Fn3000(m, ae+75118, 128, ae+1307)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, l+102398, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	J = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+76))
	if K == 0 {
		goto q
	}
	au = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, J, I)
	a = m.M
	L = au
r:
	N = 0
	if N <= L {
		goto s
	}
	U = 129
t:
	V = m.G1
	Fn3000(m, V+75118, U, V+1307)
	a = m.M
	g = N
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		i = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto u
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
v:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if ao == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto v
	}
	v = E
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = v
	e = b + 72 + v<<2
w:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == 0 {
		h = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq != 0 {
		goto x
	}
	h = d + 1
	goto a
l:
	am = m.G1
	an = Fn3046(m, l3, x, b+56, b+72, l2, j, am+78734)
	a = m.M
	if an < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ah = m.G1
	ai = Fn3046(m, l3, x, b+56, b+72, l2, j, ah+78734)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
x:
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ar == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if as == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto w
	}
	goto e
q:
	av = m.Env.PyObject_SetAttr(m, c, J, I)
	a = m.M
	L = av
	goto r
s:
	aw = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[30])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if P == 0 {
		goto C
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, f)
	a = m.M
	Q = ay
D:
	if 0 <= Q {
		goto E
	}
	U = 130
	goto t
C:
	az = m.Env.PyObject_SetAttr(m, c, O, f)
	a = m.M
	Q = az
	goto D
E:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		g = R
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	g = T
	goto i
}
func Fn3279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 67761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21592
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+102398, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn3161(m, aa+67734, 88, aa+811)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 67761
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+102398, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn3268(m, l3, C, b+64, b+80, l2, g, ah+67761)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn3268(m, l3, C, b+64, b+80, l2, g, ac+67761)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ab, b, ac, r, s, v, ad, ae, f, k, af, ag, ah, l, w int32
	var c, ai, x, aj, y, ak, n, al, am, an, z, A, ao, h, i, B int32
	var C, ap, aq, D, ar, E, as, at, e, au, av, F, o, G, aw, H int32
	var ax, I, ay, az, d, J, K, L, aA, aB, p, N, t, O, P, Q int32
	var R, S, T, U, V, W, g, X, j, Y, Z, aa, q int32
	var aC int64
	_, _ = ah, an
	u = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	ac = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == u {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+102398, b)
	a = m.M
b:
	aa = m.G1
	Fn3161(m, aa+47169, 2132, aa+811)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
i:
	i = 2134
	if h == 0 {
		g = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ap = m.G5
	if h == ap {
		goto c
	}
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if E == 0 {
		goto o
	}
	as = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = as
p:
	if e == 0 {
		g = i
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	F = m.Env.PyObject_HasAttrWithError(m, e, av)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == -1 {
		goto q
	}
	if 1073741823 < o {
		goto k
	}
	G = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if F == 0 {
		goto c
	}
	aw = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[34])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if I == 0 {
		goto r
	}
	ay = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ay
s:
	J = 2135
	if d == 0 {
		g = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
t:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto f
	}
	t = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		P = t
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto f
	}
	P = O
u:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		g = J
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		j = T
		goto l
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	j = V
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		q = j
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = j
	goto e
v:
	ao = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	h = ao
	goto i
w:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	ai = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if y == 0 {
		goto v
	}
	ak = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	h = ak
	goto i
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto d
h:
	ad = m.G1
	ae = Fn3268(m, l3, l1+l2<<2, b+56, b+52, l2, r, ad+47552)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < 0 {
		goto w
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+102398, b+32)
	a = m.M
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
a:
	X = m.G1
	Fn3161(m, X+47169, g, X+811)
	a = m.M
	j = 0
	goto l
q:
	if 1073741823 < o {
		g = i
		goto a
	}
	W = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = i
	goto a
o:
	at = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	e = at
	goto p
r:
	az = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = az
	goto s
}
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ab, b, ac, r, s, v, ad, ae, f, k, af, ag, ah, l, w int32
	var c, ai, x, aj, y, ak, n, al, am, an, z, A, ao, h, i, B int32
	var C, ap, aq, D, ar, E, as, at, e, au, av, F, o, G, aw, H int32
	var ax, I, ay, az, d, J, K, L, aA, aB, p, N, t, O, P, Q int32
	var R, S, T, U, V, W, g, X, j, Y, Z, aa, q int32
	var aC int64
	_, _ = ah, an
	u = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	ac = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == u {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+102398, b)
	a = m.M
b:
	aa = m.G1
	Fn3161(m, aa+52492, 2137, aa+811)
	a = m.M
	q = 0
e:
	m.G0 = b + 64
	return q
i:
	i = 2139
	if h == 0 {
		g = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ap = m.G5
	if h == ap {
		goto c
	}
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[34])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if E == 0 {
		goto o
	}
	as = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = as
p:
	if e == 0 {
		g = i
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[36])))
	F = m.Env.PyObject_HasAttrWithError(m, e, av)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == -1 {
		goto q
	}
	if 1073741823 < o {
		goto k
	}
	G = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if F == 0 {
		goto c
	}
	aw = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[34])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if I == 0 {
		goto r
	}
	ay = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ay
s:
	J = 2140
	if d == 0 {
		g = J
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
t:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto f
	}
	t = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		P = t
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto f
	}
	P = O
u:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		g = J
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
c:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		j = T
		goto l
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	j = V
l:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		q = j
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		q = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = j
	goto e
v:
	ao = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	h = ao
	goto i
w:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	ai = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if y == 0 {
		goto v
	}
	ak = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	h = ak
	goto i
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	c = l
	goto d
h:
	ad = m.G1
	ae = Fn3268(m, l3, l1+l2<<2, b+56, b+52, l2, r, ad+53166)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < 0 {
		goto w
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+102398, b+32)
	a = m.M
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
a:
	X = m.G1
	Fn3161(m, X+52492, g, X+811)
	a = m.M
	j = 0
	goto l
q:
	if 1073741823 < o {
		g = i
		goto a
	}
	W = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = i
	goto a
o:
	at = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	e = at
	goto p
r:
	az = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = az
	goto s
}
func Fn3785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, t, af, n, o, u, p, v, ag, w, ah, x, ai, y, aj int32
	var z, q, ak, g, al, am, an, h, A, B, i, C, r, s, D, ao int32
	var E, ap, F, d, c, G, aq, ar, j, H, I, e, as, J, K, L int32
	var at, au, av, k, N, O, P, Q, R, aw, S, ax, T, ay, az, aA int32
	var aB, U, V, W, X, Y, Z, f, aa, ab, ac, ad, l int32
	var aC int64
	_, _, _ = an, as, av
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	t = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	aC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 78734
	as = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	J = e + 4913
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 1 {
		goto s
	}
	K = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if l2 < 1 {
		goto u
	}
	L = e + 21592
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, e+102398, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	P = m.G1
	Fn3701(m, P+75854, 119, P+2189)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		l = f
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = f
	goto e
k:
	Z = m.G1
	Fn3701(m, Z+75854, Y, Z+2189)
	a = m.M
	f = 0
	goto f
w:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	aw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[40])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if T == 0 {
		goto x
	}
	ay = m.G5
	az = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, ay)
	a = m.M
	U = az
y:
	if 0 <= U {
		goto z
	}
	Y = 126
	goto k
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j != 0 {
		goto w
	}
	Y = 125
	goto k
g:
	switch l2 + -1 {
	case 0:
		r = 0
		goto n
	case 1:
		goto B
	default:
		goto p
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
h:
	ag = m.G1
	w = 0
	ah = Fn3786(m, l3, l1+l2<<2, b+56, b+72, l2, n, ag+78734, w)
	a = m.M
	if ah < w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x != 0 {
		q = x
		goto C
	}
	ai = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < y {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = y + 1
D:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	q = z
C:
	if l2 != 0 {
		d = q
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak != 0 {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, g+102398, b+32)
	a = m.M
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	goto h
o:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < u {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	if r != 0 {
		d = r
		goto b
	}
	ao = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < E {
		goto H
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = E + 1
H:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	d = F
	goto b
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	r = i
	goto n
q:
	J = e + 5666
	goto r
s:
	K = 1
	goto t
u:
	L = e + 102944
	goto v
x:
	aA = m.G5
	aB = m.Env.PyObject_SetAttr(m, c, S, aA)
	a = m.M
	U = aB
	goto y
z:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		goto f
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	goto f
}
func Fn3895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, am, b, G, w, x, H, y, I, z, J, an, K, ao, L, ap int32
	var f, N, A, O, aq, g, P, B, ar, h, as, at, au, i, Q, R int32
	var j, S, T, k, U, C, D, E, V, av, l, W, F, aw, n, X int32
	var o, p, ax, q, r, Y, Z, s, aa, ab, t, ac, ad, c, ay, ae int32
	var af, ag, az, aA, aB, u, ah, ai, v, aj, ak, al, d int32
	var aC, aD int64
	_, _, _ = au, ay, aB
	e = 0
	am = m.G0
	b = am - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == e {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 50554
	ay = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	ae = c + 4913
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 1 {
		goto s
	}
	af = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	if l2 < 1 {
		goto u
	}
	ag = c + 21592
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, c+102398, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	al = m.G1
	Fn3701(m, al+50540, 789, al+2189)
	a = m.M
	d = 0
b:
	m.G0 = b + 96
	return d
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	q = Fn3896(m, ax, o, p)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		d = q
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		d = q
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		d = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = q
	goto b
i:
	switch l2 + -1 {
	case 0:
		C = 0
		D = e
		goto m
	case 1:
		T = e
		goto n
	case 2:
		goto w
	default:
		goto p
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	an = m.G1
	K = 0
	ao = Fn3786(m, l3, l1+l2<<2, b+64, b+80, l2, w, an+50554, K)
	a = m.M
	if ao < K {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L != 0 {
		A = L
		goto x
	}
	ap = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[43])))
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	A = f
x:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O != 0 {
		B = O
		goto z
	}
	aq = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[44])))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	B = g
z:
	if l2 != 0 {
		o = A
		p = B
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar != 0 {
		o = A
		p = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 50554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, h+102398, b+32)
	a = m.M
	goto d
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto j
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto k
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto l
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		F = C
		goto F
	}
	av = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[43])))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	F = l
F:
	if D != 0 {
		o = F
		p = D
		goto c
	}
	aw = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[44])))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	o = F
	p = n
	goto c
n:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	C = k
	D = T
	goto m
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	T = j
	goto n
q:
	ae = c + 5666
	goto r
s:
	af = 1
	goto t
u:
	ag = c + 102944
	goto v
}
func Fn4664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, U, c, V, q, r, x, W, y, X, d, f, Y, Z, aa, g int32
	var z, b, ab, h, i, j, ac, ad, ae, A, B, af, ag, C, ah, D int32
	var ai, aj, E, ak, s, al, F, am, G, an, ao, H, ap, k, aq, ar int32
	var I, as, J, at, au, K, av, t, aw, L, ax, N, ay, az, O, P int32
	var Q, l, R, S, n, o, u, aA, aB, aC, aD, v, p, T, e int32
	var aE int64
	_, _, _ = aa, ae, aC
	w = 0
	U = m.G0
	c = U - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	V = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = aE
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j + 65189
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j + 102944
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+102398, c+16)
	a = m.M
a:
	S = m.G1
	Fn4423(m, S+65168, 1052, S+2220)
	a = m.M
	e = 0
b:
	m.G0 = c + 96
	return e
h:
	if 1073741823 < v {
		e = p
		goto b
	}
	T = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		e = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = p
	goto b
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	v = aD
	p = 0
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	u = m.G1
	aA = m.G18
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, u+55644, c)
	a = m.M
	Fn4423(m, u+65168, n, u+2220)
	a = m.M
	if b != 0 {
		goto i
	}
	e = 0
	goto b
n:
	af = m.G5
	if i == af {
		goto j
	}
	ag = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[48])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ah)+76))
	if D == 0 {
		goto o
	}
	ai = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, C, i)
	a = m.M
	E = ai
p:
	if 0 <= E {
		goto q
	}
	l = 1054
e:
	R = m.G1
	Fn4423(m, R+65168, l, R+2220)
	a = m.M
	goto i
r:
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
	ab = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i != 0 {
		goto n
	}
	n = 1053
	o = ab + 65198
	goto c
f:
	if l2 != 1 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	b = g
	goto d
g:
	W = m.G1
	y = 0
	X = Fn4566(m, l3, l1+l2<<2, c+80, c+92, l2, q, W+65189, y)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if X < y {
		goto r
	}
	if l2 != 0 {
		b = d
		goto d
	}
	if d != 0 {
		b = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + 65189
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f + 102944
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, f+102398, c+48)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = r
	goto g
j:
	ap = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k != 0 {
		goto t
	}
	n = 1056
	o = ap + 65079
	goto c
o:
	aj = m.Env.PyObject_SetAttr(m, b, C, i)
	a = m.M
	E = aj
	goto p
q:
	ak = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if s == 0 {
		n = 1055
		o = ak + 33716
		goto c
	}
	al = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[49])))
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(am)+76))
	if G == 0 {
		goto u
	}
	an = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, b, F, s)
	a = m.M
	H = an
v:
	if 0 <= H {
		goto j
	}
	l = 1055
	goto e
u:
	ao = m.Env.PyObject_SetAttr(m, b, F, s)
	a = m.M
	H = ao
	goto v
t:
	aq = m.G5
	if k == aq {
		goto k
	}
	ar = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[46])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if J == 0 {
		goto w
	}
	at = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, b, I, k)
	a = m.M
	K = at
x:
	if 0 <= K {
		goto y
	}
	l = 1057
	goto e
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P <= 1073741823 {
		goto z
	}
	e = b
	goto b
w:
	au = m.Env.PyObject_SetAttr(m, b, I, k)
	a = m.M
	K = au
	goto x
y:
	av = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if t == 0 {
		n = 1058
		o = av + 32057
		goto c
	}
	aw = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[47])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if N == 0 {
		goto A
	}
	ay = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, b, L, t)
	a = m.M
	O = ay
B:
	if 0 <= O {
		goto k
	}
	l = 1058
	goto e
A:
	az = m.Env.PyObject_SetAttr(m, b, L, t)
	a = m.M
	O = az
	goto B
z:
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	v = Q
	p = b
	goto h
}
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, an, b, E, F, u, v, G, w, H, x, I, ao, J, ap, K int32
	var f, L, y, N, aq, O, ar, P, z, as, g, at, au, av, h, Q int32
	var R, i, S, T, j, U, A, B, C, V, k, W, D, aw, X, ax int32
	var Y, l, n, ay, o, p, Z, aa, q, ab, ac, r, ad, ae, c, az int32
	var af, ag, ah, aA, aB, aC, s, ai, aj, t, ak, al, am, d int32
	var aD, aE int64
	_, _, _ = av, az, aC
	e = 0
	an = m.G0
	b = an - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == e {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 45305
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	af = c + 4913
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto s
	}
	ag = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto u
	}
	ah = c + 21592
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, c+102398, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	am = m.G1
	Fn4423(m, am+45298, 1571, am+2220)
	a = m.M
	d = 0
b:
	m.G0 = b + 96
	return d
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = Fn4700(m, ay, l, n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		d = o
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		d = o
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		d = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = o
	goto b
i:
	switch l2 + -1 {
	case 0:
		A = 0
		B = e
		goto m
	case 1:
		T = e
		goto n
	case 2:
		goto w
	default:
		goto p
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	ao = m.G1
	J = 0
	ap = Fn4566(m, l3, l1+l2<<2, b+64, b+80, l2, u, ao+45305, J)
	a = m.M
	if ap < J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K != 0 {
		y = K
		goto x
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)+8))
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	y = f
x:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		z = N
		goto z
	}
	aq = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < O {
		goto A
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = O + 1
A:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	z = P
z:
	if l2 != 0 {
		l = y
		n = z
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if as != 0 {
		l = y
		n = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 45305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 102944
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, g+102398, b+32)
	a = m.M
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto k
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if A != 0 {
		D = A
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	D = k
F:
	if B != 0 {
		l = D
		n = B
		goto c
	}
	aw = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < X {
		goto H
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = X + 1
H:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	l = D
	n = Y
	goto c
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	A = j
	B = T
	goto m
w:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	T = i
	goto n
q:
	af = c + 5666
	goto r
s:
	ag = 1
	goto t
u:
	ah = c + 102944
	goto v
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ai, b, s, t, f, aj, q, r, u, v, w, ak, al, e, x int32
	var y, z, A, B, C, D, E, F, G, j, H, k, am, an, ao, c int32
	var ap, I, aq, J, ar, as, d, l, at, au, av, aw, K, L, N, O int32
	var P, Q, ax, ay, n, R, S, T, U, V, W, X, Y, Z, g, aa int32
	var h, ab, ac, ad, ae, o, az, aA, aB, af, ag, ah, i int32
	var aC int64
	_, _ = ao, aB
	p = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	s = 1
	if s < l2 {
		goto n
	}
	t = s
o:
	f = m.Env.PyTuple_FromArray(m, l1+4, t+-1)
	a = m.M
	if f == 0 {
		i = p
		goto b
	}
	aj = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	if l2 == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
p:
	v = 1
	if l2 < v {
		goto r
	}
	w = v
s:
	ak = m.G1
	al = Fn4920(m, l3, l1+l2<<2, b+56, b+52, w, q, ak+73147)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto t
	}
	if 0 < l2 {
		c = e
		goto c
	}
	x = (1 - l2) & 7
	if x == 0 {
		C = l2
		goto u
	}
	y = l2
	z = x
v:
	if e == 0 {
		goto g
	}
	A = y + 1
	B = z + -1
	if B != 0 {
		y = A
		z = B
		goto v
	}
	C = A
u:
	if uint32(l2+6) < 7 {
		c = e
		goto c
	}
	D = C + -1
w:
	if e == 0 {
		goto g
	}
	E = D + 8
	if E != 0 {
		D = E
		goto w
	}
	c = e
c:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[53])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	d = ar
y:
	l = 245
	if d == 0 {
		g = l
		goto d
	}
	at = m.G23
	if d == at {
		goto h
	}
	au = m.G24
	if d == au {
		goto h
	}
	av = m.G5
	if d != av {
		goto z
	}
h:
	aw = m.G23
	L = base.B2i32(d == aw)
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if L != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
B:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if n != 0 {
		goto C
	}
	g = 246
d:
	aa = m.G1
	Fn4841(m, aa+72889, g, aa+890)
	a = m.M
	h = 0
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		i = h
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = h
b:
	m.G0 = b + 64
	return i
n:
	t = l2
	goto o
a:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ah = m.G1
	Fn4841(m, ah+72889, 244, ah+890)
	a = m.M
	i = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+102398, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto D
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	c = j
	goto c
r:
	w = l2
	goto s
t:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 102944
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, k+102398, b)
	a = m.M
	goto a
x:
	as = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	d = as
	goto y
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		g = l
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		g = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = l
	goto d
z:
	K = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if K < 0 {
		goto E
	}
	L = K
	goto A
e:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto k
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto k
C:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
}
func Fn4937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Y, b, Z, q, r, u, aa, ab, f, j, ac, ad, ae, k, v int32
	var g, af, w, ag, x, ah, l, ai, aj, ak, y, z, al, c, am, A int32
	var an, B, ao, ap, d, C, D, aq, n, ar, as, at, E, e, F, G int32
	var H, au, av, aw, I, h, J, K, ax, ay, i, L, N, O, P, Q int32
	var R, o, S, T, s, U, p, V, W, X int32
	var az int64
	_, _ = ae, ak
	t = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	Z = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == t {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+102398, b)
	a = m.M
b:
	X = m.G1
	Fn4841(m, X+92648, 278, X+890)
	a = m.M
c:
	m.G0 = b + 80
	return 0
g:
	if c == 0 {
		goto a
	}
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[56])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto p
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	d = ao
q:
	if d != 0 {
		goto r
	}
	o = c
s:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto a
	}
	s = o
h:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	U = m.G1
	Fn4841(m, U+92648, 279, U+890)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
t:
	al = m.Env.PyObject_GetAttr(m, g, w)
	a = m.M
	c = al
	goto g
u:
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	af = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[55])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if x == 0 {
		goto t
	}
	ah = m.T0[x].(func(*base.Module, int32, int32) int32)(m, g, w)
	a = m.M
	c = ah
	goto g
e:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	g = k
	goto d
f:
	aa = m.G1
	ab = Fn4920(m, l3, l1+l2<<2, b+64, b+52, l2, q, aa+92834)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < 0 {
		goto u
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 92834
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	ac = m.G15
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+102398, b+32)
	a = m.M
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto f
p:
	ap = m.Env.PyObject_GetAttr(m, c, A)
	a = m.M
	d = ap
	goto q
r:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	aq = m.G1
	n = m.Env.PyObject_Repr(m, d)
	a = m.M
	if n == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[57])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = m.G11
	if as == at {
		e = n
		goto x
	}
	E = Fn4938(m, n, ar)
	a = m.M
	if E == 0 {
		goto j
	}
	e = E
x:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	H = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = Fn4939(m, b+64, 3, aw+21, I<<25>>31+int32(uint32(I)>>2)&7)
	a = m.M
	if h != 0 {
		goto y
	}
	o = e
	goto s
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto a
	}
	s = d
	goto h
y:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	i = Fn4847(m, ay, b+60, -2147483647)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	Fn4940(m, i, 0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P == 0 {
		s = i
		goto h
	}
	goto a
	goto a
}
func Fn5222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, ag, c, l, ah, ai, x, aj, ak, al, q, y, am, an, z, ao int32
	var ap, aq, b, n, ar, h, as, at, r, au, av, aw, ax, e, ay, az int32
	var aA, aB, aC, s, A, B, i, C, D, E, o, F, aD, aE, aF, G int32
	var aG, aH, f, aI, aJ, t, u, H, I, J, K, g, j, L, N, aK int32
	var k, O, P, Q, R, S, T, U, V, v, W, X, p, Y, Z, aa int32
	var ab, d, aL, ac, ad, ae, aM, aN, af int32
	_ = aF
	w = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ah {
	case 0:
		goto p
	case 1:
		goto q
	default:
		af = w
	}
r:
	m.G0 = c + 16
	return af
h:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = aN
	goto r
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5110(m, l0)
	a = m.M
	goto h
c:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		goto b
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = ae + 1
	goto b
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == 0 {
		goto b
	}
	ac = m.G1
	Fn5219(m)
	a = m.M
	Fn5097(m, ac+32831, d, ac+1834)
	a = m.M
	goto b
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		d = n
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		d = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
q:
	if l2 != 0 {
		goto c
	}
	d = 39
	goto a
p:
	ai = m.G5
	if l2 == ai {
		goto s
	}
	x = 34
	if l2 == 0 {
		d = x
		goto a
	}
	aj = m.G1
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.Env.PyErr_SetString(m, al, aj+56199)
	a = m.M
	d = x
	goto a
s:
	q = *(*int32)(unsafe.Add(a, uint32(l)+12))
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	am = m.G9
	an = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[60])))
	if y == am {
		goto t
	}
	ao = m.G33
	if y != ao {
		goto u
	}
t:
	ap = Fn5210(m, q, z)
	a = m.M
	b = ap
v:
	n = 37
	if b == 0 {
		d = n
		goto a
	}
	ar = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	as = m.G5
	if h != as {
		goto w
	}
	at = m.G5
	if b != at {
		goto d
	}
	i = 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 1
x:
	o = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if o != 0 {
		goto y
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 63749
	aD = m.G18
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, F+55644, c)
	a = m.M
	d = 39
	goto a
u:
	aq = m.Env.PyObject_GetItem(m, q, z)
	a = m.M
	b = aq
	goto v
d:
	e = m.Env.PyObject_RichCompare(m, b, h, int32(2))
	a = m.M
	if e == 0 {
		goto i
	}
	ay = m.G23
	if e == ay {
		goto k
	}
	az = m.G24
	if e == az {
		goto k
	}
	aA = m.G5
	if e != aA {
		goto z
	}
k:
	aB = m.G23
	s = base.B2i32(e == aB)
A:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if s < 0 {
		goto i
	}
	i = s
	goto e
w:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = m.G22
	if r == au {
		goto d
	}
	av = m.G25
	if r != av {
		goto B
	}
	if b != h {
		goto d
	}
	i = 1
	goto e
B:
	aw = m.G11
	if r != aw {
		goto d
	}
	if b == h {
		i = 1
		goto e
	}
	ax = m.Env.PyUnicode_Equal(m, b, h)
	a = m.M
	i = base.B2i32(ax != 0)
	goto e
z:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	s = aC
	goto A
y:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		f = o
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	f = aH
C:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if aI == aJ {
		goto D
	}
	g = 0
	j = f
	L = -2147483647
	N = c + 8
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	k = Fn5126(m, j, N, L)
	a = m.M
	if g == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	S = 39
	if k == 0 {
		d = S
		goto a
	}
	T = Fn5218(m, l0, k, c+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if T == 1 {
		goto F
	}
	if T != 0 {
		d = S
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
D:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
G:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
H:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto o
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	g = u
	j = t
	L = 2
	N = c + 4
	goto E
F:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, B, an, t, u, C, v, D, w, ao, ap, E, aq, F, ar int32
	var G, x, as, k, at, au, av, l, H, I, n, J, y, z, K, aw int32
	var L, ax, N, ay, f, az, O, P, Q, aA, aB, aC, o, R, S, T int32
	var c, U, p, A, aD, aE, V, h, e, i, W, X, Y, d, aF, Z int32
	var aG, aa, aH, aI, ab, q, ac, ad, ae, af, ag, ah, g, r, ai, aj int32
	var s, ak, al, j int32
	var aJ int64
	_, _, _ = av, az, aC
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aJ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 78734
	az = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	O = f + 4913
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if l2 < 1 {
		goto t
	}
	P = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	if l2 < 1 {
		goto v
	}
	Q = f + 21592
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, f+102398, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn5563(m, T+73840, 27, T+2479)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = g
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		j = g
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = g
	goto d
a:
	ah = m.G1
	Fn5563(m, ah+73840, 28, ah+2479)
	a = m.M
	g = 0
	goto g
b:
	if h == 0 {
		goto x
	}
	W = m.Env.PySequence_List(m, i)
	a = m.M
	if W != 0 {
		d = W
		goto m
	}
	goto a
i:
	U = m.G23
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = base.B2i32(c == U)
	if c == U {
		h = A
		e = p
		i = c
		goto b
	}
	aD = m.G24
	if c == aD {
		h = A
		e = p
		i = c
		goto b
	}
	aE = m.G5
	if c == aE {
		h = A
		e = p
		i = c
		goto b
	}
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if V < 0 {
		goto a
	}
	h = V
	e = p
	i = c
	goto b
j:
	switch l2 + -1 {
	case 0:
		y = 0
		goto n
	case 1:
		goto y
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
k:
	w = 0
	ao = m.G1
	ap = Fn5657(m, l3, l1+l2<<2, b+56, w, b+72, l2, t, ao+78734, w)
	a = m.M
	if ap < w {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto z
	}
	aq = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < F {
		goto A
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = F + 1
A:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
z:
	if l2 != 0 {
		c = x
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as != 0 {
		c = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+102398, b+32)
	a = m.M
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto k
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		c = y
		goto i
	}
	aw = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < L {
		goto E
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = L + 1
E:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = 0
	e = ay
	i = N
	goto b
y:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto n
r:
	O = f + 5666
	goto s
t:
	P = 1
	goto u
v:
	Q = f + 102944
	goto w
m:
	aF = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[64])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if aa == 0 {
		goto G
	}
	aH = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, e, Z, d)
	a = m.M
	ab = aH
H:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab < 0 {
		goto I
	}
	if 1073741823 < q {
		goto o
	}
	ac = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		g = ad
		goto g
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	g = af
	goto g
x:
	X = 0
	Y = m.Env.PyList_New(m, X)
	a = m.M
	if Y == X {
		goto a
	}
	d = Y
	goto m
G:
	aI = m.Env.PyObject_SetAttr(m, e, Z, d)
	a = m.M
	ab = aI
	goto H
I:
	if 1073741823 < q {
		goto a
	}
	ag = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, l, B, r, C, s, D, t, ag, ah, u, E, v int32
	var F, n, ai, aj, ak, w, al, am, G, x, y, H, an, I, J, z int32
	var f, g, ao, ap, aq, ar, K, as, L, d, h, at, N, au, av, c int32
	var O, P, Q, R, aw, ax, ay, az, i, S, T, U, e, V, W, X int32
	var Y, j, o, aA, aB, aC, p, Z, aa, q, ab, ac, ad, k int32
	var aD int64
	_, _ = ak, aC
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ad = m.G1
	Fn5790(m, ad+89323, 262, ad+1713)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+102398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[67])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto t
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = au
u:
	if c == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto k
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
l:
	if i == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = i
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		k = e
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if an == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao == 0 {
		j = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ap != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	w = 0
	al = m.G1
	am = Fn5908(m, l3, B, b+56, w, b+72, l2, l, al+89537, w)
	a = m.M
	if am < w {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ag = m.G1
	ah = Fn5908(m, l3, B, b+56, t, b+72, l2, l, ag+89537, t)
	a = m.M
	if ah < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ar == 0 {
		goto s
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
t:
	av = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = av
	goto u
j:
	Fn5765(m, c)
	a = m.M
	U = m.G1
	Fn5790(m, U+89323, 263, U+1713)
	a = m.M
	e = 0
	goto g
k:
	if P == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ax != 0 {
		ay = Fn5798(m, c, d)
		a = m.M
		i = ay
		goto l
	}
D:
	az = Fn5799(m, c, d)
	a = m.M
	i = az
	goto l
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, l, B, r, C, s, D, t, ag, ah, u, E, v int32
	var F, n, ai, aj, ak, w, al, am, G, x, y, H, an, I, J, z int32
	var f, g, ao, ap, aq, ar, K, as, L, d, h, at, N, au, av, c int32
	var O, P, Q, R, aw, ax, ay, az, i, S, T, U, e, V, W, X int32
	var Y, j, o, aA, aB, aC, p, Z, aa, q, ab, ac, ad, k int32
	var aD int64
	_, _ = ak, aC
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ad = m.G1
	Fn5790(m, ad+89222, 323, ad+1713)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+102398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[70])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto t
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = au
u:
	if c == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto k
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
l:
	if i == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = i
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		k = e
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if an == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao == 0 {
		j = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ap != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	w = 0
	al = m.G1
	am = Fn5908(m, l3, B, b+56, w, b+72, l2, l, al+89537, w)
	a = m.M
	if am < w {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ag = m.G1
	ah = Fn5908(m, l3, B, b+56, t, b+72, l2, l, ag+89537, t)
	a = m.M
	if ah < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ar == 0 {
		goto s
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
t:
	av = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = av
	goto u
j:
	Fn5765(m, c)
	a = m.M
	U = m.G1
	Fn5790(m, U+89222, 324, U+1713)
	a = m.M
	e = 0
	goto g
k:
	if P == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ax != 0 {
		ay = Fn5798(m, c, d)
		a = m.M
		i = ay
		goto l
	}
D:
	az = Fn5799(m, c, d)
	a = m.M
	i = az
	goto l
}
func Fn5983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn5790(m, ab+82687, 326, ab+1713)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+102398, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[70])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if O < 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = m.G24
	av = m.G23
	if O == 1 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn5908(m, l3, B, b+56, w, b+72, l2, l, aj+82777, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn5908(m, l3, B, b+56, t, b+72, l2, l, ae+82777, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn5765(m, c)
	a = m.M
	S = m.G1
	Fn5790(m, S+82687, 327, S+1713)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn6062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, l, B, r, C, s, D, t, ag, ah, u, E, v int32
	var F, n, ai, aj, ak, w, al, am, G, x, y, H, an, I, J, z int32
	var f, g, ao, ap, aq, ar, K, as, L, d, h, at, N, au, av, c int32
	var O, P, Q, R, aw, ax, ay, az, i, S, T, U, e, V, W, X int32
	var Y, j, o, aA, aB, aC, p, Z, aa, q, ab, ac, ad, k int32
	var aD int64
	_, _ = ak, aC
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ad = m.G1
	Fn5790(m, ad+89467, 712, ad+1713)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+102398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[71])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto t
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = au
u:
	if c == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto k
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
l:
	if i == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = i
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		k = e
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if an == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao == 0 {
		j = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ap != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	w = 0
	al = m.G1
	am = Fn5908(m, l3, B, b+56, w, b+72, l2, l, al+89537, w)
	a = m.M
	if am < w {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ag = m.G1
	ah = Fn5908(m, l3, B, b+56, t, b+72, l2, l, ag+89537, t)
	a = m.M
	if ah < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ar == 0 {
		goto s
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
t:
	av = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = av
	goto u
j:
	Fn5765(m, c)
	a = m.M
	U = m.G1
	Fn5790(m, U+89467, 713, U+1713)
	a = m.M
	e = 0
	goto g
k:
	if P == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ax != 0 {
		ay = Fn5798(m, c, d)
		a = m.M
		i = ay
		goto l
	}
D:
	az = Fn5799(m, c, d)
	a = m.M
	i = az
	goto l
}
func Fn6529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G22
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G22
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G25
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G25
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G25
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G11
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G11
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G22
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G23
	if c == ak {
		goto g
	}
	al = m.G24
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G23
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G10
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G10
	if T != au {
		goto I
	}
	av = Fn6533(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G26
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G26
	if U != az {
		goto J
	}
	aA = Fn6535(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G26
	if T != aw {
		goto c
	}
	ax = Fn6534(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G10
	if U != aB {
		goto c
	}
	aC = Fn6536(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G23
	if d == aD {
		goto h
	}
	aE = m.G24
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G23
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G23
	if e == aK {
		goto i
	}
	aL = m.G24
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G23
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn6552(m *base.Module) int32 {
	a := m.M
	var C, b, o, e, f, D, E, F, G, H, I, J, K, L, N, O int32
	var P, p, g, Q, R, S, T, U, V, W, X, Y, q, h, Z, aa int32
	var r, ab, ac, ad, ae, af, ag, s, c, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, t, i int32
	var aC, aD, aE, aF, aG, aH, u, d, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, v, j, aX, aY, aZ, a0, a1, a2, w int32
	var x, y, l, z, n, A, B, k int32
	C = m.G0
	b = C - 112
	m.G0 = b
	o = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		k = o
		goto b
	}
	f = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	p = Fn6564(m, b+28, b+32, L, N, O, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))) = p
	if p == 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	q = Fn6564(m, b+24, b+32, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[89]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	s = Fn6564(m, b+20, b+32, af, r, ag, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	t = Fn6564(m, b+16, b+32, ay, az, aA, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	u = Fn6564(m, b+12, b+32, aF, aG, aH, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117]))) = u
	if u == 0 {
		goto a
	}
	d = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	v = Fn6564(m, b+8, b+32, aU, aV, aW, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	w = Fn6564(m, b+4, b+32, a0, a1, a2, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132]))) = w
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		k = 0
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	l = 0
	if y == l {
		B = l
		goto c
	}
	k = l
b:
	m.G0 = b + 112
	return k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = B
	goto b
a:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		k = o
		goto b
	}
	n = -1
	A = z + n
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		k = n
		goto b
	}
	B = n
	goto c
}
func Fn6985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ah, c, l, ai, aj, v, ak, al, am, an, ao, j, ap, aq, f int32
	var ar, w, n, x, as, at, y, e, z, au, A, q, av, B, aw, ax int32
	var d, r, ay, C, s, az, D, aA, aB, g, aC, h, E, aD, aE, k int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, t, S, T, o int32
	var U, V, W, i, X, Y, Z, aa, p, ab, ac, b, aF, ad, ae, af int32
	var aG, aH, ag int32
	u = 0
	ah = m.G0
	c = ah - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ai {
	case 0:
		goto o
	case 1:
		goto p
	default:
		ag = u
	}
q:
	m.G0 = c + 16
	return ag
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = aH
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6872(m, l0)
	a = m.M
	goto g
c:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		goto b
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = af + 1
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == 0 {
		goto b
	}
	ad = m.G1
	Fn6978(m)
	a = m.M
	Fn6862(m, ad+37048, b, ad+1412)
	a = m.M
	goto b
d:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	p = 73
	if i == 0 {
		b = p
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		b = p
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = p
	goto a
r:
	i = g
	goto d
s:
	if 1073741823 < n {
		b = j
		goto a
	}
	W = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = j
	goto a
p:
	if l2 != 0 {
		goto c
	}
	b = 73
	goto a
o:
	aj = m.G5
	if l2 == aj {
		goto t
	}
	v = 71
	if l2 == 0 {
		b = v
		goto a
	}
	ak = m.G1
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetString(m, am, ak+56199)
	a = m.M
	b = v
	goto a
t:
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[133])))
	if ao == 0 {
		goto u
	}
	j = 72
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
	f = Fn6971(m, aq)
	a = m.M
	if f == 0 {
		b = j
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = m.Env.PyObject_IsInstance(m, ar, f)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == -1 {
		goto s
	}
	if 1073741823 < n {
		goto i
	}
	x = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if w == 0 {
		as = m.G44
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		y = 0
		Fn6894(m, at, y, y)
		a = m.M
		b = j
		goto a
	}
u:
	e = *(*int32)(unsafe.Add(a, uint32(l)+16))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
v:
	au = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[134])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if B == 0 {
		goto w
	}
	aw = m.T0[B].(func(*base.Module, int32, int32) int32)(m, q, A)
	a = m.M
	d = aw
x:
	r = 0
	if d == r {
		i = r
		goto d
	}
	ay = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[135])))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if D == 0 {
		goto y
	}
	aA = m.T0[D].(func(*base.Module, int32, int32) int32)(m, s, C)
	a = m.M
	g = aA
z:
	if g == 0 {
		i = r
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aC = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[137])))
	if h == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
A:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[138])))
	k = m.Env.PyObject_VectorcallMethod(m, aE, c, int32(-2147483647), h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	O = 73
	if k == 0 {
		b = O
		goto a
	}
	P = Fn6977(m, l0, k, c+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if P == 1 {
		goto B
	}
	if P != 0 {
		b = O
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
w:
	ax = m.Env.PyObject_GetAttr(m, q, A)
	a = m.M
	d = ax
	goto x
y:
	aB = m.Env.PyObject_GetAttr(m, s, C)
	a = m.M
	g = aB
	goto z
B:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn7652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, l, B, r, C, s, D, t, ag, ah, u, E, v int32
	var F, n, ai, aj, ak, w, al, am, G, x, y, H, an, I, J, z int32
	var f, g, ao, ap, aq, ar, K, as, L, d, h, at, N, au, av, c int32
	var O, P, Q, R, aw, ax, ay, az, i, S, T, U, e, V, W, X int32
	var Y, j, o, aA, aB, aC, p, Z, aa, q, ab, ac, ad, k int32
	var aD int64
	_, _ = ak, aC
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	aD = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ad = m.G1
	Fn7453(m, ad+89382, 91, ad+996)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 89537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+102398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[141])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto t
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = au
u:
	if c == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+56))
	if Q == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R == 0 {
		goto k
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
l:
	if i == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = i
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		k = e
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if an == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao == 0 {
		j = f
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ap != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	w = 0
	al = m.G1
	am = Fn7638(m, l3, B, b+56, w, b+72, l2, l, al+89537, w)
	a = m.M
	if am < w {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ag = m.G1
	ah = Fn7638(m, l3, B, b+56, t, b+72, l2, l, ag+89537, t)
	a = m.M
	if ah < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	aq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aq == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ar == 0 {
		goto s
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
t:
	av = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = av
	goto u
j:
	Fn7430(m, c)
	a = m.M
	U = m.G1
	Fn7453(m, U+89382, 92, U+996)
	a = m.M
	e = 0
	goto g
k:
	if P == 0 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ax != 0 {
		ay = Fn7476(m, c, d)
		a = m.M
		i = ay
		goto l
	}
D:
	az = Fn7477(m, c, d)
	a = m.M
	i = az
	goto l
}
func Fn7679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ah, b, ai, w, x, A, y, aj, ak, f, l, al, am, an, n int32
	var B, h, C, o, D, ao, E, F, g, ap, p, aq, ar, as, G, H int32
	var at, I, J, K, L, N, d, O, i, q, r, s, t, au, c, P int32
	var av, Q, u, R, S, T, U, V, W, j, X, Y, Z, aa, ab, ac int32
	var e, v, ad, ae, k int32
	var aw, af, ag int64
	_, _, _ = an, ap, as
	z = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ai = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == z {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 41438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+102398, b)
	a = m.M
a:
	N = m.G1
	Fn7453(m, N+41411, 235, N+996)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		k = e
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		k = e
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	e = ac
	goto b
d:
	X = m.G1
	Fn7453(m, X+41411, 235, X+996)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		e = 0
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	aa = 0
	if Z != 0 {
		e = aa
		goto b
	}
	ab = j
	ac = aa
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
q:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	c = m.Env.X_PyObject_GC_New(m, au)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+67)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	av = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av + 4069
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		e = c
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W == 0 {
		ab = d
		ac = c
		goto h
	}
	e = c
	goto b
n:
	at = *(*int32)(unsafe.Add(a, uint32(o)+152))
	I = m.T0[at].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if I != 0 {
		d = I
		goto i
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		j = J
		goto d
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	j = L
	goto d
s:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	C = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[143])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[144])))
	if D < 1 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if ao != 20 {
		goto n
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144]))) = F
	g = *(*int32)(unsafe.Add(a, uint32(E+924372+F<<2)+1708))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	af = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(g))) = af
	ap = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	d = g
	goto i
f:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	y = 0
	aj = m.G1
	ak = Fn7638(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, aj+41438, y)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak < y {
		goto s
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 41438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+102398, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
}
func Fn7992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, ai, c, i, aj, ak, B, al, am, an, C, D, E, t, u, F int32
	var ao, f, ap, aq, j, k, G, H, v, w, I, J, g, p, q, h int32
	var K, l, L, N, O, P, Q, R, S, T, ar, r, U, V, as, x int32
	var W, at, au, X, av, aw, ax, b, s, ay, n, az, aA, y, aB, aC int32
	var aD, d, aE, aF, aG, aH, aI, aJ, z, Y, Z, o, aa, ab, ac, ad int32
	var aK, ae, af, e, aL, ag, aM, ah int32
	A = 0
	ai = m.G0
	c = ai - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aj {
	case 0:
		goto r
	case 1:
		goto s
	default:
		ah = A
	}
t:
	m.G0 = c + 16
	return ah
h:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = aM
	goto t
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7754(m, l0)
	a = m.M
	goto h
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == 0 {
		goto c
	}
	Fn7981(m, 0)
	a = m.M
	ag = m.G1
	Fn7741(m, ag+10245, e, ag+1683)
	a = m.M
	goto c
i:
	E = l2
	t = D
j:
	switch t {
	case 0:
		goto u
	default:
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	Fn7703(m, as)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(x)+4))
	at = m.G9
	au = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[150])))
	if W == at {
		goto v
	}
	av = m.G33
	if W != av {
		goto w
	}
v:
	aw = Fn7979(m, x, X)
	a = m.M
	b = aw
x:
	s = 250
	if b == 0 {
		e = s
		goto a
	}
	ay = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[151])))
	az = m.G5
	if n != az {
		goto y
	}
	aA = m.G5
	if b != aA {
		goto b
	}
	o = 1
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	if o == 0 {
		goto z
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		goto c
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = ad + 1
	goto c
A:
	D = 0
	goto i
s:
	if l2 != 0 {
		goto B
	}
	e = 249
	goto a
r:
	ak = m.G5
	if l2 == ak {
		goto A
	}
	B = 247
	if l2 == 0 {
		e = B
		goto a
	}
	al = m.G1
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+56199)
	a = m.M
	e = B
	goto a
B:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + 1
C:
	D = 1
	goto i
D:
	E = ar
	t = 1
	goto j
u:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		f = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = ao
E:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = m.G28
	if ap == aq {
		goto F
	}
	g = 0
	p = c + 8
	q = -2147483648
	h = f
e:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	l = Fn7732(m, h, p, q)
	a = m.M
	if g == K {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	Q = 249
	if l == 0 {
		e = Q
		goto a
	}
	R = Fn7980(m, l0, l, c+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if R == 1 {
		goto G
	}
	if R != 0 {
		e = Q
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto D
F:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
H:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
I:
	v = 1
	w = c + 4
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		g = k
		p = w
		q = v
		h = j
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		g = k
		p = w
		q = v
		h = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = k
	p = w
	q = v
	h = j
	goto e
G:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
w:
	ax = m.Env.PyObject_GetItem(m, x, X)
	a = m.M
	b = ax
	goto x
z:
	t = 0
	goto j
n:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		e = s
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if z < 0 {
		goto n
	}
	o = z
	goto d
J:
	aJ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	z = aJ
	goto o
K:
	if b == n {
		o = 1
		goto d
	}
	aI = m.Env.PyUnicode_Equal(m, b, n)
	a = m.M
	o = base.B2i32(aI != 0)
	goto d
b:
	d = m.Env.PyObject_RichCompare(m, b, n, int32(2))
	a = m.M
	if d == 0 {
		goto n
	}
	aE = m.G23
	if d == aE {
		goto q
	}
	aF = m.G24
	if d == aF {
		goto q
	}
	aG = m.G5
	if d != aG {
		goto J
	}
q:
	aH = m.G23
	z = base.B2i32(d == aH)
	goto o
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G22
	if y == aB {
		goto b
	}
	aC = m.G25
	if y != aC {
		goto L
	}
	if b == n {
		o = 1
		goto d
	}
	goto b
L:
	aD = m.G11
	if y == aD {
		goto K
	}
	goto b
	goto b
}
func Fn8023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, af, b, ag, w, x, z, ah, ai, f, k, aj, ak, al, l, A int32
	var g, B, n, C, am, D, E, o, an, p, ao, ap, aq, F, G, ar int32
	var H, I, J, K, L, d, N, h, q, r, s, t, as, c, O, at int32
	var P, u, Q, R, S, T, U, V, i, W, X, Y, Z, aa, ab, e int32
	var v, ac, ad, j int32
	var au, ae int64
	_, _, _ = al, an, aq
	y = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ag = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == y {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 58697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+102398, b)
	a = m.M
a:
	L = m.G1
	Fn7741(m, L+58664, 443, L+1683)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		j = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		j = e
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	e = ab
	goto b
d:
	W = m.G1
	Fn7741(m, W+58664, 443, W+1683)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		e = 0
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	Z = 0
	if Y != 0 {
		e = Z
		goto b
	}
	aa = i
	ab = Z
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	c = m.Env.X_PyObject_GC_New(m, as)
	a = m.M
	if c == 0 {
		i = d
		goto d
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+67)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 4266
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		e = c
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		aa = d
		ab = c
		goto h
	}
	e = c
	goto b
n:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+152))
	H = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if H != 0 {
		d = H
		goto i
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		i = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	i = K
	goto d
s:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	B = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[153])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[154])))
	if C < 1 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if am != 76 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154]))) = E
	o = *(*int32)(unsafe.Add(a, uint32(D+927092+E<<2)+2620))
	base.MemoryFill(m, o, int32(0), int32(76))
	an = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	d = o
	goto i
f:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	g = l
	goto e
g:
	ah = m.G1
	ai = Fn7951(m, l3, l1+l2<<2, b+64, b+76, l2, w, ah+58697)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto s
	}
	if l2 != 0 {
		g = f
		goto e
	}
	if f != 0 {
		g = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 58697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+102398, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
}
func Fn8327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ac, b, ad, x, y, B, z, ae, af, g, r, ag, ah, ai, s int32
	var C, k, D, t, E, aj, F, G, l, ak, u, al, am, an, H, I int32
	var ao, J, K, L, N, O, P, d, Q, v, c, R, ap, aq, ar, S int32
	var as, at, au, T, av, aw, ax, U, ay, az, aA, n, aB, aC, aD, aE int32
	var e, o, p, V, W, i, j, X, f, h, Y, Z, w, aa, ab, q int32
	var aF int64
	_, _, _ = ai, ak, an
	A = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ad = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == A {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39064
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, u+102398, b)
	a = m.M
a:
	P = m.G1
	Fn8113(m, P+39046, 70, P+2298)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		q = f
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		q = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto e
b:
	X = m.G1
	Fn8113(m, X+39046, j, X+2298)
	a = m.M
	f = 0
	h = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
o:
	v = 78
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = d
		j = v
		goto b
	}
	R = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[163])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	ar = m.Env.PyDict_SetItem(m, c, ap, aq)
	a = m.M
	if ar < 0 {
		goto d
	}
	S = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[165])))
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[166])))
	au = m.Env.PyDict_SetItem(m, c, as, at)
	a = m.M
	if au < 0 {
		goto d
	}
	T = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[167])))
	aw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[168])))
	ax = m.Env.PyDict_SetItem(m, c, av, aw)
	a = m.M
	if ax < 0 {
		goto d
	}
	U = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[169])))
	az = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	aA = m.Env.PyDict_SetItem(m, c, ay, az)
	a = m.M
	if aA < 0 {
		goto d
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	e = Fn8107(m, n+801720, 8, aB, d, aC, aD, aE)
	a = m.M
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = d
	goto c
l:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+152))
	J = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if J != 0 {
		d = J
		goto k
	}
	K = 70
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		i = L
		j = K
		goto b
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	i = O
	j = K
	goto b
p:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	D = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[162])))
	if E < 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aj != 12 {
		goto l
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[162]))) = G
	l = *(*int32)(unsafe.Add(a, uint32(F+930772+G<<2)+2576))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ak = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	d = l
	goto k
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto g
i:
	z = 0
	ae = m.G1
	af = Fn8310(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ae+39064, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < z {
		goto p
	}
	if l2 != 0 {
		k = g
		goto g
	}
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 39064
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, r+102398, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		i = d
		j = v
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		i = d
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn9099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ae, b, E, j, F, r, G, s, H, t, I, u, af, ag, v int32
	var J, w, K, x, L, k, ah, ai, aj, y, ak, al, N, O, z, A int32
	var am, B, C, c, d, an, ao, ap, aq, P, e, f, g, Q, l, R int32
	var S, T, U, V, W, h, n, ar, as, at, o, X, Y, p, Z, aa int32
	var q, ab, ac, ad, i int32
	var au, av int64
	_, _ = aj, at
	D = 0
	ae = m.G0
	b = ae - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == D {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 64674
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+102398, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ad = m.G1
	Fn8996(m, ad+64657, 281, ad+2734)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 64674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+102398, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + A
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = m.Env.PyObject_Format(m, e, f)
	a = m.M
	if g != 0 {
		goto t
	}
	Q = m.G1
	Fn8996(m, Q+64657, 282, Q+2734)
	a = m.M
t:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		i = g
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		i = g
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto u
	}
	z = b + 80 + l2<<2
	A = 0
v:
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if am == 0 {
		goto s
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto v
	}
	C = l2 + B
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + C<<2
	d = C
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ao != 0 {
		goto x
	}
	h = d + 1
	goto a
n:
	y = 0
	ak = m.G1
	al = Fn9058(m, l3, F, b+64, y, b+80, l2, j, ak+64674, y)
	a = m.M
	if al < y {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	af = m.G1
	ag = Fn9058(m, l3, F, b+64, u, b+80, l2, j, af+64674, u)
	a = m.M
	if ag < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aq == 0 {
		goto r
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto w
	}
	goto b
	goto b
}
func Fn9434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G22
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G22
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(p) >> 31)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto l
	}
	Z = k
m:
	p = Z
	goto d
b:
	return 0
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if e != 0 {
		goto n
	}
	return -1
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	aj = m.G25
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G25
	if F != ak {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
u:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	x = al - am
	if uint32(w) < 2 {
		k = x
		goto e
	}
	N = -4
	if x == 0 {
		u = u + N
		v = v + N
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G25
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_lt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
y:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto z
	}
	return -1
x:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto y
z:
	ae = m.G23
	if c == ae {
		goto g
	}
	af = m.G24
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G23
	l = base.B2i32(c == ah)
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
A:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto B
q:
	ap = m.G11
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G11
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto D
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
D:
	return int32(uint32(S) >> 31)
r:
	an = m.G22
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto E
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
s:
	G = 3
	s = i & G
	H = r & G
	if !(uint32(s) <= uint32(H)) {
		p = -1
		goto d
	}
	if !(uint32(H) <= uint32(s)) {
		p = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(r)>>(uint(I)%32))) * (1 - s)
	if K != 0 {
		p = K
		goto d
	}
	j = J
	goto t
E:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto F
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto b
	}
	return 1
F:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
G:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
C:
	at = m.G10
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G10
	if T != au {
		goto I
	}
	av = Fn9435(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G26
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G26
	if U != az {
		goto J
	}
	aA = Fn9437(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G26
	if T != aw {
		goto c
	}
	ax = Fn9436(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G10
	if U != aB {
		goto c
	}
	aC = Fn9438(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G23
	if d == aD {
		goto h
	}
	aE = m.G24
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G23
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
n:
	aK = m.G23
	if e == aK {
		goto i
	}
	aL = m.G24
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G23
	o = base.B2i32(e == aN)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return o
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aO
	goto N
l:
	Z = 0 - k
	goto m
}
func Fn9467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, af, b, ag, w, x, A, ah, ai, f, l, aj, ak, al, n, B int32
	var h, C, o, D, am, E, F, g, an, p, ao, ap, aq, G, H, ar int32
	var I, J, K, L, N, d, O, i, q, r, s, t, as, c, at, P int32
	var u, Q, R, S, T, U, V, j, W, X, Y, Z, aa, ab, e, v int32
	var ac, ad, k int32
	var au, y, ae int64
	_, _, _ = al, an, aq
	z = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ag = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == z {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+102398, b)
	a = m.M
a:
	N = m.G1
	Fn9284(m, N+87514, 603, N+2460)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		k = e
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		k = e
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	e = ab
	goto b
d:
	W = m.G1
	Fn9284(m, W+87514, 603, W+2460)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		e = 0
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	Z = 0
	if Y != 0 {
		e = Z
		goto b
	}
	aa = j
	ab = Z
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
q:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[181])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	c = m.Env.X_PyObject_GC_New(m, as)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 5157
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		e = c
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V == 0 {
		aa = d
		ab = c
		goto h
	}
	e = c
	goto b
n:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+152))
	I = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if I != 0 {
		d = I
		goto i
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		j = J
		goto d
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	j = L
	goto d
s:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	C = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	if D < 1 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if am != 28 {
		goto n
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179]))) = F
	g = *(*int32)(unsafe.Add(a, uint32(E+941972+F<<2)+2384))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(g))) = y
	an = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	d = g
	goto i
f:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto e
g:
	ah = m.G1
	ai = Fn9409(m, l3, l1+l2<<2, b+64, b+76, l2, w, ah+87853)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto s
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 87853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+102398, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
}
func Fn9478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G22
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G22
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G25
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G25
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G25
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G11
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G11
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G22
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G23
	if c == ak {
		goto g
	}
	al = m.G24
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G23
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G10
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G10
	if T != au {
		goto I
	}
	av = Fn9479(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G26
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G26
	if U != az {
		goto J
	}
	aA = Fn9481(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G26
	if T != aw {
		goto c
	}
	ax = Fn9480(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G10
	if U != aB {
		goto c
	}
	aC = Fn9482(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G23
	if d == aD {
		goto h
	}
	aE = m.G24
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G23
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G23
	if e == aK {
		goto i
	}
	aL = m.G24
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G23
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, t, u, z, ae, af, f, l, ag, ah, ai, n, A int32
	var c, g, aj, v, h, ak, B, w, o, al, am, an, C, D, E, x int32
	var F, ao, p, i, j, ap, G, aq, H, ar, as, d, at, I, au, J int32
	var av, aw, k, K, L, N, q, O, P, Q, R, S, T, ax, ay, az int32
	var r, U, V, W, aA, X, aB, aC, Y, e, Z, aa, ab, s int32
	var aD int64
	_, _ = ai, an
	y = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ad = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 57833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+102398, b)
	a = m.M
a:
	ab = m.G1
	Fn9284(m, ab+57733, 867, ab+2460)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
j:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[185])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto o
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = ar
p:
	if d == 0 {
		goto k
	}
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[186])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if J == 0 {
		goto q
	}
	av = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	k = av
r:
	if k == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)+92))
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	if q == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if i == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		e = k
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = k
b:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		s = e
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		s = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = e
	goto d
s:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
t:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
u:
	ao = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	p = h
	i = x
	j = ao
	goto j
v:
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
c:
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)+92))
	v = aj
w:
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == 0 {
		goto x
	}
	ak = m.G5
	if h != ak {
		goto s
	}
x:
	B = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if B != 0 {
		v = B
		goto w
	}
	w = 0
	p = w
	i = w
	j = w
	goto j
h:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
	c = n
	goto c
i:
	ae = m.G1
	af = Fn9409(m, l3, l1+l2<<2, b+64, b+76, l2, t, ae+57833)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 57833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+102398, b+32)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
o:
	as = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = as
	goto p
k:
	Fn9259(m, d)
	a = m.M
	ax = m.G4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = Fn9283(m, g, ay)
	a = m.M
	if az == 0 {
		goto z
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+88))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = U
	if r == U {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aA = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < X {
		goto A
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = X + 1
A:
	Fn9286(m, g, i, p, j)
	a = m.M
	aC = m.G5
	e = aC
	goto b
q:
	aw = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	k = aw
	goto r
z:
	Fn9286(m, g, i, p, j)
	a = m.M
	Y = m.G1
	Fn9284(m, Y+57733, 870, Y+2460)
	a = m.M
	e = 0
	goto b
}
func Fn9499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aj, b, x, y, d, ak, t, u, z, A, B, al, am, e, C int32
	var D, E, F, G, H, I, J, K, L, n, N, o, an, ao, ap, g int32
	var aq, O, ar, P, as, at, f, k, au, Q, av, R, aw, ax, c, S int32
	var T, ay, U, az, aA, v, V, aB, aC, aD, aE, w, W, X, Y, Z int32
	var h, i, aa, ab, p, q, ac, ad, j, ae, af, r, aF, aG, aH, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, aH
	s = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	x = 1
	if x < l2 {
		goto l
	}
	y = x
m:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d == 0 {
		l = s
		goto c
	}
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	A = 1
	if l2 < A {
		goto p
	}
	B = A
q:
	al = m.G1
	am = Fn9409(m, l3, l1+l2<<2, b+64, b+76, B, t, al+66863)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am < 0 {
		goto r
	}
	if 0 < l2 {
		g = e
		goto d
	}
	C = (1 - l2) & 7
	if C == 0 {
		H = l2
		goto s
	}
	D = l2
	E = C
t:
	if e == 0 {
		goto g
	}
	F = D + 1
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto t
	}
	H = F
s:
	if uint32(l2+6) < 7 {
		g = e
		goto d
	}
	I = H + -1
u:
	if e == 0 {
		goto g
	}
	J = I + 8
	if J != 0 {
		I = J
		goto u
	}
	g = e
d:
	aq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[185])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if P == 0 {
		goto v
	}
	as = m.T0[P].(func(*base.Module, int32, int32) int32)(m, g, O)
	a = m.M
	f = as
w:
	k = 0
	if f == k {
		h = k
		i = k
		goto b
	}
	au = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[187])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if R == 0 {
		goto x
	}
	aw = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	c = aw
y:
	if c != 0 {
		goto z
	}
	h = 0
	i = f
b:
	Fn9259(m, i)
	a = m.M
	Fn9259(m, h)
	a = m.M
	aa = m.G1
	Fn9284(m, aa+66677, 882, aa+2460)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		j = k
		goto e
	}
	p = ab
	q = k
A:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		j = q
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		j = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		l = j
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
c:
	m.G0 = b + 80
	return l
l:
	y = l2
	goto m
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ai = m.G1
	Fn9284(m, ai+66677, 881, ai+2460)
	a = m.M
	l = s
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 66863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, r+102398, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
p:
	B = l2
	goto q
r:
	if e == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+102398, b)
	a = m.M
	goto a
v:
	at = m.Env.PyObject_GetAttr(m, g, O)
	a = m.M
	f = at
	goto w
x:
	ax = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	c = ax
	goto y
z:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	if U == 0 {
		goto D
	}
	az = m.G1
	aA = m.Env.Py_EnterRecursiveCall(m, az+10679)
	a = m.M
	if aA == 0 {
		goto E
	}
	h = c
	i = 0
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	p = g
	q = X
	goto A
D:
	w = 0
	W = m.Env.PyObject_Call(m, c, d, w)
	a = m.M
	if W == w {
		h = c
		i = w
		goto b
	}
	X = W
	goto j
E:
	v = 0
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if V != 0 {
		X = V
		goto j
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB != 0 {
		h = c
		i = v
		goto b
	}
	aC = m.G1
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+42561)
	a = m.M
	h = c
	i = v
	goto b
}
func Fn9501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 35338
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn9284(m, ab+35283, 887, ab+2460)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 35338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[185])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn9284(m, S+35283, 888, S+2460)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn9409(m, l3, z, b+56, b+72, l2, k, aj+35338)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn9409(m, l3, z, b+56, b+72, l2, k, ae+35338)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn9502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 95348
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+102398, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn9284(m, ab+95318, 890, ab+2460)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 95348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[185])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn9284(m, S+95318, 891, S+2460)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn9409(m, l3, z, b+56, b+72, l2, k, aj+95348)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn9409(m, l3, z, b+56, b+72, l2, k, ae+95348)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn9679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, B, ad, k, C, s, D, t, E, u, ae, af, v, F, w int32
	var G, l, ag, ah, ai, x, aj, ak, H, y, z, I, al, J, K, A int32
	var f, g, am, an, ao, ap, L, h, c, N, aq, ar, d, O, P, as int32
	var at, n, o, Q, R, S, e, T, U, V, W, i, p, au, av, aw int32
	var q, X, Y, r, Z, aa, ab, j int32
	var ax int64
	_, _ = ai, aw
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+102398, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ab = m.G1
	Fn9551(m, ab+42263, 361, ab+1909)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 42298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+102398, b+32)
	a = m.M
	goto b
q:
	i = f + 2
	goto a
r:
	i = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto f
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[195])))
	n = m.Env.PyUnicode_Join(m, at, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto t
	}
	if 1073741823 < o {
		e = n
		goto h
	}
	Q = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		e = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if h == 0 {
		j = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		j = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
m:
	H = (2 - l2) & 3
	if H == 0 {
		A = l2
		goto u
	}
	y = l2
	z = b + 72 + l2<<2
	I = H
v:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		i = y
		goto a
	}
	J = y + 1
	K = I + -1
	if K != 0 {
		y = J
		z = z + 4
		I = K
		goto v
	}
	A = J
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		i = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto x
	}
	i = f + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn9625(m, l3, C, b+56, x, b+72, l2, k, aj+42298, x)
	a = m.M
	if ak < x {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	ae = m.G1
	af = Fn9625(m, l3, C, b+56, u, b+72, l2, k, ae+42298, u)
	a = m.M
	if af < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
x:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto r
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto w
	}
	goto e
f:
	S = m.G1
	Fn9551(m, S+42263, 368, S+1909)
	a = m.M
	e = 0
	goto h
t:
	if 1073741823 < o {
		goto f
	}
	R = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
}
func Fn9857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, ak, b, x, y, d, al, t, u, z, A, B, am, C, an, e int32
	var D, E, F, G, H, I, J, K, L, N, n, O, o, ao, ap, aq int32
	var g, ar, P, as, Q, at, au, f, k, av, R, aw, S, ax, ay, c int32
	var T, U, az, V, aA, aB, v, W, aC, aD, aE, aF, w, X, Y, Z int32
	var aa, h, i, ab, ac, p, q, ad, ae, j, af, ag, r, aG, aH, aI int32
	var ah, ai, aj, l int32
	var aJ int64
	_, _ = aq, aI
	s = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	x = 1
	if x < l2 {
		goto l
	}
	y = x
m:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d == 0 {
		l = s
		goto c
	}
	al = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	if l2 == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
n:
	A = 1
	if l2 < A {
		goto p
	}
	B = A
q:
	am = m.G1
	C = 0
	an = Fn9802(m, l3, l1+l2<<2, b+64, 0, b+76, B, t, am+73147, C)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < C {
		goto r
	}
	if 0 < l2 {
		g = e
		goto d
	}
	D = (1 - l2) & 7
	if D == 0 {
		I = l2
		goto s
	}
	E = l2
	F = D
t:
	if e == 0 {
		goto g
	}
	G = E + 1
	H = F + -1
	if H != 0 {
		E = G
		F = H
		goto t
	}
	I = G
s:
	if uint32(l2+6) < 7 {
		g = e
		goto d
	}
	J = I + -1
u:
	if e == 0 {
		goto g
	}
	K = J + 8
	if K != 0 {
		J = K
		goto u
	}
	g = e
d:
	ar = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[197])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if Q == 0 {
		goto v
	}
	at = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	f = at
w:
	k = 0
	if f == k {
		h = k
		i = k
		goto b
	}
	av = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[198])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if S == 0 {
		goto x
	}
	ax = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	c = ax
y:
	if c != 0 {
		goto z
	}
	h = 0
	i = f
b:
	Fn9694(m, i)
	a = m.M
	Fn9694(m, h)
	a = m.M
	ab = m.G1
	Fn9710(m, ab+72984, 311, ab+2355)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		j = k
		goto e
	}
	p = ac
	q = k
A:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		j = q
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		j = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
e:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		l = j
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
c:
	m.G0 = b + 80
	return l
l:
	y = l2
	goto m
a:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aj = m.G1
	Fn9710(m, aj+72984, 310, aj+2355)
	a = m.M
	l = s
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+102398, b+32)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto d
p:
	B = l2
	goto q
r:
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, o+102398, b)
	a = m.M
	goto a
v:
	au = m.Env.PyObject_GetAttr(m, g, P)
	a = m.M
	f = au
	goto w
x:
	ay = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	c = ay
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(az)+64))
	if V == 0 {
		goto D
	}
	aA = m.G1
	aB = m.Env.Py_EnterRecursiveCall(m, aA+10679)
	a = m.M
	if aB == 0 {
		goto E
	}
	h = c
	i = 0
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	p = g
	q = Y
	goto A
D:
	w = 0
	X = m.Env.PyObject_Call(m, c, d, w)
	a = m.M
	if X == w {
		h = c
		i = w
		goto b
	}
	Y = X
	goto j
E:
	v = 0
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, d, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if W != 0 {
		Y = W
		goto j
	}
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC != 0 {
		h = c
		i = v
		goto b
	}
	aD = m.G1
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+42561)
	a = m.M
	h = c
	i = v
	goto b
}
func Fn10486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, c, b, aG, aH, L, aI, aJ, aK, g, N, aL, aM, aN, n, aO int32
	var aP, O, P, o, aQ, Q, p, y, R, S, aR, h, z, e, aS, T int32
	var aT, A, U, B, V, W, C, D, X, E, k, Y, Z, aU, aV, aW int32
	var l, aa, ab, ac, ad, ae, af, ag, q, r, s, ah, ai, aX, d, aY int32
	var aj, aZ, ak, al, a0, am, a1, a2, an, ao, ap, aq, ar, as, F, t int32
	var at, au, av, aw, ax, a3, a4, a5, a6, ay, az, G, H, I, u, v int32
	var w, aA, aB, i, j, aC, aD, f, J, a7, aE, x, K int32
	_, _ = aN, a6
	aF = m.G0
	c = aF - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aG {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
h:
	m.G0 = c + 32
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10351(m, l0)
	a = m.M
	K = x
	goto h
a:
	J = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a7 == J {
		x = J
		goto b
	}
	aE = m.G1
	Fn10480(m)
	a = m.M
	Fn10340(m, aE+26275, f, aE+2409)
	a = m.M
	x = J
	goto b
c:
	if j == 0 {
		f = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		f = i
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	goto a
i:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		i = u
		j = w
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		i = u
		j = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = u
	j = w
	goto c
j:
	if H == 0 {
		i = G
		j = I
		goto c
	}
	u = G
	v = H
	w = I
	goto i
k:
	G = 149
	H = ay
	I = az
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	a3 = m.G1
	a4 = m.G18
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+55644, c+16)
	a = m.M
	ay = q
	az = d
	goto k
m:
	G = av
	H = aw
	I = 0
	goto j
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if s == 0 {
		d = r
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		d = r
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aX
o:
	aY = m.G5
	if d == aY {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
y:
	aZ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al != 0 {
		goto z
	}
	ax = aZ + 46308
	goto l
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		x = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	x = ae
	goto b
q:
	Y = m.T0[E].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Y != 0 {
		af = X
		ag = E
		q = k
		r = Y
		goto n
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		l = k
		goto d
	}
	aU = m.G30
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn10362(m, Z, aV)
	a = m.M
	if aW != 0 {
		goto A
	}
	av = 151
	aw = k
	goto m
e:
	aS = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z != aS {
		goto B
	}
	if T <= h {
		l = e
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aT+h<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if U < 1073741824 {
		W = U
		C = A
		goto r
	}
	D = A
s:
	af = h + 1
	ag = 0
	q = e
	r = D
	goto n
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if l2 == y {
		ay = p
		az = y
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 0 {
		X = R
		E = S
		k = p
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = R
	z = aR
	e = p
	goto e
u:
	aH = m.G5
	if l2 == aH {
		goto C
	}
	L = 149
	if l2 == 0 {
		f = L
		goto a
	}
	aI = m.G1
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+26685)
	a = m.M
	f = L
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = N + 95682
		aL = m.G43
		aM = *(*int32)(unsafe.Add(a, uint32(aL)))
		aN = m.Env.PyErr_Format(m, aM, N+7274, c)
		a = m.M
		f = 151
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = m.G12
	if n == aO {
		goto D
	}
	aP = m.G29
	if n != aP {
		goto E
	}
D:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		h = O
		z = n
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	h = O
	z = n
	e = g
	goto e
E:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == 0 {
		f = 151
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if Q != 0 {
		X = -1
		E = Q
		k = o
		goto q
	}
	u = 151
	v = o
	w = 0
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	D = C
	goto s
B:
	if T <= h {
		l = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+h<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		D = B
		goto s
	}
	W = V
	C = B
	goto r
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = F
	goto h
x:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		F = aq
		goto f
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	F = as
	goto f
z:
	a0 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if am == 0 {
		ax = a0 + 14389
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	an = m.Env.PyObject_VectorcallMethod(m, a2, c+20, int32(-2147483645), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if an != 0 {
		F = an
		goto f
	}
	av = 149
	aw = q
	goto m
}
func Fn10492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, c, b, aG, aH, L, aI, aJ, aK, g, N, aL, aM, aN, n, aO int32
	var aP, O, P, o, aQ, Q, p, y, R, S, aR, h, z, e, aS, T int32
	var aT, A, U, B, V, W, C, D, X, E, k, Y, Z, aU, aV, aW int32
	var l, aa, ab, ac, ad, ae, af, ag, q, r, s, ah, ai, aX, d, aY int32
	var aj, aZ, ak, al, a0, am, a1, a2, an, ao, ap, aq, ar, as, F, t int32
	var at, au, av, aw, ax, a3, a4, a5, a6, ay, az, G, H, I, u, v int32
	var w, aA, aB, i, j, aC, aD, f, J, a7, aE, x, K int32
	_, _ = aN, a6
	aF = m.G0
	c = aF - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aG {
	case 0:
		goto u
	case 1:
		goto v
	default:
		K = 0
	}
h:
	m.G0 = c + 32
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10351(m, l0)
	a = m.M
	K = x
	goto h
a:
	J = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a7 == J {
		x = J
		goto b
	}
	aE = m.G1
	Fn10480(m)
	a = m.M
	Fn10340(m, aE+26275, f, aE+2409)
	a = m.M
	x = J
	goto b
c:
	if j == 0 {
		f = i
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		f = i
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		f = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
	goto a
i:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		i = u
		j = w
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		i = u
		j = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = u
	j = w
	goto c
j:
	if H == 0 {
		i = G
		j = I
		goto c
	}
	u = G
	v = H
	w = I
	goto i
k:
	G = 164
	H = ay
	I = az
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	a3 = m.G1
	a4 = m.G18
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+55644, c+16)
	a = m.M
	ay = q
	az = d
	goto k
m:
	G = av
	H = aw
	I = 0
	goto j
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if s == 0 {
		d = r
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		d = r
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = aX
o:
	aY = m.G5
	if d == aY {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
y:
	aZ = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al != 0 {
		goto z
	}
	ax = aZ + 46308
	goto l
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		x = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	x = ae
	goto b
q:
	Y = m.T0[E].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Y != 0 {
		af = X
		ag = E
		q = k
		r = Y
		goto n
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		l = k
		goto d
	}
	aU = m.G30
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = Fn10362(m, Z, aV)
	a = m.M
	if aW != 0 {
		goto A
	}
	av = 166
	aw = k
	goto m
e:
	aS = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if z != aS {
		goto B
	}
	if T <= h {
		l = e
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aT+h<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if U < 1073741824 {
		W = U
		C = A
		goto r
	}
	D = A
s:
	af = h + 1
	ag = 0
	q = e
	r = D
	goto n
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if l2 == y {
		ay = p
		az = y
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 0 {
		X = R
		E = S
		k = p
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = R
	z = aR
	e = p
	goto e
u:
	aH = m.G5
	if l2 == aH {
		goto C
	}
	L = 164
	if l2 == 0 {
		f = L
		goto a
	}
	aI = m.G1
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+26685)
	a = m.M
	f = L
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = N + 95682
		aL = m.G43
		aM = *(*int32)(unsafe.Add(a, uint32(aL)))
		aN = m.Env.PyErr_Format(m, aM, N+7274, c)
		a = m.M
		f = 166
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = m.G12
	if n == aO {
		goto D
	}
	aP = m.G29
	if n != aP {
		goto E
	}
D:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		h = O
		z = n
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	h = O
	z = n
	e = g
	goto e
E:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == 0 {
		f = 166
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if Q != 0 {
		X = -1
		E = Q
		k = o
		goto q
	}
	u = 166
	v = o
	w = 0
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	D = C
	goto s
B:
	if T <= h {
		l = e
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+h<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		D = B
		goto s
	}
	W = V
	C = B
	goto r
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	l = k
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = F
	goto h
x:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		F = aq
		goto f
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	F = as
	goto f
z:
	a0 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if am == 0 {
		ax = a0 + 14389
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	an = m.Env.PyObject_VectorcallMethod(m, a2, c+20, int32(-2147483645), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if an != 0 {
		F = an
		goto f
	}
	av = 164
	aw = q
	goto m
}
func Fn10826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ab, b, ac, q, r, A, ad, ae, e, j, af, ag, ah, k, B int32
	var g, ai, C, aj, D, ak, l, al, am, an, E, F, ao, c, n, ap int32
	var aq, ar, G, s, H, I, J, K, as, at, au, av, aw, L, N, ax int32
	var ay, h, az, o, t, O, d, aA, aB, P, Q, R, S, T, aC, aD int32
	var aE, aF, u, v, w, U, aG, x, V, W, f, p, X, Y, Z, i int32
	var aH, aI, aJ, aa, y int64
	_, _ = ah, an
	z = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ac = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == z {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 7670
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+102398, b)
	a = m.M
a:
	Z = m.G1
	Fn10645(m, Z+7660, 362, Z+2510)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
j:
	n = 0
	if c == n {
		v = n
		w = n
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G25
	ar = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[203])))
	if ap != aq {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s&1 == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto s
	}
	d = c
f:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = m.G25
	if aA != aB {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P&1 == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto v
	}
	f = d
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		i = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto b
w:
	ao = m.Env.PyObject_GetAttr(m, g, C)
	a = m.M
	c = ao
	goto j
x:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[202])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if D == 0 {
		goto w
	}
	ak = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, C)
	a = m.M
	c = ak
	goto j
h:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto g
i:
	ad = m.G1
	ae = Fn10745(m, l3, l1+l2<<2, b+64, b+76, l2, q, ad+7670)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto x
	}
	if l2 != 0 {
		g = e
		goto g
	}
	if e != 0 {
		g = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 7670
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+102398, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
l:
	if 1073741823 < x {
		goto m
	}
	W = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	f = V
	goto k
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aG
	V = u
	goto l
d:
	Fn10620(m, w)
	a = m.M
	Fn10620(m, v)
	a = m.M
	U = m.G1
	Fn10645(m, U+7660, 364, U+2510)
	a = m.M
	f = n
	goto k
n:
	if 1073741823 < t {
		d = o
		goto f
	}
	O = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		d = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto f
c:
	if h != 0 {
		goto B
	}
	v = 0
	w = c
	goto d
C:
	ay = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	h = ay
	goto c
e:
	ax = m.Env.PyNumber_Rshift(m, c, G)
	a = m.M
	h = ax
	goto c
r:
	J = s & 2
	K = int32(uint32(s) >> 3)
	if K == 1 {
		goto D
	}
	if K != 2 {
		goto E
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aa = aI<<30 | aJ
	if J != 0 {
		goto F
	}
	y = aa
G:
	if y < 0 {
		goto e
	}
	as = m.Env.PyLong_FromLongLong(m, int64(uint64(y)>>56))
	a = m.M
	h = as
	goto c
s:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	o = c
	t = I
	goto n
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != 0 {
		goto H
	}
	N = L
I:
	if 0 <= N {
		goto C
	}
	goto e
E:
	at = m.G25
	au = *(*int32)(unsafe.Add(a, uint32(at)+48))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	h = aw
	goto c
F:
	y = 0 - aa
	goto G
H:
	N = 0 - L
	goto I
B:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	o = h
	t = az
	goto n
o:
	if u != 0 {
		goto A
	}
	v = d
	w = 0
	goto d
t:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[204])))
	aF = m.Env.PyNumber_And(m, d, aE)
	a = m.M
	u = aF
	goto o
u:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P&2 == 0 {
		T = S
		goto J
	}
	T = 1073741824 - S
J:
	aC = m.Env.PyLong_FromLong(m, T&255)
	a = m.M
	u = aC
	goto o
v:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	x = R
	V = d
	goto l
}
func Fn10827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ab, b, ac, q, r, A, ad, ae, e, j, af, ag, ah, k, B int32
	var g, ai, C, aj, D, ak, l, al, am, an, E, F, ao, c, n, ap int32
	var aq, ar, G, s, H, I, J, K, as, at, au, av, aw, L, N, ax int32
	var ay, h, az, o, t, O, d, aA, aB, P, Q, R, S, T, aC, aD int32
	var aE, aF, u, v, w, U, aG, x, V, W, f, p, X, Y, Z, i int32
	var aH, aI, aJ, aa, y int64
	_, _ = ah, an
	z = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ac = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	if l3 == z {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 3927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+102398, b)
	a = m.M
a:
	Z = m.G1
	Fn10645(m, Z+3917, 366, Z+2510)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
j:
	n = 0
	if c == n {
		v = n
		w = n
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G25
	ar = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[205])))
	if ap != aq {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s&1 == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto s
	}
	d = c
f:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = m.G25
	if aA != aB {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if P&1 == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto v
	}
	f = d
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		i = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		i = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		i = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = f
	goto b
w:
	ao = m.Env.PyObject_GetAttr(m, g, C)
	a = m.M
	c = ao
	goto j
x:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[202])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if D == 0 {
		goto w
	}
	ak = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, C)
	a = m.M
	c = ak
	goto j
h:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	g = k
	goto g
i:
	ad = m.G1
	ae = Fn10745(m, l3, l1+l2<<2, b+64, b+76, l2, q, ad+3927)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < 0 {
		goto x
	}
	if l2 != 0 {
		g = e
		goto g
	}
	if e != 0 {
		g = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 3927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+102398, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
l:
	if 1073741823 < x {
		goto m
	}
	W = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	f = V
	goto k
A:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aG
	V = u
	goto l
d:
	Fn10620(m, w)
	a = m.M
	Fn10620(m, v)
	a = m.M
	U = m.G1
	Fn10645(m, U+3917, 368, U+2510)
	a = m.M
	f = n
	goto k
n:
	if 1073741823 < t {
		d = o
		goto f
	}
	O = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		d = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
	goto f
c:
	if h != 0 {
		goto B
	}
	v = 0
	w = c
	goto d
C:
	ay = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	h = ay
	goto c
e:
	ax = m.Env.PyNumber_Rshift(m, c, G)
	a = m.M
	h = ax
	goto c
r:
	J = s & 2
	K = int32(uint32(s) >> 3)
	if K == 1 {
		goto D
	}
	if K != 2 {
		goto E
	}
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aa = aI<<30 | aJ
	if J != 0 {
		goto F
	}
	y = aa
G:
	if y < 0 {
		goto e
	}
	as = m.Env.PyLong_FromLongLong(m, int64(uint64(y)>>48))
	a = m.M
	h = as
	goto c
s:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	o = c
	t = I
	goto n
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J != 0 {
		goto H
	}
	N = L
I:
	if 0 <= N {
		goto C
	}
	goto e
E:
	at = m.G25
	au = *(*int32)(unsafe.Add(a, uint32(at)+48))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	h = aw
	goto c
F:
	y = 0 - aa
	goto G
H:
	N = 0 - L
	goto I
B:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	o = h
	t = az
	goto n
o:
	if u != 0 {
		goto A
	}
	v = d
	w = 0
	goto d
t:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[204])))
	aF = m.Env.PyNumber_And(m, d, aE)
	a = m.M
	u = aF
	goto o
u:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P&2 == 0 {
		T = S
		goto J
	}
	T = 1073741824 - S
J:
	aC = m.Env.PyLong_FromLong(m, T&255)
	a = m.M
	u = aC
	goto o
v:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	x = R
	V = d
	goto l
}
func Fn11180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, B, ae, j, C, r, D, s, E, t, af, ag, u, F, v int32
	var G, k, ah, ai, aj, w, ak, al, H, x, y, I, am, J, K, z int32
	var e, f, an, ao, ap, aq, L, g, c, N, ar, as, l, O, P, Q int32
	var R, S, T, U, at, A, n, V, d, W, X, h, o, au, av, aw int32
	var p, Y, Z, q, aa, ab, ac, i int32
	var ax int64
	_, _ = aj, aw
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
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
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86388
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ac = m.G1
	Fn10991(m, ac+86312, 257, ac+2375)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 86388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+102398, b+32)
	a = m.M
	goto b
q:
	h = e + 2
	goto a
r:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto u
	}
	d = c
g:
	if g == 0 {
		i = d
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		i = d
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
l:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
w:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if am == 0 {
		h = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto w
	}
	z = J
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
x:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an == 0 {
		h = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ao != 0 {
		goto y
	}
	h = e + 1
	goto a
n:
	w = 0
	ak = m.G1
	al = Fn11118(m, l3, C, b+56, w, b+72, l2, j, ak+86388, w)
	a = m.M
	if al < w {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	af = m.G1
	ag = Fn11118(m, l3, C, b+56, t, b+72, l2, j, af+86388, t)
	a = m.M
	if ag < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aq == 0 {
		goto r
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto x
	}
	goto e
m:
	if 1073741823 < A {
		d = n
		goto g
	}
	V = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
t:
	U = m.G1
	Fn10991(m, U+86312, 258, U+2375)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	A = at
	n = 0
	goto m
u:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	A = T
	n = c
	goto m
}
func Fn11208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, B, ae, j, C, r, D, s, E, t, af, ag, u, F, v int32
	var G, k, ah, ai, aj, w, ak, al, H, x, y, I, am, J, K, z int32
	var e, f, an, ao, ap, aq, L, g, c, N, ar, as, l, O, P, Q int32
	var R, S, T, U, at, A, n, V, d, W, X, h, o, au, av, aw int32
	var p, Y, Z, q, aa, ab, ac, i int32
	var ax int64
	_, _ = aj, aw
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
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
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86388
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ac = m.G1
	Fn10991(m, ac+86278, 422, ac+2375)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 86388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+102398, b+32)
	a = m.M
	goto b
q:
	h = e + 2
	goto a
r:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto u
	}
	d = c
g:
	if g == 0 {
		i = d
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		i = d
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
l:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
w:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if am == 0 {
		h = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto w
	}
	z = J
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
x:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if an == 0 {
		h = e
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ao != 0 {
		goto y
	}
	h = e + 1
	goto a
n:
	w = 0
	ak = m.G1
	al = Fn11118(m, l3, C, b+56, w, b+72, l2, j, ak+86388, w)
	a = m.M
	if al < w {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	af = m.G1
	ag = Fn11118(m, l3, C, b+56, t, b+72, l2, j, af+86388, t)
	a = m.M
	if ag < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ap = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aq == 0 {
		goto r
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto x
	}
	goto e
m:
	if 1073741823 < A {
		d = n
		goto g
	}
	V = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
t:
	U = m.G1
	Fn10991(m, U+86278, 423, U+2375)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	A = at
	n = 0
	goto m
u:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	A = T
	n = c
	goto m
}
func Fn11233(m *base.Module) int32 {
	a := m.M
	var E, b, n, F, o, G, p, H, I, J, K, L, N, e, O, q int32
	var P, r, Q, R, S, T, U, V, f, W, s, X, t, Y, Z, aa int32
	var ab, ac, ad, g, ae, u, af, v, ag, ah, ai, aj, ak, al, h, am int32
	var w, an, x, ao, ap, aq, ar, as, at, i, au, y, av, z, aw, ax int32
	var ay, az, aA, aB, j, aC, A, aD, B, aE, aF, aG, aH, aI, aJ, k int32
	var aK, C, aL, D, aM, aN, aO, aP, aQ, aR, c, aS, l, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G, L, P, U, X, ac, af, ak, an, as, av, aA, aD, aI, aL, aQ
	E = m.G0
	b = E - 128
	m.G0 = b
	n = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210])))
	G = m.Env.PyObject_GetOptionalAttr(m, F, o, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))) = p
		O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
		q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
		P = m.Env.PyObject_GetOptionalAttr(m, O, q, b+124)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)+124))
		if r != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = r
			W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
			s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
			X = m.Env.PyObject_GetOptionalAttr(m, W, s, b+124)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(b)+124))
			if t != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215]))) = t
				ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
				u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
				af = m.Env.PyObject_GetOptionalAttr(m, ae, u, b+124)
				a = m.M
				v = *(*int32)(unsafe.Add(a, uint32(b)+124))
				if v != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217]))) = v
					am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
					w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
					an = m.Env.PyObject_GetOptionalAttr(m, am, w, b+124)
					a = m.M
					x = *(*int32)(unsafe.Add(a, uint32(b)+124))
					if x != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219]))) = x
						au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
						y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
						av = m.Env.PyObject_GetOptionalAttr(m, au, y, b+124)
						a = m.M
						z = *(*int32)(unsafe.Add(a, uint32(b)+124))
						if z != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221]))) = z
							aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
							A = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
							aD = m.Env.PyObject_GetOptionalAttr(m, aC, A, b+124)
							a = m.M
							B = *(*int32)(unsafe.Add(a, uint32(b)+124))
							if B != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223]))) = B
								aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
								C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
								aL = m.Env.PyObject_GetOptionalAttr(m, aK, C, b+124)
								a = m.M
								D = *(*int32)(unsafe.Add(a, uint32(b)+124))
								if D != 0 {
									c = m.G1
									aS = m.G12
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225]))) = aS
									l = m.G9
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229]))) = D
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230]))) = c + 964688
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231]))) = c + 965072
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))) = c + 964588
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233]))) = c + 964308
									d = 0
								} else {
									aM = m.Env.PyErr_Occurred(m)
									a = m.M
									if aM != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
										aN = m.G1
										aO = m.G18
										aP = *(*int32)(unsafe.Add(a, uint32(aO)))
										aQ = m.Env.PyErr_Format(m, aP, aN+66012, b+112)
										a = m.M
									}
									aR = m.G1
									*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[229]))) = 0
									d = -1
								}
							} else {
								aE = m.Env.PyErr_Occurred(m)
								a = m.M
								if aE != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
									aF = m.G1
									aG = m.G18
									aH = *(*int32)(unsafe.Add(a, uint32(aG)))
									aI = m.Env.PyErr_Format(m, aH, aF+66012, b+96)
									a = m.M
								}
								aJ = m.G1
								*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[223]))) = 0
								d = -1
							}
						} else {
							aw = m.Env.PyErr_Occurred(m)
							a = m.M
							if aw != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
								ax = m.G1
								ay = m.G18
								az = *(*int32)(unsafe.Add(a, uint32(ay)))
								aA = m.Env.PyErr_Format(m, az, ax+66012, b+80)
								a = m.M
							}
							aB = m.G1
							*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[221]))) = 0
							d = -1
						}
					} else {
						ao = m.Env.PyErr_Occurred(m)
						a = m.M
						if ao != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
							ap = m.G1
							aq = m.G18
							ar = *(*int32)(unsafe.Add(a, uint32(aq)))
							as = m.Env.PyErr_Format(m, ar, ap+66012, b+64)
							a = m.M
						}
						at = m.G1
						*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[219]))) = 0
						d = -1
					}
				} else {
					ag = m.Env.PyErr_Occurred(m)
					a = m.M
					if ag != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
						ah = m.G1
						ai = m.G18
						aj = *(*int32)(unsafe.Add(a, uint32(ai)))
						ak = m.Env.PyErr_Format(m, aj, ah+66012, b+48)
						a = m.M
					}
					al = m.G1
					*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[217]))) = 0
					d = -1
				}
			} else {
				Y = m.Env.PyErr_Occurred(m)
				a = m.M
				if Y != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
					Z = m.G1
					aa = m.G18
					ab = *(*int32)(unsafe.Add(a, uint32(aa)))
					ac = m.Env.PyErr_Format(m, ab, Z+66012, b+32)
					a = m.M
				}
				ad = m.G1
				*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[215]))) = 0
				d = -1
			}
		} else {
			Q = m.Env.PyErr_Occurred(m)
			a = m.M
			if Q != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
				R = m.G1
				S = m.G18
				T = *(*int32)(unsafe.Add(a, uint32(S)))
				U = m.Env.PyErr_Format(m, T, R+66012, b+16)
				a = m.M
			}
			V = m.G1
			*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[213]))) = 0
			d = -1
		}
	} else {
		H = m.Env.PyErr_Occurred(m)
		a = m.M
		if H != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			I = m.G1
			J = m.G18
			K = *(*int32)(unsafe.Add(a, uint32(J)))
			L = m.Env.PyErr_Format(m, K, I+66012, b)
			a = m.M
		}
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[211]))) = 0
		d = -1
	}
	m.G0 = b + 128
	return d
}
func Fn11536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, w, ag, j, x, p, y, q, z, ah, ai, r, A, s, B int32
	var k, aj, ak, al, am, an, C, t, u, D, ao, E, F, v, d, e int32
	var ap, aq, ar, as, G, at, H, f, c, au, I, av, aw, J, K, L int32
	var N, O, ax, P, ay, az, Q, R, S, T, U, V, g, W, X, Y int32
	var Z, h, l, aA, aB, aC, n, aa, ab, o, ac, ad, ae, i int32
	var aD int64
	_, _ = al, aC
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aD = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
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
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+102398, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ae = m.G1
	Fn11252(m, ae+77811, 945, ae+2891)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, l+102398, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[236])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if I == 0 {
		goto q
	}
	av = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	J = av
r:
	K = 0
	if K <= J {
		goto s
	}
	U = 946
t:
	V = m.G1
	Fn11252(m, V+77811, U, V+2891)
	a = m.M
	g = K
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		i = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto u
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
v:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if ao == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto v
	}
	v = E
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = v
	e = b + 72 + v<<2
w:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap == 0 {
		h = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aq != 0 {
		goto x
	}
	h = d + 1
	goto a
l:
	am = m.G1
	an = Fn11405(m, l3, x, b+56, b+72, l2, j, am+78734)
	a = m.M
	if an < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ah = m.G1
	ai = Fn11405(m, l3, x, b+56, b+72, l2, j, ah+78734)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
x:
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ar == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if as == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto w
	}
	goto e
q:
	aw = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	J = aw
	goto r
s:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[237])))
	O = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[238])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if P == 0 {
		goto C
	}
	ay = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, N)
	a = m.M
	Q = ay
D:
	if 0 <= Q {
		goto E
	}
	U = 947
	goto t
C:
	az = m.Env.PyObject_SetAttr(m, c, O, N)
	a = m.M
	Q = az
	goto D
E:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		g = R
		goto i
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	g = T
	goto i
}
func Fn11880(m *base.Module) int32 {
	a := m.M
	var L, b, s, c, n, N, O, P, Q, R, t, f, S, T, U, V int32
	var W, X, u, g, Y, Z, aa, ab, ac, ad, v, h, ae, af, ag, ah int32
	var ai, aj, w, i, ak, al, am, an, ao, ap, x, j, aq, ar, as, at int32
	var au, av, y, k, aw, ax, ay, az, aA, aB, z, l, aC, aD, aE, aF int32
	var aG, aH, A, d, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, e, aQ int32
	var aR, D, aS, aT, aU, aV, aW, E, o, aX, aY, aZ, a0, a1, F, G int32
	var H, q, I, r, J, K, p int32
	L = m.G0
	b = L - 80
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	n = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241])))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[242])))
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	t = Fn11891(m, b+44, b+48, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[244]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248])))
	u = Fn11891(m, b+40, b+48, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	v = Fn11891(m, b+36, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[259])))
	w = Fn11891(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[260]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[263])))
	x = Fn11891(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[264]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[241])))
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	y = Fn11891(m, b+24, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[241])))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	z = Fn11891(m, b+20, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[272]))) = z
	if z == 0 {
		goto a
	}
	l = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[274])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	A = Fn11891(m, b+16, b+48, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[276]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	C = Fn11891(m, b+12, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	E = Fn11891(m, b+8, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[241])))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289])))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	F = Fn11891(m, b+4, b+48, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	q = 0
	if H == q {
		K = q
		goto c
	}
	p = q
b:
	m.G0 = b + 80
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		p = s
		goto b
	}
	r = -1
	J = I + r
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		p = r
		goto b
	}
	K = r
	goto c
}
