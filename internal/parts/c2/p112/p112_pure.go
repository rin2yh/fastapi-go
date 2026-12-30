//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p111"
	"unsafe"
)

func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aD, b, aE, o, O, u, P, v, aF, aG, w, aH, aI, aJ, p int32
	var aK, aL, aM, x, Q, R, aN, y, aO, j, S, q, aP, aQ, aR, T int32
	var aS, aT, aU, U, e, aV, V, aW, W, aX, aY, c, z, X, Y, aZ int32
	var k, a0, a1, A, a2, a3, a4, f, a5, a6, a7, a8, a9, B, Z, aa int32
	var ab, ac, ba, l, ad, ae, af, C, ag, ah, D, ai, aj, ak, al, bb int32
	var g, bc, bd, be, d, am, an, bf, bg, bh, ao, ap, r, aq, ar, as int32
	var at, E, F, G, au, H, I, J, K, L, av, h, i, aw, ax, s int32
	var ay, az, t, aA, aB, aC, n int32
	var bi int64
	_, _ = aM, aR
	N = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aE = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == N {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+104387, b)
	a = m.M
a:
	aC = m.G1
	Fn225(m, aC+81535, 630, aC+2828)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
c:
	if i == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = h
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		n = h
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		n = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto b
g:
	Fn206(m, J)
	a = m.M
	Fn206(m, I)
	a = m.M
	Fn206(m, H)
	a = m.M
	av = m.G1
	Fn225(m, av+81535, L, av+2828)
	a = m.M
	h = 0
	i = K
	goto c
h:
	au = 0
	H = E
	I = F
	J = au
	K = au
	L = G
	goto g
m:
	at = 0
	E = at
	F = at
	G = 631
	goto h
i:
	aV = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if W == 0 {
		goto v
	}
	aX = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	c = aX
w:
	z = 631
	if c != 0 {
		goto x
	}
	E = 0
	F = e
	G = z
	goto h
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto z
	}
	aS = m.G17
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, T, aT)
	a = m.M
	if aU == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	U = Fn244(m, y)
	a = m.M
	if U == 0 {
		goto m
	}
	e = U
	goto i
j:
	R = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if j == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	e = j
	goto i
k:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
s:
	w = 0
	aH = m.G1
	aI = Fn351(m, l3, O, b+64, w, b+60, l2, o, aH+82333, w)
	a = m.M
	if aI < w {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+104387, b+32)
	a = m.M
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = 0
	aF = m.G1
	aG = Fn351(m, l3, O, b+64, v, b+60, l2, o, aF+82333, v)
	a = m.M
	if v <= aG {
		goto j
	}
	goto l
v:
	aY = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	c = aY
	goto w
x:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aZ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	a0 = m.G5
	if k != a0 {
		goto C
	}
	a1 = m.G5
	if c != a1 {
		goto d
	}
	l = 1
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if l == 0 {
		goto D
	}
	af = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= ag {
		g = C
		goto p
	}
	aj = af + 784744
	ak = ag
	al = C
E:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = bb
p:
	bc = m.G5
	if g != bc {
		d = g
		goto F
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	d = be
F:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
G:
	an = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = 7
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Fn442(m, b+64, 3, bh+ao, ap<<25>>31+int32(uint32(ap)>>2)&ao)
	a = m.M
	if r != 0 {
		goto H
	}
	aq = 0
	H = aq
	I = aq
	J = d
	K = g
	L = 632
	goto g
I:
	ba = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(ba != 0)
	goto e
d:
	f = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if f != 0 {
		goto J
	}
	E = c
	F = 0
	G = z
	goto h
C:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G23
	if A == a2 {
		goto d
	}
	a3 = m.G24
	if A != a3 {
		goto K
	}
	if c != k {
		goto d
	}
	l = 1
	goto e
K:
	a4 = m.G25
	if A != a4 {
		goto d
	}
	if c != k {
		goto I
	}
	l = 1
	goto e
J:
	a5 = m.G12
	if f == a5 {
		goto q
	}
	a6 = m.G11
	if f == a6 {
		goto q
	}
	a7 = m.G5
	if f != a7 {
		goto L
	}
q:
	a8 = m.G12
	B = base.B2i32(f == a8)
M:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ab = 0
	if ab <= B {
		l = B
		goto e
	}
	ac = 0
	H = c
	I = ac
	J = ab
	K = ac
	L = z
	goto g
L:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	B = a9
	goto M
D:
	ah = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		g = D
		goto p
	}
	aj = ah + 784500
	ak = ai
	al = D
	goto E
H:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		h = r
		i = g
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		h = r
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = r
	i = g
	goto c
}
func Fn534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, I, aD, n, J, w, K, x, L, y, aE, aF, z, N, A int32
	var O, o, aG, aH, aI, B, aJ, aK, P, C, D, Q, aL, R, S, E int32
	var e, f, aM, aN, aO, aP, T, U, aQ, aR, aS, F, aT, i, V, W int32
	var aU, aV, aW, X, c, aX, Y, aY, Z, aZ, a0, d, p, aa, a1, a2 int32
	var G, H, ab, ac, ad, ae, j, g, af, ag, ah, q, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, h, r, at, au, s, av, aw, k, t int32
	var a3, a4, a5, u, ax, ay, v, az, aA, aB, l int32
	var a6 int64
	_, _ = aI, a5
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	a6 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 35707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+104387, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aB = m.G1
	Fn225(m, aB+35694, 1425, aB+2828)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 35707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+104387, b+32)
	a = m.M
	goto c
v:
	k = e + 2
	goto b
w:
	k = e + 3
	goto b
f:
	U = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aS, F, aT)
	a = m.M
	if i == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	c = i
l:
	aX = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[12])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Z == 0 {
		goto y
	}
	aZ = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = aZ
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto A
	}
	if 1073741823 < p {
		goto m
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G22
	if a1 == a2 {
		goto B
	}
	j = d
	g = 0
	af = b + 68
	ag = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ah = 0
	q = Fn236(m, j, af, ag, ah)
	a = m.M
	if g == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if q == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		h = ao
		goto p
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	h = aq
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = h
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		l = h
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
q:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto D
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
E:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aL == 0 {
		k = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto E
	}
	E = R
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
F:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 0 {
		k = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aN != 0 {
		goto G
	}
	k = e + 1
	goto b
s:
	B = 0
	aJ = m.G1
	aK = Fn351(m, l3, J, b+64, B, b+56, l2, n, aJ+35707, B)
	a = m.M
	if aK < B {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aE = m.G1
	aF = Fn351(m, l3, J, b+64, y, b+56, l2, n, aE+35707, y)
	a = m.M
	if aF < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
G:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aO == 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aP == 0 {
		goto w
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto F
	}
	goto f
a:
	as = m.G1
	Fn225(m, as+35694, 1431, as+2828)
	a = m.M
	h = 0
	goto p
x:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto L
	}
	aU = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, W, aV)
	a = m.M
	if aW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	X = Fn244(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto l
y:
	a0 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a0
	goto z
A:
	if 1073741823 < p {
		goto a
	}
	ar = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
M:
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	j = G
	g = H
	af = b + 64
	ag = 3
	goto C
}
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aw, b, ax, t, u, A, ay, az, g, n, aA, aB, aC, o, B int32
	var c, aD, C, aE, D, aF, p, aG, aH, aI, E, F, aJ, d, q, aK int32
	var aL, aM, aN, G, H, I, J, aO, K, aP, L, aQ, aR, e, N, O int32
	var aS, aT, i, P, v, Q, R, S, aU, aV, T, U, V, w, W, x int32
	var aW, aX, h, X, aY, aZ, r, Y, Z, aa, ab, ac, ad, a0, ae, a1 int32
	var af, a2, a3, a4, a5, ag, ah, ai, s, aj, ak, al, am, an, f, ao int32
	var y, ap, aq, ar, as, j, k, at, au, av, l int32
	var a6 int64
	_, _ = aC, aI
	z = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ax = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == z {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+104387, b)
	a = m.M
b:
	av = m.G1
	Fn886(m, av+43896, 209, av+2447)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	q = 210
	if d == 0 {
		f = q
		goto a
	}
	aK = m.G12
	if d == aK {
		goto j
	}
	aL = m.G11
	if d == aL {
		goto j
	}
	aM = m.G5
	if d != aM {
		goto s
	}
j:
	aN = m.G12
	H = base.B2i32(d == aN)
t:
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
	if H == 0 {
		goto d
	}
	aO = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[14])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if L == 0 {
		goto u
	}
	aQ = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = aQ
v:
	if e == 0 {
		f = q
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
w:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto e
	}
	v = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		R = v
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q
x:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if i == 0 {
		f = q
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[16])))
	T = Fn986(m, i, aV)
	a = m.M
	if 0 <= T {
		goto y
	}
	s = i
z:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		f = q
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	al = 210
	if ak != 0 {
		f = al
		goto a
	}
	am = s
	an = al
A:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	f = an
a:
	ao = m.G1
	Fn886(m, ao+43896, f, ao+2447)
	a = m.M
	y = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == y {
		l = y
		goto c
	}
	j = y
	k = ap
l:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		l = j
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
B:
	aJ = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aJ
	goto i
C:
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	aD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[14])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if D == 0 {
		goto B
	}
	aF = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = aF
	goto i
g:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	ay = m.G1
	az = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, t, ay+43911)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto C
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+104387, b+32)
	a = m.M
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
d:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		j = aq
		k = c
		goto l
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	j = as
	k = c
	goto l
s:
	G = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= G {
		H = G
		goto t
	}
	s = d
	goto z
u:
	aR = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = aR
	goto v
y:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if T == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto F
	}
	W = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	x = W
F:
	aW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[17])))
	if h == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
H:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[18])))
	r = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), h)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if r != 0 {
		goto I
	}
	f = 211
	goto a
G:
	if x <= 1073741823 {
		goto J
	}
	f = 211
	goto a
I:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a0 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[14])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if af == 0 {
		goto K
	}
	a2 = m.G5
	a3 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, a2)
	a = m.M
	ag = a3
L:
	if 0 <= ag {
		goto d
	}
	f = 212
	goto a
K:
	a4 = m.G5
	a5 = m.Env.PyObject_SetAttr(m, c, ae, a4)
	a = m.M
	ag = a5
	goto L
J:
	ah = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = 211
	if ah != 0 {
		f = ai
		goto a
	}
	am = c
	an = ai
	goto A
}
func Fn999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, B, at, n, C, t, D, u, E, au, av, v, F, w, G int32
	var o, aw, ax, ay, az, aA, H, x, y, I, aB, J, K, z, g, h int32
	var aC, aD, aE, aF, L, aG, N, i, c, aH, O, aI, aJ, d, p, aK int32
	var aL, aM, aN, P, Q, R, S, aO, T, aP, U, aQ, aR, e, V, W int32
	var aS, aT, X, Y, A, Z, aa, ab, ac, aU, aV, ad, ae, af, ag, ah int32
	var f, ai, j, aj, ak, al, am, k, q, aW, aX, aY, r, an, ao, s int32
	var ap, aq, ar, l int32
	var aZ int64
	_, _ = ay, aY
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aZ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 47347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+104387, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ar = m.G1
	Fn886(m, ar+47332, 238, ar+2447)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21106
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+104387, b+32)
	a = m.M
	goto c
t:
	k = g + 2
	goto b
u:
	k = g + 3
	goto b
f:
	aG = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[14])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if O == 0 {
		goto v
	}
	aI = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aI
w:
	p = 239
	if d == 0 {
		f = p
		goto a
	}
	aK = m.G12
	if d == aK {
		goto k
	}
	aL = m.G11
	if d == aL {
		goto k
	}
	aM = m.G5
	if d != aM {
		goto x
	}
k:
	aN = m.G12
	Q = base.B2i32(d == aN)
y:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if Q == 0 {
		goto z
	}
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[14])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if U == 0 {
		goto A
	}
	aQ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aQ
B:
	V = 240
	if e == 0 {
		f = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	X = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	A = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		aa = A
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
D:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if X == 0 {
		f = V
		goto a
	}
	j = X
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if i == 0 {
		l = j
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		l = j
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto e
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto E
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
F:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if aB == 0 {
		k = x
		goto b
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto F
	}
	z = J
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = z
	h = b + 72 + z<<2
G:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		k = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto H
	}
	k = g + 1
	goto b
q:
	az = m.G1
	aA = Fn978(m, l3, C, b+56, b+72, l2, n, az+47347)
	a = m.M
	if aA < 0 {
		goto c
	}
	goto o
i:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	au = m.G1
	av = Fn978(m, l3, C, b+56, b+72, l2, n, au+47347)
	a = m.M
	if av < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
H:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto u
	}
	L = g + 4
	if L != 2 {
		g = L
		h = h + 16
		goto G
	}
	goto f
v:
	aJ = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aJ
	goto w
a:
	ai = m.G1
	Fn886(m, ai+47332, f, ai+2447)
	a = m.M
	j = 0
	goto m
M:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		f = p
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
	goto a
x:
	P = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P < 0 {
		goto M
	}
	Q = P
	goto y
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ad != 0 {
		j = ad
		goto m
	}
	f = 242
	goto a
A:
	aR = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = aR
	goto B
}
func Fn1001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, r, aC, s, t, F, u, G, v, H, w, I, aD, aE, J int32
	var aF, K, aG, L, g, aH, x, aI, y, aJ, j, N, z, A, O, B int32
	var P, C, Q, aK, R, aL, S, h, aM, T, U, aN, aO, aP, d, aQ int32
	var V, e, f, c, aR, W, aS, aT, X, Y, aU, Z, aV, aa, aW, aX int32
	var ab, aY, ac, aZ, ad, a0, a1, a2, a3, ae, af, ag, ah, D, ai, i int32
	var aj, ak, al, am, an, ao, ap, aq, E, k, a4, a5, a6, l, ar, as int32
	var n, at, au, o, av, aw, p, ax, ay, az, q int32
	var aA, a7, a8 int64
	_, _, _ = aM, aP, a6
	aB = m.G0
	b = aB - 112
	m.G0 = b
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	r = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	a7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	aM = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto v
	}
	T = h + 4536
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 3 {
		goto x
	}
	U = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, h+104387, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	az = m.G1
	Fn886(m, az+74775, 262, az+2447)
	a = m.M
	q = 0
g:
	m.G0 = b + 112
	return q
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, k+104387, b+32)
	a = m.M
	goto c
a:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[26])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if W == 0 {
		goto z
	}
	aS = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, f)
	a = m.M
	X = aS
A:
	Y = 0
	if Y <= X {
		goto B
	}
	D = 263
p:
	ai = m.G1
	Fn886(m, ai+74775, D, ai+2447)
	a = m.M
	i = Y
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if f == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if e == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		q = i
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		q = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = i
	goto g
k:
	switch l2 + -3 {
	case 0:
		z = 0
		goto s
	case 1:
		goto C
	default:
		goto u
	}
l:
	aD = m.G1
	aE = Fn978(m, l3, l1+l2<<2, b+64, b+96, l2, s, aD+77019)
	a = m.M
	if aE < 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		g = J
		goto D
	}
	aF = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto E
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
E:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	g = L
D:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aH != 0 {
		goto F
	}
	E = l2
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
F:
	x = l2 + 1
	if x == 3 {
		d = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if aI == 0 {
		E = x
		goto h
	}
	y = l2 + 2
	if y == 3 {
		d = g
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if aJ == 0 {
		E = y
		goto h
	}
	d = g
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	if z != 0 {
		d = z
		goto a
	}
	aK = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < R {
		goto N
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
	goto a
C:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	z = j
	goto s
v:
	T = h + 5039
	goto w
x:
	U = 3
	goto y
z:
	aT = m.Env.PyObject_SetAttr(m, c, V, f)
	a = m.M
	X = aT
	goto A
B:
	aU = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[27])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if aa == 0 {
		goto P
	}
	aW = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, e)
	a = m.M
	ab = aW
Q:
	if 0 <= ab {
		goto R
	}
	D = 264
	goto p
P:
	aX = m.Env.PyObject_SetAttr(m, c, Z, e)
	a = m.M
	ab = aX
	goto Q
R:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ad == 0 {
		goto S
	}
	a0 = m.G5
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, a0)
	a = m.M
	ae = a1
T:
	if 0 <= ae {
		goto U
	}
	D = 265
	goto p
S:
	a2 = m.G5
	a3 = m.Env.PyObject_SetAttr(m, c, ac, a2)
	a = m.M
	ae = a3
	goto T
U:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto q
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto q
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ao, b, ap, v, w, B, aq, ar, g, o, as, at, au, p, C int32
	var d, D, E, av, aw, f, F, G, H, I, J, ax, ay, az, aA, aB int32
	var q, aC, aD, aE, K, L, aF, aG, c, N, O, j, aH, x, P, Q int32
	var aI, R, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var k, aX, y, z, S, aY, aZ, a0, T, e, a1, a2, U, r, V, a3 int32
	var a4, a5, a6, a7, W, s, X, Y, Z, aa, ab, ac, ad, ae, af, t int32
	var l, ag, ah, ai, aj, h, u, ak, al, am, n int32
	var a8 int64
	var a9, ba, bb, bc, bd, i, an float64
	_, _, _ = au, aB, aE
	A = 0
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	ap = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	if l3 == A {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 8838
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 104795
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+104387, b+16)
	a = m.M
b:
	am = m.G1
	Fn886(m, am+8820, 1447, am+2447)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		n = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		n = h
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = h
	goto d
a:
	aj = m.G1
	Fn886(m, aj+8820, 1448, aj+2447)
	a = m.M
	h = 0
	goto f
l:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto a
	}
	ai = l
	goto l
v:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[29])))
	c = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	if c == 0 {
		l = f
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G23
	if j != aH {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		Q = x
		goto x
	}
	P = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	y = c
	z = Q
y:
	if 1073741823 < z {
		goto n
	}
	S = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = m.G23
	if aY == aZ {
		e = y
		goto z
	}
	a0 = Fn1126(m, b+84)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 < 0 {
		t = T
		goto h
	}
	e = T
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G37
	if a1 != a2 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U <= r {
		goto o
	}
	if r <= U>>1 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a3+r<<2))) = e
e:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		h = ab
		goto f
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	h = ad
	goto f
C:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aw, b+88, int32(-2147483647), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto q
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	if I == 0 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J != 0 {
		goto v
	}
E:
	ax = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = m.G1
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, ay+52717, b)
	a = m.M
	l = f
	goto g
j:
	if l2 != 1 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d = p
	goto i
k:
	aq = m.G1
	ar = Fn978(m, l3, l1+l2<<2, b+88, b+80, l2, v, aq+8838)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar < 0 {
		goto C
	}
	if l2 != 0 {
		d = g
		goto i
	}
	if g != 0 {
		d = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 8838
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 104795
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+104387, b+48)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto k
h:
	if t == 0 {
		goto a
	}
	l = t
	goto g
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto a
	}
	ai = c
	goto l
w:
	aI = m.G24
	if j != aI {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(R) {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(aJ*(1-R&3)))
	a = m.M
	k = aK
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	y = k
	z = aX
	goto y
J:
	aW = m.Env.PyNumber_Float(m, c)
	a = m.M
	k = aW
	goto s
c:
	if base.F64_ne(i, float64(-1)) != 0 {
		an = i
		goto K
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		goto r
	}
	an = float64(-1)
K:
	aV = m.Env.PyFloat_FromDouble(m, an)
	a = m.M
	k = aV
	goto s
I:
	bd = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	i = bd
	goto c
H:
	aL = m.G25
	if j != aL {
		goto L
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM&64 == 0 {
		goto M
	}
	aN = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+88)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = Fn1124(m, c, aN, aO)
	a = m.M
	i = a9
	goto c
L:
	aP = m.G39
	if j != aP {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = Fn1124(m, c, c+16, aQ)
	a = m.M
	i = bb
	goto c
M:
	ba = Fn1125(m, c)
	a = m.M
	i = ba
	goto c
N:
	aR = m.G40
	if j != aR {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = Fn1124(m, c, aS, aT)
	a = m.M
	i = bc
	goto c
A:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	W = 0
	s = m.Env.PyObject_VectorcallMethod(m, a7, b+88, int32(-2147483646), W)
	a = m.M
	if s == W {
		t = e
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
o:
	a4 = m.Env.PyList_Append(m, d, e)
	a = m.M
	if -1 < a4 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = a5
	goto h
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 8779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+104387, b)
	a = m.M
b:
	at = m.G1
	Fn886(m, at+8761, 1451, at+2447)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn886(m, aq+8761, 1452, aq+2447)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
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
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G17
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn899(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if j == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	e = j
	goto f
i:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn978(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+8779)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 8779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+104387, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G22
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn895(m, l, U, V)
	a = m.M
	if h == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn896(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G37
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, al, b, am, s, t, w, an, ao, f, k, ap, aq, ar, l, x int32
	var c, y, z, as, at, g, A, B, u, j, n, C, D, au, av, h int32
	var E, F, o, aw, ax, ay, G, H, I, az, aA, d, J, K, aB, aC int32
	var L, p, N, aD, aE, aF, O, q, P, Q, R, S, aG, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, i, af, ag, ah, ai, e, aj int32
	var ak, r int32
	var aH int64
	_, _ = ar, ay
	v = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	am = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == v {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 43208
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	aw = m.G13
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+104387, b)
	a = m.M
a:
	ac = m.G1
	Fn886(m, ac+43190, 1552, ac+2447)
	a = m.M
	r = 0
e:
	m.G0 = b + 64
	return r
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		r = e
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = e
	goto e
f:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if h == 0 {
		e = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		e = i
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = i
	goto b
j:
	i = 0
	goto f
k:
	ae = m.G1
	Fn886(m, ae+43190, ad, ae+2447)
	a = m.M
	goto j
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto f
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto f
w:
	W = m.G1
	Fn886(m, W+43190, 1553, W+2447)
	a = m.M
	e = 0
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	V = m.G1
	Fn886(m, V+43190, 1555, V+2447)
	a = m.M
	goto j
o:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto c
	}
	goto m
x:
	if 1073741823 < n {
		goto p
	}
	R = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = m.G1
	Fn886(m, S+43190, 1553, S+2447)
	a = m.M
	e = 0
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto q
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d != 0 {
		goto A
	}
	ad = 1555
	goto k
B:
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
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
C:
	z = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto w
	}
	u = 0
	j = Fn896(m, g, u, u)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == u {
		goto x
	}
	if 1073741823 < n {
		goto s
	}
	C = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto t
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h != 0 {
		goto y
	}
	ad = 1554
	goto k
g:
	if l2 != 1 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = l
	goto d
h:
	an = m.G1
	ao = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, s, an+43208)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < 0 {
		goto B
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43208
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+104387, b+32)
	a = m.M
	goto a
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
A:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G37
	if aB != aC {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= p {
		goto o
	}
	if p <= L>>1 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+p<<2))) = d
	goto c
F:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	O = 0
	q = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), O)
	a = m.M
	if q == O {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, s, t, y, ao, ap, e, k, aq, ar, as, l, z int32
	var c, A, B, at, au, f, C, D, u, h, n, E, F, av, aw, i int32
	var G, H, v, ax, ay, I, az, aA, w, o, aB, aC, aD, J, K, aE int32
	var aF, L, aG, N, aH, aI, aJ, aK, d, O, P, aL, aM, Q, p, R int32
	var aN, aO, aP, S, q, T, U, V, W, aQ, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, ai, g, aj, ak, al, r int32
	var aR int64
	_, _ = as, aD
	x = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	an = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == x {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+104387, b)
	a = m.M
a:
	al = m.G1
	Fn886(m, al+53416, 1563, al+2447)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		r = g
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = g
	goto e
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		g = j
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = j
	goto b
c:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto f
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
	goto f
j:
	j = 0
	goto f
k:
	ab = m.G1
	Fn886(m, ab+53416, 1565, ab+2447)
	a = m.M
	goto j
y:
	aa = m.G1
	Fn886(m, aa+53416, 1564, aa+2447)
	a = m.M
	g = 0
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	Z = m.G1
	Fn886(m, Z+53416, 1565, Z+2447)
	a = m.M
	goto j
n:
	aQ = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aQ {
		goto c
	}
	goto l
z:
	if 1073741823 < n {
		goto o
	}
	V = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	W = m.G1
	Fn886(m, W+53416, 1564, W+2447)
	a = m.M
	g = 0
	goto b
p:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto q
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G37
	if aL != aM {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= p {
		goto n
	}
	if p <= Q>>1 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aN+p<<2))) = d
	goto c
r:
	aJ = m.G25
	aK = m.Env.PyObject_VectorcallDict(m, aJ, I, int32(-2147483645), int32(0))
	a = m.M
	d = aK
	goto p
s:
	aG = m.G25
	N = *(*int32)(unsafe.Add(a, uint32(aG+L)))
	if N == 0 {
		goto r
	}
	aH = m.G25
	aI = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, I, -2147483645, 0)
	a = m.M
	d = aI
	goto p
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aE&8 == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+28))
	L = aF
	goto s
D:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
E:
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, au, b+64, int32(-2147483646), int32(0))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto t
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if f == 0 {
		goto y
	}
	u = 0
	h = Fn896(m, f, u, u)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == u {
		goto z
	}
	if 1073741823 < n {
		goto u
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aw, b+64, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto v
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	v = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	I = b + 64 | 4
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	aA = m.G25
	w = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if az != w {
		goto C
	}
	L = 24
	goto s
g:
	if l2 != 1 {
		goto x
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	c = l
	goto d
h:
	ao = m.G1
	ap = Fn978(m, l3, l1+l2<<2, b+64, b+60, l2, s, ao+53434)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < 0 {
		goto D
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 53434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+104387, b+32)
	a = m.M
	goto a
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
A:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = 0
	q = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483646), S)
	a = m.M
	if q == S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, az, y, z, D, aA, aB, h, t, aC, aD, aE, u, E int32
	var c, aF, F, aG, G, aH, v, aI, aJ, aK, H, I, aL, d, aM, J int32
	var aN, K, aO, aP, e, A, aQ, aR, L, w, N, aS, aT, aU, aV, O int32
	var x, P, Q, R, S, T, U, i, aW, V, aX, W, aY, aZ, X, Y int32
	var Z, a0, aa, a1, ab, a2, a3, f, a4, ac, a5, ad, a6, a7, g, ae int32
	var af, a8, ag, a9, ah, ba, bb, ai, aj, ak, al, am, an, ao, k, l int32
	var n, ap, aq, o, p, ar, as, j, at, B, au, q, r, av, aw, ax int32
	var s int32
	var bc int64
	_, _ = aE, aK
	C = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	az = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == C {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 41293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104795
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, v+104387, b)
	a = m.M
a:
	ax = m.G1
	Fn886(m, ax+41275, 1878, ax+2447)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
i:
	if d != 0 {
		goto u
	}
	j = 1879
b:
	at = m.G1
	Fn886(m, at+41275, j, at+2447)
	a = m.M
	B = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == B {
		s = B
		goto c
	}
	q = au
	r = B
j:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		s = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
v:
	aL = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aL
	goto i
w:
	if h == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	aF = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if G == 0 {
		goto v
	}
	aH = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aH
	goto i
g:
	if l2 != 1 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto e
h:
	aA = m.G1
	aB = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, y, aA+41293)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto w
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 41293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+104387, b+32)
	a = m.M
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto h
u:
	aM = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[42])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if K == 0 {
		goto z
	}
	aO = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	e = aO
A:
	A = 1879
	if e != 0 {
		goto B
	}
	k = d
	l = 0
	n = A
f:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l == 0 {
		j = n
		goto b
	}
	o = l
	p = n
l:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = p
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	goto b
z:
	aP = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	e = aP
	goto A
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G37
	if aQ != aR {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L <= w {
		goto m
	}
	if w <= L>>1 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w + 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aS+w<<2))) = e
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto E
	}
	j = 1880
	goto b
C:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = 0
	x = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), O)
	a = m.M
	if x == O {
		k = d
		l = e
		n = A
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
m:
	aT = m.Env.PyList_Append(m, d, e)
	a = m.M
	if aT < 0 {
		k = d
		l = e
		n = A
		goto f
	}
	goto d
E:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[42])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if W == 0 {
		goto F
	}
	aY = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, i)
	a = m.M
	X = aY
G:
	if 0 <= X {
		goto H
	}
	o = i
	p = 1880
	goto l
F:
	aZ = m.Env.PyObject_SetAttr(m, c, V, i)
	a = m.M
	X = aZ
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[42])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto I
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	f = a2
J:
	if f != 0 {
		goto K
	}
	j = 1881
	goto b
I:
	a3 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	f = a3
	goto J
K:
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[30])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto L
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	g = a6
M:
	if g != 0 {
		goto N
	}
	o = f
	p = 1881
	goto l
L:
	a7 = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	g = a7
	goto M
N:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	a8 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[30])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if ah == 0 {
		goto O
	}
	ba = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, g)
	a = m.M
	ai = ba
P:
	aj = 0
	if aj <= ai {
		goto Q
	}
	k = g
	l = aj
	n = 1881
	goto f
O:
	bb = m.Env.PyObject_SetAttr(m, c, ag, g)
	a = m.M
	ai = bb
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		q = c
		r = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	q = c
	r = ao
	goto j
}
func Fn1391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aC, b, aD, E, F, K, aE, aF, f, r, aG, aH, aI, s, L int32
	var j, aJ, N, aK, O, aL, t, aM, aN, aO, P, Q, aP, c, u, G int32
	var R, v, S, aQ, T, U, h, aR, aS, V, W, X, Y, g, Z, aT int32
	var k, aU, aV, aW, aX, aY, d, aa, ab, ac, ad, aZ, a0, H, a1, a2 int32
	var a3, l, w, ae, af, ag, a4, a5, I, i, ah, ai, a6, a7, n, x int32
	var y, aj, ak, al, a8, a9, ba, e, am, an, bb, bc, bd, ao, ap, aq int32
	var ar, as, z, A, B, C, at, au, av, o, p, aw, ax, D, ay, az int32
	var aA, q int32
	var be, aB int64
	_, _, _, _ = aI, aO, aR, a5
	J = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aD = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == J {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+104387, b)
	a = m.M
a:
	aA = m.G1
	Fn1282(m, aA+81485, 230, aA+2208)
	a = m.M
	q = 0
b:
	m.G0 = b + 80
	return q
j:
	u = 231
	if c != 0 {
		goto t
	}
	G = 0
	z = G
	A = G
	B = G
	C = u
d:
	Fn1265(m, A)
	a = m.M
	Fn1265(m, B)
	a = m.M
	at = m.G1
	Fn1282(m, at+81485, C, at+2208)
	a = m.M
	o = z
	p = 0
u:
	if o == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		q = p
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		q = p
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	if az != 0 {
		q = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = p
	goto b
v:
	aP = m.Env.PyObject_GetAttr(m, j, N)
	a = m.M
	c = aP
	goto j
w:
	if f == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	aJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[44])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if O == 0 {
		goto v
	}
	aL = m.T0[O].(func(*base.Module, int32, int32) int32)(m, j, N)
	a = m.M
	c = aL
	goto j
h:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	j = s
	goto f
i:
	aE = m.G1
	aF = Fn1365(m, l3, l1+l2<<2, b+64, b+60, l2, E, aE+82333)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto w
	}
	if l2 != 0 {
		j = f
		goto f
	}
	if f != 0 {
		j = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 82333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+104387, b+32)
	a = m.M
	goto a
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto i
z:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	o = n
	p = ap
	goto u
t:
	R = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
	if S < 1 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aQ != 20 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[46]))) = U
	h = *(*int32)(unsafe.Add(a, uint32(T+795252+U<<2)+1336))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	aR = m.Env.PyObject_Init(m, h, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	g = h
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
B:
	aT = m.G2
	k = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	d = Fn1393(m, aU, aT+613, aV, g, aW, aX, aY)
	a = m.M
	if d == 0 {
		l = g
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a0)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	if aZ == H {
		goto C
	}
	a1 = m.G1
	a2 = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+43162)
	a = m.M
	z = 0
	A = H
	B = d
	C = u
	goto d
o:
	z = aq
	A = 0
	B = ar
	C = as
	goto d
D:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a8 = m.G5
	if n != a8 {
		e = n
		goto E
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[52])))
	e = ba
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
F:
	an = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = Fn1394(m, b+64, 3, bd+15, ao<<25>>31+int32(uint32(ao)>>2)&7)
	a = m.M
	if ap != 0 {
		goto z
	}
	aq = n
	ar = e
	as = 232
	goto o
c:
	aj = 0
	z = aj
	A = x
	B = aj
	C = y
	goto d
C:
	a4 = m.G5
	a5 = Fn1298(m, d, a4, b+64)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(I)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == I {
		aq = I
		ar = d
		as = u
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[55])))
	n = m.Env.PyUnicode_Join(m, a7, i)
	a = m.M
	if n != 0 {
		goto D
	}
	x = i
	y = u
	goto c
g:
	w = 231
	ae = m.G1
	Fn1282(m, ae+28775, w, ae+2208)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		x = c
		y = w
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		x = c
		y = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = c
	y = w
	goto c
l:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		g = V
		goto A
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		l = W
		goto g
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	l = Y
	goto g
}
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aN, b, i, aO, D, O, c, P, e, Q, aP, aQ, aR, aS, R int32
	var aT, aU, aV, S, aW, aX, T, aY, U, V, W, X, l, Y, Z, aZ int32
	var a0, E, F, aa, ab, a1, u, v, r, G, H, d, ac, ad, s, a2 int32
	var w, a3, ae, af, x, a4, ag, ah, ai, j, I, a5, aj, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, q, n, bi, bj, k, ak, bk int32
	var bl, bm, J, al, am, o, bn, bo, an, bp, bq, ao, ap, aq, ar, as int32
	var p, at, au, av, aw, br, K, bs, L, ax, ay, y, az, aA, z, f int32
	var g, aB, aC, aD, aE, h, A, aF, aG, B, aH, aI, aJ, aK, N, bt int32
	var aL, t, aM int32
	_, _ = aR, aV
	C = 0
	aN = m.G0
	b = aN - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aO != 0 {
		aM = C
		goto t
	}
	D = 0
	if l2 == D {
		h = D
		goto b
	}
	O = 0
	c = m.Env.PyList_New(m, O)
	a = m.M
	if c == O {
		h = D
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto u
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 99464
	aP = m.G35
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, Q+5851, b)
	a = m.M
	z = P
f:
	f = 0
	g = z
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		h = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		h = g
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	N = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == N {
		t = N
		goto c
	}
	aL = m.G1
	Fn1395(m)
	a = m.M
	Fn1282(m, aL+29050, 231, aL+2208)
	a = m.M
	t = N
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1293(m, l0)
	a = m.M
	aM = t
t:
	m.G0 = b + 48
	return aM
u:
	aS = m.G5
	if e == aS {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 14935
		aT = m.G4
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, R+104551, b+16)
		a = m.M
		z = 0
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G10
	aX = m.G1
	if S == aW {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[56])))
	aY = m.G38
	if S != aY {
		goto w
	}
v:
	U = m.Env.PyDict_Size(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		r = e
		G = U
		H = 1
		goto n
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V + W
	r = e
	G = U
	H = W
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r != 0 {
		d = r
		ac = G
		ad = H
		goto o
	}
	z = 0
	goto f
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
x:
	a2 = Fn1387(m, d, ac, b+44, b+40, b+36, ad)
	a = m.M
	switch a2 + 1 {
	case 0:
		f = d
		g = s
		goto a
	case 1:
		goto y
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a3
	if w == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a4
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	if x == ag {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = m.G25
	if I != a5 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj < 1073741824 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	n = j
B:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.Env.PyObject_Repr(m, bj)
	a = m.M
	if k != 0 {
		goto C
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	f = d
	g = ak
	goto a
p:
	d = l
	ac = 0
	ad = X
	goto o
w:
	if T == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	X = 0
	l = m.Env.PyObject_VectorcallMethod(m, T, b+24, int32(-2147483647), X)
	a = m.M
	if l != 0 {
		goto E
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	z = Y
	goto f
d:
	r = u
	G = v
	H = 0
	goto n
D:
	a1 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	u = a1
	v = 0
	goto d
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = m.G32
	if Z == aZ {
		goto p
	}
	a0 = m.G37
	if Z == a0 {
		goto p
	}
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	F = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		u = E
		v = F
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		u = E
		v = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = E
	v = F
	goto d
y:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		t = c
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		t = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = c
	goto c
F:
	f = d
	g = p
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		f = d
		g = s
		goto a
	}
	n = q
	goto B
z:
	a7 = m.G24
	if I != a7 {
		goto G
	}
	a8 = m.G24
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	q = ba
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = a6
	goto e
G:
	bb = m.G23
	if I == bb {
		bc = m.G23
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+44))
		be = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		q = be
		goto e
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[57])))
	bh = m.Env.PyObject_Format(m, j, bg)
	a = m.M
	q = bh
	goto e
C:
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = m.G25
	if bl != bm {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	o = k
I:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ap = 25
	aq = 31
	ar = 2
	as = 7
	p = Fn1394(m, b+24, 3, bp+bq+1, ao<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(ao)>>(uint(ar)%32))&as|(an<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(an)>>(uint(ar)%32))&as))
	a = m.M
	if p == 0 {
		f = d
		g = s
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bs+K<<2))) = p
	y = 0
l:
	if y == 0 {
		goto x
	}
	goto F
H:
	J = m.Env.PyObject_Format(m, k, bk)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	if J == 0 {
		f = d
		g = s
		goto a
	}
	o = J
	goto I
J:
	L = m.Env.PyList_Append(m, c, p)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		y = L
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		y = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = L
	goto l
}
func Fn1512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, c, r, s, t, d, i, u, h, v, w, x, j, k, y, z int32
	var f, l, n, A, B, b, g, C, D, E, F, G, H, I, J, K int32
	var o, p, e int32
	_ = t
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	t = m.Env.PyObject_GetOptionalAttr(m, l0, s, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	i = c + 8
	if l4 != 0 {
		goto b
	}
	u = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	if h != v {
		goto g
	}
	j = 24
h:
	k = *(*int32)(unsafe.Add(a, uint32(d+j)))
	if k == 0 {
		goto b
	}
	y = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, -2147483646, 0)
	a = m.M
	f = y
i:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		b = f
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		b = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
c:
	if b != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = c + 16
	return e
e:
	B = m.Env.PyDict_New(m)
	a = m.M
	b = B
	goto c
f:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto e
	}
	e = 0
	goto a
b:
	z = m.Env.PyObject_VectorcallDict(m, d, i, int32(-2147483646), l4)
	a = m.M
	f = z
	goto i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if w&8 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+28))
	j = x
	goto h
j:
	g = 0
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	E = m.Env.PyObject_SetItem(m, b, D, l5)
	a = m.M
	if E < g {
		goto d
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[60])))
	H = m.Env.PyObject_SetItem(m, b, G, l3)
	a = m.M
	if H < 0 {
		goto d
	}
	if l6 != 0 {
		goto k
	}
	e = b
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
k:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	K = m.Env.PyObject_SetItem(m, b, J, l6)
	a = m.M
	if K <= -1 {
		goto d
	}
	e = b
	goto a
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, v, I, w, J, az, aA, x, K, y, L int32
	var p, aB, aC, aD, aE, aF, N, z, A, O, aG, P, Q, B, i, j int32
	var aH, aI, aJ, aK, R, k, d, f, aL, aM, aN, S, T, U, q, C int32
	var aO, aP, aQ, V, W, aR, aS, c, X, Y, Z, aT, aU, e, aa, D int32
	var ab, ac, ad, aV, ae, af, aW, ag, aX, aY, ah, ai, aj, ak, al, aZ int32
	var E, r, am, an, F, g, ao, ap, h, aq, ar, l, s, a0, a1, a2 int32
	var t, as, at, u, au, av, aw, n int32
	var a3 int64
	_, _ = aD, a2
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a3 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 6759
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+104387, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2077(m, aw+6706, 20, aw+2055)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 6759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21106
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+104387, b+32)
	a = m.M
	goto b
t:
	l = i + 2
	goto a
u:
	l = i + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+40175)
	a = m.M
l:
	an = m.G1
	Fn2077(m, an+6706, 21, an+2055)
	a = m.M
	F = 0
	if d == F {
		h = F
		goto h
	}
	g = F
f:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		h = g
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		h = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
h:
	if k == 0 {
		n = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		n = h
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = h
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	O = N
x:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if aG == 0 {
		l = z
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
	i = B
	j = b + 56 + B<<2
y:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH == 0 {
		l = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aI != 0 {
		goto z
	}
	l = i + 1
	goto a
q:
	aE = m.G1
	aF = Fn2118(m, l3, H, b+64, b+56, l2, o, aE+6759)
	a = m.M
	if aF < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	az = m.G1
	aA = Fn2118(m, l3, H, b+64, b+56, l2, o, az+6759)
	a = m.M
	if aA < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aK == 0 {
		goto u
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
		goto y
	}
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	T = b + 68
	U = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	if C != aO {
		goto F
	}
	V = 24
G:
	W = *(*int32)(unsafe.Add(a, uint32(q+V)))
	if W == 0 {
		goto n
	}
	aR = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, T, -2147483646, 0)
	a = m.M
	c = aR
H:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto i
	}
	D = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ac = D
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto l
	}
	aV = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[69])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ag == 0 {
		goto K
	}
	aX = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, d, ae, af)
	a = m.M
	ah = aX
L:
	ai = 0
	if ah < ai {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj <= 1073741823 {
		goto N
	}
	g = e
	goto f
n:
	aS = m.Env.PyObject_VectorcallDict(m, q, T, int32(-2147483646), int32(0))
	a = m.M
	c = aS
	goto H
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aP&8 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	V = aQ
	goto G
K:
	aY = m.Env.PyObject_SetAttr(m, d, ae, af)
	a = m.M
	ah = aY
	goto L
p:
	if 1073741823 < E {
		g = r
		goto f
	}
	am = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = r
	goto f
M:
	al = m.G1
	Fn2077(m, al+6706, 22, al+2055)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aZ
	r = ai
	goto p
N:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	E = ak
	r = e
	goto p
}
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, F, az, n, G, w, H, x, I, aA, aB, y, J, z, K int32
	var o, aC, aD, aE, aF, aG, L, A, B, N, aH, O, P, C, f, g int32
	var aI, aJ, aK, aL, Q, e, R, aM, aN, aO, D, E, S, T, U, V int32
	var W, i, h, X, c, Y, Z, aa, ab, aP, aQ, aR, aS, aT, aU, aV int32
	var p, ac, ad, ae, aW, q, af, ag, ah, d, ai, aX, aY, aZ, aj, ak int32
	var al, am, an, ao, j, r, ap, aq, s, ar, as, k, t, a0, a1, a2 int32
	var u, at, au, v, av, aw, ax, l int32
	var a3 int64
	_, _ = aE, a2
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 95709
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+104387, b)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	ax = m.G1
	Fn2460(m, ax+95645, 725, ax+2690)
	a = m.M
	l = 0
f:
	m.G0 = b + 80
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 95709
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+104387, b+32)
	a = m.M
	goto d
u:
	k = f + 2
	goto a
v:
	k = f + 3
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G22
	if aN == aO {
		goto x
	}
	W = b + 60
	i = e
	h = 0
	X = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = Fn2447(m, i, W, X)
	a = m.M
	if h == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if c == 0 {
		goto b
	}
	aP = m.G5
	if c != aP {
		goto z
	}
	aQ = m.G1
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+49899)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto b
	}
	an = c
A:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b:
	ao = m.G1
	Fn2460(m, ao+95645, 725, ao+2690)
	a = m.M
	j = 0
B:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = j
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		l = j
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		l = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto f
o:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
D:
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if aH == 0 {
		k = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto D
	}
	C = O
C:
	if uint32(l2+1) < 3 {
		goto g
	}
	f = C
	g = b + 72 + C<<2
E:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto F
	}
	k = f + 1
	goto a
r:
	aF = m.G1
	aG = Fn2662(m, l3, G, b+56, b+72, l2, n, aF+95709)
	a = m.M
	if aG < 0 {
		goto d
	}
	goto o
k:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto g
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aA = m.G1
	aB = Fn2662(m, l3, G, b+56, b+72, l2, n, aA+95709)
	a = m.M
	if aB < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
F:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto v
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto E
	}
	goto g
x:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	W = b + 56
	i = D
	h = E
	X = 2
	goto y
z:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G10
	if aT != aU {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV != 1 {
		goto N
	}
	d = c
c:
	ai = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[72])))
	aY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[73])))
	aZ = m.Env.PyDict_SetItem(m, d, aX, aY)
	a = m.M
	if -1 < aZ {
		j = d
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto b
	}
	an = d
	goto A
q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = ah
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	aW = m.G10
	q = Fn2447(m, aW, b+60, -2147483647)
	a = m.M
	if q == ae {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		d = q
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		d = q
		goto c
	}
	ah = q
	goto q
N:
	p = m.Env.PyDict_Copy(m, c)
	a = m.M
	if p == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ah = p
		goto q
	}
	d = p
	goto c
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, I, az, o, J, w, K, x, L, y, aA, aB, z, N, A int32
	var O, p, aC, aD, aE, B, aF, aG, P, C, D, Q, aH, R, S, E int32
	var h, i, aI, aJ, aK, aL, T, aM, U, e, j, aN, V, aO, aP, d int32
	var W, X, aQ, aR, c, Y, F, Z, aa, ab, aS, aT, aU, aV, ac, ad int32
	var ae, af, ag, ah, ai, aj, aW, aX, aY, aZ, q, G, r, a0, a1, k int32
	var H, ak, al, f, am, s, an, ao, g, ap, aq, ar, as, l, t, a2 int32
	var a3, a4, u, at, au, v, av, aw, ax, n int32
	var a5 int64
	_, _ = aE, a4
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a5 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+104387, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ax = m.G1
	Fn3304(m, ax+80244, 282, ax+2006)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+104387, b+32)
	a = m.M
	goto c
v:
	l = h + 2
	goto b
w:
	l = h + 3
	goto b
f:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[76])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if V == 0 {
		goto x
	}
	aO = m.T0[V].(func(*base.Module, int32, int32) int32)(m, j, U)
	a = m.M
	d = aO
y:
	if d == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto h
	}
	F = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		aa = F
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
A:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if c == 0 {
		goto l
	}
	aS = m.G12
	if c == aS {
		goto m
	}
	aT = m.G11
	if c == aT {
		goto m
	}
	aU = m.G5
	if c != aU {
		goto B
	}
m:
	aV = m.G12
	ae = base.B2i32(c == aV)
C:
	if ae == 0 {
		goto n
	}
	af = m.Env.PySequence_Contains(m, c, e)
	a = m.M
	if 0 <= af {
		goto D
	}
	f = 285
a:
	am = m.G1
	Fn3304(m, am+80244, f, am+2006)
	a = m.M
	s = 0
E:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		g = s
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		g = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = s
i:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if e == 0 {
		n = g
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		n = g
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = g
	goto e
p:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
G:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		l = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto G
	}
	E = R
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = E
	i = b + 72 + E<<2
H:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == 0 {
		l = h
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aJ != 0 {
		goto I
	}
	l = h + 1
	goto b
s:
	B = 0
	aF = m.G1
	aG = Fn3405(m, l3, J, b+56, B, b+72, l2, o, aF+80589, B)
	a = m.M
	if aG < B {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aA = m.G1
	aB = Fn3405(m, l3, J, b+56, y, b+72, l2, o, aA+80589, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aK == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aL == 0 {
		goto w
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto H
	}
	goto f
x:
	aP = m.Env.PyObject_GetAttr(m, j, U)
	a = m.M
	d = aP
	goto y
l:
	ad = m.G1
	Fn3304(m, ad+80244, 284, ad+2006)
	a = m.M
	g = 0
	goto i
B:
	ac = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ac {
		ae = ac
		goto C
	}
	f = 285
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	r = 287
	a0 = m.G4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = Fn3295(m, a1, b+60, -2147483647, G)
	a = m.M
	if k == G {
		f = r
		goto a
	}
	H = 0
	Fn3337(m, k, H, H, H)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		f = r
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = r
	goto a
D:
	if af != 1 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ai == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto q
	}
	aW = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	q = aW
r:
	if q != 0 {
		s = q
		goto E
	}
	f = 286
	goto a
q:
	if ah == 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aX != 0 {
		aY = Fn3440(m, c, e)
		a = m.M
		q = aY
		goto r
	}
N:
	aZ = Fn3441(m, c, e)
	a = m.M
	q = aZ
	goto r
}
func Fn4183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, at, b, au, w, x, D, y, av, aw, i, q, ax, ay, az, r int32
	var E, g, F, G, aA, aB, c, H, I, aC, aD, aE, aF, s, aG, aH int32
	var aI, J, K, L, N, j, O, P, aJ, z, aK, l, Q, R, aL, aM int32
	var aN, S, d, aO, T, aP, U, aQ, aR, h, t, V, aS, aT, A, B int32
	var W, X, Y, Z, n, aa, k, ab, e, ac, ad, ae, af, aU, aV, aW int32
	var aX, ag, ah, ai, aj, aY, aZ, o, ak, u, al, am, an, ao, ap, f int32
	var v, aq, ar, as, p int32
	var a0 int64
	_, _ = az, aI
	C = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	au = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == C {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 34508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+104387, b)
	a = m.M
c:
	as = m.G1
	Fn4108(m, as+34482, 120, as+1242)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = f
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		p = f
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
a:
	ap = m.G1
	Fn4108(m, ap+34482, 125, ap+1242)
	a = m.M
	f = 0
	goto b
i:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto a
w:
	if 1073741823 < t {
		goto a
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto a
	}
	ao = d
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am == 0 {
		ao = u
		goto i
	}
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto x
	}
	if 1073741823 < j {
		goto l
	}
	O = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[81])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[82])))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, z, aK)
	a = m.M
	if l == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		d = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	d = l
m:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[83])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if U == 0 {
		goto z
	}
	aQ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	h = aQ
A:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto w
	}
	if 1073741823 < t {
		goto n
	}
	V = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = m.G22
	if aS == aT {
		goto B
	}
	n = h
	aa = b + 60
	k = 0
	ab = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = Fn4101(m, n, aa, ab)
	a = m.M
	if k == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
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
	if e == 0 {
		goto a
	}
	aU = m.G12
	if e == aU {
		goto p
	}
	aV = m.G11
	if e == aV {
		goto p
	}
	aW = m.G5
	if e != aW {
		goto D
	}
p:
	aX = m.G12
	ah = base.B2i32(e == aX)
E:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aY = m.G12
	aZ = m.G11
	if ah != 0 {
		goto F
	}
	o = aY
G:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	f = o
	goto b
H:
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L < 0 {
		u = c
		goto j
	}
	N = L
	goto k
I:
	if i == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
J:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto r
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	aC = m.G12
	if c == aC {
		goto s
	}
	aD = m.G11
	if c == aD {
		goto s
	}
	aE = m.G5
	if c != aE {
		goto H
	}
s:
	aF = m.G12
	N = base.B2i32(c == aF)
	goto k
g:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	g = r
	goto f
h:
	y = 0
	av = m.G1
	aw = Fn4159(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, av+34508, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < y {
		goto I
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 34508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+104387, b+32)
	a = m.M
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
x:
	if 1073741823 < j {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto M
	}
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, R, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	S = Fn4110(m, z)
	a = m.M
	if S != 0 {
		d = S
		goto m
	}
	goto a
z:
	aR = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	h = aR
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
N:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
O:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	n = A
	aa = b + 56
	k = B
	ab = 2
	goto C
D:
	ag = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ag < 0 {
		u = e
		goto j
	}
	ah = ag
	goto E
F:
	o = aZ
	goto G
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, az, b, c, aA, w, x, A, aB, aC, i, r, aD, aE, aF, s int32
	var B, d, C, e, t, aG, aH, aI, D, E, F, G, H, aJ, I, f int32
	var g, aK, y, J, aL, k, z, K, aM, j, L, N, O, P, aN, aO int32
	var aP, Q, R, aQ, aR, aS, l, n, S, T, U, V, h, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, aT, aU, u, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, o, v, as, at, au, av, aw, ax, ay, p int32
	var aV int64
	_, _ = aF, aI
	q = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == q {
		p = q
		goto d
	}
	aA = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 50181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104795
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, t+104387, b)
	a = m.M
a:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ay = m.G1
	Fn4108(m, ay+50155, 142, ay+1242)
	a = m.M
	p = q
d:
	m.G0 = b + 80
	return p
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		p = o
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	goto d
b:
	ar = m.G1
	Fn4108(m, ar+50155, 143, ar+1242)
	a = m.M
	o = 0
	goto e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if g == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if f == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if u == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		o = ao
		goto e
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	o = aq
	goto e
c:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto u
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if e == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if h == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = m.Env.PyDict_Size(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
z:
	aJ = m.Env.PyDict_Size(m, c)
	a = m.M
	if G != aJ {
		Q = F
		R = 0
		goto A
	}
	I = 0
	f = I
	g = I
B:
	aK = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if aK == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		k = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = aL
C:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		j = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = aM
D:
	if g == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aN = m.G5
	if j == aN {
		goto E
	}
	aO = m.Env.PyDict_SetItem(m, e, k, j)
	a = m.M
	if aO != 0 {
		l = j
		n = k
		goto F
	}
E:
	aP = m.Env.PyDict_Size(m, c)
	a = m.M
	if G == aP {
		f = j
		g = k
		goto B
	}
	Q = j
	R = k
A:
	aQ = m.G1
	aR = m.G6
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+38454)
	a = m.M
	l = Q
	n = R
F:
	if n == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		h = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		h = c
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = c
	goto c
G:
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
H:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	h = 0
	goto c
n:
	if l2 != 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto m
o:
	aB = m.G1
	aC = Fn4159(m, l3, l1+l2<<2, b+64, c, b+60, l2, w, aB+50181, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC < 0 {
		goto G
	}
	if l2 != 0 {
		d = i
		goto m
	}
	if i != 0 {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 50181
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104795
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+104387, b+32)
	a = m.M
	goto a
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto o
}
func Fn4355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, g, H, aK, z, aL, n, I, J, aM, aN, aO, K, d, aP, L int32
	var aQ, N, aR, aS, f, O, P, Q, R, S, aT, T, aU, U, aV, aW int32
	var h, aX, aY, V, W, X, aZ, a0, i, a1, a2, o, Y, Z, A, aa int32
	var ab, ac, a3, ad, ae, a4, B, a5, p, af, ag, a6, a7, a8, ah, a9 int32
	var ba, c, bb, bc, q, ai, aj, C, ak, al, am, D, bd, be, r, t int32
	var an, E, ao, ap, aq, ar, as, e, bf, bg, F, G, at, au, av, aw int32
	var s, j, ax, ay, az, aA, aB, aC, aD, u, v, aE, aF, w, x, aG int32
	var aH, k, l, b, aI, y int32
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[86])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aK, z, aL)
	a = m.M
	if n == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	d = n
e:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[88])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if N == 0 {
		goto r
	}
	aR = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	f = aR
s:
	if f != 0 {
		goto t
	}
	w = 144
	x = d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		b = w
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		b = w
		goto a
	}
	k = w
	l = x
b:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = k
a:
	aI = m.G1
	Fn4242(m, aI+30547, b, aI+919)
	a = m.M
	y = 0
c:
	m.G0 = g + 16
	return y
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto f
	}
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, J, aN)
	a = m.M
	if aO != 0 {
		goto v
	}
	b = 144
	goto a
f:
	K = Fn4249(m, z)
	a = m.M
	if K != 0 {
		d = K
		goto e
	}
	b = 144
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
r:
	aS = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	f = aS
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	Q = m.Env.PyObject_IsInstance(m, l1, f)
	a = m.M
	if Q != -1 {
		goto w
	}
	u = 144
	v = f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		b = u
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF == 0 {
		k = u
		l = v
		goto b
	}
	b = u
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if Q == 0 {
		goto y
	}
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[91])))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto z
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, T)
	a = m.M
	h = aV
A:
	if h != 0 {
		goto B
	}
	b = 145
	goto a
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if ad&268435456 == 0 {
		goto C
	}
	ae = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[92])))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, B, a5)
	a = m.M
	if p == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	e = p
i:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G22
	if bf == bg {
		goto E
	}
	s = e
	j = 0
	ax = g + 12
	ay = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	az = Fn4239(m, s, ax, ay)
	a = m.M
	if j == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if az != 0 {
		y = az
		goto c
	}
	b = 150
	goto a
z:
	aW = m.Env.PyObject_GetAttr(m, l1, T)
	a = m.M
	h = aW
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if aY&268435456 == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		y = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	y = l1
	goto c
G:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[89])))
	i = Fn4238(m, a0)
	a = m.M
	if i == 0 {
		b = 148
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[93])))
	o = Fn4276(m, i, a2)
	a = m.M
	if o == 0 {
		u = 148
		v = i
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	A = 0
	Fn4275(m, o, A, A, A)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aa <= 1073741823) {
		b = 148
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = 148
	if ab == 0 {
		k = ac
		l = o
		goto b
	}
	b = ac
	goto a
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[89])))
	c = Fn4238(m, ba)
	a = m.M
	if ad&134217728 == 0 {
		goto H
	}
	if c != 0 {
		goto I
	}
	b = 152
	goto a
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto m
	}
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 != 0 {
		goto J
	}
	b = 150
	goto a
m:
	ah = Fn4249(m, B)
	a = m.M
	if ah != 0 {
		e = ah
		goto i
	}
	b = 150
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
H:
	D = 154
	if c == 0 {
		b = D
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[90])))
	r = Fn4276(m, c, be)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto K
	}
	if 1073741823 < t {
		goto n
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	E = 0
	Fn4275(m, r, E, E, E)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		b = D
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	aq = 154
	if ap == 0 {
		k = aq
		l = r
		goto b
	}
	b = aq
	goto a
I:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[93])))
	q = Fn4276(m, c, bc)
	a = m.M
	if q == 0 {
		w = 152
		x = c
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	C = 0
	Fn4275(m, q, C, C, C)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ak <= 1073741823) {
		b = 152
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	am = 152
	if al == 0 {
		k = am
		l = q
		goto b
	}
	b = am
	goto a
K:
	if 1073741823 < t {
		b = D
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 154
	if ar != 0 {
		b = as
		goto a
	}
	k = as
	l = c
	goto b
E:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
L:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
M:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	s = F
	j = G
	ax = g + 8
	ay = 2
	goto F
}
func Fn4356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, g, H, aK, z, aL, n, I, J, aM, aN, aO, K, d, aP, L int32
	var aQ, N, aR, aS, f, O, P, Q, R, S, aT, T, aU, U, aV, aW int32
	var h, aX, aY, V, W, X, aZ, a0, i, a1, a2, o, Y, Z, A, aa int32
	var ab, ac, a3, ad, ae, a4, B, a5, p, af, ag, a6, a7, a8, ah, a9 int32
	var ba, c, bb, bc, q, ai, aj, C, ak, al, am, D, bd, be, r, t int32
	var an, E, ao, ap, aq, ar, as, e, bf, bg, F, G, at, au, av, aw int32
	var s, j, ax, ay, az, aA, aB, aC, aD, u, v, aE, aF, w, x, aG int32
	var aH, k, l, b, aI, y int32
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[86])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aK, z, aL)
	a = m.M
	if n == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	d = n
e:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[88])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if N == 0 {
		goto r
	}
	aR = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	f = aR
s:
	if f != 0 {
		goto t
	}
	w = 158
	x = d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		b = w
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		b = w
		goto a
	}
	k = w
	l = x
b:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = k
a:
	aI = m.G1
	Fn4242(m, aI+30436, b, aI+919)
	a = m.M
	y = 0
c:
	m.G0 = g + 16
	return y
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto f
	}
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, J, aN)
	a = m.M
	if aO != 0 {
		goto v
	}
	b = 158
	goto a
f:
	K = Fn4249(m, z)
	a = m.M
	if K != 0 {
		d = K
		goto e
	}
	b = 158
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
r:
	aS = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	f = aS
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	Q = m.Env.PyObject_IsInstance(m, l1, f)
	a = m.M
	if Q != -1 {
		goto w
	}
	u = 158
	v = f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		b = u
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF == 0 {
		k = u
		l = v
		goto b
	}
	b = u
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if Q == 0 {
		goto y
	}
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[91])))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto z
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, T)
	a = m.M
	h = aV
A:
	if h != 0 {
		goto B
	}
	b = 159
	goto a
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if ad&134217728 == 0 {
		goto C
	}
	ae = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[92])))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, B, a5)
	a = m.M
	if p == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	e = p
i:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G22
	if bf == bg {
		goto E
	}
	s = e
	j = 0
	ax = g + 12
	ay = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	az = Fn4239(m, s, ax, ay)
	a = m.M
	if j == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if az != 0 {
		y = az
		goto c
	}
	b = 164
	goto a
z:
	aW = m.Env.PyObject_GetAttr(m, l1, T)
	a = m.M
	h = aW
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if aY&134217728 == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		y = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	y = l1
	goto c
G:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[89])))
	i = Fn4238(m, a0)
	a = m.M
	if i == 0 {
		b = 162
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[94])))
	o = Fn4276(m, i, a2)
	a = m.M
	if o == 0 {
		u = 162
		v = i
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	A = 0
	Fn4275(m, o, A, A, A)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aa <= 1073741823) {
		b = 162
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = 162
	if ab == 0 {
		k = ac
		l = o
		goto b
	}
	b = ac
	goto a
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[89])))
	c = Fn4238(m, ba)
	a = m.M
	if ad&268435456 == 0 {
		goto H
	}
	if c != 0 {
		goto I
	}
	b = 166
	goto a
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto m
	}
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 != 0 {
		goto J
	}
	b = 164
	goto a
m:
	ah = Fn4249(m, B)
	a = m.M
	if ah != 0 {
		e = ah
		goto i
	}
	b = 164
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
H:
	D = 168
	if c == 0 {
		b = D
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[90])))
	r = Fn4276(m, c, be)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto K
	}
	if 1073741823 < t {
		goto n
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	E = 0
	Fn4275(m, r, E, E, E)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		b = D
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	aq = 168
	if ap == 0 {
		k = aq
		l = r
		goto b
	}
	b = aq
	goto a
I:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[94])))
	q = Fn4276(m, c, bc)
	a = m.M
	if q == 0 {
		w = 166
		x = c
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	C = 0
	Fn4275(m, q, C, C, C)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ak <= 1073741823) {
		b = 166
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	am = 166
	if al == 0 {
		k = am
		l = q
		goto b
	}
	b = am
	goto a
K:
	if 1073741823 < t {
		b = D
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 168
	if ar != 0 {
		b = as
		goto a
	}
	k = as
	l = c
	goto b
E:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
L:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
M:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	s = F
	j = G
	ax = g + 8
	ay = 2
	goto F
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn4675(m, aw+88640, 101, aw+1805)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+104387, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[100])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn4803(m, l3, L, b+64, b+80, l2, j, aD+89259)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn4803(m, l3, L, b+64, b+80, l2, j, ay+89259)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn4675(m, ah+88640, 105, ah+1805)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn4675(m, ag+88640, 106, ag+1805)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, c, aq, x, y, E, z, ar, as, j, p, at, au, av, q int32
	var F, b, aw, G, ax, H, ay, r, az, aA, aB, I, J, aC, k, K int32
	var L, aD, N, O, P, aE, Q, aF, R, aG, aH, l, aI, S, T, aJ int32
	var aK, s, aL, t, aM, aN, e, U, aO, aP, aQ, aR, V, W, X, Y int32
	var aS, A, Z, aT, aU, aa, ab, ac, aV, aW, n, u, aX, aY, ad, ae int32
	var aZ, v, a0, w, a1, a2, B, a3, a4, g, a5, af, a6, ag, a7, a8 int32
	var o, ah, ai, h, i, aj, ak, al, d, f, am, an, ao, C int32
	var a9 int64
	_, _ = av, aB
	D = 0
	ap = m.G0
	c = ap - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	aq = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	if l3 == D {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 53112
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+104387, c)
	a = m.M
c:
	ao = m.G1
	Fn5078(m, ao+53086, 875, ao+1639)
	a = m.M
	C = 0
g:
	m.G0 = c + 80
	return C
h:
	if k != 0 {
		goto q
	}
	h = 0
	i = 878
b:
	Fn5034(m, h)
	a = m.M
	aj = m.G1
	Fn5078(m, aj+53086, i, aj+1639)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == ak {
		C = 0
		goto g
	}
	d = al
	f = ak
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	C = f
	goto g
r:
	aC = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	k = aC
	goto h
s:
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto r
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	k = ay
	goto h
e:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto d
f:
	z = 0
	ar = m.G1
	as = Fn5203(m, l3, l1+l2<<2, c+64, z, c+76, l2, x, ar+53112, z)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if as < z {
		goto s
	}
	if l2 != 0 {
		b = j
		goto d
	}
	if j != 0 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 53112
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+104387, c+32)
	a = m.M
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = m.G5
	if k != aD {
		goto v
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		d = b
		f = N
		goto a
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	d = b
	f = P
	goto a
v:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[102])))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if R == 0 {
		goto w
	}
	aG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	l = aG
x:
	if l != 0 {
		goto y
	}
	h = 0
	i = 880
	goto b
w:
	aH = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	l = aH
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aJ = m.G46
	aK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[102])))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if aI != aJ {
		goto z
	}
	if t == 0 {
		goto A
	}
	aM = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	e = aM
B:
	U = 881
	if e != 0 {
		goto C
	}
	h = 0
	i = U
	goto b
z:
	if t == 0 {
		goto D
	}
	aV = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	n = aV
E:
	u = 882
	if n != 0 {
		goto F
	}
	h = 0
	i = u
	goto b
A:
	aN = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	e = aN
	goto B
C:
	aO = m.G12
	if e == aO {
		goto l
	}
	aP = m.G11
	if e == aP {
		goto l
	}
	aQ = m.G5
	if e != aQ {
		goto G
	}
l:
	aR = m.G12
	W = base.B2i32(e == aR)
H:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if W == 0 {
		goto I
	}
	aS = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[102])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		d = b
		f = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[102])))
	d = b
	f = aU
	goto a
G:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if V < 0 {
		h = e
		i = U
		goto b
	}
	W = V
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = b
		f = aa
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = b
	f = ac
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	n = aW
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aZ = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[102])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aY&268435456 == 0 {
		goto J
	}
	if w == 0 {
		goto K
	}
	a1 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	B = a1
L:
	if B != 0 {
		d = b
		f = B
		goto a
	}
	h = 0
	i = u
	goto b
J:
	if w == 0 {
		goto M
	}
	a3 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	g = a3
N:
	if g != 0 {
		goto O
	}
	h = 0
	i = u
	goto b
K:
	a2 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	B = a2
	goto L
M:
	a4 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	g = a4
	goto N
O:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[103])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto P
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	o = a7
Q:
	if o == 0 {
		h = g
		i = u
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		d = b
		f = o
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		d = b
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	f = o
	goto a
P:
	a8 = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	o = a8
	goto Q
}
func Fn5286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, c, aq, x, y, E, z, ar, as, j, p, at, au, av, q int32
	var F, b, aw, G, ax, H, ay, r, az, aA, aB, I, J, aC, k, K int32
	var L, aD, N, O, P, aE, Q, aF, R, aG, aH, l, aI, S, T, aJ int32
	var aK, s, aL, t, aM, aN, e, U, aO, aP, aQ, aR, V, W, X, Y int32
	var aS, A, Z, aT, aU, aa, ab, ac, aV, aW, n, u, aX, aY, ad, ae int32
	var aZ, v, a0, w, a1, a2, B, a3, a4, g, a5, af, a6, ag, a7, a8 int32
	var o, ah, ai, h, i, aj, ak, al, d, f, am, an, ao, C int32
	var a9 int64
	_, _ = av, aB
	D = 0
	ap = m.G0
	c = ap - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	aq = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	if l3 == D {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 53112
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 104795
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+104387, c)
	a = m.M
c:
	ao = m.G1
	Fn5078(m, ao+53032, 1778, ao+1639)
	a = m.M
	C = 0
g:
	m.G0 = c + 80
	return C
h:
	if k != 0 {
		goto q
	}
	h = 0
	i = 1781
b:
	Fn5034(m, h)
	a = m.M
	aj = m.G1
	Fn5078(m, aj+53032, i, aj+1639)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == ak {
		C = 0
		goto g
	}
	d = al
	f = ak
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	C = f
	goto g
r:
	aC = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	k = aC
	goto h
s:
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto r
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	k = ay
	goto h
e:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto d
f:
	z = 0
	ar = m.G1
	as = Fn5203(m, l3, l1+l2<<2, c+64, z, c+76, l2, x, ar+53112, z)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if as < z {
		goto s
	}
	if l2 != 0 {
		b = j
		goto d
	}
	if j != 0 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 53112
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 104795
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+104387, c+32)
	a = m.M
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = m.G5
	if k != aD {
		goto v
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		d = b
		f = N
		goto a
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	d = b
	f = P
	goto a
v:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[102])))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if R == 0 {
		goto w
	}
	aG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	l = aG
x:
	if l != 0 {
		goto y
	}
	h = 0
	i = 1783
	goto b
w:
	aH = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	l = aH
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aJ = m.G46
	aK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[102])))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if aI != aJ {
		goto z
	}
	if t == 0 {
		goto A
	}
	aM = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	e = aM
B:
	U = 1784
	if e != 0 {
		goto C
	}
	h = 0
	i = U
	goto b
z:
	if t == 0 {
		goto D
	}
	aV = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	n = aV
E:
	u = 1785
	if n != 0 {
		goto F
	}
	h = 0
	i = u
	goto b
A:
	aN = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	e = aN
	goto B
C:
	aO = m.G12
	if e == aO {
		goto l
	}
	aP = m.G11
	if e == aP {
		goto l
	}
	aQ = m.G5
	if e != aQ {
		goto G
	}
l:
	aR = m.G12
	W = base.B2i32(e == aR)
H:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if W == 0 {
		goto I
	}
	aS = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[102])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		d = b
		f = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[102])))
	d = b
	f = aU
	goto a
G:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if V < 0 {
		h = e
		i = U
		goto b
	}
	W = V
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = b
		f = aa
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = b
	f = ac
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	n = aW
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aZ = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[102])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aY&268435456 == 0 {
		goto J
	}
	if w == 0 {
		goto K
	}
	a1 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	B = a1
L:
	if B != 0 {
		d = b
		f = B
		goto a
	}
	h = 0
	i = u
	goto b
J:
	if w == 0 {
		goto M
	}
	a3 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	g = a3
N:
	if g != 0 {
		goto O
	}
	h = 0
	i = u
	goto b
K:
	a2 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	B = a2
	goto L
M:
	a4 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	g = a4
	goto N
O:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[103])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto P
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	o = a7
Q:
	if o == 0 {
		h = g
		i = u
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		d = b
		f = o
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		d = b
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	f = o
	goto a
P:
	a8 = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	o = a8
	goto Q
}
func Fn5292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, Y, b, d, q, j, f, Z, aa, ab, ac, r, ad, ae, af, ag int32
	var s, ah, ai, aj, ak, t, al, am, an, ao, u, ap, aq, ar, as, v int32
	var at, au, av, aw, w, ax, ay, az, aA, x, aB, aC, aD, aE, y, aF int32
	var aG, aH, aI, z, aJ, aK, aL, aM, A, aN, aO, aP, k, B, aQ, c int32
	var aR, C, aS, D, aT, E, aU, F, aV, G, aW, H, aX, I, aY, J int32
	var aZ, a0, a1, K, a2, a3, l, L, N, g, a4, a5, a6, O, n, h int32
	var P, Q, R, S, a7, T, a8, o, i, U, V, a9, W, X int32
	var e, ba, bb, bc, bd, be, bf int64
	_ = a6
	p = 0
	Y = m.G0
	b = Y - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	d = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == p {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto d
	}
	if j == 0 {
		goto c
	}
	if l2 != 0 {
		goto e
	}
	f = 0
	Z = m.G1
	aa = Fn5203(m, l3, l1+l2<<2, b+32, f, b+80, f, j, Z+56185, f)
	a = m.M
	if aa < f {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		goto j
	}
	ac = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < r {
		goto k
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = r + 1
k:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af != 0 {
		goto l
	}
	ag = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < s {
		goto m
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = s + 1
m:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj != 0 {
		goto n
	}
	ak = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < t {
		goto o
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = t + 1
o:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an != 0 {
		goto p
	}
	ao = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < u {
		goto q
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = u + 1
q:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar != 0 {
		goto r
	}
	as = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < v {
		goto s
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = v + 1
s:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av != 0 {
		goto t
	}
	aw = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < w {
		goto u
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = w + 1
u:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az != 0 {
		goto v
	}
	aA = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < x {
		goto w
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = x + 1
w:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD != 0 {
		goto x
	}
	aE = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < y {
		goto y
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = y + 1
y:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH != 0 {
		goto z
	}
	aI = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < z {
		goto A
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z + 1
A:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL != 0 {
		goto B
	}
	aM = m.G12
	A = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < A {
		goto C
	}
	aN = m.G12
	*(*int32)(unsafe.Add(a, uint32(aN))) = A + 1
C:
	aO = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+8))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
f:
	a7 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < T {
		goto E
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = T + 1
E:
	o = 0
F:
	i = *(*int32)(unsafe.Add(a, uint32(b+80+o)))
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	a9 = m.G5
	W = o + 4
	if W != 44 {
		o = W
		goto F
	}
	X = a9
G:
	m.G0 = b + 128
	return X
g:
	n = O
H:
	h = *(*int32)(unsafe.Add(a, uint32(b+80+n)))
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	R = n + 4
	if R != 44 {
		n = R
		goto H
	}
	S = m.G1
	Fn5078(m, S+56169, 1848, S+1639)
	a = m.M
	X = 0
	goto G
d:
	O = 0
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, g+104387, b)
	a = m.M
	O = N
	goto g
c:
	if l2 != 0 {
		goto e
	}
	aQ = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if c < 1073741824 {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
h:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
J:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
K:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
L:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
M:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
N:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
i:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < K {
		goto P
	}
	a2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a2))) = K + 1
P:
	a3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	l = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	goto f
R:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	if 1073741815 < c {
		goto i
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c + 9
	goto i
S:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	if c != 1073741817 {
		goto R
	}
	goto O
T:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if c < 1073741818 {
		goto S
	}
	goto N
U:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if c != 1073741819 {
		goto T
	}
	goto M
V:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	if c < 1073741820 {
		goto U
	}
	goto L
W:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if c != 1073741821 {
		goto V
	}
	goto K
X:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	if c < 1073741822 {
		goto W
	}
	goto J
I:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(C))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if c != 1073741823 {
		goto X
	}
	goto h
	goto h
}
func Fn5434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, E, aC, p, F, w, G, x, H, aD, aE, y, I, z, J int32
	var q, aF, aG, aH, aI, aJ, K, A, B, L, aK, N, O, C, h, i int32
	var aL, aM, aN, aO, P, j, c, Q, aP, R, aQ, S, aR, aS, d, aT int32
	var aU, k, e, T, U, V, W, aV, X, D, aW, Y, f, l, Z, n int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, g, an, ao int32
	var ap, aq, ar, r, as, at, au, av, o, s, aX, aY, aZ, t, aw, ax int32
	var u, ay, az, aA, v int32
	var a0 int64
	_, _ = aH, aZ
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 29443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+104387, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aA = m.G1
	Fn5325(m, aA+29211, 85, aA+878)
	a = m.M
	v = 0
h:
	m.G0 = b + 80
	return v
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 29443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21106
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+104387, b+32)
	a = m.M
	goto d
v:
	o = h + 2
	goto a
w:
	o = h + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	aP = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[112])))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if S == 0 {
		goto y
	}
	aR = m.T0[S].(func(*base.Module, int32, int32) int32)(m, j, R)
	a = m.M
	d = aR
z:
	if d == 0 {
		g = c
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G22
	if aT != aU {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
C:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
	if X == 0 {
		goto D
	}
	f = X
	l = k
	Z = b + 56
	n = e
	aa = 1
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
F:
	ac = m.Env.PyObject_Vectorcall(m, l, Z, aa, f)
	a = m.M
	if n == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if ac == 0 {
		goto c
	}
	r = ac
G:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		v = r
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		v = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = r
	goto h
q:
	K = (2 - l2) & 3
	if K == 0 {
		C = l2
		goto H
	}
	A = l2
	B = b + 72 + l2<<2
	L = K
I:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if aK == 0 {
		o = A
		goto a
	}
	N = A + 1
	O = L + -1
	if O != 0 {
		A = N
		B = B + 4
		L = O
		goto I
	}
	C = N
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = C
	i = b + 72 + C<<2
J:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		o = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto K
	}
	o = h + 1
	goto a
s:
	aI = m.G1
	aJ = Fn5429(m, l3, F, b+56, b+72, l2, p, aI+29443)
	a = m.M
	if aJ < 0 {
		goto d
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aD = m.G1
	aE = Fn5429(m, l3, F, b+56, b+72, l2, p, aD+29443)
	a = m.M
	if aE < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
K:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto w
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto J
	}
	goto f
y:
	aS = m.Env.PyObject_GetAttr(m, j, R)
	a = m.M
	d = aS
	goto z
c:
	ar = m.G1
	Fn5325(m, ar+29211, 87, ar+878)
	a = m.M
	r = 0
	goto G
b:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
P:
	g = c
	goto b
D:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		g = k
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = k
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[113])))
	if Y == D {
		goto P
	}
	f = Y
	l = c
	Z = b + 60
	n = D
	aa = -2147483648
	goto E
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, C, ay, l, D, u, E, v, F, az, aA, w, G, x, H int32
	var n, aB, aC, aD, aE, aF, I, y, z, J, aG, K, L, A, f, g int32
	var aH, aI, aJ, aK, N, h, O, P, aL, aM, e, Q, R, aN, S, aO int32
	var T, aP, aQ, c, o, U, aR, V, aS, W, aT, aU, X, aV, aW, aX int32
	var aY, Y, Z, d, aa, ab, ac, ad, aZ, a0, ae, af, B, ag, ah, ai int32
	var aj, ak, al, am, an, i, p, ao, ap, q, aq, ar, j, r, a1, a2 int32
	var a3, s, as, at, t, au, av, aw, k int32
	var a4 int64
	_, _ = aD, a3
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a4 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto k
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 51095
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+104387, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aw = m.G1
	Fn5516(m, aw+51055, 2367, aw+2659)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 51095
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+104387, b+32)
	a = m.M
	goto c
u:
	j = f + 2
	goto b
v:
	j = f + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
w:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto a
	}
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[117])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if T == 0 {
		goto x
	}
	aP = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	c = aP
y:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < o {
		goto n
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[118])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if W == 0 {
		goto A
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+8445)
	a = m.M
	if aU != 0 {
		goto h
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		d = X
		goto o
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto h
	}
	aW = m.G1
	aX = m.G18
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+40250)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	am = c
B:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a:
	an = m.G1
	Fn5516(m, an+51055, 2376, an+2659)
	a = m.M
	i = 0
C:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		k = i
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = i
	goto e
p:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto D
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
E:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG == 0 {
		j = y
		goto b
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto E
	}
	A = K
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 72 + A<<2
F:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		j = f
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto G
	}
	j = f + 1
	goto b
r:
	aE = m.G1
	aF = Fn5653(m, l3, D, b+56, b+72, l2, l, aE+51095)
	a = m.M
	if aF < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	az = m.G1
	aA = Fn5653(m, l3, D, b+56, b+72, l2, l, az+51095)
	a = m.M
	if aA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto l
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto v
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto F
	}
	goto f
x:
	aQ = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	c = aQ
	goto y
z:
	if 1073741823 < o {
		goto a
	}
	aj = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto a
	}
	am = e
	goto B
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
L:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ae = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto j
	}
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		ah = B
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
M:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if ae == 0 {
		goto a
	}
	i = ae
	goto C
A:
	Y = 0
	Z = m.Env.PyObject_Call(m, c, V, Y)
	a = m.M
	if Z == Y {
		goto h
	}
	d = Z
	goto o
}
func Fn5866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aS, b, i, aT, D, Q, c, R, e, S, aU, aV, aW, aX, T int32
	var aY, aZ, a0, U, a1, a2, V, a3, W, X, Y, Z, l, aa, ab, a4 int32
	var a5, E, F, ac, ad, a6, s, t, o, G, H, d, ae, af, u, a7 int32
	var v, a8, ag, ah, w, a9, ai, aj, I, ak, ba, J, bb, p, al, am int32
	var bc, bd, be, an, f, bf, bg, x, K, ao, ap, aq, ar, q, as, at int32
	var au, bh, bi, y, av, aw, ax, ay, az, g, L, aA, bj, aB, bk, N int32
	var bl, O, aC, aD, z, aE, aF, n, j, k, aG, aH, aI, aJ, h, A int32
	var aK, aL, B, aM, aN, aO, aP, P, bm, aQ, r, aR int32
	_, _ = aW, a0
	C = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aT != 0 {
		aR = C
		goto t
	}
	D = 0
	if l2 == D {
		h = D
		goto a
	}
	Q = 0
	c = m.Env.PyList_New(m, Q)
	a = m.M
	if c == Q {
		h = D
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto u
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 99464
	aU = m.G35
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, S+5851, b)
	a = m.M
	n = R
b:
	j = n
	k = 0
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		h = k
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		h = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = k
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	P = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == P {
		r = P
		goto d
	}
	aQ = m.G1
	Fn5667(m)
	a = m.M
	Fn5516(m, aQ+29050, 2987, aQ+2659)
	a = m.M
	r = P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5529(m, l0)
	a = m.M
	aR = r
t:
	m.G0 = b + 48
	return aR
u:
	aX = m.G5
	if e == aX {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 14935
		aY = m.G4
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
		a0 = m.Env.PyErr_Format(m, aZ, T+104551, b+16)
		a = m.M
		n = 0
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = m.G10
	a2 = m.G1
	if U == a1 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[120])))
	a3 = m.G38
	if U != a3 {
		goto w
	}
v:
	W = m.Env.PyDict_Size(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X <= 1073741823 {
		goto x
	}
	o = e
	G = 1
	H = W
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		d = o
		ae = G
		af = H
		goto o
	}
	n = 0
	goto b
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
y:
	a7 = Fn5673(m, d, af, b+44, b+40, b+36, ae)
	a = m.M
	switch a7 + 1 {
	case 0:
		j = d
		k = u
		goto c
	case 1:
		goto z
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a8
	if v == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a9
	if w == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	ak = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[122])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if p == I {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		f = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	f = p
p:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = m.G22
	if bf == bg {
		goto B
	}
	q = f
	as = 0
	at = -2147483647
	au = b + 32
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = Fn5509(m, q, au, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		n = d
		goto b
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		n = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		aB = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = bj
D:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bl+N<<2))) = g
	z = 0
l:
	if z == 0 {
		goto y
	}
	j = d
	k = g
	goto c
r:
	d = l
	ae = Z
	af = 0
	goto o
w:
	if V == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Z = 0
	l = m.Env.PyObject_VectorcallMethod(m, V, b+28, int32(-2147483647), Z)
	a = m.M
	if l != 0 {
		goto G
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	n = aa
	goto b
x:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X + Y
	o = e
	G = Y
	H = W
	goto n
e:
	o = s
	G = 0
	H = t
	goto n
F:
	a6 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	s = a6
	t = 0
	goto e
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = m.G32
	if ab == a4 {
		goto r
	}
	a5 = m.G37
	if ab == a5 {
		goto r
	}
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	F = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		s = E
		t = F
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		s = E
		t = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = E
	t = F
	goto e
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		r = c
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		r = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	goto d
A:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto H
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, am, bd)
	a = m.M
	if be == 0 {
		j = d
		k = u
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	an = Fn5519(m, J)
	a = m.M
	if an == 0 {
		j = d
		k = u
		goto c
	}
	f = an
	goto p
B:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	q = K
	as = x
	at = 2
	au = b + 28
	goto C
E:
	O = m.Env.PyList_Append(m, c, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		z = O
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		z = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = O
	goto l
}
func Fn6074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn5905(m, aw+88352, 1239, aw+1278)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+104387, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[127])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[128])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn5962(m, l3, L, b+64, b+80, l2, j, aD+89259)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn5962(m, l3, L, b+64, b+80, l2, j, ay+89259)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn5905(m, ah+88352, 1243, ah+1278)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn5905(m, ag+88352, 1244, ag+1278)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn6078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ay, b, K, j, L, v, N, w, O, x, P, az, aA, y, Q int32
	var z, R, A, S, k, aB, aC, aD, aE, aF, T, U, B, C, aG, D int32
	var E, f, g, aH, aI, aJ, aK, V, c, F, W, G, H, aL, aM, e int32
	var X, aN, aO, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aP, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aQ int32
	var aR, aS, s, aq, ar, t, as, at, u, au, av, aw, ax, i int32
	var aT, aU int64
	_, _ = aD, aS
	J = 0
	ay = m.G0
	b = ay - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, k+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	ax = 1278
	Fn5905(m, aw+89095, ax, aw+ax)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+104387, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[127])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[128])))
	l = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if aH == 0 {
		h = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aI != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aE = m.G1
	aF = Fn5962(m, l3, L, b+64, b+80, l2, j, aE+89259)
	a = m.M
	if aF < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	az = m.G1
	aA = Fn5962(m, l3, L, b+64, b+80, l2, j, az+89259)
	a = m.M
	if aA < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aK == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn5905(m, ah+89095, 1282, ah+1278)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn5905(m, ag+89095, 1283, ag+1278)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aP
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn6082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21106
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104387, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn5905(m, aw+88924, 1319, aw+1278)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+104387, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[127])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[128])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if l == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn5962(m, l3, L, b+64, b+80, l2, j, aD+89259)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn5962(m, l3, L, b+64, b+80, l2, j, ay+89259)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn5905(m, ah+88924, 1323, ah+1278)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn5905(m, ag+88924, 1324, ag+1278)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn6375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, L, ax, p, N, x, O, y, P, ay, az, z, Q, A, R int32
	var q, aA, aB, aC, aD, aE, S, B, C, T, aF, U, V, D, i, j int32
	var aG, aH, aI, aJ, W, aK, aL, aM, aN, X, aO, d, aP, E, Y, Z int32
	var aQ, aa, aR, ab, aS, aT, c, aU, k, aV, aW, F, aX, aY, aZ, a0 int32
	var e, a1, a2, a3, a4, a5, G, ac, ad, l, ae, af, H, ag, ah, I int32
	var ai, r, J, K, f, g, aj, ak, al, am, h, s, an, ao, t, ap int32
	var aq, n, u, a6, a7, a8, v, ar, as, w, at, au, av, o int32
	var a9 int64
	_, _ = aC, a8
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 13537
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+104387, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	av = m.G1
	Fn6248(m, av+13503, 140, av+1761)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 13537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
	a = m.M
	goto b
x:
	n = i + 2
	goto a
y:
	n = i + 3
	goto a
e:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = m.Env.PyObject_GetOptionalAttr(m, aK, aL, b+56)
	a = m.M
	if aM != 0 {
		goto z
	}
	aN = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < X {
		goto p
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = X + 1
p:
	E = m.G11
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	Z = m.G5
	if Y < 1073741824 {
		r = E
		J = Z
		K = Y
		goto j
	}
	f = E
	g = Z
f:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		h = f
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		h = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		o = h
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto d
q:
	S = (2 - l2) & 3
	if S == 0 {
		D = l2
		goto A
	}
	B = l2
	C = b + 72 + l2<<2
	T = S
B:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == 0 {
		n = B
		goto a
	}
	U = B + 1
	V = T + -1
	if V != 0 {
		B = U
		C = C + 4
		T = V
		goto B
	}
	D = U
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = D
	j = b + 72 + D<<2
C:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if aG == 0 {
		n = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aH != 0 {
		goto D
	}
	n = i + 1
	goto a
u:
	aD = m.G1
	aE = Fn6352(m, l3, N, b+56, b+72, l2, p, aD+13537)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto q
n:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	ay = m.G1
	az = Fn6352(m, l3, N, b+56, b+72, l2, p, ay+13537)
	a = m.M
	if az < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto o
D:
	aI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aJ == 0 {
		goto y
	}
	W = i + 4
	if W != 2 {
		i = W
		j = j + 16
		goto C
	}
	goto e
I:
	al = 0
	Fn6228(m, al)
	a = m.M
	am = m.G1
	Fn6248(m, am+13503, 144, am+1761)
	a = m.M
	h = al
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	f = r
	g = J
	goto f
J:
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[133])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if ab == 0 {
		goto K
	}
	aS = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = aS
L:
	if c == 0 {
		goto m
	}
	aU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[134])))
	aV = m.G5
	if k != aV {
		goto M
	}
	aW = m.G5
	if c != aW {
		goto g
	}
	l = 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if l == 0 {
		goto N
	}
	H = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag < 1073741824 {
		r = H
		J = d
		K = ag
		goto j
	}
	f = H
	g = d
	goto f
z:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto I
	}
	aP = m.G5
	if d != aP {
		goto J
	}
	goto p
K:
	aT = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = aT
	goto L
N:
	I = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741824 <= ai {
		f = I
		g = d
		goto f
	}
	r = I
	J = d
	K = ai
	goto j
m:
	Fn6228(m, c)
	a = m.M
	ah = m.G1
	Fn6248(m, ah+13503, 147, ah+1761)
	a = m.M
	f = 0
	g = d
	goto f
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e == 0 {
		goto m
	}
	a1 = m.G12
	if e == a1 {
		goto s
	}
	a2 = m.G11
	if e == a2 {
		goto s
	}
	a3 = m.G5
	if e != a3 {
		goto O
	}
s:
	a4 = m.G12
	G = base.B2i32(e == a4)
P:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if G < 0 {
		goto m
	}
	l = G
	goto h
M:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G23
	if F == aX {
		goto g
	}
	aY = m.G24
	if F != aY {
		goto Q
	}
	if c != k {
		goto g
	}
	l = 1
	goto h
Q:
	aZ = m.G25
	if F != aZ {
		goto g
	}
	if c == k {
		l = 1
		goto h
	}
	a0 = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(a0 != 0)
	goto h
O:
	a5 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a5
	goto P
}
func Fn6653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, B, aw, n, C, s, D, t, E, ax, ay, u, F, v, G int32
	var o, az, aA, aB, aC, aD, H, w, x, I, aE, J, K, y, f, g int32
	var aF, aG, aH, aI, L, aJ, N, d, h, aK, O, aL, aM, c, P, Q int32
	var R, aN, aO, i, S, T, aP, aQ, e, U, V, W, X, Y, Z, aa int32
	var ab, aR, aS, ac, ad, z, ae, af, ag, ah, A, ai, aj, ak, al, j int32
	var am, an, ao, ap, k, p, aT, aU, aV, q, aq, ar, r, as, at, au int32
	var l int32
	var aW int64
	_, _ = aB, aV
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aW = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 21447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+104387, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	au = m.G1
	Fn6406(m, au+21421, 2713, au+1553)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 21447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21106
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+104387, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto b
u:
	k = f + 3
	goto b
f:
	aJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[137])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if O == 0 {
		goto v
	}
	aL = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aL
w:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
x:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
y:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if i == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if e == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
A:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ac = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto h
	}
	z = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		af = z
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto h
	}
	af = ae
B:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if ac == 0 {
		goto a
	}
	j = ac
C:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if d == 0 {
		l = j
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		l = j
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
	goto e
p:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto D
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
E:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE == 0 {
		k = w
		goto b
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto E
	}
	y = J
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = y
	g = b + 72 + y<<2
F:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		k = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG != 0 {
		goto G
	}
	k = f + 1
	goto b
q:
	aC = m.G1
	aD = Fn6510(m, l3, C, b+56, b+72, l2, n, aC+21447)
	a = m.M
	if aD < 0 {
		goto c
	}
	goto p
i:
	if l2 != 2 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ax = m.G1
	ay = Fn6510(m, l3, C, b+56, b+72, l2, n, ax+21447)
	a = m.M
	if ay < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
G:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aI == 0 {
		goto u
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto F
	}
	goto f
v:
	aM = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aM
	goto w
a:
	al = m.G1
	Fn6406(m, al+21421, 2722, al+1553)
	a = m.M
	j = 0
	goto C
z:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		aj = A
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai
L:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn6956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, j, b, a2, a3, U, H, a4, a5, a6, f, V, a7, a8, a9, t int32
	var ba, bb, W, X, Y, I, u, Z, bc, aa, v, ab, ac, ad, bd, g int32
	var J, e, be, ae, bf, K, af, L, ag, N, ah, O, ai, k, P, aj int32
	var ak, bg, bh, bi, al, am, l, an, w, ao, ap, bj, x, aq, bk, bl int32
	var bm, bn, ar, bo, as, bp, bq, c, at, Q, au, av, aw, ax, br, bs int32
	var bt, bu, d, ay, az, aA, y, aB, bv, aC, aD, h, bw, bx, aE, aF int32
	var aG, aH, o, p, q, n, aI, aJ, aK, aL, aM, i, aN, by, r, bz int32
	var bA, bB, bC, bD, aO, aP, aQ, aR, aS, z, aT, aU, s, aV, aW, aX int32
	var aY, A, B, aZ, C, D, E, F, R, bE, a0, G, S int32
	var T int64
	_, _, _ = a9, bm, bw
	a1 = m.G0
	j = a1 - 32
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		S = 0
	}
j:
	m.G0 = j + 32
	return S
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6820(m, l0)
	a = m.M
	S = G
	goto j
c:
	Fn6783(m, E)
	a = m.M
	Fn6783(m, D)
	a = m.M
	Fn6783(m, F)
	a = m.M
	R = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bE == R {
		G = R
		goto b
	}
	a0 = m.G1
	Fn6938(m)
	a = m.M
	Fn6807(m, a0+29050, C, a0+839)
	a = m.M
	G = R
	goto b
d:
	aZ = 0
	C = A
	D = B
	E = aZ
	F = aZ
	goto c
f:
	aV = 180
	aW = m.G1
	Fn6807(m, aW+26871, aV, aW+839)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	C = aV
	D = 0
	E = l
	F = d
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
z:
	by = m.G2
	r = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	aO = Fn6937(m, bz, by+3745, bA, i, bB, bC, bD)
	a = m.M
	if aO == 0 {
		s = i
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = aO
	goto j
e:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		G = aK
		goto b
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	G = aM
	goto b
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	n = k
	goto e
a:
	C = o
	D = p
	E = q
	F = 0
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	if w == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if x != 0 {
		goto B
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aq + 44986
	bk = m.G14
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, aq+50000, j+16)
	a = m.M
	o = 181
	p = 0
	q = l
	goto a
q:
	aj = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aj != 0 {
		al = ai
		am = aj
		l = k
		an = P
		goto p
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		n = k
		goto e
	}
	bg = m.G27
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = Fn6831(m, ak, bh)
	a = m.M
	if bi != 0 {
		goto A
	}
	o = 184
	p = 0
	q = k
	goto a
i:
	be = m.G37
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J != be {
		goto C
	}
	if ae <= g {
		n = e
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(bf+g<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af < 1073741824 {
		N = K
		ah = af
		goto r
	}
	O = K
s:
	al = g + 1
	am = O
	l = e
	an = 0
	goto p
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if l2 != 0 {
		goto D
	}
	o = 180
	p = ab
	q = v
	goto a
x:
	a3 = m.G5
	if l2 == a3 {
		goto E
	}
	U = 180
	H = 0
	if l2 == H {
		A = U
		B = H
		goto d
	}
	a4 = m.G1
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+29677)
	a = m.M
	A = U
	B = H
	goto d
E:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(j))) = V + 99464
		a7 = m.G35
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		a9 = m.Env.PyErr_Format(m, a8, V+5851, j)
		a = m.M
		A = 184
		B = 0
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ba = m.G37
	if t == ba {
		goto F
	}
	bb = m.G32
	if t != bb {
		goto G
	}
F:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		g = W
		J = t
		e = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	g = W
	J = t
	e = f
	goto i
G:
	Y = 184
	I = 0
	u = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if u == I {
		A = Y
		B = I
		goto d
	}
	Z = 0
	bc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	if aa == Z {
		C = Y
		D = I
		E = u
		F = Z
		goto c
	}
	ai = -1
	k = u
	P = aa
	goto q
D:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ad != 0 {
		ai = ac
		k = v
		P = ad
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = ac
	J = bd
	e = v
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
	O = N
	goto s
C:
	if ae <= g {
		n = e
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		O = L
		goto s
	}
	N = L
	ah = ag
	goto r
B:
	bn = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[140])))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if as == 0 {
		goto H
	}
	bp = m.T0[as].(func(*base.Module, int32, int32) int32)(m, x, ar)
	a = m.M
	c = bp
I:
	at = 181
	if c != 0 {
		goto J
	}
	o = at
	p = 0
	q = l
	goto a
H:
	bq = m.Env.PyObject_GetAttr(m, x, ar)
	a = m.M
	c = bq
	goto I
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto t
	}
	br = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	d = br
u:
	if d == 0 {
		o = at
		p = c
		q = l
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[146])))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[147])))
	if aB < 1 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bv != 28 {
		goto w
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[147]))) = aD
	h = *(*int32)(unsafe.Add(a, uint32(aC+855252+aD<<2)+1528))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	bw = m.Env.PyObject_Init(m, h, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
	goto l
t:
	if av == 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bs != 0 {
		bt = Fn6815(m, c, Q)
		a = m.M
		d = bt
		goto u
	}
K:
	bu = Fn6816(m, c, Q)
	a = m.M
	d = bu
	goto u
w:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+152))
	aE = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if aE != 0 {
		i = aE
		goto l
	}
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		s = aF
		goto f
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	s = aH
	goto f
}
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, c, W, h, o, p, u, q, X, Y, Z, aa, v, ab, ac int32
	var ad, ae, w, af, ag, ah, ai, x, aj, ak, al, am, y, an, ao, ap int32
	var aq, z, ar, as, at, au, A, av, aw, ax, ay, B, az, aA, aB, aC int32
	var C, aD, aE, aF, aG, D, aH, aI, aJ, i, aK, aL, aM, r, E, aN int32
	var d, aO, F, aP, G, aQ, aR, aS, e, aT, H, aU, I, aV, aW, aX int32
	var f, aY, J, aZ, K, a0, a1, a2, L, a3, s, j, N, O, a4, P int32
	var k, a5, a6, a7, l, t, n, Q, R, S, T, U int32
	var g, a8, a9, ba, bb, bc int64
	_, _ = aM, a7
	V = m.G0
	b = V - 160
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto e
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < h {
		l = h
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 11802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, k+104387, b)
	a = m.M
	l = 0
a:
	t = l
m:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+t)))
	if n == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	S = t + 4
	if S != 40 {
		t = S
		goto m
	}
	T = m.G1
	Fn7346(m, T+11778, 157, T+1454)
	a = m.M
	U = 0
n:
	m.G0 = b + 160
	return U
c:
	a2 = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < L {
		goto o
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = L + 1
o:
	s = 0
p:
	j = *(*int32)(unsafe.Add(a, uint32(b+112+s)))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	a4 = m.G5
	P = s + 4
	if P != 40 {
		s = P
		goto p
	}
	U = a4
	goto n
e:
	if l2 != 1 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aN = m.G12
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d < 1073741824 {
		goto r
	}
	aO = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
s:
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
g:
	aR = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	aS = m.G11
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	if e < 1073741824 {
		goto t
	}
	aT = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
u:
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
h:
	aW = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	if f < 1073741824 {
		goto v
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
i:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ
j:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a1
	goto c
f:
	q = 0
	X = m.G1
	Y = Fn7464(m, l3, l1+l2<<2, b+64, q, b+112, l2, o, X+11802, q)
	a = m.M
	if Y < q {
		l = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z != 0 {
		goto w
	}
	aa = m.G12
	v = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < v {
		goto x
	}
	ab = m.G12
	*(*int32)(unsafe.Add(a, uint32(ab))) = v + 1
x:
	ac = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 0 {
		goto y
	}
	ae = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < w {
		goto z
	}
	af = m.G12
	*(*int32)(unsafe.Add(a, uint32(af))) = w + 1
z:
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		goto A
	}
	ai = m.G12
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < x {
		goto B
	}
	aj = m.G12
	*(*int32)(unsafe.Add(a, uint32(aj))) = x + 1
B:
	ak = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto C
	}
	am = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < y {
		goto D
	}
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(an))) = y + 1
D:
	ao = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		goto E
	}
	aq = m.G11
	z = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < z {
		goto F
	}
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(ar))) = z + 1
F:
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at != 0 {
		goto G
	}
	au = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < A {
		goto H
	}
	av = m.G11
	*(*int32)(unsafe.Add(a, uint32(av))) = A + 1
H:
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto I
	}
	ay = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < B {
		goto J
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = B + 1
J:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
I:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aB != 0 {
		goto K
	}
	aC = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < C {
		goto L
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = C + 1
L:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
K:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		goto M
	}
	aG = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < D {
		goto N
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = D + 1
N:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
M:
	if l2 != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 11802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, i+104387, b+32)
	a = m.M
	l = h
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto f
P:
	G = m.G12
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if 1073741821 < d {
		goto g
	}
	aQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d + 3
	goto g
r:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(F))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if d != 1073741823 {
		goto P
	}
	goto s
Q:
	I = m.G11
	*(*int32)(unsafe.Add(a, uint32(I))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	if 1073741821 < e {
		goto h
	}
	aV = m.G11
	*(*int32)(unsafe.Add(a, uint32(aV))) = e + 3
	goto h
t:
	H = m.G11
	*(*int32)(unsafe.Add(a, uint32(H))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	if e != 1073741823 {
		goto Q
	}
	goto u
R:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	if 1073741821 < f {
		goto j
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = f + 3
	goto j
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	if f != 1073741823 {
		goto R
	}
	goto i
	goto i
}
func Fn7723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, G, aH, y, z, H, A, aI, aJ, i, aK, I, aL, J, q int32
	var K, aM, L, aN, B, N, aO, aP, aQ, O, P, Q, R, C, r, aR int32
	var j, aS, S, T, aT, aU, aV, U, V, s, W, X, Y, k, Z, t int32
	var g, aa, u, ab, aW, ac, ad, l, aX, aY, ae, af, ag, ah, ai, e int32
	var aj, c, D, E, ak, al, aZ, a0, a1, am, a2, a3, a4, n, a5, a6 int32
	var a7, a8, d, o, a9, ba, bb, bc, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, bd, ax, ay, v, F, az, h, f, aA, aB, w, aC, aD, x int32
	var aE, aF, p int32
	var be int64
	_, _ = aV, aX
	aG = m.G0
	b = aG - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	G = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	be = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	if l3 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto a
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 10422
	aS = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if -1 < l2 {
		goto x
	}
	S = j + 5039
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if -1 < l2 {
		goto z
	}
	T = j + 21106
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, j+104387, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Y = m.G1
	Fn7649(m, Y+10400, 30, Y+1729)
	a = m.M
	p = 0
c:
	m.G0 = b + 48
	return p
k:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[156])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[157])))
	if ab < 1 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aW != 12 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[157]))) = ad
	l = *(*int32)(unsafe.Add(a, uint32(ac+863700+ad<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aX = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	e = l
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
C:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto D
	}
	D = e
	E = 35
m:
	ak = m.G1
	Fn7649(m, ak+10400, E, ak+1729)
	a = m.M
	ar = D
E:
	h = ar
	f = 0
d:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == 0 {
		p = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		p = f
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto c
b:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	t = Z
	g = k
	goto k
F:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	default:
		goto w
	}
j:
	A = 0
	aI = m.G1
	aJ = Fn7715(m, l3, l1+l2<<2, b+24, A, b+40, l2, y, aI+10422, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ < A {
		goto F
	}
	if i != 0 {
		q = i
		goto I
	}
	aK = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < I {
		goto J
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = I + 1
J:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	q = J
I:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K != 0 {
		t = K
		g = q
		goto k
	}
	aM = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < L {
		k = q
		goto b
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = L + 1
	k = q
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if 1073741823 < C {
		k = r
		goto b
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = C + 1
	k = r
	goto b
G:
	aQ = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if O < 1073741824 {
		goto L
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	k = P
	goto b
H:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
M:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	r = B
	goto o
L:
	Q = m.G5
	R = O + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	C = R
	r = Q
	goto o
x:
	S = j + 4536
	goto y
z:
	T = j + 104795
	goto A
p:
	if 1073741823 < F {
		h = e
		f = v
		goto d
	}
	az = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		h = e
		f = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = e
	f = v
	goto d
N:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto O
	}
	h = e
	f = d
	goto d
q:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aw
	F = bd
	goto p
r:
	av = m.G1
	Fn7649(m, av+10400, au, av+1729)
	a = m.M
	aw = 0
	goto q
s:
	if as == 0 {
		goto N
	}
	at = Fn7724(m, d, g)
	a = m.M
	if at != 0 {
		aw = at
		goto q
	}
	au = 49
	goto r
D:
	al = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[158])))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[159])))
	a1 = m.Env.PyDict_SetItem(m, c, aZ, a0)
	a = m.M
	if a1 < 0 {
		goto g
	}
	am = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[160])))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[159])))
	a4 = m.Env.PyDict_SetItem(m, c, a2, a3)
	a = m.M
	if a4 < 0 {
		goto g
	}
	n = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	d = Fn7645(m, n+756148, a5, e, a6, a7, a8)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	a9 = m.G12
	if g == a9 {
		goto t
	}
	ba = m.G11
	if g == ba {
		goto t
	}
	bb = m.G5
	if g != bb {
		goto P
	}
t:
	bc = m.G12
	as = base.B2i32(g == bc)
	goto s
l:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ae = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ae != 0 {
		e = ae
		goto B
	}
	af = 30
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		D = ag
		E = af
		goto m
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	D = ai
	E = af
	goto m
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aq = m.G1
	Fn7649(m, aq+10400, 35, aq+1729)
	a = m.M
	ar = e
	goto E
P:
	an = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= an {
		as = an
		goto s
	}
	au = 48
	goto r
O:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	v = d
	F = ay
	goto p
}
func Fn7745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aC, b, d, x, y, i, z, A, aD, v, w, B, C, D, aE int32
	var aF, g, E, F, G, H, I, J, K, L, p, N, c, O, aG, aH int32
	var j, P, Q, aI, R, aJ, S, aK, q, aL, aM, aN, T, U, aO, e int32
	var aP, aQ, aR, aS, aT, V, r, aU, W, f, aV, X, aW, Y, aX, aY int32
	var Z, aZ, a0, a1, aa, s, ab, ac, ad, ae, af, ag, ah, a2, h, ai int32
	var aj, ak, al, am, n, an, ao, ap, o, t, aq, ar, as, at, au, av int32
	var aw, u, a3, a4, a5, ax, ay, az, aA, aB, l int32
	var a6 int64
	_, _ = aN, a5
	k = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		l = k
		goto b
	}
	x = 1
	if x < l2 {
		goto t
	}
	y = x
u:
	i = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if i != 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		l = k
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		aw = k
		goto i
	}
	l = k
b:
	m.G0 = b + 80
	return l
a:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aB = m.G1
	Fn7649(m, aB+53797, 128, aB+1729)
	a = m.M
	l = k
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53837
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+104387, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = aw
	goto b
v:
	aD = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	if l2 == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
w:
	C = 1
	if l2 < C {
		goto y
	}
	D = C
z:
	aE = m.G1
	aF = Fn7715(m, l3, l1+l2<<2, b+64, d, b+60, D, v, aE+53837, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto A
	}
	if 0 < l2 {
		c = g
		goto e
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto B
	}
	F = l2
	G = E
C:
	if g == 0 {
		goto l
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto C
	}
	J = H
B:
	if uint32(l2+6) < 7 {
		c = g
		goto e
	}
	K = J + -1
D:
	if g == 0 {
		goto l
	}
	L = K + 8
	if L != 0 {
		K = L
		goto D
	}
	c = g
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483645), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto F
	}
	aI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[167])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if S == 0 {
		goto G
	}
	aK = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aK
H:
	if e == 0 {
		goto d
	}
	aP = m.G1
	aQ = m.G5
	aR = m.G13
	if j != aQ {
		goto I
	}
	af = 0
	ag = aR
	ah = aP + 49899
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, a2, ah)
	a = m.M
	h = af
c:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if h == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	am = m.G1
	Fn7649(m, am+53797, 130, am+1729)
	a = m.M
	n = 0
f:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		o = n
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		o = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = n
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		l = o
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = o
		goto b
	}
	aw = o
	goto i
t:
	y = l2
	goto u
F:
	ap = m.G1
	Fn7649(m, ap+53797, 129, ap+1729)
	a = m.M
	o = 0
	goto g
G:
	aO = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aO
	goto H
A:
	if g == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 53837
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+104387, b)
	a = m.M
	goto a
m:
	if l2 < 1 {
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	c = p
	goto e
y:
	D = l2
	goto z
I:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = m.G10
	if aS != aT {
		goto M
	}
	V = m.Env.PyDict_Copy(m, j)
	a = m.M
	if V != 0 {
		f = V
		goto q
	}
	h = 0
	goto c
q:
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[168])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+64))
	if Y == 0 {
		goto N
	}
	aX = m.G1
	aY = m.Env.Py_EnterRecursiveCall(m, aX+8445)
	a = m.M
	if aY == 0 {
		goto O
	}
	h = f
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aU = m.G10
	W = Fn7646(m, aU, b+68, -2147483647, r)
	a = m.M
	if W == r {
		h = r
		goto c
	}
	f = W
	goto q
P:
	af = f
	ag = a0
	ah = aZ + 40250
	goto J
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		n = s
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = s
	goto f
N:
	aa = m.Env.PyObject_Call(m, e, X, f)
	a = m.M
	if aa != 0 {
		s = aa
		goto r
	}
	h = f
	goto c
O:
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, X, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Z != 0 {
		s = Z
		goto r
	}
	aZ = m.G1
	a0 = m.G18
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto P
	}
	h = f
	goto c
}
func Fn8107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aF, b, I, y, z, J, A, K, B, L, aG, aH, N, aI, O int32
	var aJ, P, k, aK, C, aL, l, Q, D, E, R, F, S, aM, T, aN int32
	var U, g, aO, V, W, aP, aQ, aR, f, X, n, G, H, Y, aS, Z int32
	var aa, d, aT, aU, ab, ac, ad, ae, c, af, ag, ah, aV, o, aW, aX int32
	var ai, aY, p, aj, ak, h, al, am, an, ao, ap, aq, e, q, ar, as int32
	var r, at, au, s, av, aw, ax, t, aZ, a0, a1, u, ay, az, v, aA int32
	var aB, w, aC, aD, aE, i int32
	var a2, a3, j int64
	_, _, _, _ = aO, aR, aT, a1
	x = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 13094
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 4536
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+104387, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aE = m.G1
	Fn7978(m, aE+13067, 99, aE+1015)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13094
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21106
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+104387, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[171])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[172])))
	if Y < 1 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aS != 40 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172]))) = aa
	d = *(*int32)(unsafe.Add(a, uint32(Z+866500+aa<<2)+1072))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	aT = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
B:
	aV = m.G2
	o = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	p = Fn8098(m, aW, aV+4354, aX, c, ai, ai, aY)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = p
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto q
	}
	e = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = e
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = x
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aG = m.G1
	aH = Fn8079(m, l3, l1+l2<<2, b+64, b+80, l2, y, aG+13094)
	a = m.M
	if aH < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		k = N
		goto D
	}
	aI = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto E
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	k = P
D:
	if 1 < uint32(l2) {
		f = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		f = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aL == 0 {
		ax = C
		goto o
	}
	f = k
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		f = D
		goto a
	}
	aM = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto K
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	f = U
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	D = l
	goto r
u:
	V = g + 5039
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto d
h:
	al = m.G1
	Fn7978(m, al+13067, 99, al+1015)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		e = 0
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto d
	}
	ap = h
	aq = ao
	goto q
p:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ab = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		h = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	h = ae
	goto h
}
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, at, b, C, j, D, t, E, u, au, av, v, aw, ax, ay, az int32
	var k, aA, aB, aC, w, aD, aE, aF, l, aG, aH, aI, f, g, h, d int32
	var F, G, H, n, x, aJ, aK, aL, I, J, aM, aN, c, K, L, y int32
	var N, z, aO, e, O, aP, aQ, o, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, A, aa, ab, ac, aR, aS, aT, ad, i, ae, af, ag, ah int32
	var ai, aj, ak, al, aU, aV, aW, aX, aY, p, am, an, q, ao, ap, r int32
	var aq, ar, as, s int32
	var aZ, a0 int64
	_, _, _, _ = az, aC, aI, aY
	B = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	C = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	if l3 == B {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+104387, b+16)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	as = m.G1
	Fn8134(m, as+74272, 310, as+986)
	a = m.M
	s = 0
f:
	m.G0 = b + 128
	return s
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f != 0 {
		goto u
	}
	ak = b + 96 | 4
v:
	al = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, al+91793, b+48)
	a = m.M
	goto b
r:
	w = 0
	aD = m.G1
	aE = Fn8217(m, l3, D, b+96, w, b+112, l2, j, aD+77019, w)
	a = m.M
	if aE < w {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 104795
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, l+104387, b+64)
	a = m.M
	goto b
h:
	if l2 != 1 {
		goto t
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 77019
	aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, v+91793, b)
	a = m.M
	goto b
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	u = 0
	au = m.G1
	av = Fn8217(m, l3, D, b+96, u, b+112, l2, j, au+77019, u)
	a = m.M
	if av < u {
		goto b
	}
	goto i
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g == 0 {
		ak = b + 96 | 8
		goto v
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	G = b + 100
	H = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	if x != aJ {
		goto z
	}
	I = 24
A:
	J = *(*int32)(unsafe.Add(a, uint32(n+I)))
	if J == 0 {
		goto j
	}
	aM = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, G, -2147483646, 0)
	a = m.M
	c = aM
B:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto C
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aO = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[182])))
	if e == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
E:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[183])))
	o = m.Env.PyObject_VectorcallMethod(m, aQ, b+96, int32(-2147483647), e)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto p
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
p:
	if h == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		s = i
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		s = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = i
	goto f
a:
	ad = m.G1
	Fn8134(m, ad+74272, 311, ad+986)
	a = m.M
	i = 0
	goto p
x:
	aR = m.G1
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+40175)
	a = m.M
	goto a
j:
	aN = m.Env.PyObject_VectorcallDict(m, n, G, int32(-2147483646), int32(0))
	a = m.M
	c = aN
	goto B
z:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	I = aL
	goto A
D:
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		ab = A
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa
F:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
