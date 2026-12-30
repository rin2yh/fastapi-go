//go:build !arm64 && !amd64

package p116

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p115"
	"unsafe"
)

func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, v, az, w, x, J, y, K, z, L, A, N, B, aA, aB int32
	var O, aC, P, aD, Q, g, R, aE, S, aF, T, h, aG, C, aH, D int32
	var i, U, V, j, W, E, F, G, X, H, Y, aI, Z, aJ, aa, I int32
	var aK, ab, aL, ac, c, aM, ad, ae, aN, aO, aP, d, e, aQ, aR, k int32
	var l, af, ag, n, ah, ai, o, aj, ak, p, al, am, an, q, aS, aT int32
	var aU, r, ao, ap, s, aq, ar, t, as, at, u, au, av, aw, f int32
	var ax, aV, aW int64
	_, _, _ = aM, aP, aU
	ay = m.G0
	b = ay - 112
	m.G0 = b
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	v = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aV = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 103567
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 30434
	aM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ad = c + 6331
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 2 {
		goto w
	}
	ae = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, c+123345, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aw = m.G1
	Fn388(m, aw+103548, 3825, aw+2422)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 103567
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+123345, b+32)
	a = m.M
	goto d
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = Fn781(m, aQ, aR, e, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		f = k
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		f = k
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = k
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto q
	case 1:
		V = D
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	B = 0
	aA = m.G1
	aB = Fn524(m, l3, l1+l2<<2, b+64, B, b+96, l2, w, aA+103567, B)
	a = m.M
	if aB < B {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		g = O
		goto z
	}
	aC = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < P {
		goto A
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = P + 1
A:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	g = Q
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		h = R
		goto B
	}
	aE = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < S {
		goto C
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = S + 1
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	h = T
B:
	if 1 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aG == 0 {
		an = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = h
		e = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aH == 0 {
		an = C
		goto p
	}
	d = h
	e = g
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto n
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto J
	}
	aI = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Z {
		goto K
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Z + 1
K:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	I = aa
J:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	aK = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ab {
		goto L
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = ab + 1
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	d = ac
	e = I
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	E = V
	F = j
	goto q
y:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	V = i
	goto r
u:
	ad = c + 7301
	goto v
w:
	ae = 2
	goto x
}
func Fn1118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, c, b, aO, aP, aQ, aR, aS, f, P, aT, aU, aV, s, aW, aX int32
	var Q, R, t, aY, S, u, C, T, U, aZ, g, D, e, a0, V, a1 int32
	var E, W, F, X, Y, G, H, Z, j, I, aa, ab, a2, a3, a4, k int32
	var ac, ad, ae, af, ag, ah, h, ai, aj, v, ak, al, am, a5, J, a6 int32
	var o, an, ao, a7, a8, a9, ap, d, ba, w, aq, bb, bc, bd, be, ar int32
	var bf, as, bg, bh, l, bi, bj, K, L, at, au, av, aw, ax, p, n int32
	var ay, bk, az, aA, aB, aC, aD, aE, aF, x, aG, aH, y, q, r, z int32
	var A, aI, aJ, i, aK, aL, N, bl, aM, B, O int32
	_, _ = aV, bd
	aN = m.G0
	c = aN - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aO {
	case 0:
		goto v
	case 1:
		goto w
	default:
		O = 0
	}
k:
	m.G0 = c + 32
	return O
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn947(m, l0)
	a = m.M
	O = B
	goto k
a:
	N = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bl == N {
		B = N
		goto b
	}
	aM = m.G1
	Fn1078(m)
	a = m.M
	Fn936(m, aM+33520, 134, aM+789)
	a = m.M
	B = N
	goto b
c:
	if i == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		i = A
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		i = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	goto c
d:
	if q == 0 {
		i = r
		goto c
	}
	z = q
	A = r
	goto l
e:
	q = y
	r = 0
	goto d
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	if v == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	am = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a5, J, a6)
	a = m.M
	if o == 0 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		d = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	d = o
n:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if w != 0 {
		goto y
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq + 66589
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, aq+76954, c+16)
	a = m.M
	q = h
	r = d
	goto d
f:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		B = ae
		goto b
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	B = ag
	goto b
p:
	aa = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aa != 0 {
		ah = Z
		h = j
		ai = aa
		aj = I
		goto m
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		k = j
		goto f
	}
	a2 = m.G22
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn958(m, ab, a3)
	a = m.M
	if a4 == 0 {
		y = j
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto f
h:
	a0 = m.G20
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != a0 {
		goto z
	}
	if V <= g {
		k = e
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(a1+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if W < 1073741824 {
		Y = W
		G = E
		goto q
	}
	H = E
r:
	ah = g + 1
	h = e
	ai = H
	aj = 0
	goto m
w:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	if l2 == C {
		q = u
		r = C
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != 0 {
		Z = T
		j = u
		I = U
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g = T
	D = aZ
	e = u
	goto h
v:
	aP = m.G5
	if l2 == aP {
		goto A
	}
	if l2 == 0 {
		goto a
	}
	aQ = m.G1
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+34336)
	a = m.M
	goto a
A:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = P + 116176
		aT = m.G27
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, P+11168, c)
		a = m.M
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = m.G20
	if s == aW {
		goto B
	}
	aX = m.G21
	if s != aX {
		goto C
	}
B:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		g = Q
		D = s
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	g = Q
	D = s
	e = f
	goto h
C:
	t = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if t == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if S != 0 {
		Z = -1
		j = t
		I = S
		goto p
	}
	z = t
	A = 0
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
	H = G
	goto r
z:
	if V <= g {
		k = e
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		H = F
		goto r
	}
	Y = X
	G = F
	goto q
x:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto D
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ao, a8)
	a = m.M
	if a9 == 0 {
		y = h
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	ap = Fn943(m, J)
	a = m.M
	if ap == 0 {
		y = h
		goto e
	}
	d = ap
	goto n
y:
	be = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if as == 0 {
		goto E
	}
	bg = m.T0[as].(func(*base.Module, int32, int32) int32)(m, w, ar)
	a = m.M
	l = bg
F:
	if l == 0 {
		q = h
		r = d
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G43
	if bi == bj {
		goto G
	}
	ax = c + 24
	p = d
	n = 0
	ay = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	az = Fn961(m, p, ax, ay)
	a = m.M
	if n == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if az == 0 {
		y = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = az
	goto k
E:
	bh = m.Env.PyObject_GetAttr(m, w, ar)
	a = m.M
	l = bh
	goto F
G:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
I:
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
J:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ax = c + 20
	p = K
	n = L
	ay = 3
	goto H
}
func Fn1200(m *base.Module) int32 {
	a := m.M
	var Q, b, v, c, n, R, S, T, U, V, w, o, W, X, Y, Z int32
	var aa, x, e, ab, ac, ad, ae, af, ag, y, f, ah, ai, aj, ak, al int32
	var am, z, g, an, ao, ap, aq, ar, as, A, h, at, au, av, aw, ax int32
	var ay, B, i, az, aA, aB, aC, aD, aE, C, j, aF, aG, aH, aI, aJ int32
	var aK, D, p, aL, aM, aN, aO, aP, E, q, aQ, aR, aS, aT, aU, F int32
	var d, aV, aW, aX, aY, aZ, a0, a1, G, r, a2, a3, a4, a5, a6, H int32
	var k, a7, a8, a9, ba, bb, I, l, bc, bd, be, bf, bg, bh, J, K int32
	var L, t, N, u, O, P, s int32
	var bi int64
	Q = m.G0
	b = Q - 80
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		s = v
		goto b
	}
	n = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	S = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	U = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	V = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	w = Fn1222(m, b+64, b+68, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	x = Fn1222(m, b+60, b+68, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	y = Fn1222(m, b+56, b+68, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	z = Fn1222(m, b+52, b+68, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	A = Fn1222(m, b+48, b+68, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = A
	if A == 0 {
		goto a
	}
	h = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	B = Fn1222(m, b+44, b+68, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	C = Fn1222(m, b+40, b+68, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	D = Fn1222(m, b+36, b+68, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	E = Fn1222(m, b+32, b+68, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38]))) = E
	if E == 0 {
		goto a
	}
	q = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	F = Fn1222(m, b+28, b+68, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	G = Fn1222(m, b+24, b+68, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = G
	if G == 0 {
		goto a
	}
	r = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	H = Fn1222(m, b+20, b+68, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	bi = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	I = Fn1222(m, b+16, b+68, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55]))) = I
	if I == 0 {
		goto a
	}
	l = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	J = Fn1222(m, b+12, b+68, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60]))) = J
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		s = 0
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	t = 0
	if L == t {
		P = t
		goto c
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = P
	goto b
a:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		s = v
		goto b
	}
	u = -1
	O = N + u
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		s = u
		goto b
	}
	P = u
	goto c
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ax, b, u, I, v, w, J, x, ay, az, K, aA, L, aB, N int32
	var y, O, aC, P, aD, Q, z, R, aE, S, aF, T, A, U, d, V int32
	var B, aG, e, aH, aI, aJ, f, W, X, C, Y, aK, g, aL, Z, aM int32
	var aN, aO, aa, aP, aQ, h, ab, ac, aR, D, E, F, G, aS, i, j int32
	var ad, ae, k, af, ag, l, ah, ai, n, aj, ak, o, al, am, p, aT int32
	var aU, aV, q, an, ao, r, ap, aq, s, ar, as, t, at, au, av, c int32
	var aw, aW, aX, aY int64
	_, _ = aJ, aV
	H = 0
	ax = m.G0
	b = ax - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	u = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == H {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 24462
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+123345, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto g
	}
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
	av = m.G1
	Fn1370(m, av+24448, 943, av+2819)
	a = m.M
	c = 0
b:
	m.G0 = b + 128
	return c
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	i = Fn1592(m, aS, D, E, G, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		c = i
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		c = i
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		c = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = i
	goto b
m:
	if l2 != 1 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aK = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	if g < 1073741824 {
		goto s
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
o:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aa {
		goto t
	}
	aP = m.G30
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa + 1
t:
	aQ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	h = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	ac = m.G5
	aR = m.G30
	D = ac
	E = ac
	F = h
	G = aR
	goto h
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if f == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	x = 0
	ay = m.G1
	az = Fn1495(m, l3, l1+l2<<2, b+64, x, b+96, l2, v, ay+24462, x)
	a = m.M
	if az < x {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if K != 0 {
		y = K
		goto v
	}
	aA = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < L {
		goto w
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = L + 1
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	y = N
v:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O != 0 {
		z = O
		goto x
	}
	aC = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < P {
		goto y
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = P + 1
y:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	z = Q
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		A = R
		goto z
	}
	aE = m.G30
	S = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < S {
		goto A
	}
	aF = m.G30
	*(*int32)(unsafe.Add(a, uint32(aF))) = S + 1
A:
	T = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	A = T
z:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U != 0 {
		B = U
		goto B
	}
	d = *(*int32)(unsafe.Add(a, uint32(I)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	B = d
B:
	if l2 != 0 {
		D = y
		E = z
		F = B
		G = A
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG != 0 {
		D = y
		E = z
		F = B
		G = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 24462
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 123923
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, e+123345, b+32)
	a = m.M
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto n
s:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if g == 1073741823 {
		goto o
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = g + 2
	goto o
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, w, H, x, I, av, aw, y, J, z, K int32
	var n, ax, ay, az, aA, aB, L, A, B, N, aC, O, P, C, g, h int32
	var aD, aE, aF, aG, Q, R, o, D, E, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, p, aL, aM, ab, aN, q, ac, ad int32
	var i, ae, af, ag, ah, ai, aj, e, r, ak, al, s, am, an, j, t int32
	var aO, aP, aQ, u, ao, ap, v, aq, ar, as, k int32
	var aR, f int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	as = m.G1
	Fn1633(m, as+45154, 141, as+1586)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+123345, b+32)
	a = m.M
	goto b
r:
	j = g + 2
	goto a
s:
	j = g + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[66])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[67])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 64 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[67]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+913364+U<<2)+1248))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aI = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aK = m.G2
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	q = Fn1815(m, aL, aK+854, aM, d, ab, ab, aN)
	a = m.M
	if q == 0 {
		i = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = q
		aj = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		k = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if aC == 0 {
		j = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = C
	h = b + 72 + C<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		j = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto z
	}
	j = g + 1
	goto a
o:
	aA = m.G1
	aB = Fn1849(m, l3, G, b+56, b+72, l2, l, aA+45185)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	av = m.G1
	aw = Fn1849(m, l3, G, b+56, b+72, l2, l, av+45185)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto s
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn1633(m, ae+45154, 141, ae+1586)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, A, at, u, v, B, au, av, C, aw, D, ax, E, w, ay int32
	var k, az, aA, aB, l, F, G, x, H, aC, I, aD, J, n, K, L int32
	var aE, y, aF, f, N, o, aG, aH, aI, p, O, P, Q, R, aJ, aK int32
	var aL, S, c, aM, aN, q, d, T, U, V, W, aO, X, z, aP, Y int32
	var g, e, h, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, r int32
	var al, am, an, i, s, ao, ap, t, aq, ar, j int32
	var aQ int64
	_, _ = aB, aI
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	aQ = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 80368
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+123345, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	Q = m.G1
	Fn2373(m, Q+80348, 246, Q+2299)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		j = i
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		j = i
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = i
	goto c
a:
	an = m.G1
	Fn2373(m, an+80348, 261, an+2299)
	a = m.M
	i = 0
	goto l
g:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G43
	if aM != aN {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
u:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
v:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[76])))
	if X == 0 {
		goto w
	}
	g = q
	e = X
	h = d
	Z = b + 64
	aa = 2
x:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
y:
	ac = m.Env.PyObject_Vectorcall(m, g, Z, aa, e)
	a = m.M
	if h == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ac == 0 {
		goto a
	}
	i = ac
	goto l
z:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto A
	}
	aJ = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, R, aK)
	a = m.M
	if aL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	S = Fn2376(m, y)
	a = m.M
	if S == 0 {
		goto a
	}
	c = S
	goto g
i:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74])))
	y = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[75])))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aE, y, aF)
	a = m.M
	if f == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	c = f
	goto g
j:
	if l2 != 1 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aC = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < I {
		goto C
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = I + 1
C:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	n = J
	goto i
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	au = m.G1
	av = Fn2868(m, l3, l1+l2<<2, b+64, b+56, l2, u, au+80368)
	a = m.M
	if av < 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C != 0 {
		w = C
		goto D
	}
	aw = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < D {
		goto E
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = D + 1
E:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	w = E
D:
	if l2 != 0 {
		n = w
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ay != 0 {
		n = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 80368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+123345, b+32)
	a = m.M
	goto d
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	goto k
p:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
w:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	r = q
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[76])))
	if Y == z {
		r = c
		goto p
	}
	g = c
	e = Y
	h = z
	Z = b + 68
	aa = -2147483647
	goto x
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ao, b, A, q, r, B, s, C, ap, aq, D, ar, E, as, F int32
	var h, at, t, au, u, G, v, H, av, I, aw, J, i, ax, ay, az int32
	var d, aA, K, g, f, aB, L, aC, aD, c, w, N, x, aE, e, O int32
	var aF, aG, P, Q, R, S, T, U, V, y, W, X, Y, Z, j, aa int32
	var ab, ac, ad, ae, af, ag, k, aH, aI, aJ, l, ah, ai, n, aj, ak int32
	var o, al, am, an, p int32
	var aK, aL int64
	_, _ = az, aJ
	z = 0
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == z {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 61019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, i+123345, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	an = m.G1
	Fn2373(m, an+60994, 485, an+2299)
	a = m.M
	p = 0
g:
	m.G0 = b + 96
	return p
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 61019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+123345, b+32)
	a = m.M
	goto d
c:
	aA = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[79])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if L == 0 {
		goto s
	}
	aC = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aC
t:
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto u
	}
	N = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	x = N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aE = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[80])))
	if e == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
w:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[81])))
	P = m.Env.PyObject_VectorcallMethod(m, aG, b+64, int32(-2147483646), e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if P == 0 {
		goto a
	}
	j = P
x:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		p = j
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		p = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = j
	goto g
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	av = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < I {
		goto A
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = I + 1
A:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	d = J
	goto c
j:
	ap = m.G1
	aq = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, q, ap+61019)
	a = m.M
	if aq < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		h = D
		goto B
	}
	ar = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto C
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
C:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	h = F
B:
	if 1 < uint32(l2) {
		d = h
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if at == 0 {
		ag = l2
		goto l
	}
	t = l2 + 1
	if t == 2 {
		d = h
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if au == 0 {
		ag = t
		goto l
	}
	d = h
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
s:
	aD = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aD
	goto t
a:
	Z = m.G1
	Fn2373(m, Z+60994, 488, Z+2299)
	a = m.M
	j = 0
	goto x
v:
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		X = y
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto a
	}
	X = W
F:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ao, b, A, q, r, B, s, C, ap, aq, D, ar, E, as, F int32
	var h, at, t, au, u, G, v, H, av, I, aw, J, i, ax, ay, az int32
	var d, aA, K, g, f, aB, L, aC, aD, c, w, N, x, aE, e, O int32
	var aF, aG, P, Q, R, S, T, U, V, y, W, X, Y, Z, j, aa int32
	var ab, ac, ad, ae, af, ag, k, aH, aI, aJ, l, ah, ai, n, aj, ak int32
	var o, al, am, an, p int32
	var aK, aL int64
	_, _ = az, aJ
	z = 0
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == z {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 61070
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, i+123345, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	an = m.G1
	Fn2373(m, an+61030, 490, an+2299)
	a = m.M
	p = 0
g:
	m.G0 = b + 96
	return p
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 61070
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 30434
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, k+123345, b+32)
	a = m.M
	goto d
c:
	aA = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[79])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if L == 0 {
		goto s
	}
	aC = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aC
t:
	if c == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto u
	}
	N = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	x = N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aE = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[80])))
	if e == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
w:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[82])))
	P = m.Env.PyObject_VectorcallMethod(m, aG, b+64, int32(-2147483646), e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if P == 0 {
		goto a
	}
	j = P
x:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		p = j
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		p = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = j
	goto g
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	av = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < I {
		goto A
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = I + 1
A:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	d = J
	goto c
j:
	ap = m.G1
	aq = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, q, ap+61070)
	a = m.M
	if aq < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		h = D
		goto B
	}
	ar = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto C
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
C:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	h = F
B:
	if 1 < uint32(l2) {
		d = h
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if at == 0 {
		ag = l2
		goto l
	}
	t = l2 + 1
	if t == 2 {
		d = h
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if au == 0 {
		ag = t
		goto l
	}
	d = h
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
s:
	aD = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aD
	goto t
a:
	Z = m.G1
	Fn2373(m, Z+61030, 493, Z+2299)
	a = m.M
	j = 0
	goto x
v:
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		X = y
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto a
	}
	X = W
F:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 67988
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn2373(m, ar+67963, 543, ar+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 67988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[85])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[86])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[86]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+917812+U<<2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	p = Fn2885(m, aK, aJ+1392, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, G, b+56, b+72, l2, l, az+67988)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, G, b+56, b+72, l2, l, au+67988)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn2373(m, ad+67963, 543, ad+2299)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn2970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 46223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn2373(m, ar+46198, 553, ar+2299)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 46223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[96])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[96]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+917812+U<<2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	p = Fn2885(m, aK, aJ+1393, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn2868(m, l3, G, b+56, b+72, l2, l, az+46223)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn2868(m, l3, G, b+56, b+72, l2, l, au+46223)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn2373(m, ad+46198, 553, ad+2299)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn3690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ax, b, F, w, x, G, ay, az, H, aA, I, aB, J, y, K int32
	var aC, L, aD, N, z, aE, j, aF, aG, aH, k, O, P, A, Q, aI int32
	var l, aJ, R, aK, B, f, g, S, n, C, T, aL, U, V, e, aM int32
	var o, aN, aO, aP, p, W, X, q, Y, Z, aa, aQ, ab, ac, ad, ae int32
	var c, af, ag, ah, aR, r, aS, aT, ai, aU, s, aj, ak, h, al, am int32
	var an, ao, ap, aq, d, t, ar, as, u, at, au, v, av, aw, i int32
	var aV, aW, D int64
	_, _, _ = aH, aM, aP
	E = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == E {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 17327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, o+123345, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aa = m.G1
	Fn3437(m, aa+17306, 614, aa+1025)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		i = d
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		i = d
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = d
	goto c
m:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	d = ap
	goto a
i:
	al = m.G1
	Fn3437(m, al+17306, 614, al+1025)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		d = 0
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto a
	}
	ap = ao
	aq = h
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
u:
	aR = m.G2
	r = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	s = Fn3643(m, aS, aR+2109, aT, c, ai, ai, aU)
	a = m.M
	if s == 0 {
		h = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = s
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = s
		aq = c
		goto m
	}
	d = s
	goto a
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ab = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto n
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		h = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	h = ae
	goto i
j:
	S = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[103])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[104])))
	if T < 1 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aL != 24 {
		goto o
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104]))) = V
	e = *(*int32)(unsafe.Add(a, uint32(U+926020+V<<2)+2384))
	D = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	aM = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto n
k:
	if l2 != 1 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aI = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	if l < 1073741824 {
		goto w
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
p:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	f = B
	g = B
	goto j
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	ay = m.G1
	az = Fn3632(m, l3, l1+l2<<2, b+64, b+80, l2, w, ay+17327)
	a = m.M
	if az < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H != 0 {
		y = H
		goto x
	}
	aA = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < I {
		goto y
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = I + 1
y:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	y = J
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K != 0 {
		z = K
		goto z
	}
	aC = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < L {
		goto A
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = L + 1
A:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	z = N
z:
	if l2 != 0 {
		f = z
		g = y
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE != 0 {
		f = z
		g = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 17327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 123923
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, j+123345, b+32)
	a = m.M
	goto d
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	goto l
w:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if l == 1073741823 {
		goto p
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = l + 2
	goto p
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, ar, b, n, as, at, w, au, av, aw, ax, x, o, ay, y, az int32
	var aA, c, i, aB, aC, aD, aE, z, A, B, C, aF, D, p, aG, E int32
	var aH, aI, e, F, G, H, aJ, aK, j, I, q, J, K, L, N, O int32
	var P, Q, aL, g, aM, aN, aO, R, aP, S, T, k, r, aQ, aR, aS int32
	var U, V, aT, aU, f, W, X, s, Y, Z, aV, aW, h, aa, t, ab int32
	var ac, ad, ae, af, ag, u, ah, ai, l, aj, ak, al, am, d, aX, an int32
	var ao, ap, aY, aZ, aq int32
	v = 0
	ar = m.G0
	b = ar - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto n
	case 1:
		goto o
	default:
		aq = v
	}
p:
	m.G0 = b + 16
	return aq
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = aZ
	goto p
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto g
c:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		goto b
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ap + 1
	goto b
a:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aX == 0 {
		goto b
	}
	an = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, an+73128, d, an+2647)
	a = m.M
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		d = i
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = i
	goto a
o:
	if l2 != 0 {
		goto c
	}
	d = 314
	goto a
n:
	at = m.G5
	if l2 == at {
		goto r
	}
	w = 309
	if l2 == 0 {
		d = w
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+78268)
	a = m.M
	d = w
	goto a
r:
	ax = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[109])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if y == 0 {
		goto s
	}
	az = m.T0[y].(func(*base.Module, int32, int32) int32)(m, o, x)
	a = m.M
	c = az
t:
	i = 310
	if c == 0 {
		d = i
		goto a
	}
	aB = m.G31
	if c == aB {
		goto h
	}
	aC = m.G30
	if c == aC {
		goto h
	}
	aD = m.G5
	if c != aD {
		goto u
	}
h:
	aE = m.G31
	A = base.B2i32(c == aE)
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if A != 0 {
		goto w
	}
	aF = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[112])))
	p = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if E == 0 {
		goto x
	}
	aH = m.T0[E].(func(*base.Module, int32, int32) int32)(m, p, D)
	a = m.M
	e = aH
y:
	F = 311
	if e == 0 {
		d = F
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
z:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	j = m.Env.PyObject_VectorcallMethod(m, aK, b, int32(-2147483647), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto d
	}
	q = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		K = q
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto d
	}
	K = J
A:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if j == 0 {
		d = F
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto b
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q + 1
	goto b
s:
	aA = m.Env.PyObject_GetAttr(m, o, x)
	a = m.M
	c = aA
	goto t
u:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto q
	}
	A = z
	goto v
w:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto B
	}
	aM = m.G1
	aN = m.G6
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+54851)
	a = m.M
	d = 314
	goto a
x:
	aI = m.Env.PyObject_GetAttr(m, p, D)
	a = m.M
	e = aI
	goto y
B:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	S = b + 4
	T = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[110])))
	r = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[111])))
	if r != aQ {
		goto D
	}
	U = 24
E:
	V = *(*int32)(unsafe.Add(a, uint32(k+U)))
	if V == 0 {
		goto k
	}
	aT = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, S, -2147483646, 0)
	a = m.M
	f = aT
F:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	s = 314
	if f == 0 {
		d = s
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
G:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	h = m.Env.PyObject_VectorcallMethod(m, aW, b, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto e
	}
	t = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		ac = t
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab
H:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if h == 0 {
		d = s
		goto a
	}
	ae = Fn4677(m, l0, h, b+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if ae == 1 {
		goto I
	}
	if ae != 0 {
		d = s
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
k:
	aU = m.Env.PyObject_VectorcallDict(m, k, S, int32(-2147483646), int32(0))
	a = m.M
	f = aU
	goto F
D:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if aR&8 == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+28))
	U = aS
	goto E
I:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn4717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, G, at, l, H, v, I, w, J, au, av, x, K, y, L int32
	var n, aw, ax, ay, az, aA, N, z, A, O, aB, P, Q, B, e, f int32
	var aC, aD, aE, aF, R, S, o, C, D, T, aG, U, V, g, aH, aI int32
	var W, X, Y, Z, c, aa, ab, aJ, h, aK, aL, aM, aN, aO, p, ac int32
	var ad, E, ae, i, af, F, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn4407(m, aq+45590, 371, aq+2647)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 45672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[117])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[118])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[118]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+932916+V<<2)+2012))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	p = Fn4676(m, aK, aJ+2770, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4667(m, l3, H, b+56, b+72, l2, l, az+45672)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4667(m, l3, H, b+56, b+72, l2, l, au+45672)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
h:
	af = m.G1
	Fn4407(m, af+45590, 371, af+2647)
	a = m.M
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = F
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		d = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = F
	goto f
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn4719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, G, at, l, H, v, I, w, J, au, av, x, K, y, L int32
	var n, aw, ax, ay, az, aA, N, z, A, O, aB, P, Q, B, e, f int32
	var aC, aD, aE, aF, R, S, o, C, D, T, aG, U, V, g, aH, aI int32
	var W, X, Y, Z, c, aa, ab, aJ, h, aK, aL, aM, aN, aO, p, ac int32
	var ad, E, ae, i, af, F, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 115552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn4407(m, aq+115469, 378, aq+2647)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 115552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[125]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+932916+V<<2)+2048))
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	p = Fn4676(m, aK, aJ+2771, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4667(m, l3, H, b+56, b+72, l2, l, az+115552)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4667(m, l3, H, b+56, b+72, l2, l, au+115552)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
h:
	af = m.G1
	Fn4407(m, af+115469, 378, af+2647)
	a = m.M
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = F
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		d = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = F
	goto f
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, G, at, l, H, v, I, w, J, au, av, x, K, y, L int32
	var n, aw, ax, ay, az, aA, N, z, A, O, aB, P, Q, B, e, f int32
	var aC, aD, aE, aF, R, S, o, C, D, T, aG, U, V, g, aH, aI int32
	var W, X, Y, Z, c, aa, ab, aJ, h, aK, aL, aM, aN, aO, p, ac int32
	var ad, E, ae, i, af, F, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn4407(m, aq+70532, 411, aq+2647)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 70611
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[129])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[130])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[130]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+932916+V<<2)+2264))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	p = Fn4676(m, aK, aJ+2777, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4667(m, l3, H, b+56, b+72, l2, l, az+70611)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4667(m, l3, H, b+56, b+72, l2, l, au+70611)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
h:
	af = m.G1
	Fn4407(m, af+70532, 411, af+2647)
	a = m.M
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = F
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		d = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = F
	goto f
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn4737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, G, at, l, H, v, I, w, J, au, av, x, K, y, L int32
	var n, aw, ax, ay, az, aA, N, z, A, O, aB, P, Q, B, e, f int32
	var aC, aD, aE, aF, R, S, o, C, D, T, aG, U, V, g, aH, aI int32
	var W, X, Y, Z, c, aa, ab, aJ, h, aK, aL, aM, aN, aO, p, ac int32
	var ad, E, ae, i, af, F, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn4407(m, aq+28523, 440, aq+2647)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 28607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[137])))
	if T < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[137]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+932916+V<<2)+2372))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	p = Fn4676(m, aK, aJ+2780, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = E
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		d = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn4667(m, l3, H, b+56, b+72, l2, l, az+28607)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn4667(m, l3, H, b+56, b+72, l2, l, au+28607)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
h:
	af = m.G1
	Fn4407(m, af+28523, 440, af+2647)
	a = m.M
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = F
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		d = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = F
	goto f
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, D, ap, l, E, t, F, u, G, aq, ar, v, H, w, I int32
	var n, as, at, au, av, aw, J, x, y, K, ax, L, N, z, d, e int32
	var ay, az, aA, aB, O, P, aC, aD, aE, A, aF, g, Q, R, aG, aH int32
	var aI, S, c, aJ, aK, B, C, T, U, V, W, f, h, X, Y, Z int32
	var aa, ab, ac, ad, ae, i, o, af, ag, p, ah, ai, j, q, aL, aM int32
	var aN, r, aj, ak, s, al, am, an, k int32
	var aO int64
	_, _ = au, aN
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aO = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 40974
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+123345, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	an = m.G1
	Fn6319(m, an+40941, 531, an+2770)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 40974
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30434
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+123345, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	P = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[143])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	aF = *(*int32)(unsafe.Add(a, uint32(A)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aE, A, aF)
	a = m.M
	if g == 0 {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		c = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	c = g
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = m.G43
	if aJ == aK {
		goto v
	}
	f = 0
	h = c
	X = b + 68
	Y = -2147483646
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Z = Fn6312(m, h, X, Y)
	a = m.M
	if f == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if Z != 0 {
		i = Z
		goto x
	}
m:
	ae = m.G1
	Fn6319(m, ae+40941, 546, ae+2770)
	a = m.M
	i = 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		k = i
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		k = i
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = i
	goto d
n:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto y
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
z:
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if ax == 0 {
		j = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto z
	}
	z = L
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = z
	e = b + 56 + z<<2
A:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if ay == 0 {
		j = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if az != 0 {
		goto B
	}
	j = d + 1
	goto a
p:
	av = m.G1
	aw = Fn6475(m, l3, E, b+64, b+56, l2, l, av+40974)
	a = m.M
	if aw < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aq = m.G1
	ar = Fn6475(m, l3, E, b+64, b+56, l2, l, aq+40974)
	a = m.M
	if ar < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto j
B:
	aA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aA == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aB == 0 {
		goto t
	}
	O = d + 4
	if O != 2 {
		d = O
		e = e + 16
		goto A
	}
	goto e
u:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto G
	}
	aG = m.G11
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, R, aH)
	a = m.M
	if aI == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	S = Fn6322(m, A)
	a = m.M
	if S == 0 {
		goto m
	}
	c = S
	goto k
v:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = C
	h = B
	X = b + 64
	Y = 3
	goto w
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, b, E, k, F, r, G, s, H, t, I, u, aq, ar, v int32
	var J, w, K, x, L, l, as, at, au, y, av, aw, N, O, z, A int32
	var ax, B, C, d, e, ay, az, aA, aB, P, aC, Q, f, g, c, aD int32
	var R, aE, aF, S, T, aG, U, aH, V, aI, aJ, W, X, Y, Z, aa int32
	var ab, h, ac, ad, ae, af, ag, ah, i, n, aK, aL, aM, o, ai, aj int32
	var p, ak, al, q, am, an, ao, j int32
	var aN, aO int64
	_, _ = au, aM
	D = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == D {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+123345, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ao = m.G1
	Fn6585(m, ao+100761, 79, ao+1532)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+123345, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
t:
	i = l2 + A
	goto a
e:
	aC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[147])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if R == 0 {
		goto u
	}
	aE = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, g)
	a = m.M
	S = aE
v:
	T = 0
	if T <= S {
		goto w
	}
	aa = 80
x:
	ab = m.G1
	Fn6585(m, ab+100761, aa, ab+1532)
	a = m.M
	h = T
l:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if f == 0 {
		j = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		j = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto y
	}
	z = b + 80 + l2<<2
	A = 0
z:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto z
	}
	C = l2 + B
y:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 80 + C<<2
	e = C
A:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay == 0 {
		i = e
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if az != 0 {
		goto B
	}
	i = e + 1
	goto a
o:
	y = 0
	av = m.G1
	aw = Fn6721(m, l3, F, b+64, y, b+80, l2, k, av+103078, y)
	a = m.M
	if aw < y {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	aq = m.G1
	ar = Fn6721(m, l3, F, b+64, u, b+80, l2, k, aq+103078, u)
	a = m.M
	if ar < u {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
B:
	aA = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aB == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto A
	}
	goto e
u:
	aF = m.Env.PyObject_SetAttr(m, c, Q, g)
	a = m.M
	S = aF
	goto v
w:
	aG = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[148])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if V == 0 {
		goto I
	}
	aI = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, f)
	a = m.M
	W = aI
J:
	if 0 <= W {
		goto K
	}
	aa = 81
	goto x
I:
	aJ = m.Env.PyObject_SetAttr(m, c, U, f)
	a = m.M
	W = aJ
	goto J
K:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto l
}
func Fn7101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, n, G, w, H, x, I, au, av, y, J, z, K int32
	var o, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, p, D, E, S, aG, T, U, c, aH, aI int32
	var V, W, X, Y, d, Z, aa, aJ, i, aK, aL, aM, aN, aO, q, ab int32
	var ac, j, ad, ae, af, ag, ah, ai, e, r, aj, ak, s, al, am, k int32
	var t, aP, aQ, aR, u, an, ao, v, ap, aq, ar, l int32
	var aS, h int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ar = m.G1
	Fn6832(m, ar+54373, 91, ar+1506)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 54399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+123345, b+32)
	a = m.M
	goto b
r:
	k = f + 2
	goto a
s:
	k = f + 3
	goto a
e:
	R = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[152])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != 48 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[152]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+948980+U<<2)+1596))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aH = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	q = Fn7086(m, aK, aJ+4325, aL, d, aM, aN, aO)
	a = m.M
	if q == 0 {
		j = d
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		e = q
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		ah = q
		ai = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		l = e
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		k = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		k = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	k = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7084(m, l3, G, b+56, b+72, l2, n, az+54399)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	au = m.G1
	av = Fn7084(m, l3, G, b+56, b+72, l2, n, au+54399)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = ah
	goto f
h:
	ad = m.G1
	Fn6832(m, ad+54373, 91, ad+1506)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		e = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	ag = 0
	if af != 0 {
		e = ag
		goto f
	}
	ah = ag
	ai = j
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		j = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	j = Y
	goto h
}
func Fn7124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, k, G, v, H, w, I, av, aw, x, J, y, K int32
	var l, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, f, g int32
	var aD, aE, aF, aG, Q, R, n, C, D, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, E, aL, ab, aM, o, ac, ad, h int32
	var ae, af, ag, ah, ai, aj, e, p, ak, al, q, am, an, i, r, aN int32
	var aO, aP, s, ao, ap, t, aq, ar, as, j int32
	var aQ, u int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 24582
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	as = m.G1
	Fn6832(m, as+24566, 235, as+1506)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 24582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+123345, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[161])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 36 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[161]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+948980+U<<2)+1812))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	aI = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aK = m.G2
	E = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	o = Fn7111(m, aK+4331, aL, d, ab, ab, aM)
	a = m.M
	if o == 0 {
		h = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = o
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = o
		aj = d
		goto m
	}
	e = o
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn7084(m, l3, G, b+56, b+72, l2, k, aA+24582)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn7084(m, l3, G, b+56, b+72, l2, k, av+24582)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn6832(m, ae+24566, 235, ae+1506)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn7127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, k, G, v, H, w, I, av, aw, x, J, y, K int32
	var l, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, f, g int32
	var aD, aE, aF, aG, Q, R, n, C, D, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, E, aL, ab, aM, o, ac, ad, h int32
	var ae, af, ag, ah, ai, aj, e, p, ak, al, q, am, an, i, r, aN int32
	var aO, aP, s, ao, ap, t, aq, ar, as, j int32
	var aQ, u int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11373
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	as = m.G1
	Fn6832(m, as+11357, 243, as+1506)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 11373
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+123345, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[165])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 36 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[165]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+948980+U<<2)+1848))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	aI = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aK = m.G2
	E = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	o = Fn7111(m, aK+4332, aL, d, ab, ab, aM)
	a = m.M
	if o == 0 {
		h = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = o
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = o
		aj = d
		goto m
	}
	e = o
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn7084(m, l3, G, b+56, b+72, l2, k, aA+11373)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn7084(m, l3, G, b+56, b+72, l2, k, av+11373)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn6832(m, ae+11357, 243, ae+1506)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn7129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, v, H, w, I, av, aw, x, J, y, K int32
	var n, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, g, h int32
	var aD, aE, aF, aG, Q, R, o, C, D, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, E, aL, ab, aM, p, ac, ad, i int32
	var ae, af, ag, ah, ai, aj, e, q, ak, al, r, am, an, j, s, aN int32
	var aO, aP, t, ao, ap, u, aq, ar, as, k int32
	var aQ, f int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 23038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn6832(m, as+23022, 251, as+1506)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 23038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+123345, b+32)
	a = m.M
	goto b
r:
	j = g + 2
	goto a
s:
	j = g + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[170])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[171])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 60 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[171]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+948980+U<<2)+1884))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aI = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aK = m.G2
	E = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	p = Fn7111(m, aK+4333, aL, d, ab, ab, aM)
	a = m.M
	if p == 0 {
		i = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = p
		aj = d
		goto m
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		j = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto z
	}
	j = g + 1
	goto a
o:
	aA = m.G1
	aB = Fn7084(m, l3, G, b+56, b+72, l2, l, aA+23038)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn7084(m, l3, G, b+56, b+72, l2, l, av+23038)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto s
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn6832(m, ae+23022, 251, ae+1506)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, k, G, v, H, w, I, av, aw, x, J, y, K int32
	var l, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, f, g int32
	var aD, aE, aF, aG, Q, R, n, C, D, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, E, aL, ab, aM, o, ac, ad, h int32
	var ae, af, ag, ah, ai, aj, e, p, ak, al, q, am, an, i, r, aN int32
	var aO, aP, s, ao, ap, t, aq, ar, as, j int32
	var aQ, u int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 79821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+123345, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	as = m.G1
	Fn6832(m, as+79805, 302, as+1506)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 79821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+123345, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[176])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[177])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 36 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[177]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+948980+U<<2)+1992))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	aI = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aK = m.G2
	E = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[178])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	o = Fn7111(m, aK+4336, aL, d, ab, ab, aM)
	a = m.M
	if o == 0 {
		h = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = o
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = o
		aj = d
		goto m
	}
	e = o
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		j = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn7084(m, l3, G, b+56, b+72, l2, k, aA+79821)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn7084(m, l3, G, b+56, b+72, l2, k, av+79821)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn6832(m, ae+79805, 302, ae+1506)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn7174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, v, H, w, I, av, aw, x, J, y, K int32
	var n, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, f, g int32
	var aD, aE, aF, aG, Q, R, o, C, D, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, E, aL, ab, aM, p, ac, ad, h int32
	var ae, af, ag, ah, ai, aj, e, q, ak, al, r, am, an, i, s, aN int32
	var aO, aP, t, ao, ap, u, aq, ar, as, j int32
	var aQ, k int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn6832(m, as+45072, 543, as+1506)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 45088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+123345, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[182])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[183])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 44 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[183]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+948980+U<<2)+2280))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	aI = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aK = m.G2
	E = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[184])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	p = Fn7111(m, aK+4344, aL, d, ab, ab, aM)
	a = m.M
	if p == 0 {
		h = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = p
		aj = d
		goto m
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		j = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn7084(m, l3, G, b+56, b+72, l2, l, aA+45088)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn7084(m, l3, G, b+56, b+72, l2, l, av+45088)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn6832(m, ae+45072, 543, ae+1506)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, n, G, w, H, x, I, au, av, y, J, z, K int32
	var o, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, p, D, E, S, aG, T, U, c, aH, aI int32
	var V, W, X, Y, d, Z, aa, aJ, h, aK, aL, aM, aN, aO, q, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, e, r, aj, ak, s, al, am, j int32
	var t, aP, aQ, aR, u, an, ao, v, ap, aq, ar, k int32
	var aS, l int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 3217
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ar = m.G1
	Fn7375(m, ar+3168, 94, ar+2679)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 3217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[188])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[189])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != 44 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[189]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+953124+U<<2)+876))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aH = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	q = Fn7497(m, aK, aJ+4651, aL, d, aM, aN, aO)
	a = m.M
	if q == 0 {
		i = d
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		e = q
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		ah = q
		ai = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		k = e
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		j = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7495(m, l3, G, b+56, b+72, l2, n, az+3217)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	au = m.G1
	av = Fn7495(m, l3, G, b+56, b+72, l2, n, au+3217)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = ah
	goto f
h:
	ad = m.G1
	Fn7375(m, ad+3168, 94, ad+2679)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		e = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		e = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ao, b, ap, u, v, z, aq, ar, h, o, as, at, au, p, A int32
	var g, av, B, aw, C, ax, q, ay, az, aA, D, E, aB, d, aC, F int32
	var aD, G, aE, aF, c, w, H, I, J, aG, aH, i, x, K, L, N int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, O, P, aQ, j, e, Q, R, aR int32
	var S, aS, T, aT, aU, f, aV, U, aW, V, aX, aY, W, l, r, X int32
	var Y, s, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, k, t, aj, ak int32
	var al, n int32
	var aZ, a0, a1, am, an int64
	var a2 float64
	_, _ = au, aA
	y = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ap = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == y {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 98885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+123345, b)
	a = m.M
a:
	al = m.G1
	Fn7555(m, al+98730, 85, al+729)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	if d == 0 {
		goto d
	}
	aC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[197])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if G == 0 {
		goto s
	}
	aE = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	c = aE
t:
	w = 0
	if c == w {
		l = d
		r = w
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G36
	aH = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[198])))
	if J != aG {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&1 == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		e = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	e = i
k:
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
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[196])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if T == 0 {
		goto w
	}
	aT = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	f = aT
x:
	if f == 0 {
		l = e
		r = w
		goto i
	}
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[197])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if V == 0 {
		goto y
	}
	aX = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, f, U, e)
	a = m.M
	W = aX
z:
	if 0 <= W {
		goto A
	}
	l = e
	r = f
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if r == 0 {
		goto d
	}
	s = r
B:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	ab = m.G1
	Fn7555(m, ab+98730, 86, ab+729)
	a = m.M
	k = 0
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		n = k
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto c
C:
	aB = m.Env.PyObject_GetAttr(m, g, B)
	a = m.M
	d = aB
	goto h
D:
	if h == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	av = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[196])))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if C == 0 {
		goto C
	}
	ax = m.T0[C].(func(*base.Module, int32, int32) int32)(m, g, B)
	a = m.M
	d = ax
	goto h
f:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	g = p
	goto e
g:
	aq = m.G1
	ar = Fn7665(m, l3, l1+l2<<2, b+64, b+76, l2, u, aq+98885)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar < 0 {
		goto D
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 98885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+123345, b+32)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
A:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		k = ag
		goto n
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	k = ai
	goto n
s:
	aF = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	c = aF
	goto t
b:
	if j != 0 {
		e = j
		goto k
	}
	s = c
	goto B
G:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 0 {
		goto H
	}
	P = O
I:
	aQ = m.Env.PyLong_FromLong(m, P+1)
	a = m.M
	j = aQ
	goto b
u:
	aN = m.G35
	if J != aN {
		goto J
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aO = m.Env.PyFloat_FromDouble(m, base.F64_add(a2, float64(1)))
	a = m.M
	j = aO
	goto b
v:
	L = x & 2
	N = int32(uint32(x) >> 3)
	if N == 1 {
		goto G
	}
	if N != 2 {
		goto K
	}
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	am = a0<<30 | a1
	if L != 0 {
		goto L
	}
	an = am
M:
	aI = m.Env.PyLong_FromLongLong(m, an+1)
	a = m.M
	j = aI
	goto b
K:
	aJ = m.G36
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	j = aM
	goto b
L:
	an = 0 - am
	goto M
J:
	aP = m.Env.PyNumber_InPlaceAdd(m, c, i)
	a = m.M
	j = aP
	goto b
H:
	P = 0 - O
	goto I
w:
	aU = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	f = aU
	goto x
y:
	aY = m.Env.PyObject_SetAttr(m, f, U, e)
	a = m.M
	W = aY
	goto z
}
func Fn7697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ao, b, ap, u, v, z, aq, ar, h, o, as, at, au, p, A int32
	var g, av, B, aw, C, ax, q, ay, az, aA, D, E, aB, d, aC, F int32
	var aD, G, aE, aF, c, w, H, I, J, aG, aH, i, x, K, L, N int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, O, P, aQ, j, e, Q, R, aR int32
	var S, aS, T, aT, aU, f, aV, U, aW, V, aX, aY, W, l, r, X int32
	var Y, s, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, k, t, aj, ak int32
	var al, n int32
	var aZ, a0, a1, am, an int64
	var a2 float64
	_, _ = au, aA
	y = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ap = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == y {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 98885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+123345, b)
	a = m.M
a:
	al = m.G1
	Fn7555(m, al+98791, 221, al+729)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	if d == 0 {
		goto d
	}
	aC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[199])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if G == 0 {
		goto s
	}
	aE = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	c = aE
t:
	w = 0
	if c == w {
		l = d
		r = w
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G36
	aH = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[198])))
	if J != aG {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&1 == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		e = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	e = i
k:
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
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[196])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if T == 0 {
		goto w
	}
	aT = m.T0[T].(func(*base.Module, int32, int32) int32)(m, g, S)
	a = m.M
	f = aT
x:
	if f == 0 {
		l = e
		r = w
		goto i
	}
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[199])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if V == 0 {
		goto y
	}
	aX = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, f, U, e)
	a = m.M
	W = aX
z:
	if 0 <= W {
		goto A
	}
	l = e
	r = f
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if r == 0 {
		goto d
	}
	s = r
B:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	ab = m.G1
	Fn7555(m, ab+98791, 222, ab+729)
	a = m.M
	k = 0
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = k
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		n = k
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto c
C:
	aB = m.Env.PyObject_GetAttr(m, g, B)
	a = m.M
	d = aB
	goto h
D:
	if h == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	av = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[196])))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if C == 0 {
		goto C
	}
	ax = m.T0[C].(func(*base.Module, int32, int32) int32)(m, g, B)
	a = m.M
	d = ax
	goto h
f:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	g = p
	goto e
g:
	aq = m.G1
	ar = Fn7665(m, l3, l1+l2<<2, b+64, b+76, l2, u, aq+98885)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar < 0 {
		goto D
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 98885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+123345, b+32)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
A:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		k = ag
		goto n
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	k = ai
	goto n
s:
	aF = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	c = aF
	goto t
b:
	if j != 0 {
		e = j
		goto k
	}
	s = c
	goto B
G:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 0 {
		goto H
	}
	P = O
I:
	aQ = m.Env.PyLong_FromLong(m, P+1)
	a = m.M
	j = aQ
	goto b
u:
	aN = m.G35
	if J != aN {
		goto J
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aO = m.Env.PyFloat_FromDouble(m, base.F64_add(a2, float64(1)))
	a = m.M
	j = aO
	goto b
v:
	L = x & 2
	N = int32(uint32(x) >> 3)
	if N == 1 {
		goto G
	}
	if N != 2 {
		goto K
	}
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	am = a0<<30 | a1
	if L != 0 {
		goto L
	}
	an = am
M:
	aI = m.Env.PyLong_FromLongLong(m, an+1)
	a = m.M
	j = aI
	goto b
K:
	aJ = m.G36
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+48))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	j = aM
	goto b
L:
	an = 0 - am
	goto M
J:
	aP = m.Env.PyNumber_InPlaceAdd(m, c, i)
	a = m.M
	j = aP
	goto b
H:
	P = 0 - O
	goto I
w:
	aU = m.Env.PyObject_GetAttr(m, g, S)
	a = m.M
	f = aU
	goto x
y:
	aY = m.Env.PyObject_SetAttr(m, f, U, e)
	a = m.M
	W = aY
	goto z
}
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, n, G, w, H, x, I, au, av, y, J, z, K int32
	var o, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, p, D, E, S, aG, T, U, c, aH, aI int32
	var V, W, X, Y, d, Z, aa, aJ, i, aK, aL, aM, aN, aO, q, ab int32
	var ac, j, ad, ae, af, ag, ah, ai, e, r, aj, ak, s, al, am, k int32
	var t, aP, aQ, aR, u, an, ao, v, ap, aq, ar, l int32
	var aS, h int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ar = m.G1
	Fn7555(m, ar+85989, 253, ar+729)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 86156
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+123345, b+32)
	a = m.M
	goto b
r:
	k = f + 2
	goto a
s:
	k = f + 3
	goto a
e:
	R = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[202])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[203])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != 52 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[203]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+954228+U<<2)+1144))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aH = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	q = Fn7679(m, aK, aJ+4756, aL, d, aM, aN, aO)
	a = m.M
	if q == 0 {
		j = d
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		e = q
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		ah = q
		ai = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		l = e
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		k = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		k = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	k = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7665(m, l3, G, b+56, b+72, l2, n, az+86156)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	au = m.G1
	av = Fn7665(m, l3, G, b+56, b+72, l2, n, au+86156)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = ah
	goto f
h:
	ad = m.G1
	Fn7555(m, ad+85989, 253, ad+729)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		e = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	ag = 0
	if af != 0 {
		e = ag
		goto f
	}
	ah = ag
	ai = j
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(p)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		j = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	j = Y
	goto h
}
func Fn9244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, au, b, av, x, y, F, z, aw, ax, h, o, ay, az, aA, p int32
	var G, c, aB, H, aC, I, aD, q, aE, aF, aG, J, K, aH, d, aI int32
	var aJ, aK, aL, L, aM, aN, N, O, g, P, aO, A, aP, l, Q, R int32
	var aQ, aR, aS, S, e, aT, T, aU, U, aV, aW, i, V, W, X, Y int32
	var Z, aa, ab, ac, aX, ad, aY, ae, aZ, a0, j, af, ag, r, ah, ai int32
	var a1, a2, aj, ak, al, am, B, C, D, an, s, t, u, v, ao, f int32
	var ap, aq, k, w, ar, as, at, n int32
	var a3 int64
	_, _ = aA, aG
	E = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	av = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == E {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 80631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+123345, b)
	a = m.M
a:
	at = m.G1
	Fn8947(m, at+80611, 73, at+967)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
j:
	if d == 0 {
		goto s
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[211])))
	aK = m.Env.PyObject_GetOptionalAttr(m, d, aJ, b+64)
	a = m.M
	if aK != 0 {
		goto t
	}
	aL = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < L {
		goto u
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = L + 1
u:
	aN = m.G5
	g = aN
v:
	P = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[212])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[213])))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aO, A, aP)
	a = m.M
	if l == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	e = l
k:
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[214])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto x
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	i = aV
y:
	V = 75
	if i != 0 {
		goto z
	}
	s = e
	t = 0
	u = g
	v = V
d:
	Fn8899(m, u)
	a = m.M
	Fn8899(m, s)
	a = m.M
	Fn8899(m, t)
	a = m.M
	ao = m.G1
	Fn8947(m, ao+80611, v, ao+967)
	a = m.M
	f = 0
b:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		k = f
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		k = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = f
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		n = k
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		n = k
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = k
	goto c
A:
	aH = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = aH
	goto j
B:
	if h == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aB = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[210])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if I == 0 {
		goto A
	}
	aD = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = aD
	goto j
h:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto f
i:
	z = 0
	aw = m.G1
	ax = Fn9245(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, aw+80631, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < z {
		goto B
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 80631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+123345, b+32)
	a = m.M
	goto a
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
l:
	an = 0
	s = an
	t = an
	u = g
	v = 75
	goto d
g:
	s = B
	t = C
	u = 0
	v = D
	goto d
m:
	am = 0
	B = am
	C = am
	D = al
	goto g
s:
	O = m.G1
	Fn8947(m, O+80611, 74, O+967)
	a = m.M
	k = 0
	goto e
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N != 0 {
		g = N
		goto v
	}
	al = 75
	goto m
w:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto E
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, R, aR)
	a = m.M
	if aS == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	S = Fn8967(m, A)
	a = m.M
	if S == 0 {
		goto l
	}
	e = S
	goto k
x:
	aW = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	i = aW
	goto y
z:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	Y = m.Env.PyObject_IsInstance(m, g, i)
	a = m.M
	if Y == -1 {
		s = 0
		t = i
		u = g
		v = V
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if Y == 0 {
		goto F
	}
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[211])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if ae == 0 {
		goto G
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	j = aZ
H:
	af = 77
	ag = 0
	if j != 0 {
		goto I
	}
	B = ag
	C = 0
	D = af
	goto g
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G17
	if a1 != a2 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
	goto b
G:
	a0 = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	j = a0
	goto H
I:
	r = m.Env.PyObject_Repr(m, j)
	a = m.M
	if r == 0 {
		B = ag
		C = j
		D = af
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		f = r
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = r
	goto b
J:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak != 0 {
		f = ak
		goto b
	}
	al = 79
	goto m
}
func Fn9735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, n, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, o, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var g, h, aE, aF, aG, aH, S, T, p, F, G, U, aI, V, W, c int32
	var aJ, aK, X, Y, Z, aa, d, ab, ac, aL, i, aM, aN, aO, aP, aQ int32
	var q, ad, ae, j, af, ag, ah, ai, aj, ak, e, r, al, am, s, an int32
	var ao, k, t, aR, aS, aT, u, ap, aq, v, ar, as, at, l int32
	var aU, f int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 28005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn9575(m, at+27957, 182, at+1085)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 28005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+123345, b+32)
	a = m.M
	goto b
r:
	k = g + 2
	goto a
s:
	k = g + 3
	goto a
e:
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[217])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[218])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aI != 64 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[218]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+970324+W<<2)+1248))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aJ = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	i = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	q = Fn9737(m, aM, aL+5972, aN, d, aO, aP, aQ)
	a = m.M
	if q == 0 {
		j = d
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		e = q
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae == 0 {
		aj = q
		ak = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		l = e
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		k = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = E
	h = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 0 {
		k = g
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aF != 0 {
		goto z
	}
	k = g + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn9685(m, l3, I, b+56, B, b+72, l2, n, aB+28005, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn9685(m, l3, I, b+56, y, b+72, l2, n, aw+28005, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aH == 0 {
		goto s
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	e = aj
	goto f
h:
	af = m.G1
	Fn9575(m, af+27957, 182, af+1085)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	ai = 0
	if ah != 0 {
		e = ai
		goto f
	}
	aj = ai
	ak = j
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if X != 0 {
		d = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		j = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	j = aa
	goto h
}
func Fn10221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aq, b, ar, u, v, B, as, at, g, o, au, av, aw, p, C int32
	var e, D, ax, w, ay, k, E, q, az, aA, aB, F, G, H, aC, aD int32
	var aE, I, c, aF, J, aG, K, aH, aI, d, r, L, aJ, aK, x, y int32
	var N, O, P, Q, l, R, i, S, T, f, U, V, W, X, z, aL int32
	var Y, aM, Z, aN, aO, aa, s, ab, aP, ac, aQ, ad, aR, aS, aT, aU int32
	var ae, af, ag, ah, ai, aj, ak, al, h, am, j, t, an, ao, ap, n int32
	var aV int64
	_, _ = aw, aB
	A = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	ar = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	if l3 == A {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+123345, b)
	a = m.M
b:
	ap = m.G1
	Fn10022(m, ap+99561, 167, ap+1738)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		n = j
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		n = j
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		n = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = j
	goto c
a:
	am = m.G1
	Fn10022(m, am+99561, h, am+1738)
	a = m.M
	j = 0
	goto d
e:
	h = 168
	goto a
f:
	aF = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[227])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if K == 0 {
		goto r
	}
	aH = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	d = aH
s:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto t
	}
	if 1073741823 < r {
		goto k
	}
	L = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = m.G43
	if aJ == aK {
		goto u
	}
	l = d
	R = b + 60
	i = 0
	S = -2147483648
v:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	f = Fn10021(m, l, R, S)
	a = m.M
	if i == T {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	z = 168
	if f == 0 {
		h = z
		goto a
	}
	aL = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[228])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aM)+76))
	if Z == 0 {
		goto w
	}
	aN = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, e, Y, f)
	a = m.M
	aa = aN
x:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa < 0 {
		goto y
	}
	if 1073741823 < s {
		goto m
	}
	ab = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aP = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[229])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if ad == 0 {
		goto z
	}
	aR = m.G30
	aS = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, aR)
	a = m.M
	ae = aS
A:
	if 0 <= ae {
		goto B
	}
	h = 169
	goto a
C:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto D
	}
	aC = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_GivenExceptionMatches(m, H, aD)
	a = m.M
	if aE == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	I = Fn10029(m, w)
	a = m.M
	if I == 0 {
		goto e
	}
	c = I
	goto f
E:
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
h:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225])))
	w = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[226])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ax, w, ay)
	a = m.M
	if k == 0 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	c = k
	goto f
i:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	e = p
	goto h
j:
	as = m.G1
	at = Fn10194(m, l3, l1+l2<<2, b+56, b+52, l2, u, as+103078)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at < 0 {
		goto E
	}
	if l2 != 0 {
		e = g
		goto h
	}
	if g != 0 {
		e = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 123923
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+123345, b+32)
	a = m.M
	goto b
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
r:
	aI = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	d = aI
	goto s
n:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
t:
	aj = 168
	if 1073741823 < r {
		h = aj
		goto a
	}
	ak = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		h = aj
		goto a
	}
	al = c
	goto n
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	l = x
	R = b + 56
	i = y
	S = 1
	goto v
w:
	aO = m.Env.PyObject_SetAttr(m, e, Y, f)
	a = m.M
	aa = aO
	goto x
y:
	if 1073741823 < s {
		h = z
		goto a
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai == 0 {
		al = f
		goto n
	}
	h = z
	goto a
z:
	aT = m.G30
	aU = m.Env.PyObject_SetAttr(m, e, ac, aT)
	a = m.M
	ae = aU
	goto A
B:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		j = af
		goto d
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	j = ah
	goto d
}
func Fn10233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, aA, b, c, aB, aC, F, aD, aE, aF, u, G, aG, d, aH, aI int32
	var v, w, H, I, J, K, i, l, L, N, O, x, P, Q, R, S int32
	var T, U, y, j, aJ, aK, aL, aM, z, V, aN, e, aO, aP, W, X int32
	var k, Y, Z, aQ, aR, n, aa, ab, ac, ad, ae, af, A, ag, ah, q int32
	var ai, aj, o, p, ak, al, B, C, am, an, h, r, f, s, ao, ap int32
	var aq, ar, as, at, D, au, av, aS, aT, E, aw, aU, ax, g, aV, ay int32
	var aW, az int32
	t = 0
	aA = m.G0
	b = aA - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		az = t
	}
u:
	m.G0 = b + 16
	return az
g:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = aW
	goto u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10033(m, l0)
	a = m.M
	goto g
a:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aV == 0 {
		goto b
	}
	ay = m.G1
	Fn10202(m)
	a = m.M
	Fn10022(m, ay+35284, g, ay+1738)
	a = m.M
	goto b
h:
	y = T
	j = U
i:
	switch y {
	case 0:
		goto v
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		e = z
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aN
w:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = m.G43
	if aO == aP {
		goto x
	}
	h = e
	r = -2147483648
	f = 0
	s = b + 8
c:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	ap = Fn10021(m, h, s, r)
	a = m.M
	if f == ao {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if ap != 0 {
		goto y
	}
	g = 314
	goto a
t:
	if l2 != 0 {
		goto z
	}
	g = 313
	goto a
s:
	aC = m.G5
	if l2 == aC {
		goto A
	}
	F = 303
	if l2 == 0 {
		g = F
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+78268)
	a = m.M
	g = F
	goto a
A:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		d = u
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = aG
B:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G43
	if aH == aI {
		goto C
	}
	i = 0
	l = d
	L = -2147483648
	N = b + 8
D:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	x = Fn10021(m, l, N, L)
	a = m.M
	if i == O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if x != 0 {
		goto E
	}
	g = 311
	goto a
C:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
F:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
G:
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
	i = w
	l = v
	L = 1
	N = b + 4
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	T = 0
	U = x
	goto h
z:
	T = 1
	U = t
	goto h
H:
	y = 0
	j = aS
	goto i
I:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aw {
		ax = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aw + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = aU
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	Fn9988(m, aT)
	a = m.M
	goto b
x:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
K:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
L:
	B = 1
	C = b + 4
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		h = o
		r = B
		f = p
		s = C
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		h = o
		r = B
		f = p
		s = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = o
	r = B
	f = p
	s = C
	goto c
M:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
N:
	g = 312
	goto a
m:
	if X != 0 {
		goto I
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
O:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	n = m.Env.PyObject_VectorcallMethod(m, aR, b+4, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ac = 313
	if n == 0 {
		g = ac
		goto a
	}
	ad = Fn10201(m, l0, n, b+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if ad == 1 {
		goto M
	}
	if ad != 0 {
		g = ac
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = 1
	goto i
P:
	W = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if W < 0 {
		goto N
	}
	X = W
	goto m
v:
	aJ = m.G31
	if j == aJ {
		goto q
	}
	aK = m.G30
	if j == aK {
		goto q
	}
	aL = m.G5
	if j != aL {
		goto P
	}
q:
	aM = m.G31
	X = base.B2i32(j == aM)
	goto m
y:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ap
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	goto H
}
func Fn10590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, w, H, x, I, au, av, y, J, z, K int32
	var n, aw, ax, ay, az, aA, L, A, B, N, aB, O, P, C, f, g int32
	var aC, aD, aE, aF, Q, R, o, D, E, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, v int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 5950
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn10459(m, ar+5929, 125, ar+1804)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5950
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[233])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[234])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 32 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[234]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+976356+U<<2)+936))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[236])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	p = Fn10592(m, aK, aJ+6492, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		j = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn10565(m, l3, G, b+56, b+72, l2, l, az+5950)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	au = m.G1
	av = Fn10565(m, l3, G, b+56, b+72, l2, l, au+5950)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn10459(m, ad+5929, 125, ad+1804)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn11490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, n, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var f, g, aE, aF, aG, aH, S, T, o, F, G, U, aI, V, W, c int32
	var aJ, aK, X, Y, Z, aa, d, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, e, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, v int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 51214
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn11333(m, at+51187, 148, at+1119)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 51214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[243])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 36 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[243]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+983780+W<<2)+1080))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	aJ = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	p = Fn11482(m, aM, aL+7016, aN, d, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = d
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		e = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae == 0 {
		aj = p
		ak = d
		goto m
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = e
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn11460(m, l3, I, b+56, B, b+72, l2, l, aB+51214, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn11460(m, l3, I, b+56, y, b+72, l2, l, aw+51214, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	e = aj
	goto f
h:
	af = m.G1
	Fn11333(m, af+51187, 148, af+1119)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		e = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		e = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		d = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn11496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, n, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var f, g, aE, aF, aG, aH, S, T, o, F, G, U, aI, V, W, e int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, v int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 53129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn11333(m, at+53102, 171, at+1119)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 53129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[251])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[252])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 32 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[252]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+983780+W<<2)+1152))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	aJ = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[244])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	p = Fn11482(m, aM, aL+7018, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn11460(m, l3, I, b+56, B, b+72, l2, l, aB+53129, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn11460(m, l3, I, b+56, y, b+72, l2, l, aw+53129, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn11333(m, af+53102, 171, af+1119)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		c = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn11655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, I, ao, l, J, v, K, w, L, x, ap, aq, y, N, z int32
	var O, n, ar, as, at, A, au, av, P, B, C, Q, aw, R, S, D int32
	var e, f, ax, ay, az, aA, T, aB, i, d, aC, aD, aE, o, aF, g int32
	var E, U, aG, V, W, F, aH, aI, X, aJ, aK, aL, p, aM, Y, Z int32
	var G, aN, aO, aa, H, ab, aP, aQ, aR, q, aS, aT, ac, aU, aV, aW int32
	var aX, c, ad, h, r, ae, af, ag, ah, j, s, aY, aZ, a0, t, ai int32
	var aj, u, ak, al, am, k int32
	var a1 int64
	_, _ = at, a0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	a1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto d
	}
	if l == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 34841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+123345, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	am = m.G1
	Fn11527(m, am+34812, 244, am+1262)
	a = m.M
	k = 0
f:
	m.G0 = b + 80
	return k
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 34841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+123345, b+32)
	a = m.M
	goto d
r:
	j = e + 2
	goto b
s:
	j = e + 3
	goto b
g:
	aB = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[258])))
	if aC == 0 {
		goto t
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aD&64 == 0 {
		goto u
	}
t:
	aE = m.G74
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = m.G31
	if d == o {
		c = aF
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto v
	}
	E = d
w:
	if E == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(E)+128))
	aG = m.G31
	if U != o {
		E = U
		goto w
	}
	c = aG
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		h = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	h = c
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if i == 0 {
		k = h
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		k = h
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		k = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = h
	goto f
m:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto y
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
z:
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if aw == 0 {
		j = B
		goto b
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto z
	}
	D = R
y:
	if uint32(l2+1) < 3 {
		goto g
	}
	e = D
	f = b + 72 + D<<2
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax == 0 {
		j = e
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ay != 0 {
		goto B
	}
	j = e + 1
	goto b
o:
	A = 0
	au = m.G1
	av = Fn11628(m, l3, J, b+56, A, b+72, l2, l, au+34841, A)
	a = m.M
	if av < A {
		goto d
	}
	goto m
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto g
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ap = m.G1
	aq = Fn11628(m, l3, J, b+56, x, b+72, l2, l, ap+34841, x)
	a = m.M
	if aq < x {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
B:
	az = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if az == 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aA == 0 {
		goto s
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto A
	}
	goto g
c:
	aX = m.G30
	c = aX
	goto a
G:
	aU = m.G75
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.G31
	if d == aV {
		c = aW
		goto a
	}
	goto c
u:
	q = 0
	aS = m.G23
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn11559(m, aT, q, q, q)
	a = m.M
	ac = m.G1
	Fn11527(m, ac+34812, 245, ac+1262)
	a = m.M
	h = q
	goto l
n:
	aL = m.G75
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = m.G31
	if d == p {
		c = aM
		goto a
	}
	if g == 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if Y < 1 {
		goto c
	}
	Z = Y
	G = g + 16
I:
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	aO = m.G31
	if aN == p {
		c = aO
		goto a
	}
	aa = Z + -1
	if aa == 0 {
		goto c
	}
	Z = aa
	G = G + 4
	goto I
x:
	aJ = m.G14
	aK = m.G31
	if o == aJ {
		c = aK
		goto a
	}
	goto n
v:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if V < 1 {
		goto G
	}
	W = V
	F = g + 16
J:
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	aI = m.G31
	if aH == o {
		c = aI
		goto a
	}
	X = W + -1
	if X == 0 {
		goto n
	}
	W = X
	F = F + 4
	goto J
H:
	H = d
K:
	if H == 0 {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+128))
	aP = m.G31
	if ab != p {
		H = ab
		goto K
	}
	c = aP
	goto a
L:
	aQ = m.G14
	aR = m.G31
	if p == aQ {
		c = aR
		goto a
	}
	goto c
	goto c
}
func Fn11908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, az, b, G, H, x, y, I, z, aA, aB, J, aC, K, aD, L int32
	var A, N, j, O, B, aE, k, aF, aG, aH, l, P, Q, C, R, aI int32
	var S, aJ, aK, n, T, aL, f, g, U, o, D, V, aM, W, X, e int32
	var aN, p, aO, aP, aQ, q, Y, Z, r, aa, ab, ac, aR, ad, ae, af int32
	var ag, c, ah, ai, aj, aS, s, aT, aU, ak, aV, t, al, am, h, an int32
	var ao, ap, aq, ar, as, d, u, at, au, v, av, aw, w, ax, ay, i int32
	var aW, aX, E int64
	_, _, _ = aH, aN, aQ
	F = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == F {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 123923
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+123345, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	ac = m.G1
	Fn11698(m, ac+14182, 414, ac+1714)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		i = d
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		i = d
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	i = d
	goto c
m:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	d = ar
	goto a
i:
	an = m.G1
	Fn11698(m, an+14182, 414, an+1714)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		d = 0
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	aq = 0
	if ap != 0 {
		d = aq
		goto a
	}
	ar = aq
	as = h
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aj + 1
t:
	aS = m.G2
	s = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[263])))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[264])))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[265])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[266])))
	t = Fn11910(m, aT, aS+7243, aU, c, ak, ak, aV)
	a = m.M
	if t == 0 {
		h = c
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		d = t
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am == 0 {
		ar = t
		as = c
		goto m
	}
	d = t
	goto a
o:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ad = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ad != 0 {
		c = ad
		goto n
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		h = ae
		goto i
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	h = ag
	goto i
j:
	U = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[261])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[262])))
	if V < 1 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aM != 28 {
		goto o
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[262]))) = X
	e = *(*int32)(unsafe.Add(a, uint32(W+985988+X<<2)+2132))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aN = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
	goto n
k:
	if l2 != 1 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	aI = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < S {
		goto v
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = S + 1
v:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	n = *(*int32)(unsafe.Add(a, uint32(H)+8))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	aL = m.G5
	f = aL
	g = n
	goto j
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
l:
	z = 0
	aA = m.G1
	aB = Fn11866(m, l3, l1+l2<<2, b+64, z, b+80, l2, x, aA+14406, z)
	a = m.M
	if aB < z {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J != 0 {
		A = J
		goto x
	}
	aC = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < K {
		goto y
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = K + 1
y:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	A = L
x:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		B = N
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(H)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	B = j
z:
	if l2 != 0 {
		f = A
		g = B
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE != 0 {
		f = A
		g = B
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 14406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, k+123345, b+32)
	a = m.M
	goto d
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto l
}
func Fn11921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, H, aw, l, I, w, J, x, K, y, ax, ay, z, L, A int32
	var N, n, az, aA, aB, B, aC, aD, O, C, D, P, aE, Q, R, E int32
	var f, g, aF, aG, aH, aI, S, T, o, F, G, U, aJ, V, W, c int32
	var aK, aL, X, Y, Z, aa, d, ab, ac, aM, p, aN, aO, ad, aP, q int32
	var ae, af, i, ag, ah, ai, aj, ak, al, e, r, am, an, s, ao, ap int32
	var j, t, aQ, aR, aS, u, aq, ar, v, as, at, au, k int32
	var aT, h int64
	_, _, _ = aB, aK, aS
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 35284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+123345, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	au = m.G1
	Fn11698(m, au+35189, 449, au+1714)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 35284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30434
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[269])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[270])))
	if U < 1 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aJ != 52 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[270]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+985988+W<<2)+2204))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aK = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aM = m.G2
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[263])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[272])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266])))
	q = Fn11910(m, aN, aM+7245, aO, d, ad, ad, aP)
	a = m.M
	if q == 0 {
		i = d
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		e = q
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af == 0 {
		ak = q
		al = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = e
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		k = e
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if aE == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		j = f
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aC = m.G1
	aD = Fn11866(m, l3, I, b+56, B, b+72, l2, l, aC+35284, B)
	a = m.M
	if aD < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ax = m.G1
	ay = Fn11866(m, l3, I, b+56, y, b+72, l2, l, ax+35284, y)
	a = m.M
	if ay < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aI == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = ak
	goto f
h:
	ag = m.G1
	Fn11698(m, ag+35189, 449, ag+1714)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		e = 0
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		e = aj
		goto f
	}
	ak = aj
	al = i
	goto m
l:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		d = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn12408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, ax, b, d, y, z, f, A, B, ay, w, x, C, D, E, az int32
	var aA, g, F, G, H, I, J, K, L, N, O, P, s, Q, t, aB int32
	var aC, aD, i, aE, R, aF, S, aG, aH, h, p, aI, T, aJ, U, aK int32
	var aL, c, V, W, e, aM, X, aN, aO, Y, aP, aQ, aR, aS, Z, u int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, k, l, aj, ak, q, r, al int32
	var am, o, an, ao, ap, aq, ar, v, aT, aU, aV, as, at, au, av, aw int32
	var n int32
	var aW int64
	_, _ = aD, aV
	j = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == j {
		n = j
		goto b
	}
	y = 1
	if y < l2 {
		goto r
	}
	z = y
s:
	f = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if f != 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		n = j
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		ar = j
		goto f
	}
	n = j
b:
	m.G0 = b + 80
	return n
a:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aw = m.G1
	Fn12346(m, aw+9641, 73, aw+2443)
	a = m.M
	n = j
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 9672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 123923
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+123345, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = ar
	goto b
t:
	ay = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	if l2 == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
u:
	D = 1
	if l2 < D {
		goto w
	}
	E = D
x:
	az = m.G1
	aA = Fn12386(m, l3, l1+l2<<2, b+64, d, b+76, E, w, az+9672, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA < 0 {
		goto y
	}
	if 0 < l2 {
		i = g
		goto d
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto z
	}
	G = l2
	H = F
A:
	if g == 0 {
		goto i
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto A
	}
	K = I
z:
	if uint32(l2+6) < 7 {
		i = g
		goto d
	}
	L = K + -1
B:
	if g == 0 {
		goto i
	}
	N = L + 8
	if N != 0 {
		L = N
		goto B
	}
	i = g
d:
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[274])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto C
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, i, R)
	a = m.M
	h = aG
D:
	p = 0
	if h == p {
		k = p
		l = p
		goto c
	}
	aI = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[275])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if U == 0 {
		goto E
	}
	aK = m.T0[U].(func(*base.Module, int32, int32) int32)(m, h, T)
	a = m.M
	c = aK
F:
	if c != 0 {
		goto G
	}
	k = 0
	l = h
c:
	Fn12335(m, l)
	a = m.M
	Fn12335(m, k)
	a = m.M
	aj = m.G1
	Fn12346(m, aj+9641, 74, aj+2443)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		o = p
		goto e
	}
	q = ak
	r = p
k:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		o = r
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		o = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	o = r
e:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		n = o
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		n = o
		goto b
	}
	ar = o
	goto f
r:
	z = l2
	goto s
j:
	if l2 < 1 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	i = s
	goto d
w:
	E = l2
	goto x
y:
	if g == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 9672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 123923
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, t+123345, b)
	a = m.M
	goto a
C:
	aH = m.Env.PyObject_GetAttr(m, i, R)
	a = m.M
	h = aH
	goto D
E:
	aL = m.Env.PyObject_GetAttr(m, h, T)
	a = m.M
	c = aL
	goto F
G:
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
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		k = c
		l = 0
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aM)+64))
	if X == 0 {
		goto J
	}
	aN = m.G1
	aO = m.Env.Py_EnterRecursiveCall(m, aN+19374)
	a = m.M
	if aO != 0 {
		k = c
		l = e
		goto c
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		u = Y
		goto n
	}
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP != 0 {
		k = c
		l = e
		goto c
	}
	aQ = m.G1
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+55649)
	a = m.M
	k = c
	l = e
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		q = i
		r = ag
		goto k
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	q = i
	r = ai
	goto k
J:
	Z = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if Z == 0 {
		k = c
		l = e
		goto c
	}
	u = Z
	goto n
}
func Fn12821(m *base.Module) int32 {
	a := m.M
	var v, b, k, e, f, w, x, y, z, A, B, C, D, E, l, c int32
	var F, G, H, I, J, K, L, N, O, P, n, g, Q, R, S, T int32
	var U, V, W, X, Y, o, d, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, p, q, r, i, s, j, t, u, h int32
	v = m.G0
	b = v - 48
	m.G0 = b
	k = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		h = k
		goto a
	}
	f = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
	l = Fn12831(m, b+12, b+16, C, D, E, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285]))) = l
	if l == 0 {
		goto b
	}
	c = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288])))
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289])))
	n = Fn12831(m, b+8, b+16, N, O, P, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[292])))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	o = Fn12831(m, b+4, b+16, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294]))) = o
	if o == 0 {
		goto b
	}
	d = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	p = Fn12831(m, b, b+16, ag, ah, ai, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 48
	return h
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
func Fn13616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ak, b, al, x, y, E, am, an, h, l, ao, ap, aq, n, F int32
	var g, ar, G, as, H, at, o, au, av, aw, I, J, ax, c, i, z int32
	var ay, K, L, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, p, N int32
	var aK, q, A, O, e, aL, P, aM, Q, aN, aO, d, B, aP, R, S int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, r, a1, C, s, T int32
	var f, a2, a3, U, a4, a5, V, W, X, Y, Z, aa, ab, t, u, v int32
	var ac, ad, ae, af, ag, j, w, ah, ai, aj, k int32
	var a6 int64
	_, _ = aq, aw
	D = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	al = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == D {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 123923
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+123345, b)
	a = m.M
a:
	aj = m.G1
	Fn13562(m, aj+106091, 67, aj+2144)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
i:
	i = 0
	if c == i {
		t = i
		u = i
		v = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G17
	if z != ay {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto s
	}
	e = c
d:
	aL = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[302])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if Q == 0 {
		goto t
	}
	aN = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, g, P)
	a = m.M
	d = aN
u:
	if d != 0 {
		goto v
	}
	ab = 0
w:
	t = e
	u = 0
	v = ab
c:
	Fn13546(m, u)
	a = m.M
	Fn13546(m, t)
	a = m.M
	Fn13546(m, v)
	a = m.M
	ac = m.G1
	Fn13562(m, ac+106091, 68, ac+2144)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		k = j
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	ax = m.Env.PyObject_GetAttr(m, g, G)
	a = m.M
	c = ax
	goto i
z:
	if h == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	ar = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[300])))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if H == 0 {
		goto y
	}
	at = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	c = at
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
h:
	am = m.G1
	an = Fn13605(m, l3, l1+l2<<2, b+64, b+60, l2, x, am+106629)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < 0 {
		goto z
	}
	if l2 != 0 {
		g = h
		goto e
	}
	if h != 0 {
		g = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 123923
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+123345, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = aa
	goto x
l:
	if 1073741823 < A {
		e = q
		goto d
	}
	O = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	az = m.G36
	if z != az {
		goto D
	}
	aA = m.G36
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aC
m:
	if p != 0 {
		goto E
	}
	N = 0
	t = N
	u = c
	v = N
	goto c
s:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	q = c
	A = L
	goto l
D:
	aD = m.G35
	if z == aD {
		aE = m.G35
		aF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
		aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aG
		goto m
	}
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[301])))
	aJ = m.Env.PyObject_Format(m, c, aI)
	a = m.M
	p = aJ
	goto m
E:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	A = aK
	goto l
t:
	aO = m.Env.PyObject_GetAttr(m, g, P)
	a = m.M
	d = aO
	goto u
v:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = m.G17
	if B != aP {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R <= 1073741823 {
		goto G
	}
	f = d
f:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = 25
	X = 31
	Y = 2
	Z = 7
	aa = Fn13614(m, b+64, 3, a4+a5+1, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
	goto w
n:
	if 1073741823 < C {
		f = s
		goto f
	}
	T = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aQ = m.G36
	if B != aQ {
		goto H
	}
	aR = m.G36
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+44))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aT
o:
	if r != 0 {
		goto I
	}
	t = e
	u = d
	v = 0
	goto c
G:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	C = S
	s = d
	goto n
H:
	aU = m.G35
	if B == aU {
		aV = m.G35
		aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
		aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aX
		goto o
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[301])))
	a0 = m.Env.PyObject_Format(m, d, aZ)
	a = m.M
	r = a0
	goto o
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = a1
	s = r
	goto n
}
func Fn14068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, s, ar, g, G, t, H, u, I, v, J, w, K, x, as int32
	var at, y, L, z, N, A, O, B, P, h, au, av, aw, C, ax, ay int32
	var Q, R, D, S, E, az, T, U, F, c, d, aA, aB, aC, aD, V int32
	var W, aE, X, aF, i, Y, Z, j, aa, ab, k, ac, ad, aG, l, ae int32
	var aH, af, aI, aJ, e, n, aK, aL, aM, o, ag, ah, p, ai, aj, q int32
	var ak, al, r, am, an, ao, f int32
	var ap, aN, aO int64
	_, _ = aw, aM
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ap
	s = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto l
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30434
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, h+123345, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ao = m.G1
	Fn13806(m, ao+98101, 35, ao+2798)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 98671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 30434
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+123345, b+32)
	a = m.M
	goto c
t:
	e = d + 2
	goto a
u:
	e = d + 3
	goto a
b:
	aE = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < X {
		goto v
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = X + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aG = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		f = aG
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = m.G5
	if 1073741823 < ae {
		f = aH
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	aI = m.G5
	if af != 0 {
		f = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aJ = m.G5
	f = aJ
	goto e
p:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto w
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
x:
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if az == 0 {
		e = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto x
	}
	F = T
w:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + F<<2
	d = F
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA == 0 {
		e = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aB != 0 {
		goto z
	}
	e = d + 1
	goto a
q:
	C = 0
	ax = m.G1
	ay = Fn14062(m, l3, G, b+64, C, b+96, l2, g, ax+98671, C)
	a = m.M
	if ay < C {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	x = 0
	as = m.G1
	at = Fn14062(m, l3, G, b+64, x, b+96, l2, g, as+98671, x)
	a = m.M
	if at < x {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aC == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aD == 0 {
		goto u
	}
	V = 4
	W = d + V
	if W != V {
		c = c + 16
		d = W
		goto y
	}
	goto b
	goto b
}
func Fn14161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, n, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var f, g, aE, aF, aG, aH, S, T, o, F, G, U, aI, V, W, e int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, v int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 5409
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30434
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+123345, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn13806(m, at+5383, 709, at+2798)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30434
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+123345, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[309])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[310])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 32 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[310]))) = W
	e = *(*int32)(unsafe.Add(a, uint32(V+1001828+W<<2)+2680))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	aJ = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	p = Fn14072(m, aM, aL+8441, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn14062(m, l3, I, b+56, B, b+72, l2, l, aB+5409, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn14062(m, l3, I, b+56, y, b+72, l2, l, aw+5409, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn13806(m, af+5383, 709, af+2798)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		c = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
