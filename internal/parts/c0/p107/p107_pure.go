//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p106"
	"unsafe"
)

func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, P, aM, q, Q, z, R, A, S, B, aN, aO, C, T, D int32
	var U, r, aP, aQ, aR, E, aS, aT, V, F, G, W, aU, X, Y, H int32
	var h, i, aV, aW, aX, aY, Z, aa, aZ, I, a0, J, a1, k, ab, ac int32
	var a2, a3, a4, ad, c, a5, ae, a6, af, a7, a8, j, a9, ba, l, n int32
	var ag, ah, K, L, ai, aj, g, e, s, t, d, ak, al, am, an, ao int32
	var ap, bb, bc, bd, be, aq, ar, as, at, bf, N, au, bg, bh, bi, O int32
	var av, bj, bk, aw, ax, ay, az, aA, aB, f, u, aC, aD, v, aE, aF int32
	var o, w, bl, bm, bn, x, aG, aH, y, aI, aJ, aK, p int32
	var bo int64
	_, _ = aR, bn
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	bo = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
	if l3 == 0 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 49432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30796
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+124823, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aK = m.G1
	Fn389(m, aK+49413, 1815, aK+2451)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 49432
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, w+124823, b+32)
	a = m.M
	goto c
x:
	o = h + 2
	goto b
y:
	o = h + 3
	goto b
f:
	aa = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	J = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a0, J, a1)
	a = m.M
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	c = k
n:
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == 0 {
		goto A
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, I, ae)
	a = m.M
	j = a7
B:
	if j == 0 {
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G43
	if a9 == ba {
		goto D
	}
	g = c
	e = 0
	s = b + 68
	t = -2147483646
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = Fn400(m, g, s, t)
	a = m.M
	if e == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	bb = m.G31
	if d == bb {
		goto q
	}
	bc = m.G30
	if d == bc {
		goto q
	}
	bd = m.G5
	if d != bd {
		goto E
	}
q:
	be = m.G31
	ar = base.B2i32(d == be)
F:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if ar == 0 {
		goto G
	}
	bf = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5])))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		f = N
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	f = bh
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = f
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
s:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto H
	}
	F = l2
	G = b + 56 + l2<<2
	W = V
I:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU == 0 {
		o = F
		goto b
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto I
	}
	H = X
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 56 + H<<2
J:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV == 0 {
		o = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aW != 0 {
		goto K
	}
	o = h + 1
	goto b
u:
	E = 0
	aS = m.G1
	aT = Fn526(m, l3, Q, b+64, E, b+56, l2, q, aS+49432, E)
	a = m.M
	if aT < E {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = 0
	aN = m.G1
	aO = Fn526(m, l3, Q, b+64, B, b+56, l2, q, aN+49432, B)
	a = m.M
	if aO < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto m
K:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aX == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aY == 0 {
		goto y
	}
	Z = h + 4
	if Z != 2 {
		h = Z
		i = i + 16
		goto J
	}
	goto f
a:
	aB = m.G1
	Fn389(m, aB+49413, 1817, aB+2451)
	a = m.M
	f = 0
	goto g
z:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto P
	}
	a2 = m.G11
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, ac, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ad = Fn411(m, J)
	a = m.M
	if ad == 0 {
		goto a
	}
	c = ad
	goto n
A:
	a8 = m.Env.PyObject_GetAttr(m, I, ae)
	a = m.M
	j = a8
	goto B
t:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto a
C:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	aA = c
	goto t
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
R:
	K = 3
	L = b + 64
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		g = l
		e = n
		s = L
		t = K
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		g = l
		e = n
		s = L
		t = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	e = n
	s = L
	t = K
	goto i
S:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax == 0 {
		aA = d
		goto t
	}
	goto a
E:
	aq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aq < 0 {
		goto S
	}
	ar = aq
	goto F
G:
	bi = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[6])))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		f = O
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[6])))
	f = bk
	goto g
}
func Fn819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, J, aF, o, K, x, L, y, N, z, aG, aH, A, O, B int32
	var P, p, aI, aJ, aK, C, aL, aM, Q, D, E, R, aN, S, T, F int32
	var g, h, aO, aP, aQ, aR, U, V, aS, aT, aU, G, aV, j, W, X int32
	var aW, aX, aY, Y, c, aZ, Z, a0, aa, a1, a2, e, q, ab, a3, a4 int32
	var H, I, ac, ad, ae, af, k, ag, i, ah, d, ai, aj, ak, al, am int32
	var a5, a6, r, an, ao, ap, aq, ar, as, at, au, f, s, av, aw, t int32
	var ax, ay, l, u, a7, a8, a9, v, az, aA, w, aB, aC, aD, n int32
	var ba int64
	_, _ = aK, a9
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	ba = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 20108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30796
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+124823, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aD = m.G1
	Fn389(m, aD+20089, 4192, aD+2451)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 20108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30796
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+124823, b+32)
	a = m.M
	goto b
x:
	l = g + 2
	goto a
y:
	l = g + 3
	goto a
e:
	V = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[9])))
	aV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aU, G, aV)
	a = m.M
	if j == 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
m:
	aZ = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[10])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aa == 0 {
		goto A
	}
	a1 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	e = a1
B:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto C
	}
	if 1073741823 < q {
		goto n
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G43
	if a3 == a4 {
		goto D
	}
	k = e
	ag = b + 60
	i = 0
	ah = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = Fn400(m, k, ag, ah)
	a = m.M
	if i == 0 {
		goto g
	}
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
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if d == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	r = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if r != 0 {
		goto G
	}
	ap = m.G1
	Fn389(m, ap+20089, 4207, ap+2451)
	a = m.M
G:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		f = r
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		f = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = f
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		n = f
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = f
	goto d
q:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
I:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		l = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto I
	}
	F = S
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 72 + F<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		l = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	l = g + 1
	goto a
u:
	C = 0
	aL = m.G1
	aM = Fn526(m, l3, K, b+56, C, b+72, l2, o, aL+20108, C)
	a = m.M
	if aM < C {
		goto b
	}
	goto q
k:
	if l2 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aG = m.G1
	aH = Fn526(m, l3, K, b+56, z, b+72, l2, o, aG+20108, z)
	a = m.M
	if aH < z {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto y
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto J
	}
	goto e
r:
	f = 0
	goto i
h:
	au = m.G1
	Fn389(m, au+20089, 4206, au+2451)
	a = m.M
	goto r
z:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, X, aX)
	a = m.M
	if aY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn411(m, G)
	a = m.M
	if Y == 0 {
		goto h
	}
	c = Y
	goto m
A:
	a2 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	e = a2
	goto B
C:
	if 1073741823 < q {
		goto s
	}
	as = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	at = m.G1
	Fn389(m, at+20089, 4206, at+2451)
	a = m.M
	goto r
D:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	k = H
	ag = b + 56
	i = I
	ah = 2
	goto E
}
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, o, J, w, K, x, L, aM, aN, y, N, z, O int32
	var p, aO, aP, aQ, aR, aS, P, A, B, Q, aT, R, S, C, e, f int32
	var aU, aV, aW, aX, T, aY, U, aZ, D, a0, V, a1, a2, c, W, X int32
	var a3, E, a4, i, Y, Z, a5, a6, a7, aa, d, a8, a9, F, G, ab int32
	var ac, ad, ae, j, g, af, ag, k, ah, ai, aj, ak, ba, bb, q, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA int32
	var h, r, aB, aC, s, aD, aE, l, t, bc, bd, be, u, aF, aG, v int32
	var aH, aI, aJ, n int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 68662
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30796
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+124823, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aJ = m.G1
	Fn938(m, aJ+68642, 64, aJ+789)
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
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 68662
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+124823, b+32)
	a = m.M
	goto c
y:
	l = e + 2
	goto b
z:
	l = e + 3
	goto b
f:
	aY = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto A
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, D, U)
	a = m.M
	c = a1
B:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
C:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if i == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto E
	}
	j = d
	g = 0
	af = b + 60
	ag = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn963(m, j, af, ag)
	a = m.M
	if g == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		h = at
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	h = av
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		n = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
t:
	P = (2 - l2) & 3
	if P == 0 {
		C = l2
		goto G
	}
	A = l2
	B = b + 72 + l2<<2
	Q = P
H:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT == 0 {
		l = A
		goto b
	}
	R = A + 1
	S = Q + -1
	if S != 0 {
		A = R
		B = B + 4
		Q = S
		goto H
	}
	C = R
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto J
	}
	l = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn1071(m, l3, J, b+56, b+72, l2, o, aR+68662)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto t
k:
	if l2 != 2 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aM = m.G1
	aN = Fn1071(m, l3, J, b+56, b+72, l2, o, aM+68662)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
J:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto I
	}
	goto f
A:
	a2 = m.Env.PyObject_GetAttr(m, D, U)
	a = m.M
	c = a2
	goto B
a:
	aA = m.G1
	Fn938(m, aA+68642, 65, aA+789)
	a = m.M
	h = 0
	goto s
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ay = H
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax
O:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn945(m, E)
	a = m.M
	if aa == 0 {
		goto i
	}
	d = aa
	goto m
E:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	j = F
	g = G
	af = b + 56
	ag = 2
	goto F
}
func Fn1099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, o, J, w, K, x, L, aM, aN, y, N, z, O int32
	var p, aO, aP, aQ, aR, aS, P, A, B, Q, aT, R, S, C, e, f int32
	var aU, aV, aW, aX, T, aY, U, aZ, D, a0, V, a1, a2, c, W, X int32
	var a3, E, a4, i, Y, Z, a5, a6, a7, aa, d, a8, a9, F, G, ab int32
	var ac, ad, ae, j, g, af, ag, k, ah, ai, aj, ak, ba, bb, q, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA int32
	var h, r, aB, aC, s, aD, aE, l, t, bc, bd, be, u, aF, aG, v int32
	var aH, aI, aJ, n int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 85504
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30796
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+124823, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aJ = m.G1
	Fn938(m, aJ+85484, 67, aJ+789)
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
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 85504
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+124823, b+32)
	a = m.M
	goto c
y:
	l = e + 2
	goto b
z:
	l = e + 3
	goto b
f:
	aY = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[14])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto A
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, D, U)
	a = m.M
	c = a1
B:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
C:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if i == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto E
	}
	j = d
	g = 0
	af = b + 60
	ag = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn963(m, j, af, ag)
	a = m.M
	if g == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		h = at
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	h = av
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		n = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
t:
	P = (2 - l2) & 3
	if P == 0 {
		C = l2
		goto G
	}
	A = l2
	B = b + 72 + l2<<2
	Q = P
H:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT == 0 {
		l = A
		goto b
	}
	R = A + 1
	S = Q + -1
	if S != 0 {
		A = R
		B = B + 4
		Q = S
		goto H
	}
	C = R
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto J
	}
	l = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn1071(m, l3, J, b+56, b+72, l2, o, aR+85504)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto t
k:
	if l2 != 2 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aM = m.G1
	aN = Fn1071(m, l3, J, b+56, b+72, l2, o, aM+85504)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
J:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto I
	}
	goto f
A:
	a2 = m.Env.PyObject_GetAttr(m, D, U)
	a = m.M
	c = a2
	goto B
a:
	aA = m.G1
	Fn938(m, aA+85484, 68, aA+789)
	a = m.M
	h = 0
	goto s
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ay = H
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax
O:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn945(m, E)
	a = m.M
	if aa == 0 {
		goto i
	}
	d = aa
	goto m
E:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	j = F
	g = G
	af = b + 56
	ag = 2
	goto F
}
func Fn1347(m *base.Module) int32 {
	a := m.M
	var am, b, u, an, v, n, ao, ap, w, e, aq, ar, as, at, x, o int32
	var au, av, y, p, aw, ax, z, f, ay, az, aA, aB, A, B, aC, C int32
	var D, aD, E, F, aE, G, i, aF, aG, aH, H, q, aI, aJ, I, j int32
	var aK, aL, aM, J, r, aN, aO, K, k, aP, aQ, aR, L, g, aS, aT int32
	var aU, aV, N, O, aW, P, h, aX, aY, aZ, a0, Q, s, a1, a2, R int32
	var S, a3, T, U, a4, V, l, a5, a6, a7, W, X, Y, Z, a8, aa int32
	var d, a9, ba, bb, bc, bd, ab, be, ac, bf, ad, ae, bg, af, c, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, ag, ah, bs, ai, t, aj int32
	var bt, bu, ak, al int32
	var bv, bw, bx, by int64
	am = m.G0
	b = am - 64
	m.G0 = b
	u = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	A = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[38]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	L = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58]))) = L
	if L == 0 {
		goto a
	}
	g = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	N = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[64]))) = P
	if P == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	Q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65]))) = Q
	if Q == 0 {
		goto a
	}
	s = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[68]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	V = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	W = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[76]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[78]))) = aa
	if aa == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	ab = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = ab
	if ab == 0 {
		goto a
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	ac = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[82]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[83]))) = af
	if af == 0 {
		goto a
	}
	c = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bw
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	ag = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[98]))) = ai
	if ai == 0 {
		goto a
	}
	t = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	aj = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101]))) = aj
	if aj == 0 {
		goto a
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = m.G1
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[102]))) = ak
	if ak != 0 {
		al = 0
		goto b
	}
a:
	al = -1
b:
	m.G0 = b + 64
	return al
}
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aO, b, d, aP, aQ, H, aR, aS, aT, I, aU, x, aV, q, J int32
	var K, aW, aX, aY, L, N, f, aZ, O, a0, P, a1, a2, g, Q, R int32
	var a3, a4, y, z, S, T, U, V, h, W, X, e, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, Y, bd, be, j, Z, r, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, bf, t, ak, al, A, am, bg, B, bh, s, an, ao int32
	var bi, bj, bk, ap, u, aq, ar, i, bl, bm, C, D, as, at, au, av int32
	var k, p, aw, ax, bn, l, ay, az, aA, aB, aC, aD, aE, aF, v, aG int32
	var aH, E, w, F, aI, aJ, n, o, aK, aL, c, bo, aM, bp, aN int32
	var bq int64
	G = 0
	aO = m.G0
	b = aO - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aP {
	case 0:
		goto w
	case 1:
		goto x
	default:
		aN = G
	}
y:
	m.G0 = b + 48
	return aN
j:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aN = bp
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2395(m, l0)
	a = m.M
	goto j
a:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bo == 0 {
		goto b
	}
	Fn2890(m, 0)
	a = m.M
	aM = m.G1
	Fn2382(m, aM+81540, c, aM+2328)
	a = m.M
	goto b
c:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		c = o
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
k:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if E == 0 {
		c = F
		goto a
	}
	n = E
	o = F
	goto c
d:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = m.G43
	if bl == bm {
		goto z
	}
	k = 0
	p = i
	aw = b + 4
	ax = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	bq = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bq
	bn = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[107])))
	if l == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
C:
	az = m.Env.PyObject_Vectorcall(m, p, aw, ax, l)
	a = m.M
	if k == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if az != 0 {
		goto D
	}
	c = 243
	goto a
E:
	u = 231
	if e == 0 {
		n = h
		o = u
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		n = h
		o = u
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		n = h
		o = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = h
	o = u
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	am = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bg, B, bh)
	a = m.M
	if s == 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		i = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	i = s
	goto d
g:
	aZ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if P == 0 {
		goto G
	}
	a1 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	g = a1
H:
	if g != 0 {
		goto I
	}
	E = 0
	w = f
	F = 231
	goto k
x:
	if l2 != 0 {
		goto J
	}
	c = 231
	goto a
w:
	aQ = m.G5
	if l2 == aQ {
		goto K
	}
	H = 206
	if l2 == 0 {
		c = H
		goto a
	}
	aR = m.G1
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+79133)
	a = m.M
	c = H
	goto a
K:
	I = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	x = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aU, x, aV)
	a = m.M
	if q == 0 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		f = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	f = q
	goto g
L:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto o
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, K, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	c = 231
	goto a
o:
	L = Fn2385(m, x)
	a = m.M
	if L != 0 {
		f = L
		goto g
	}
	c = 231
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		A = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	A = l2
	goto f
G:
	a2 = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	g = a2
	goto H
I:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = m.G43
	if a3 == a4 {
		goto N
	}
	h = g
	W = -2147483639
	X = b | 4
	e = 0
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Y = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	j = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[107])))
	if j == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
P:
	r = m.Env.PyObject_Vectorcall(m, h, X, W, j)
	a = m.M
	if e == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ag = 231
	if r == 0 {
		c = ag
		goto a
	}
	ah = Fn2889(m, l0, r, b+44)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if ah == 1 {
		goto Q
	}
	if ah != 0 {
		c = ag
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	A = bf
	goto f
N:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
R:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
S:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto t
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	h = y
	W = 10
	X = b
	e = z
	goto O
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
F:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ao, bj)
	a = m.M
	if bk != 0 {
		goto T
	}
	c = 243
	goto a
u:
	ap = Fn2385(m, B)
	a = m.M
	if ap != 0 {
		i = ap
		goto d
	}
	c = 243
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
z:
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
V:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	k = D
	p = C
	aw = b
	ax = 2
	goto A
B:
	E = k
	w = p
	F = 243
	goto k
D:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if v == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aP, b, aQ, E, F, Q, aR, aS, i, w, aT, aU, aV, x, R int32
	var h, aW, S, aX, T, aY, y, aZ, a0, a1, U, V, a2, f, n, a3 int32
	var W, a4, X, a5, a6, c, Y, Z, aa, G, a7, ab, ac, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, z, ad, bj, H, A, ae, d, bk int32
	var af, bl, ag, bm, bn, j, k, ah, ai, bo, B, bp, bq, br, aj, e int32
	var ak, al, I, bs, bt, am, bu, bv, J, an, ao, ap, aq, ar, as, at int32
	var K, bw, g, C, au, av, bx, aw, ax, ay, l, L, o, p, N, az int32
	var by, aA, aB, aC, bz, aD, aE, aF, aG, aH, aI, bA, bB, bC, aJ, aK int32
	var q, O, r, s, t, aL, u, D, aM, aN, aO, v int32
	var bD int64
	_, _ = aV, a1
	P = 0
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aQ = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == P {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125401
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+124823, b)
	a = m.M
a:
	aO = m.G1
	Fn2382(m, aO+107641, 388, aO+2328)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
j:
	n = 0
	if f == n {
		r = n
		s = n
		t = n
		goto d
	}
	a3 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[110])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if X == 0 {
		goto w
	}
	a5 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	c = a5
x:
	if c != 0 {
		goto y
	}
	Y = 0
	r = Y
	s = Y
	t = f
d:
	Fn2287(m, t)
	a = m.M
	Fn2287(m, s)
	a = m.M
	Fn2287(m, r)
	a = m.M
	aL = m.G1
	Fn2382(m, aL+107641, 389, aL+2328)
	a = m.M
	u = n
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = u
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		v = u
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = u
	goto c
A:
	a2 = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	f = a2
	goto j
B:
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
e:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto A
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	f = aY
	goto j
h:
	if l2 != 1 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	h = x
	goto e
i:
	aR = m.G1
	aS = Fn2878(m, l3, l1+l2<<2, b+64, b+60, l2, E, aR+108023)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < 0 {
		goto B
	}
	if l2 != 0 {
		h = i
		goto e
	}
	if i != 0 {
		h = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125401
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124823, b+32)
	a = m.M
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto i
w:
	a6 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	c = a6
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G17
	if G != a7 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab <= 1073741823 {
		goto F
	}
	d = c
f:
	bk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[112])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ag == 0 {
		goto G
	}
	bm = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, h, af)
	a = m.M
	j = bm
H:
	if j != 0 {
		goto I
	}
	O = 0
l:
	r = O
	s = 0
	t = d
	goto d
m:
	if 1073741823 < H {
		d = A
		goto f
	}
	ae = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		d = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = A
	goto f
E:
	a8 = m.G36
	if G != a8 {
		goto J
	}
	a9 = m.G36
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = bb
n:
	if z != 0 {
		goto K
	}
	ad = 0
	r = ad
	s = c
	t = ad
	goto d
F:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	H = ac
	A = c
	goto m
J:
	bc = m.G35
	if G == bc {
		bd = m.G35
		be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
		bf = m.T0[be].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		z = bf
		goto n
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[113])))
	bi = m.Env.PyObject_Format(m, c, bh)
	a = m.M
	z = bi
	goto n
K:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bj
	A = z
	goto m
G:
	bn = m.Env.PyObject_GetAttr(m, h, af)
	a = m.M
	j = bn
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	k = Fn2378(m, j, b+64|4, -2147483648)
	a = m.M
	if k == 0 {
		q = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	bo = m.G1
	B = m.Env.PyObject_Repr(m, k)
	a = m.M
	if B == 0 {
		O = k
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[113])))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = m.G17
	if bq == br {
		e = B
		goto L
	}
	aj = Fn2943(m, B, bp)
	a = m.M
	if aj == 0 {
		O = k
		goto l
	}
	e = aj
L:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	I = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = 2
	an = bu + bv + J
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = 25
	aq = 31
	ar = 7
	as = ao<<(uint(ap)%32)>>(uint(aq)%32) + int32(uint32(ao)>>(uint(J)%32))&ar | (am<<(uint(ap)%32)>>(uint(aq)%32) + int32(uint32(am)>>(uint(J)%32))&ar)
	at = 4
	if as < at {
		goto M
	}
	K = at
N:
	bw = *(*int32)(unsafe.Add(a, uint32(I+300624+K<<2)))
	g = m.Env.PyUnicode_New(m, an, bw)
	a = m.M
	if g == 0 {
		q = e
		goto b
	}
	C = K >> 1
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au&32 == 0 {
		goto O
	}
	if au&64 != 0 {
		goto P
	}
	av = 28
Q:
	aw = g + av
R:
	ax = int32(base.Ui32(int32(2147483647)) >> (uint(C) % 32))
	if ax < an {
		goto q
	}
	ay = 0
	l = ay
	L = ay
S:
	o = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		aD = l
		goto T
	}
	if ax-p < l {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if N&32 == 0 {
		goto U
	}
	if N&64 != 0 {
		goto V
	}
	az = 28
W:
	aA = o + az
X:
	if int32(uint32(N)>>2)&7 != int32(1)<<(uint(C)%32) {
		goto Y
	}
	aB = p << (uint(C) % 32)
	if aB == 0 {
		goto g
	}
	base.MemoryCopy(m, int32(int64(aw)+int64(l<<(uint(C)%32))), aA, aB)
g:
	aD = p + l
T:
	aE = L + 4
	if aE != 16 {
		l = aD
		L = aE
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	u = g
	goto z
b:
	r = 0
	s = q
	t = d
	goto d
M:
	K = as
	goto N
O:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aw = bx
	goto R
P:
	av = 20
	goto Q
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		q = e
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = e
	goto b
q:
	bA = m.G1
	bB = m.G44
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	m.Env.PyErr_SetString(m, bC, bA+63804)
	a = m.M
	goto t
U:
	by = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aA = by
	goto X
V:
	az = 20
	goto W
Y:
	aC = 0
	bz = m.Env.PyUnicode_CopyCharacters(m, g, l, o, aC, p)
	a = m.M
	if bz < aC {
		goto t
	}
	goto g
	goto g
}
func Fn2952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, K, aL, r, L, B, N, C, O, aM, aN, D, P, E, Q int32
	var s, aO, aP, aQ, aR, aS, R, F, G, S, aT, T, U, H, i, j int32
	var aU, aV, aW, aX, V, k, I, W, aY, c, X, aZ, Y, Z, a0, a1 int32
	var d, a2, a3, t, e, aa, ab, ac, ad, a4, ae, J, a5, af, l, f int32
	var n, ag, ah, ai, g, aj, ak, al, am, an, ao, ap, aq, u, v, ar int32
	var as, at, au, o, av, aw, ax, ay, az, aA, h, w, aB, aC, x, aD int32
	var aE, p, y, a6, a7, a8, z, aF, aG, A, aH, aI, aJ, q int32
	var a9 int64
	_, _ = aQ, a8
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	a9 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 95946
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30796
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+124823, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aJ = m.G1
	Fn2382(m, aJ+95921, 420, aJ+2328)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 95946
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 30796
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, y+124823, b+32)
	a = m.M
	goto c
y:
	p = i + 2
	goto b
z:
	p = i + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		c = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aY
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z == 0 {
		goto B
	}
	a0 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, k, Y)
	a = m.M
	d = a0
C:
	if d == 0 {
		o = c
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G43
	if a2 != a3 {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
E:
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ab + 1
F:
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a4 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[107])))
	if ae == 0 {
		goto G
	}
	l = t
	f = ae
	n = e
	ag = b + 64
	ah = 2
H:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
I:
	g = m.Env.PyObject_Vectorcall(m, l, ag, ah, f)
	a = m.M
	if n == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if g == 0 {
		goto a
	}
	u = m.Env.PyNumber_TrueDivide(m, g, k)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto J
	}
	if 1073741823 < v {
		h = u
		goto j
	}
	ar = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		h = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = u
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		q = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = h
	goto e
r:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 56 + l2<<2
	S = R
L:
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if aT == 0 {
		p = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto L
	}
	H = T
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = H
	j = b + 56 + H<<2
M:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		p = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto N
	}
	p = i + 1
	goto b
v:
	aR = m.G1
	aS = Fn2878(m, l3, L, b+64, b+56, l2, r, aR+95946)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto r
l:
	if l2 != 2 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aM = m.G1
	aN = Fn2878(m, l3, L, b+64, b+56, l2, r, aM+95946)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
w:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto m
N:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto z
	}
	V = i + 4
	if V != 2 {
		i = V
		j = j + 16
		goto M
	}
	goto f
B:
	a1 = m.Env.PyObject_GetAttr(m, k, Y)
	a = m.M
	d = a1
	goto C
a:
	aA = m.G1
	Fn2382(m, aA+95921, 421, aA+2328)
	a = m.M
	h = 0
	goto j
s:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
h:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if d == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto a
	}
	az = d
	goto s
G:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	o = t
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[107])))
	if af == J {
		o = c
		goto h
	}
	l = c
	f = af
	n = J
	ag = b + 68
	ah = -2147483647
	goto H
J:
	if 1073741823 < v {
		goto a
	}
	as = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		az = g
		goto s
	}
	goto a
	goto a
}
func Fn3685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a0, b, H, P, I, Q, a1, a2, e, a3, R, a4, S, J, T int32
	var a5, n, U, K, V, o, W, L, X, a6, p, Y, N, Z, a7, aa int32
	var a8, ab, a9, ac, ba, bb, bc, q, ad, r, ae, bd, s, af, be, ag int32
	var bf, ah, bg, t, bh, bi, bj, ai, aj, u, ak, al, v, am, an, w int32
	var ao, ap, x, aq, ar, as, f, g, h, i, j, at, y, au, bk, av int32
	var aw, z, bl, bm, ax, ay, az, aA, c, aB, aC, aD, aE, aF, bn, A int32
	var bo, bp, aG, bq, B, aH, aI, k, aJ, aK, aL, aM, aN, aO, d, C int32
	var aP, aQ, D, aR, aS, E, aT, aU, F, aV, aW, G, aX, aY, l int32
	var aZ, br, bs, bt int64
	_, _ = bj, bl
	O = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	H = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto a
	}
	if I == 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	Q = 0
	a1 = m.G1
	a2 = Fn3645(m, l3, l1+l2<<2, b+32, b+64, Q, I, a1+40081)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a2 < Q {
		goto r
	}
	if e != 0 {
		J = e
		goto s
	}
	a3 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < R {
		goto t
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = R + 1
t:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	J = S
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T != 0 {
		K = T
		goto u
	}
	a5 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[122])))
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	K = n
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		L = V
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(P)+8))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	L = o
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X != 0 {
		N = X
		goto y
	}
	a6 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[123])))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	N = p
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z != 0 {
		f = N
		g = J
		h = L
		i = K
		j = Z
		goto o
	}
	a7 = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aa {
		goto A
	}
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa + 1
A:
	ab = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	f = N
	g = J
	h = L
	i = K
	j = ab
o:
	at = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[124])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[125])))
	if au < 1 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bk != 124 {
		goto p
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[125]))) = aw
	z = *(*int32)(unsafe.Add(a, uint32(av+942068+aw<<2)+2168))
	base.MemoryFill(m, z, int32(0), int32(124))
	bl = m.Env.PyObject_Init(m, z, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	c = z
B:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
G:
	bn = m.G2
	A = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[127])))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[128])))
	bq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[129])))
	B = Fn3656(m, bo, bn+2115, bp, c, aG, aG, bq)
	a = m.M
	if B == 0 {
		k = c
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		d = B
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI == 0 {
		aN = B
		aO = c
		goto q
	}
	d = B
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		l = d
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		l = d
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = d
c:
	m.G0 = b + 96
	return l
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	as = m.G1
	Fn3449(m, as+40006, 311, as+1025)
	a = m.M
	l = 0
	goto c
r:
	if e == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 40081
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, t+124823, b)
	a = m.M
	goto a
m:
	if l2 != 0 {
		goto n
	}
	a9 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ac {
		goto H
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = ac + 1
H:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[122])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	bd = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[123])))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	be = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ag {
		goto L
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = ag + 1
L:
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	bg = m.G5
	f = s
	g = bg
	h = r
	i = q
	j = ah
	goto o
q:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = aN
	goto b
d:
	aJ = m.G1
	Fn3449(m, aJ+40006, 311, aJ+1025)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		d = 0
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	aM = 0
	if aL != 0 {
		d = aM
		goto b
	}
	aN = aM
	aO = k
	goto q
p:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+152))
	ax = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto B
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		k = ay
		goto d
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	k = aA
	goto d
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aP, c, j, aQ, aR, L, aS, aT, aU, N, aV, x, aW, k, O int32
	var P, aX, aY, aZ, Q, R, e, a0, S, a1, T, a2, a3, d, s, U int32
	var y, l, a4, a5, a6, a7, n, a8, a9, z, A, V, W, X, Y, o int32
	var h, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, ba, t int32
	var al, am, B, an, bb, C, bc, q, ao, ap, bd, be, bf, aq, D, ar int32
	var E, as, at, f, bg, bh, F, G, au, av, aw, ax, i, r, ay, az int32
	var bi, g, aA, aB, aC, aD, u, bj, aE, H, bk, aF, bl, bm, aG, v int32
	var aH, bn, aI, I, bo, aJ, bp, bq, J, w, aK, aL, aM, b, br, aN int32
	var bs, aO int32
	K = 0
	aP = m.G0
	c = aP - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aO = K
	}
v:
	m.G0 = c + 16
	return aO
i:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = bs
	goto v
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto i
a:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if br == 0 {
		goto b
	}
	aN = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, aN+110382, b, aN+2676)
	a = m.M
	goto b
c:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G43
	if bg == bh {
		goto w
	}
	i = 0
	r = f
	ay = c + 8
	az = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	g = Fn4629(m, r, ay, az)
	a = m.M
	if i == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	u = 109
	if g == 0 {
		b = u
		goto a
	}
	bj = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136])))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aF == 0 {
		goto y
	}
	bl = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, H, aE, g)
	a = m.M
	aG = bl
z:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG < 0 {
		goto A
	}
	if 1073741823 < v {
		goto k
	}
	aH = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	bn = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[136])))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aJ == 0 {
		goto B
	}
	bp = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, I, aI)
	a = m.M
	J = bp
C:
	if J != 0 {
		goto D
	}
	b = 110
	goto a
E:
	E = 98
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		b = E
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		b = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = E
	goto a
F:
	D = 97
	if 1073741823 < s {
		b = D
		goto a
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		b = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = D
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	an = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[130])))
	C = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, C, bc)
	a = m.M
	if q == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
	goto c
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[132])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto H
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	d = a2
I:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto F
	}
	if 1073741823 < s {
		goto l
	}
	U = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = 0
	l = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	n = Fn4628(m, l+746152, y, a4, j, a5, a6, a7)
	a = m.M
	if n == y {
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto J
	}
	o = d
	h = y
	Z = -2147483647
	aa = c + 8
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	p = Fn4629(m, o, aa, Z)
	a = m.M
	if h == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	ah = 97
	if p == 0 {
		b = ah
		goto a
	}
	ai = Fn4904(m, l0, p, c+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if ai == 1 {
		goto L
	}
	if ai != 0 {
		b = ah
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = ba
	goto e
u:
	if l2 != 0 {
		goto M
	}
	b = 97
	goto a
t:
	aR = m.G5
	if l2 == aR {
		goto N
	}
	L = 96
	if l2 == 0 {
		b = L
		goto a
	}
	aS = m.G1
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+79133)
	a = m.M
	b = L
	goto a
N:
	N = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aV, x, aW)
	a = m.M
	if k == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		e = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	e = k
	goto f
O:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto p
	}
	aX = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, P, aY)
	a = m.M
	if aZ != 0 {
		goto P
	}
	b = 97
	goto a
p:
	Q = Fn4636(m, x)
	a = m.M
	if Q != 0 {
		e = Q
		goto f
	}
	b = 97
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R {
		B = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 1
	B = l2
	goto e
H:
	a3 = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	d = a3
	goto I
J:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
Q:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
R:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	o = z
	h = A
	Z = 2
	aa = c + 4
	goto K
L:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
G:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto r
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ap, be)
	a = m.M
	if bf != 0 {
		goto S
	}
	b = 109
	goto a
r:
	aq = Fn4636(m, C)
	a = m.M
	if aq != 0 {
		f = aq
		goto c
	}
	b = 109
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
w:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
T:
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	i = G
	r = F
	ay = c + 4
	az = 2
	goto x
y:
	bm = m.Env.PyObject_SetAttr(m, H, aE, g)
	a = m.M
	aG = bm
	goto z
A:
	if 1073741823 < v {
		b = u
		goto a
	}
	aM = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = u
	goto a
B:
	bq = m.Env.PyObject_GetAttr(m, I, aI)
	a = m.M
	J = bq
	goto C
D:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if w == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aP, c, j, aQ, aR, L, aS, aT, aU, N, aV, x, aW, k, O int32
	var P, aX, aY, aZ, Q, R, e, a0, S, a1, T, a2, a3, d, s, U int32
	var y, l, a4, a5, a6, a7, n, a8, a9, z, A, V, W, X, Y, o int32
	var h, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, ba, t int32
	var al, am, B, an, bb, C, bc, q, ao, ap, bd, be, bf, aq, D, ar int32
	var E, as, at, f, bg, bh, F, G, au, av, aw, ax, i, r, ay, az int32
	var bi, g, aA, aB, aC, aD, u, bj, aE, H, bk, aF, bl, bm, aG, v int32
	var aH, bn, aI, I, bo, aJ, bp, bq, J, w, aK, aL, aM, b, br, aN int32
	var bs, aO int32
	K = 0
	aP = m.G0
	c = aP - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aO = K
	}
v:
	m.G0 = c + 16
	return aO
i:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = bs
	goto v
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto i
a:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if br == 0 {
		goto b
	}
	aN = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, aN+110382, b, aN+2676)
	a = m.M
	goto b
c:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G43
	if bg == bh {
		goto w
	}
	i = 0
	r = f
	ay = c + 8
	az = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	g = Fn4629(m, r, ay, az)
	a = m.M
	if i == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	u = 209
	if g == 0 {
		b = u
		goto a
	}
	bj = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[136])))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aF == 0 {
		goto y
	}
	bl = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, H, aE, g)
	a = m.M
	aG = bl
z:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG < 0 {
		goto A
	}
	if 1073741823 < v {
		goto k
	}
	aH = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	bn = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[136])))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aJ == 0 {
		goto B
	}
	bp = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, I, aI)
	a = m.M
	J = bp
C:
	if J != 0 {
		goto D
	}
	b = 210
	goto a
E:
	E = 207
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		b = E
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		b = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = E
	goto a
F:
	D = 206
	if 1073741823 < s {
		b = D
		goto a
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		b = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = D
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	an = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[130])))
	C = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, C, bc)
	a = m.M
	if q == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
	goto c
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[132])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto H
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	d = a2
I:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto F
	}
	if 1073741823 < s {
		goto l
	}
	U = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = 0
	l = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	n = Fn4628(m, l+746224, y, a4, j, a5, a6, a7)
	a = m.M
	if n == y {
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto J
	}
	o = d
	h = y
	Z = -2147483647
	aa = c + 8
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	p = Fn4629(m, o, aa, Z)
	a = m.M
	if h == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	ah = 206
	if p == 0 {
		b = ah
		goto a
	}
	ai = Fn4904(m, l0, p, c+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if ai == 1 {
		goto L
	}
	if ai != 0 {
		b = ah
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = ba
	goto e
u:
	if l2 != 0 {
		goto M
	}
	b = 206
	goto a
t:
	aR = m.G5
	if l2 == aR {
		goto N
	}
	L = 205
	if l2 == 0 {
		b = L
		goto a
	}
	aS = m.G1
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+79133)
	a = m.M
	b = L
	goto a
N:
	N = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aV, x, aW)
	a = m.M
	if k == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		e = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	e = k
	goto f
O:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto p
	}
	aX = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, P, aY)
	a = m.M
	if aZ != 0 {
		goto P
	}
	b = 206
	goto a
p:
	Q = Fn4636(m, x)
	a = m.M
	if Q != 0 {
		e = Q
		goto f
	}
	b = 206
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R {
		B = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 1
	B = l2
	goto e
H:
	a3 = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	d = a3
	goto I
J:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
Q:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
R:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	o = z
	h = A
	Z = 2
	aa = c + 4
	goto K
L:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
G:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto r
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ap, be)
	a = m.M
	if bf != 0 {
		goto S
	}
	b = 209
	goto a
r:
	aq = Fn4636(m, C)
	a = m.M
	if aq != 0 {
		f = aq
		goto c
	}
	b = 209
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
w:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
T:
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	i = G
	r = F
	ay = c + 4
	az = 2
	goto x
y:
	bm = m.Env.PyObject_SetAttr(m, H, aE, g)
	a = m.M
	aG = bm
	goto z
A:
	if 1073741823 < v {
		b = u
		goto a
	}
	aM = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = u
	goto a
B:
	bq = m.Env.PyObject_GetAttr(m, I, aI)
	a = m.M
	J = bq
	goto C
D:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if w == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
}
func Fn5109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, o, J, p, q, l, K, L, r, s, t, u, c, h, i int32
	var d, j, N, b, O, v, k, w, x, e, y, z, A, B, C, D int32
	var E, F, G, H, f int32
	var I int64
	_ = K
	n = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	if o < 1 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if J != 8 {
		goto c
	}
	p = m.G1
	q = o + -1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141]))) = q
	l = *(*int32)(unsafe.Add(a, uint32(p+953284+q<<2)+492))
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	K = m.Env.PyObject_Init(m, l, g)
	a = m.M
	c = l
g:
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	b = m.Env.X_PyObject_GC_New(m, N)
	a = m.M
	if b == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	O = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O + 3140
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(k)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if d == k {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if i == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if j == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		f = b
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		f = b
		goto a
	}
	G = c
	H = b
k:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = H
a:
	return f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto d
b:
	y = m.G1
	Fn5005(m, y+91117, 80, y+2519)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		f = 0
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	B = 0
	if A != 0 {
		f = B
		goto a
	}
	G = e
	H = B
	goto k
c:
	L = *(*int32)(unsafe.Add(a, uint32(g)+152))
	r = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, 0)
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
func Fn6976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aK, b, aL, z, A, H, B, aM, aN, h, u, aO, aP, aQ, v int32
	var I, c, J, aR, C, aS, p, K, w, aT, aU, aV, L, N, O, aW int32
	var aX, aY, P, d, aZ, Q, a0, R, a1, a2, e, D, a3, S, a4, T int32
	var a5, a6, f, a7, U, a8, V, a9, ba, g, bb, W, bc, X, bd, be int32
	var i, bf, Y, bg, Z, bh, bi, j, bj, bk, E, F, aa, ab, ac, ad int32
	var q, ae, k, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, l, n, o, aw, ax, ay, az, aA, aB, aC, aD, x int32
	var aE, aF, r, aG, s, y, aH, aI, aJ, t int32
	var bl int64
	_, _ = aQ, aV
	G = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aL = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == G {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 48789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 125401
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+124823, b)
	a = m.M
a:
	aJ = m.G1
	Fn6820(m, aJ+48707, 119, aJ+1532)
	a = m.M
	t = 0
c:
	m.G0 = b + 96
	return t
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = s
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		t = s
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = s
	goto c
b:
	aG = m.G1
	Fn6820(m, aG+48707, r, aG+1532)
	a = m.M
	s = 0
	goto n
d:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if e == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if l == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	x = 121
	if o == 0 {
		r = x
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		r = x
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		r = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = x
	goto b
p:
	l = av
	n = 0
	o = D
	goto d
q:
	av = 0
	goto p
h:
	r = 120
	goto b
i:
	aZ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[149])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if R == 0 {
		goto A
	}
	a1 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	e = a1
B:
	D = 0
	if e == D {
		goto q
	}
	a3 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[150])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if T == 0 {
		goto C
	}
	a5 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	f = a5
D:
	if f == 0 {
		goto q
	}
	a7 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[151])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if V == 0 {
		goto E
	}
	a9 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	g = a9
F:
	if g == 0 {
		av = f
		goto p
	}
	bb = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[152])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if X == 0 {
		goto G
	}
	bd = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	i = bd
H:
	if i == 0 {
		l = f
		n = g
		o = D
		goto d
	}
	bf = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[153])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if Z == 0 {
		goto I
	}
	bh = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	j = bh
J:
	if j != 0 {
		goto K
	}
	l = f
	n = g
	o = i
	goto d
L:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto M
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, O, aX)
	a = m.M
	if aY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	P = Fn6823(m, C)
	a = m.M
	if P == 0 {
		goto h
	}
	d = P
	goto i
N:
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	J = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	C = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if p == 0 {
		goto L
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		d = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
	d = p
	goto i
l:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	c = v
	goto j
m:
	B = 0
	aM = m.G1
	aN = Fn6957(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aM+48789, B)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < B {
		goto N
	}
	if l2 != 0 {
		c = h
		goto j
	}
	if h != 0 {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 48789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125401
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+124823, b+32)
	a = m.M
	goto a
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
A:
	a2 = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	e = a2
	goto B
C:
	a6 = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	f = a6
	goto D
E:
	ba = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	g = ba
	goto F
G:
	be = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	i = be
	goto H
I:
	bi = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	j = bi
	goto J
K:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G43
	if bj == bk {
		goto Q
	}
	q = d
	ae = b + 64 | 4
	k = 0
	af = -2147483643
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ag = Fn6812(m, q, ae, af)
	a = m.M
	if k == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if ag != 0 {
		s = ag
		goto n
	}
	goto h
Q:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	q = E
	ae = b + 64
	k = F
	af = 6
	goto R
}
func Fn9366(m *base.Module, l0 int32) {
	a := m.M
	var aS, aT, aU, aV, aW, aX, aY, b, H, I, c, J, K, d, L, N int32
	var e, O, P, f, Q, R, g, S, T, h, U, V, i, W, X, j int32
	var Y, Z, k, aa, ab, l, ac, ad, n, ae, af, o, ag, ah, p, ai int32
	var aj, q, ak, al, r, am, an, s, ao, ap, t, aq, ar, u, as, at int32
	var v, au, av, w, aw, ax, x, ay, az, y, aA, aB, z, aC, aD, A int32
	var aE, aF, B, aG, aH, C, aI, aJ, D, aK, aL, E, aM, aN, F, aO int32
	var aP, aZ, aQ, G, a0, aR, a1 int32
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+196))
	if aT == 0 {
		goto a
	}
	aU = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aU != 0 {
		goto a
	}
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if aX != aV+5725 {
		goto a
	}
	aY = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aY != 0 {
		goto F
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	aZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	if 7 < G {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if a0 != 136 {
		goto G
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154]))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(aR+981428+G<<2)+uint32(_consts[155]))) = l0
	return
F:
	return
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(aQ)+160))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto F
}
func Fn9431(m *base.Module, l0 int32) {
	a := m.M
	var aS, aT, aU, aV, aW, aX, aY, b, H, I, c, J, K, d, L, N int32
	var e, O, P, f, Q, R, g, S, T, h, U, V, i, W, X, j int32
	var Y, Z, k, aa, ab, l, ac, ad, n, ae, af, o, ag, ah, p, ai int32
	var aj, q, ak, al, r, am, an, s, ao, ap, t, aq, ar, u, as, at int32
	var v, au, av, w, aw, ax, x, ay, az, y, aA, aB, z, aC, aD, A int32
	var aE, aF, B, aG, aH, C, aI, aJ, D, aK, aL, E, aM, aN, F, aO int32
	var aP, aZ, aQ, G, a0, aR, a1 int32
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+196))
	if aT == 0 {
		goto a
	}
	aU = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aU != 0 {
		goto a
	}
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if aX != aV+5751 {
		goto a
	}
	aY = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aY != 0 {
		goto F
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	aZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[156])))
	if 7 < G {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if a0 != 132 {
		goto G
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[156]))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(aR+981428+G<<2)+uint32(_consts[157]))) = l0
	return
F:
	return
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(aQ)+160))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto F
}
func Fn9620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aH, b, aI, A, B, K, C, aJ, aK, h, s, aL, aM, aN, t int32
	var L, f, aO, N, aP, O, aQ, u, aR, aS, aT, P, Q, aU, i, R int32
	var S, aV, T, U, V, W, aW, D, aX, l, X, Y, aY, aZ, a0, Z int32
	var c, a1, aa, a2, ab, a3, a4, d, v, ac, a5, a6, E, F, ad, ae int32
	var af, ag, n, j, ah, ai, G, o, aj, ak, al, am, a7, an, a8, ao int32
	var a9, ba, g, ap, w, aq, H, bb, bc, x, bd, be, p, I, ar, as int32
	var q, at, au, av, aw, ax, ay, az, aA, k, aB, aC, y, aD, e, z int32
	var aE, aF, aG, r int32
	var bf int64
	_, _ = aN, aT
	J = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aI = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == J {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 92322
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+124823, b)
	a = m.M
a:
	aG = m.G1
	Fn9193(m, aG+92288, 858, aG+967)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	if i != 0 {
		goto w
	}
	y = 867
f:
	aD = m.G1
	Fn9193(m, aD+92288, y, aD+967)
	a = m.M
x:
	e = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		r = e
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		r = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = e
	goto c
y:
	aU = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	i = aU
	goto k
z:
	if h == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
g:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[159])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto y
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	i = aQ
	goto k
i:
	if l2 != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	f = t
	goto g
j:
	C = 0
	aJ = m.G1
	aK = Fn9492(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aJ+92322, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < C {
		goto z
	}
	if l2 != 0 {
		f = h
		goto g
	}
	if h != 0 {
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 92322
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125401
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+124823, b+32)
	a = m.M
	goto a
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
w:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	aV = m.G5
	if i != aV {
		goto C
	}
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		e = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	e = V
	goto b
C:
	W = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[160])))
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[161])))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aW, D, aX)
	a = m.M
	if l == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		c = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	c = l
m:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[162])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto E
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a3
F:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto G
	}
	if 1073741823 < v {
		goto n
	}
	ac = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G43
	if a5 == a6 {
		goto H
	}
	n = d
	j = 0
	ah = b + 60
	ai = -2147483648
I:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	o = Fn9203(m, n, ah, ai, G)
	a = m.M
	if j == G {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if o != 0 {
		goto J
	}
	y = 869
	goto f
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto p
	}
	aY = m.G11
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, Y, aZ)
	a = m.M
	if a0 != 0 {
		goto K
	}
	y = 869
	goto f
p:
	Z = Fn9213(m, D)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	y = 869
	goto f
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
E:
	a4 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a4
	goto F
d:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		e = k
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = k
	goto b
G:
	if 1073741823 < v {
		goto q
	}
	az = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aA = m.G1
	Fn9193(m, aA+92288, 869, aA+967)
	a = m.M
	goto x
H:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
L:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
M:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	n = E
	j = F
	ah = b + 56
	ai = 1
	goto I
J:
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[159])))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ao == 0 {
		goto N
	}
	a9 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	g = a9
O:
	if g != 0 {
		goto P
	}
	q = 870
e:
	at = m.G1
	Fn9193(m, at+92288, q, at+967)
	a = m.M
	k = 0
	goto d
N:
	ba = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	g = ba
	goto O
Q:
	if 1073741823 < w {
		goto s
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ay = m.G1
	Fn9193(m, ay+92288, 870, ay+967)
	a = m.M
	k = 0
	goto d
R:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		k = au
		goto d
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	k = aw
	goto d
P:
	ap = Fn9508(m, o, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap < 0 {
		goto Q
	}
	if 1073741823 < w {
		goto t
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if ap == 0 {
		goto R
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	x = 871
	bd = m.G6
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	p = Fn9203(m, be, b+60, -2147483647, H)
	a = m.M
	if p == H {
		q = x
		goto e
	}
	I = 0
	Fn9242(m, p, I, I, I)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		q = x
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		q = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = x
	goto e
}
func Fn9623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, Q, aQ, r, R, z, S, A, T, B, aR, aS, C, U, D int32
	var V, s, aT, aU, aV, E, aW, aX, W, F, G, X, aY, Y, Z, H int32
	var h, i, aZ, a0, a1, a2, aa, ab, I, j, a3, J, a4, k, ac, ad int32
	var a5, a6, a7, ae, e, a8, af, a9, ag, ba, bb, d, ah, ai, bc, aj int32
	var bd, ak, be, bf, f, t, al, am, an, ao, K, bg, bh, ap, bi, bj int32
	var l, L, aq, ar, as, bk, at, bl, au, bm, bn, av, aw, ax, ay, az int32
	var aA, u, aB, aC, aD, N, O, c, aE, P, aF, n, o, aG, aH, g int32
	var v, aI, aJ, p, w, bo, bp, bq, x, aK, aL, y, aM, aN, aO, q int32
	var br int64
	_, _ = aV, bq
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	br = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	R = l1 + l2<<2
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 34074
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 30796
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+124823, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aO = m.G1
	Fn9193(m, aO+34040, 905, aO+967)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 34074
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, w+124823, b+32)
	a = m.M
	goto c
v:
	p = h + 2
	goto b
w:
	p = h + 3
	goto b
f:
	ab = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[160])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[166])))
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a3, J, a4)
	a = m.M
	if k == 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	e = k
l:
	a8 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[167])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ag == 0 {
		goto y
	}
	ba = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	d = ba
z:
	if d != 0 {
		goto A
	}
	u = e
B:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB <= 1073741823 {
		goto C
	}
	c = 906
a:
	aE = m.G1
	Fn9193(m, aE+34040, c, aE+967)
	a = m.M
	P = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aF == P {
		g = P
		goto h
	}
	n = P
	o = aF
m:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		g = n
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		g = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		q = g
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		q = g
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		q = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = g
	goto e
n:
	W = (2 - l2) & 3
	if W == 0 {
		H = l2
		goto D
	}
	F = l2
	G = b + 72 + l2<<2
	X = W
E:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		p = F
		goto b
	}
	Y = F + 1
	Z = X + -1
	if Z != 0 {
		F = Y
		G = G + 4
		X = Z
		goto E
	}
	H = Y
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 72 + H<<2
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aZ == 0 {
		p = h
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a0 != 0 {
		goto G
	}
	p = h + 1
	goto b
s:
	E = 0
	aW = m.G1
	aX = Fn9492(m, l3, R, b+56, E, b+72, l2, r, aW+34074, E)
	a = m.M
	if aX < E {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aR = m.G1
	aS = Fn9492(m, l3, R, b+56, B, b+72, l2, r, aR+34074, B)
	a = m.M
	if aS < B {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto k
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a1 == 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a2 == 0 {
		goto w
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto F
	}
	goto f
x:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto o
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ad, a6)
	a = m.M
	if a7 != 0 {
		goto L
	}
	c = 906
	goto a
o:
	ae = Fn9213(m, J)
	a = m.M
	if ae != 0 {
		e = ae
		goto l
	}
	c = 906
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
y:
	bb = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	d = bb
	goto z
i:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c = O
	goto a
A:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bc = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[168])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ak == 0 {
		goto M
	}
	be = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, aj)
	a = m.M
	f = be
N:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto O
	}
	if 1073741823 < t {
		goto q
	}
	al = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = m.Env.PyObject_IsInstance(m, I, f)
	a = m.M
	if am != -1 {
		goto P
	}
	u = f
	goto B
M:
	bf = m.Env.PyObject_GetAttr(m, d, aj)
	a = m.M
	f = bf
	goto N
O:
	if t <= 1073741823 {
		goto Q
	}
	c = 906
	goto a
P:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if am != 0 {
		goto R
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	ap = 907
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	l = Fn9203(m, bj, b+60, -2147483647, K)
	a = m.M
	if l == K {
		c = ap
		goto a
	}
	L = 0
	Fn9242(m, l, L, L, L)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		c = ap
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	as = 907
	if ar == 0 {
		N = l
		O = as
		goto i
	}
	c = as
	goto a
R:
	bk = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[170])))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if au == 0 {
		goto S
	}
	bm = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, j, at, I)
	a = m.M
	av = bm
T:
	if 0 <= av {
		goto U
	}
	c = 908
	goto a
S:
	bn = m.Env.PyObject_SetAttr(m, j, at, I)
	a = m.M
	av = bn
	goto T
U:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		n = aw
		o = j
		goto m
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	n = ay
	o = j
	goto m
Q:
	az = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	aA = 906
	if az != 0 {
		c = aA
		goto a
	}
	N = d
	O = aA
	goto i
C:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	aD = 906
	if aC != 0 {
		c = aD
		goto a
	}
	N = u
	O = aD
	goto i
}
func Fn9653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, y, aS, z, A, Q, B, R, C, S, D, T, E, aT, aU int32
	var U, aV, V, aW, W, f, aX, F, aY, G, aZ, k, X, H, I, Y int32
	var J, Z, K, aa, a0, ab, a1, ac, g, a2, ad, ae, a3, a4, a5, d int32
	var af, l, L, N, O, ag, a6, ah, ai, n, a7, a8, aj, ak, al, am int32
	var c, an, ao, ap, aq, a9, h, ba, bb, bc, bd, be, o, ar, as, i int32
	var at, au, av, aw, ax, ay, e, p, az, aA, q, aB, aC, r, aD, aE int32
	var s, aF, aG, P, t, bf, bg, bh, u, aH, aI, v, aJ, aK, w, aL int32
	var aM, x, aN, aO, aP, j int32
	var aQ, bi, bj int64
	_, _, _, _ = a2, a5, a7, bh
	aR = m.G0
	b = aR - 112
	m.G0 = b
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	bi = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59798
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30796
	a2 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = g + 6360
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 3 {
		goto z
	}
	ae = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+124823, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aP = m.G1
	Fn9193(m, aP+59764, 1017, aP+967)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 59798
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, t+124823, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[174])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[175])))
	if ag < 1 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a6 != 92 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[175]))) = ai
	n = *(*int32)(unsafe.Add(a, uint32(ah+981428+ai<<2)+uint32(_consts[181])))
	base.MemoryFill(m, n, int32(0), int32(92))
	a7 = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
B:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
F:
	a9 = m.G2
	h = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	o = Fn9518(m, ba, a9+5779, bb, c, bc, bd, be)
	a = m.M
	if o == 0 {
		i = c
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		e = o
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		ax = c
		ay = o
		goto t
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		j = e
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		j = e
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = e
	goto c
n:
	switch l2 + -3 {
	case 0:
		H = 0
		goto u
	case 1:
		goto G
	default:
		goto w
	}
o:
	E = 0
	aT = m.G1
	aU = Fn9492(m, l3, l1+l2<<2, b+64, E, b+96, l2, z, aT+59798, E)
	a = m.M
	if aU < E {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		f = U
		goto H
	}
	aV = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto I
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	f = W
H:
	if 2 < uint32(l2) {
		d = f
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aX != 0 {
		goto J
	}
	P = l2
	goto i
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto q
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto r
J:
	F = l2 + 1
	if F == 3 {
		d = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if aY == 0 {
		P = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		d = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if aZ == 0 {
		P = G
		goto i
	}
	d = f
	goto a
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		d = H
		goto a
	}
	a0 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ab {
		goto R
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ab + 1
R:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	d = ac
	goto a
G:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	H = k
	goto u
x:
	ad = g + 7330
	goto y
z:
	ae = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = ay
	goto d
j:
	at = m.G1
	Fn9193(m, at+59764, 1017, at+967)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		e = 0
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	aw = 0
	if av != 0 {
		e = aw
		goto d
	}
	ax = i
	ay = aw
	goto t
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+152))
	aj = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if aj != 0 {
		c = aj
		goto B
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		i = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	i = am
	goto j
}
func Fn9711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, z, N, A, O, B, aO, aP, C, P, D int32
	var Q, q, aQ, aR, aS, E, aT, aU, R, F, G, S, aV, T, U, H int32
	var g, h, aW, aX, aY, aZ, V, a0, W, i, I, a1, X, a2, a3, d int32
	var a4, a5, a6, a7, Y, Z, aa, ab, a8, ac, a9, ad, ba, bb, c, ae int32
	var af, bc, bd, j, J, ag, ah, ai, be, bf, bg, bh, bi, bj, bk, bl int32
	var aj, ak, bm, k, e, al, am, bn, an, bo, ao, bp, bq, ap, r, aq int32
	var ar, as, at, au, av, s, t, aw, ax, ay, az, f, aA, l, u, aB int32
	var aC, v, aD, aE, n, w, br, bs, bt, x, aF, aG, y, aH, aI, aJ int32
	var o int32
	var bu, bv, bw, aK, aL int64
	var bx float64
	_, _ = aS, bt
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 90613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+124823, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aJ = m.G1
	Fn9193(m, aJ+90579, 1985, aJ+967)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 90613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+124823, b+32)
	a = m.M
	goto d
x:
	n = g + 2
	goto b
y:
	n = g + 3
	goto b
g:
	a0 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[184])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if X == 0 {
		goto z
	}
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, I, W)
	a = m.M
	d = a2
A:
	if d != 0 {
		goto B
	}
	f = 1987
a:
	aA = m.G1
	Fn9193(m, aA+90579, f, aA+967)
	a = m.M
	l = 0
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		o = l
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		o = l
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		o = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = l
	goto f
n:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto C
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
D:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if aV == 0 {
		n = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto D
	}
	H = T
C:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 72 + H<<2
E:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == 0 {
		n = g
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aX != 0 {
		goto F
	}
	n = g + 1
	goto b
u:
	E = 0
	aT = m.G1
	aU = Fn9492(m, l3, L, b+56, E, b+72, l2, p, aT+90613, E)
	a = m.M
	if aU < E {
		goto d
	}
	goto n
k:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aO = m.G1
	aP = Fn9492(m, l3, L, b+56, B, b+72, l2, p, aO+90613, B)
	a = m.M
	if aP < B {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto n
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
F:
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aY == 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aZ == 0 {
		goto y
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto g
z:
	a3 = m.Env.PyObject_GetAttr(m, I, W)
	a = m.M
	d = a3
	goto A
B:
	a4 = m.G31
	if d == a4 {
		goto o
	}
	a5 = m.G30
	if d == a5 {
		goto o
	}
	a6 = m.G5
	if d != a6 {
		goto K
	}
o:
	a7 = m.G31
	Z = base.B2i32(d == a7)
L:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if Z == 0 {
		goto j
	}
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[185])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ad == 0 {
		goto M
	}
	ba = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	c = ba
N:
	ae = 1988
	if c == 0 {
		f = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G36
	bd = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[186])))
	if af != bc {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&1 == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	e = j
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[185])))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ao == 0 {
		goto Q
	}
	bp = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, i, an, e)
	a = m.M
	ap = bp
R:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap < 0 {
		goto S
	}
	if 1073741823 < r {
		goto j
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		l = ar
		goto m
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	l = at
	goto m
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = az
	goto a
t:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		f = t
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		f = t
		goto a
	}
	ay = s
	az = t
	goto s
K:
	Y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto L
	}
	s = d
	t = 1987
	goto t
S:
	if 1073741823 < r {
		f = ae
		goto a
	}
	au = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 1988
	if au != 0 {
		f = av
		goto a
	}
	ay = e
	az = av
	goto s
M:
	bb = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	c = bb
	goto N
c:
	if k != 0 {
		e = k
		goto q
	}
	s = c
	t = 1988
	goto t
T:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah != 0 {
		goto U
	}
	ak = aj
V:
	bm = m.Env.PyLong_FromLong(m, ak+1)
	a = m.M
	k = bm
	goto c
O:
	bj = m.G35
	if af != bj {
		goto W
	}
	bx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bk = m.Env.PyFloat_FromDouble(m, base.F64_add(bx, float64(1)))
	a = m.M
	k = bk
	goto c
P:
	ah = J & 2
	ai = int32(uint32(J) >> 3)
	if ai == 1 {
		goto T
	}
	if ai != 2 {
		goto X
	}
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aK = bv<<30 | bw
	if ah != 0 {
		goto Y
	}
	aL = aK
Z:
	be = m.Env.PyLong_FromLongLong(m, aL+1)
	a = m.M
	k = be
	goto c
X:
	bf = m.G36
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	k = bi
	goto c
Y:
	aL = 0 - aK
	goto Z
W:
	bl = m.Env.PyNumber_InPlaceAdd(m, c, j)
	a = m.M
	k = bl
	goto c
U:
	ak = 0 - aj
	goto V
Q:
	bq = m.Env.PyObject_SetAttr(m, i, an, e)
	a = m.M
	ap = bq
	goto R
}
func Fn10143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, r, G, aN, z, aO, s, H, I, aP, aQ, aR, J, j, aS, K int32
	var aT, L, aU, aV, k, w, N, O, aW, P, aX, Q, aY, aZ, b, R int32
	var S, a0, a1, a2, a3, T, U, o, V, W, a4, A, a5, t, X, Y int32
	var a6, a7, a8, Z, l, a9, aa, ba, ab, bb, bc, n, ac, ad, bd, ae int32
	var be, af, bf, bg, e, ag, ah, bh, bi, bj, bk, ai, aj, ak, al, am int32
	var an, ao, ap, bl, B, bm, u, aq, ar, bn, bo, bp, as, x, C, at int32
	var au, h, bq, av, br, aw, bs, bt, f, y, ax, ay, az, bu, bv, i int32
	var aA, D, aB, aC, aD, bw, bx, by, bz, aE, p, q, aF, aG, E, aH int32
	var c, aI, aJ, aK, aL, bA, bB, g, v, F, d int32
	aM = m.G0
	r = aM - 16
	m.G0 = r
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[187])))
	z = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[188])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		j = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	j = s
f:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[189])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if L == 0 {
		goto y
	}
	aU = m.T0[L].(func(*base.Module, int32, int32) int32)(m, j, K)
	a = m.M
	k = aU
z:
	w = 12
	if k == 0 {
		p = j
		q = w
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aW = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[190])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Q == 0 {
		goto A
	}
	aY = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, k, P)
	a = m.M
	b = aY
B:
	if b == 0 {
		x = k
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	a0 = m.G31
	if b == a0 {
		goto j
	}
	a1 = m.G30
	if b == a1 {
		goto j
	}
	a2 = m.G5
	if b != a2 {
		goto C
	}
j:
	a3 = m.G31
	U = base.B2i32(b == a3)
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		goto E
	}
	if 1073741823 < o {
		goto k
	}
	V = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	W = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[187])))
	A = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[188])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a4, A, a5)
	a = m.M
	if t == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		l = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
	l = t
l:
	a9 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[189])))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ab == 0 {
		goto G
	}
	bb = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l, aa)
	a = m.M
	n = bb
H:
	if n == 0 {
		p = l
		q = w
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[191])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if af == 0 {
		goto I
	}
	bf = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, ae)
	a = m.M
	e = bf
J:
	if e == 0 {
		x = n
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	bh = m.G31
	if e == bh {
		goto o
	}
	bi = m.G30
	if e == bi {
		goto o
	}
	bj = m.G5
	if e != bj {
		goto K
	}
o:
	bk = m.G31
	aj = base.B2i32(e == bk)
L:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if aj == 0 {
		goto M
	}
	am = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		d = am
		goto b
	}
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	d = ao
b:
	m.G0 = r + 16
	return d
q:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bA = m.G30
	bB = m.G31
	if aJ != 0 {
		goto N
	}
	g = bA
O:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		d = g
		goto b
	}
	F = v + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if v == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 2
	if 1073741821 < v {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto b
a:
	aI = m.G1
	Fn10104(m, aI+83449, c, aI+1990)
	a = m.M
	d = 0
	goto b
x:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto s
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, I, aQ)
	a = m.M
	if aR != 0 {
		goto P
	}
	c = 12
	goto a
s:
	J = Fn10110(m, z)
	a = m.M
	if J != 0 {
		j = J
		goto f
	}
	c = 12
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
y:
	aV = m.Env.PyObject_GetAttr(m, j, K)
	a = m.M
	k = aV
	goto z
Q:
	E = 13
	if 1073741823 < y {
		c = E
		goto a
	}
	aH = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = E
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		c = q
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
	goto a
A:
	aZ = m.Env.PyObject_GetAttr(m, k, P)
	a = m.M
	b = aZ
	goto B
d:
	bq = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[192])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aw == 0 {
		goto R
	}
	bs = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	f = bs
S:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto Q
	}
	if 1073741823 < y {
		goto t
	}
	ax = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
T:
	az = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	i = m.Env.PyObject_VectorcallMethod(m, bv, r+8, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto e
	}
	D = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		aC = D
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB
U:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if i != 0 {
		goto V
	}
	c = 13
	goto a
h:
	C = 12
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		c = C
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = C
	goto a
C:
	T = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if T < 0 {
		p = b
		q = w
		goto c
	}
	U = T
	goto D
E:
	if 1073741823 < o {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	if o == 1073741823 {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		d = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = b
	goto b
F:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto u
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, Y, a7)
	a = m.M
	if a8 != 0 {
		goto W
	}
	c = 12
	goto a
u:
	Z = Fn10110(m, A)
	a = m.M
	if Z != 0 {
		l = Z
		goto l
	}
	c = 12
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
G:
	bc = m.Env.PyObject_GetAttr(m, l, aa)
	a = m.M
	n = bc
	goto H
I:
	bg = m.Env.PyObject_GetAttr(m, n, ae)
	a = m.M
	e = bg
	goto J
K:
	ai = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ai < 0 {
		p = e
		q = w
		goto c
	}
	aj = ai
	goto L
M:
	ap = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[187])))
	B = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[195])))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bl, B, bm)
	a = m.M
	if u == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
	h = u
	goto d
X:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ar, bo)
	a = m.M
	if bp != 0 {
		goto Y
	}
	c = 13
	goto a
v:
	as = Fn10110(m, B)
	a = m.M
	if as != 0 {
		h = as
		goto d
	}
	c = 13
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
R:
	bt = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	f = bt
	goto S
V:
	bw = m.G31
	if i == bw {
		goto w
	}
	bx = m.G30
	if i == bx {
		goto w
	}
	by = m.G5
	if i != by {
		goto Z
	}
w:
	bz = m.G31
	aJ = base.B2i32(i == bz)
	goto q
Z:
	aE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aE {
		aJ = aE
		goto q
	}
	p = i
	q = 13
	goto c
N:
	g = bB
	goto O
}
func Fn10230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aF, b, K, o, L, w, N, x, O, y, P, aG, aH, z, Q int32
	var A, R, B, S, p, aI, aJ, aK, aL, aM, T, U, C, D, aN, E int32
	var F, g, h, aO, aP, aQ, aR, V, i, k, d, e, aS, aT, aU, W int32
	var X, Y, q, G, aV, aW, aX, Z, aa, aY, aZ, c, ab, ac, ad, a0 int32
	var a1, r, ae, H, af, ag, ah, ai, aj, a2, ak, a3, al, a4, a5, am int32
	var an, ao, ap, aq, ar, I, j, as, at, f, au, av, aw, ax, l, s int32
	var a6, a7, a8, t, ay, az, u, aA, aB, v, aC, aD, aE, n int32
	var a9, ba int64
	_, _ = aK, a8
	J = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == J {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30796
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+124823, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aE = m.G1
	Fn10183(m, aE+101148, 53, aE+1325)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30796
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+124823, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
y:
	l = l2 + D
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	aS = m.G1
	aT = m.G6
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+55529)
	a = m.M
o:
	ar = m.G1
	Fn10183(m, ar+101148, 54, ar+1325)
	a = m.M
	I = 0
	if d == I {
		f = I
		goto h
	}
	j = I
i:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		f = j
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		f = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
h:
	if k == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if i == 0 {
		n = f
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		n = f
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = f
	goto d
p:
	T = 3
	U = l2 & T
	if U == T {
		F = l2
		goto A
	}
	C = b + 80 + l2<<2
	D = 0
B:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		goto y
	}
	E = D + 1
	if U^E != 3 {
		C = C + 4
		D = E
		goto B
	}
	F = l2 + E
A:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + F<<2
	h = F
C:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO == 0 {
		l = h
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aP != 0 {
		goto D
	}
	l = h + 1
	goto a
t:
	aL = m.G1
	aM = Fn10224(m, l3, L, b+64, b+80, l2, o, aL+104311)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto p
l:
	if l2 != 3 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	aG = m.G1
	aH = Fn10224(m, l3, L, b+64, b+80, l2, o, aG+104311)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aR == 0 {
		goto x
	}
	V = h + 4
	if V != 3 {
		g = g + 16
		h = V
		goto C
	}
	goto e
z:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[198])))
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[199])))
	if G != aV {
		goto L
	}
	Z = 24
M:
	aa = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if aa == 0 {
		goto q
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, X, -2147483646, 0)
	a = m.M
	c = aY
N:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto k
	}
	H = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ag = H
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto k
	}
	ag = af
P:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if r == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	a2 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[201])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if al == 0 {
		goto Q
	}
	a4 = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, d, ak, i)
	a = m.M
	am = a4
R:
	if -1 < am {
		goto S
	}
	an = m.G1
	Fn10183(m, an+101148, 55, an+1325)
	a = m.M
	j = 0
	goto i
q:
	aZ = m.Env.PyObject_VectorcallDict(m, q, X, int32(-2147483646), int32(0))
	a = m.M
	c = aZ
	goto N
L:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if aW&8 == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)+28))
	Z = aX
	goto M
Q:
	a5 = m.Env.PyObject_SetAttr(m, d, ak, i)
	a = m.M
	am = a5
	goto R
S:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto i
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto i
}
func Fn10518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, aP, d, u, aQ, aR, I, aS, aT, aU, aV, J, v, aW, K, aX int32
	var aY, c, w, L, j, N, aZ, a0, a1, a2, k, a3, a4, l, O, P int32
	var Q, R, S, T, U, V, W, x, X, Y, q, Z, aa, ab, y, a5 int32
	var ac, z, a6, ad, a7, a8, e, ae, a9, A, ba, n, af, ag, bb, bc int32
	var bd, ah, f, be, ai, bf, aj, bg, bh, i, ak, al, am, an, ao, ap int32
	var bi, bj, h, bk, aq, bl, ar, bm, bn, g, as, at, bo, bp, B, C int32
	var au, av, aw, ax, D, o, ay, az, bq, br, p, aA, aB, r, aC, aD int32
	var aE, aF, aG, bs, E, aH, aI, aJ, s, t, aK, aL, F, G, aM, b int32
	var bt, aN, bu, aO int32
	H = 0
	aP = m.G0
	d = aP - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto w
	case 1:
		goto x
	default:
		aO = H
	}
y:
	m.G0 = d + 16
	return aO
e:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = bu
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10281(m, l0)
	a = m.M
	goto e
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto b
	}
	aN = m.G1
	Fn10451(m)
	a = m.M
	Fn10270(m, aN+59877, b, aN+1767)
	a = m.M
	goto b
f:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aM
	if aM != 0 {
		b = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = G
	goto a
c:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		b = t
		goto a
	}
	aL = aK
	F = s
	G = t
	goto f
g:
	a5 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[207])))
	z = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ad == 0 {
		goto z
	}
	a7 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, z, ac)
	a = m.M
	e = a7
A:
	if e != 0 {
		goto B
	}
	b = 547
	goto a
C:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab <= 1073741823 {
		goto D
	}
	b = 541
	goto a
x:
	if l2 != 0 {
		goto g
	}
	b = 540
	goto a
w:
	aR = m.G5
	if l2 == aR {
		goto E
	}
	I = 534
	if l2 == 0 {
		b = I
		goto a
	}
	aS = m.G1
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+79133)
	a = m.M
	b = I
	goto a
E:
	aV = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[202])))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if K == 0 {
		goto F
	}
	aX = m.T0[K].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	c = aX
G:
	w = 540
	if c == 0 {
		b = w
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
H:
	j = m.G1
	N = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	k = Fn10263(m, j+846688, N, aZ, u, a0, a1, a2)
	a = m.M
	if k == N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	l = m.Env.PyObject_VectorcallMethod(m, a4, d+4, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		b = w
		goto a
	}
	U = Fn10450(m, l0, l, d+12)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if U == 1 {
		goto I
	}
	if U != 0 {
		b = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto g
F:
	aY = m.Env.PyObject_GetAttr(m, v, J)
	a = m.M
	c = aY
	goto G
I:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
D:
	y = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		aL = y
		F = c
		G = 541
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = c
	t = 541
	goto c
z:
	a8 = m.Env.PyObject_GetAttr(m, z, ac)
	a = m.M
	e = a8
	goto A
B:
	ae = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[205])))
	A = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[209])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a9, A, ba)
	a = m.M
	if n == 0 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		f = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	f = n
m:
	be = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[210])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aj == 0 {
		goto K
	}
	bg = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	i = bg
L:
	if i == 0 {
		E = f
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if e != i {
		goto M
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[211])))
	h = Fn10265(m, bj)
	a = m.M
	if h != 0 {
		goto N
	}
	b = 548
	goto a
n:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aJ = 547
	if E == 0 {
		b = aJ
		goto a
	}
	s = E
	t = aJ
	goto c
s:
	E = 0
	goto n
J:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto O
	}
	bb = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, ag, bc)
	a = m.M
	if bd == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ah = Fn10277(m, A)
	a = m.M
	if ah == 0 {
		goto s
	}
	f = ah
	goto m
K:
	bh = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	i = bh
	goto L
M:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		goto b
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aG + 1
	goto b
N:
	bk = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[212])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ar == 0 {
		goto P
	}
	bm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	g = bm
Q:
	if g != 0 {
		goto R
	}
	s = h
	t = 548
	goto c
P:
	bn = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	g = bn
	goto Q
R:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bp = m.G43
	if bo == bp {
		goto S
	}
	D = 0
	o = g
	ay = d + 8
	az = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br
	p = Fn10269(m, o, ay, az)
	a = m.M
	Fn10236(m, D)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	r = 548
	if p == 0 {
		b = r
		goto a
	}
	aC = 0
	Fn10303(m, p, aC, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		b = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = r
	goto a
S:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av + 1
V:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	D = C
	o = B
	ay = d + 4
	az = 2
	goto T
}
func Fn10823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, H, aH, p, I, y, J, z, K, aI, aJ, A, L, B, N int32
	var q, aK, aL, aM, aN, aO, O, C, D, P, aP, Q, R, E, g, h int32
	var aQ, aR, aS, aT, S, aU, e, aV, aW, T, f, U, V, W, X, aX int32
	var aY, c, Y, Z, aa, ab, ac, ad, aZ, a0, d, ae, af, r, a1, a2 int32
	var a3, a4, ag, ah, ai, aj, ak, a5, a6, a7, s, al, am, an, ao, k int32
	var ap, aq, ar, as, at, l, F, G, au, i, j, av, aw, t, ax, ay int32
	var u, az, aA, n, v, a8, a9, ba, w, aB, aC, x, aD, aE, aF, o int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30796
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+124823, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn10708(m, aF+5715, 71, aF+1833)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 5736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30796
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+124823, b+32)
	a = m.M
	goto c
z:
	n = g + 2
	goto a
A:
	n = g + 3
	goto a
f:
	aU = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = m.G30
	aW = m.G31
	T = base.B2i32(e == aW)
	f = 0
B:
	if T|(base.B2i32(e == aV)|base.B2i32(e == aU)) != 0 {
		V = T
		goto n
	}
	U = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= U {
		V = U
		goto n
	}
	F = f
	G = 73
o:
	au = m.G1
	Fn10708(m, au+5715, G, au+1833)
	a = m.M
	i = F
	j = 0
p:
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = j
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		o = j
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
D:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		n = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto D
	}
	E = Q
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		n = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto F
	}
	n = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn10815(m, l3, I, b+56, b+72, l2, p, aN+5736)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto q
l:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aI = m.G1
	aJ = Fn10815(m, l3, I, b+56, b+72, l2, p, aI+5736)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto m
F:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto E
	}
	goto f
b:
	F = c
	G = l
	goto o
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		l = r
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		l = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = r
	goto b
g:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq <= 1073741823 {
		goto L
	}
	i = k
	j = ap
	goto p
M:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
N:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if s != 0 {
		goto O
	}
	l = 76
	goto b
n:
	if V == 0 {
		k = f
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
P:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if c == 0 {
		F = f
		G = 74
		goto o
	}
	if f == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
Q:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	r = 75
	if d == 0 {
		l = r
		goto b
	}
	a1 = m.G31
	if d == a1 {
		goto u
	}
	a2 = m.G30
	if d == a2 {
		goto u
	}
	a3 = m.G5
	if d != a3 {
		goto R
	}
u:
	a4 = m.G31
	ah = base.B2i32(d == a4)
S:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if ah != 0 {
		f = c
		goto B
	}
	goto M
R:
	ag = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ag < 0 {
		goto K
	}
	ah = ag
	goto S
O:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		k = c
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		k = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = c
	goto g
L:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	i = k
	j = ar
	goto p
}
func Fn11329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aG, b, aH, v, w, D, aI, aJ, h, n, aK, aL, aM, o, E int32
	var c, aN, F, aO, G, aP, p, aQ, aR, aS, H, I, aT, j, J, K int32
	var aU, L, aV, aW, N, aX, aY, k, x, O, P, Q, aZ, R, a0, S int32
	var a1, a2, e, T, U, V, a3, a4, i, W, y, X, Y, Z, a5, aa int32
	var a6, ab, a7, a8, ac, ad, ae, a9, af, ba, ag, bb, bc, f, bd, be int32
	var bf, bg, ah, ai, aj, ak, bh, al, bi, am, bj, bk, g, an, ao, bl int32
	var bm, bn, q, ap, z, aq, ar, as, at, au, bo, av, bp, aw, bq, br int32
	var A, r, s, ax, ay, az, aA, d, aB, B, aC, t, u, aD, aE, aF int32
	var l int32
	var bs int64
	_, _ = aM, aS
	C = 0
	aG = m.G0
	b = aG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aH = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == C {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 37747
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125401
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+124823, b)
	a = m.M
b:
	aF = m.G1
	Fn11032(m, aF+37698, 1230, aF+933)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	if j != 0 {
		goto q
	}
	d = 1231
a:
	aB = m.G1
	Fn11032(m, aB+37698, d, aB+933)
	a = m.M
	B = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC == B {
		l = B
		goto c
	}
	t = B
	u = aC
r:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		l = t
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto c
s:
	aT = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	j = aT
	goto j
t:
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	aN = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[220])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if G == 0 {
		goto s
	}
	aP = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	j = aP
	goto j
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto d
i:
	aI = m.G1
	aJ = Fn11199(m, l3, l1+l2<<2, b+56, b+52, l2, v, aI+37747)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aJ < 0 {
		goto t
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 37747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125401
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+124823, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
q:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aU = m.G5
	if j == aU {
		goto w
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	N = 1232
	aX = m.G6
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	k = Fn11037(m, aY, b+60, -2147483647)
	a = m.M
	if k == L {
		d = N
		goto a
	}
	x = 0
	Fn11082(m, k, x, x, x)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		d = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1232
	if P != 0 {
		d = Q
		goto a
	}
	az = k
	aA = Q
x:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = aA
	goto a
w:
	aZ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[221])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if S == 0 {
		goto y
	}
	a1 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = a1
z:
	T = 1233
	if e == 0 {
		d = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
A:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto e
	}
	y = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		Y = y
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto e
	}
	Y = X
B:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if i == 0 {
		d = T
		goto a
	}
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[220])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ab == 0 {
		goto C
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, i)
	a = m.M
	ac = a7
D:
	if 0 <= ac {
		goto E
	}
	r = i
	s = 1233
F:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		d = s
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		d = s
		goto a
	}
	az = r
	aA = s
	goto x
y:
	a2 = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = a2
	goto z
C:
	a8 = m.Env.PyObject_SetAttr(m, c, aa, i)
	a = m.M
	ac = a8
	goto D
E:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	a9 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[224])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ag == 0 {
		goto G
	}
	bb = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	f = bb
H:
	if f != 0 {
		goto I
	}
	d = 1234
	goto a
G:
	bc = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	f = bc
	goto H
I:
	bd = m.G31
	if f == bd {
		goto m
	}
	be = m.G30
	if f == be {
		goto m
	}
	bf = m.G5
	if f != bf {
		goto J
	}
m:
	bg = m.G31
	ai = base.B2i32(f == bg)
K:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if ai != 0 {
		goto f
	}
	bh = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[220])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if am == 0 {
		goto L
	}
	bj = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	g = bj
M:
	an = 1235
	if g == 0 {
		d = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
N:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	q = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto g
	}
	z = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		ar = z
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq
O:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if q == 0 {
		d = an
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	bo = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[220])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aw == 0 {
		goto P
	}
	bq = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	A = bq
Q:
	if A != 0 {
		t = A
		u = c
		goto r
	}
	d = 1236
	goto a
J:
	ah = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ah {
		ai = ah
		goto K
	}
	r = f
	s = 1234
	goto F
L:
	bk = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	g = bk
	goto M
P:
	br = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	A = br
	goto Q
}
func Fn11455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aQ, b, I, w, x, J, y, K, z, L, aR, aS, N, aT, O int32
	var aU, P, A, Q, aV, R, aW, S, B, aX, k, aY, aZ, a0, l, T int32
	var U, n, V, W, o, X, C, D, E, Y, a1, Z, a2, aa, F, a3 int32
	var ab, a4, ac, f, p, a5, ad, e, a6, ae, a7, g, a8, af, ag, ah int32
	var a9, ba, bb, q, ai, aj, r, ak, al, am, bc, c, an, ao, bd, be int32
	var s, ap, G, aq, ar, as, at, au, bf, av, bg, aw, bh, bi, d, ax int32
	var ay, az, bj, bk, t, aA, H, aB, aC, aD, aE, aF, aG, aH, aI, u int32
	var aJ, h, aK, aL, aM, aN, v, aO, aP, i int32
	var bl, bm int64
	_, _, _ = a0, a8, bb
	j = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == j {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 22797
	a8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 6360
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 30796
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, g+124823, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	am = m.G1
	Fn11358(m, am+22639, 146, am+2301)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
n:
	an = 165
	if c == 0 {
		u = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ar = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq
E:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if s == 0 {
		u = an
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bf = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[228])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aw == 0 {
		goto F
	}
	bh = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	d = bh
G:
	ax = 166
	if d == 0 {
		u = ax
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
H:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto i
	}
	H = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aC = H
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB
I:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if t == 0 {
		u = ax
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		h = aG
		goto q
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	h = aI
q:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		i = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		i = h
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = h
	goto b
J:
	bc = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = bc
	goto n
d:
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[228])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ae == 0 {
		goto J
	}
	a7 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a7
	goto n
j:
	switch l2 + -1 {
	case 0:
		C = 0
		D = j
		goto t
	case 1:
		W = j
		goto u
	case 2:
		goto K
	default:
		goto w
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	aR = m.G1
	aS = Fn11429(m, l3, l1+l2<<2, b+64, b+80, l2, w, aR+22797)
	a = m.M
	if aS < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		A = N
		goto L
	}
	aT = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < O {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = O + 1
M:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	A = P
L:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		B = Q
		goto N
	}
	aV = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < R {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	B = S
N:
	if l2 != 0 {
		f = A
		p = B
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		f = A
		p = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 22797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, k+124823, b+32)
	a = m.M
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		F = C
		goto T
	}
	a1 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Z {
		goto U
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	F = aa
T:
	if D != 0 {
		f = F
		p = D
		goto d
	}
	a3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto V
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
V:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	f = F
	p = ac
	goto d
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	C = o
	D = W
	goto t
K:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	W = n
	goto u
x:
	af = g + 7330
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 125401
	goto C
c:
	aJ = m.G1
	Fn11358(m, aJ+22639, u, aJ+2301)
	a = m.M
	h = 0
	goto q
F:
	bi = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	d = bi
	goto G
}
func Fn11458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aQ, b, I, w, x, J, y, K, z, L, aR, aS, N, aT, O int32
	var aU, P, A, Q, aV, R, aW, S, B, aX, k, aY, aZ, a0, l, T int32
	var U, n, V, W, o, X, C, D, E, Y, a1, Z, a2, aa, F, a3 int32
	var ab, a4, ac, f, p, a5, ad, e, a6, ae, a7, g, a8, af, ag, ah int32
	var a9, ba, bb, q, ai, aj, r, ak, al, am, bc, c, an, ao, bd, be int32
	var s, ap, G, aq, ar, as, at, au, bf, av, bg, aw, bh, bi, d, ax int32
	var ay, az, bj, bk, t, aA, H, aB, aC, aD, aE, aF, aG, aH, aI, u int32
	var aJ, h, aK, aL, aM, aN, v, aO, aP, i int32
	var bl, bm int64
	_, _, _ = a0, a8, bb
	j = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == j {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 23095
	a8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 6360
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 30796
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, g+124823, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	am = m.G1
	Fn11358(m, am+23056, 176, am+2301)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
n:
	an = 195
	if c == 0 {
		u = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ar = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq
E:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if s == 0 {
		u = an
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bf = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[228])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aw == 0 {
		goto F
	}
	bh = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	d = bh
G:
	ax = 196
	if d == 0 {
		u = ax
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
H:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto i
	}
	H = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aC = H
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB
I:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if t == 0 {
		u = ax
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		h = aG
		goto q
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	h = aI
q:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		i = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		i = h
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = h
	goto b
J:
	bc = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = bc
	goto n
d:
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[228])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ae == 0 {
		goto J
	}
	a7 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a7
	goto n
j:
	switch l2 + -1 {
	case 0:
		C = 0
		D = j
		goto t
	case 1:
		W = j
		goto u
	case 2:
		goto K
	default:
		goto w
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	aR = m.G1
	aS = Fn11429(m, l3, l1+l2<<2, b+64, b+80, l2, w, aR+23095)
	a = m.M
	if aS < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		A = N
		goto L
	}
	aT = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < O {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = O + 1
M:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	A = P
L:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		B = Q
		goto N
	}
	aV = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < R {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	B = S
N:
	if l2 != 0 {
		f = A
		p = B
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		f = A
		p = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 23095
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125401
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, k+124823, b+32)
	a = m.M
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		F = C
		goto T
	}
	a1 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Z {
		goto U
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	F = aa
T:
	if D != 0 {
		f = F
		p = D
		goto d
	}
	a3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto V
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
V:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	f = F
	p = ac
	goto d
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	C = o
	D = W
	goto t
K:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	W = n
	goto u
x:
	af = g + 7330
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 125401
	goto C
c:
	aJ = m.G1
	Fn11358(m, aJ+23056, u, aJ+2301)
	a = m.M
	h = 0
	goto q
F:
	bi = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	d = bi
	goto G
}
func Fn12190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aB, b, aC, u, v, F, w, aD, aE, h, o, aF, aG, aH, p int32
	var G, c, aI, H, aJ, I, aK, q, aL, aM, aN, J, K, aO, g, aP int32
	var aQ, aR, aS, L, N, O, P, aT, aU, x, aV, aW, aX, Q, aY, R int32
	var aZ, a0, i, a1, a2, S, T, U, a3, a4, y, a5, V, a6, W, a7 int32
	var a8, d, X, a9, ba, Y, z, bb, Z, aa, bc, bd, be, bf, bg, bh int32
	var bi, bj, ab, ac, bk, e, ad, ae, bl, af, bm, ag, bn, bo, ah, r int32
	var ai, aj, bp, bq, j, ak, br, bs, al, am, an, ao, ap, aq, A, B int32
	var k, l, ar, as, C, at, f, au, D, av, s, t, aw, ax, ay, n int32
	var bt, bu, bv, az, aA int64
	var bw float64
	_, _ = aH, aN
	E = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aC = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	if l3 == E {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 96675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 125401
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+124823, b)
	a = m.M
b:
	ay = m.G1
	Fn11952(m, ay+96640, 604, ay+1743)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	if g != 0 {
		goto u
	}
	f = 605
a:
	au = m.G1
	Fn11952(m, au+96640, f, au+1743)
	a = m.M
	D = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == D {
		n = D
		goto d
	}
	s = av
	t = D
v:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		n = t
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		n = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = t
	goto d
w:
	aO = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	g = aO
	goto i
x:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aI = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[234])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if I == 0 {
		goto w
	}
	aK = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	g = aK
	goto i
g:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
h:
	w = 0
	aD = m.G1
	aE = Fn12121(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, aD+96675, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < w {
		goto x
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 96675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125401
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+124823, b+32)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto h
u:
	aP = m.G31
	if g == aP {
		goto j
	}
	aQ = m.G30
	if g == aQ {
		goto j
	}
	aR = m.G5
	if g != aR {
		goto A
	}
j:
	aS = m.G31
	N = base.B2i32(g == aS)
B:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if N != 0 {
		goto C
	}
	aT = m.G22
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = 0
	Fn11986(m, aU, x, x, x)
	a = m.M
	f = 606
	goto a
D:
	C = 608
	if 1073741823 < r {
		f = C
		goto a
	}
	at = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = C
	goto a
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		f = k
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
l:
	if B == 0 {
		f = A
		goto a
	}
	k = A
	l = B
	goto f
A:
	L = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= L {
		N = L
		goto B
	}
	A = 605
	B = g
	goto l
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[235])))
	if aW == 0 {
		goto m
	}
	aX = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[234])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if R == 0 {
		goto E
	}
	aZ = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	i = aZ
F:
	if i != 0 {
		goto G
	}
	f = 607
	goto a
m:
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[234])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto H
	}
	a7 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a7
I:
	if d != 0 {
		goto J
	}
	f = 608
	goto a
E:
	a0 = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	i = a0
	goto F
G:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[239])))
	S = Fn12153(m, i, a2)
	a = m.M
	if !(0 <= S) {
		k = 607
		l = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if S != 0 {
		goto m
	}
	a3 = m.G23
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	y = 0
	Fn11986(m, a4, y, y, y)
	a = m.M
	f = 607
	goto a
H:
	a8 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = a8
	goto I
J:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G36
	ba = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[236])))
	if X != a9 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z&1 == 0 {
		goto L
	}
	bb = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = bb
c:
	if e != 0 {
		goto M
	}
	k = 608
	l = d
	goto f
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		goto O
	}
	ac = ab
P:
	bk = m.Env.PyLong_FromLong(m, ac+-1)
	a = m.M
	e = bk
	goto c
K:
	bh = m.G35
	if X != bh {
		goto Q
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bw, float64(-1)))
	a = m.M
	e = bi
	goto c
L:
	Z = z & 2
	aa = int32(uint32(z) >> 3)
	if aa == 1 {
		goto N
	}
	if aa != 2 {
		goto R
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	az = bu<<30 | bv
	if Z != 0 {
		goto S
	}
	aA = az
T:
	bc = m.Env.PyLong_FromLongLong(m, aA+-1)
	a = m.M
	e = bc
	goto c
R:
	bd = m.G36
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	e = bg
	goto c
S:
	aA = 0 - az
	goto T
Q:
	bj = m.Env.PyNumber_InPlaceSubtract(m, d, Y)
	a = m.M
	e = bj
	goto c
O:
	ac = 0 - ab
	goto P
M:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bl = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[234])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ag == 0 {
		goto U
	}
	bn = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, e)
	a = m.M
	ah = bn
V:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah < 0 {
		goto D
	}
	if 1073741823 < r {
		goto p
	}
	ai = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
W:
	bp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bq = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[237])))
	if j != 0 {
		goto X
	}
	aq = c
Y:
	A = 609
	B = aq
	goto l
U:
	bo = m.Env.PyObject_SetAttr(m, c, af, e)
	a = m.M
	ah = bo
	goto V
X:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
Z:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[238])))
	al = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), j)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if al != 0 {
		s = c
		t = al
		goto v
	}
	aq = 0
	goto Y
}
func Fn12596(m *base.Module) int32 {
	a := m.M
	var Y, b, z, c, g, Z, aa, ab, ac, ad, ae, A, k, af, ag, ah int32
	var ai, aj, B, l, ak, al, am, an, ao, C, n, ap, aq, ar, as, at int32
	var D, d, au, av, aw, ax, ay, az, aA, aB, E, o, aC, aD, aE, aF int32
	var aG, F, p, aH, aI, aJ, aK, aL, G, q, aM, aN, aO, aP, aQ, H int32
	var r, aR, aS, aT, aU, aV, I, h, aW, aX, aY, aZ, a0, a1, J, e int32
	var a2, a3, a4, a5, a6, a7, a8, K, f, a9, ba, bb, bc, bd, be, bf int32
	var L, s, bg, bh, bi, bj, bk, N, t, bl, bm, bn, bo, bp, O, u int32
	var bq, br, bs, bt, bu, P, i, bv, bw, bx, by, bz, bA, Q, v, bB int32
	var bC, bD, bE, bF, R, j, bG, bH, bI, bJ, bK, bL, S, T, U, x int32
	var V, y, W, X, w int32
	Y = m.G0
	b = Y - 96
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	A = Fn12604(m, b+76, b+80, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246]))) = A
	if A == 0 {
		goto a
	}
	k = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[248])))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	B = Fn12604(m, b+72, b+80, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[250]))) = B
	if B == 0 {
		goto a
	}
	l = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243])))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[252])))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	C = Fn12604(m, b+68, b+80, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[253]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[243])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	D = Fn12604(m, b+64, b+80, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[256]))) = D
	if D == 0 {
		goto a
	}
	d = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	E = Fn12604(m, b+60, b+80, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[265])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	F = Fn12604(m, b+56, b+80, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[267]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[243])))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[269])))
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[270])))
	G = Fn12604(m, b+52, b+80, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271]))) = G
	if G == 0 {
		goto a
	}
	q = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[273])))
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[274])))
	H = Fn12604(m, b+48, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[275]))) = H
	if H == 0 {
		goto a
	}
	r = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243])))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278])))
	I = Fn12604(m, b+44, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[279]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	J = Fn12604(m, b+40, b+80, aZ, a0, a1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	K = Fn12604(m, b+36, b+80, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290]))) = K
	if K == 0 {
		goto a
	}
	f = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
	L = Fn12604(m, b+32, b+80, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294]))) = L
	if L == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[296])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[297])))
	N = Fn12604(m, b+28, b+80, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[298]))) = N
	if N == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[243])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[300])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[297])))
	O = Fn12604(m, b+24, b+80, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301]))) = O
	if O == 0 {
		goto a
	}
	u = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[243])))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[303])))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[304])))
	P = Fn12604(m, b+20, b+80, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[305]))) = P
	if P == 0 {
		goto a
	}
	i = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	Q = Fn12604(m, b+16, b+80, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[310]))) = Q
	if Q == 0 {
		goto a
	}
	v = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[243])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[312])))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	R = Fn12604(m, b+12, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[314]))) = R
	if R == 0 {
		goto a
	}
	j = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	S = Fn12604(m, b+8, b+80, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319]))) = S
	if S == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		w = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	x = 0
	if U == x {
		X = x
		goto c
	}
	w = x
b:
	m.G0 = b + 96
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = X
	goto b
a:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		w = z
		goto b
	}
	y = -1
	W = V + y
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		w = y
		goto b
	}
	X = y
	goto c
}
func Fn12837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, T, aS, t, U, E, V, F, W, G, aT, aU, H, X, I int32
	var Y, u, aV, aW, aX, J, aY, aZ, Z, K, L, aa, a0, ab, ac, N int32
	var g, h, a1, a2, a3, a4, ad, i, p, ae, a5, a6, af, ag, v, a7 int32
	var ah, d, ai, O, e, f, a8, a9, aj, ba, P, ak, Q, al, R, am int32
	var S, an, ao, bb, bc, bd, ap, aq, ar, as, at, c, q, au, av, be int32
	var bf, bg, bh, aw, ax, ay, bi, bj, w, az, aA, aB, aC, j, k, l int32
	var aD, aE, x, y, aF, n, o, aG, aH, z, aI, aJ, A, aK, aL, r int32
	var B, bk, bl, bm, C, aM, aN, D, aO, aP, aQ, s int32
	var bn int64
	_, _ = aX, bm
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 94411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124823, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aQ = m.G1
	Fn12702(m, aQ+94303, 84, aQ+903)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 94411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30796
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, B+124823, b+32)
	a = m.M
	goto b
z:
	r = g + 2
	goto a
A:
	r = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = m.G20
	if ae == a5 {
		goto B
	}
	a6 = m.G21
	if ae != a6 {
		goto C
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		ag = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	ag = 0
D:
	d = p
	ai = 0
	O = ag
E:
	e = 0
	f = ai
f:
	if O != 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G20
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != a9 {
		goto G
	}
	if aj <= f {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(ba+f<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if ak < 1073741824 {
		R = P
		am = ak
		goto p
	}
	S = P
q:
	c = S
	q = f + 1
H:
	if e == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	be = m.G31
	if c == be {
		goto r
	}
	bf = m.G30
	if c == bf {
		goto r
	}
	bg = m.G5
	if c != bg {
		goto I
	}
r:
	bh = m.G31
	ax = base.B2i32(c == bh)
J:
	if ax == 0 {
		e = c
		f = q
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	w = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if w != 0 {
		goto L
	}
	j = c
	k = d
	l = 89
j:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		x = j
		y = l
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		x = j
		y = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	x = j
	y = l
k:
	aF = m.G1
	Fn12702(m, aF+94303, y, aF+903)
	a = m.M
	n = x
	o = 0
t:
	if n == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = o
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = o
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = o
	goto d
u:
	Z = (2 - l2) & 3
	if Z == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	aa = Z
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a0 == 0 {
		r = K
		goto a
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		K = ab
		L = L + 4
		aa = ac
		goto N
	}
	N = ab
M:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = N
	h = b + 72 + N<<2
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a1 == 0 {
		r = g
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a2 != 0 {
		goto P
	}
	r = g + 1
	goto a
w:
	J = 0
	aY = m.G1
	aZ = Fn12822(m, l3, U, b+56, J, b+72, l2, t, aY+94411, J)
	a = m.M
	if aZ < J {
		goto b
	}
	goto u
n:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	aT = m.G1
	aU = Fn12822(m, l3, U, b+56, G, b+72, l2, t, aT+94411, G)
	a = m.M
	if aU < G {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto o
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a4 == 0 {
		goto A
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto O
	}
	goto e
C:
	v = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if v == 0 {
		x = 0
		y = 85
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	if ah != 0 {
		d = v
		ai = -1
		O = ah
		goto E
	}
	j = 0
	k = v
	l = 85
	goto j
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		n = e
		o = ar
		goto t
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	n = e
	o = at
	goto t
F:
	an = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if an != 0 {
		c = an
		q = f
		goto H
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto g
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn12735(m, ao, bc)
	a = m.M
	if bd != 0 {
		goto U
	}
	j = e
	k = d
	l = 85
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	S = R
	goto q
G:
	if aj <= f {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		S = Q
		goto q
	}
	R = Q
	am = al
	goto p
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
I:
	aw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto J
	}
	j = c
	k = d
	l = 86
	goto j
L:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		e = c
		f = q
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		e = c
		f = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = c
	f = q
	goto f
}
func Fn13597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30796
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+124823, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	aG = m.G1
	Fn13461(m, aG+11605, 93, aG+2597)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+124823, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+55529)
	a = m.M
m:
	ax = m.G1
	Fn13461(m, ax+11605, 94, ax+2597)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn13583(m, l3, I, b+64, b+56, l2, o, aO+11807, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn13583(m, l3, I, b+64, b+56, l2, o, aJ+11807, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[325])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[326])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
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
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[328])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn13461(m, aw+11605, 95, aw+2597)
	a = m.M
	j = 0
	goto h
}
func Fn13598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 50240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30796
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+124823, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	aG = m.G1
	Fn13461(m, aG+50029, 97, aG+2597)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 50240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+124823, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+55529)
	a = m.M
m:
	ax = m.G1
	Fn13461(m, ax+50029, 98, ax+2597)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn13583(m, l3, I, b+64, b+56, l2, o, aO+50240, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn13583(m, l3, I, b+64, b+56, l2, o, aJ+50240, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[325])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[326])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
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
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[328])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn13461(m, aw+50029, 99, aw+2597)
	a = m.M
	j = 0
	goto h
}
func Fn13599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 90848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30796
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+124823, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	aG = m.G1
	Fn13461(m, aG+90637, 101, aG+2597)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 90848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30796
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+124823, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+55529)
	a = m.M
m:
	ax = m.G1
	Fn13461(m, ax+90637, 102, ax+2597)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn13583(m, l3, I, b+64, b+56, l2, o, aO+90848, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn13583(m, l3, I, b+64, b+56, l2, o, aJ+90848, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[325])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[326])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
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
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[328])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn13461(m, aw+90637, 103, aw+2597)
	a = m.M
	j = 0
	goto h
}
func Fn13607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, a3, b, R, S, j, a4, H, I, T, U, V, a5, W, a6, g int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, w, ah, x, a7, a8, a9 int32
	var k, ba, ai, bb, aj, bc, bd, c, ak, be, bf, al, am, an, q, bg int32
	var ao, bh, J, y, z, A, ap, B, d, r, f, h, bi, bj, aq, bk int32
	var K, ar, L, as, N, at, O, au, av, bl, bm, bn, aw, ax, ay, az int32
	var aA, i, C, aB, aC, bo, aD, bp, aE, bq, br, e, aF, aG, aH, bs int32
	var bt, D, aI, P, aJ, aK, aL, aM, aN, aO, aP, Q, aQ, l, n, o int32
	var aR, aS, s, t, aT, p, u, aU, aV, E, aW, aX, aY, aZ, F, bu int32
	var bv, bw, a0, a1, a2, v int32
	var bx int64
	_, _ = a9, bw
	G = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	R = 1
	if R < l2 {
		goto w
	}
	S = R
x:
	j = m.Env.PyTuple_FromArray(m, l1+4, S+-1)
	a = m.M
	if j == 0 {
		v = G
		goto b
	}
	a4 = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto m
	}
	if l2 == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
y:
	U = 1
	if l2 < U {
		goto A
	}
	V = U
B:
	a5 = m.G1
	W = 0
	a6 = Fn13583(m, l3, l1+l2<<2, b+56, b+52, V, H, a5+99865, W)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < W {
		goto C
	}
	if 0 < l2 {
		k = g
		goto e
	}
	X = (1 - l2) & 7
	if X == 0 {
		ac = l2
		goto D
	}
	Y = l2
	Z = X
E:
	if g == 0 {
		goto n
	}
	aa = Y + 1
	ab = Z + -1
	if ab != 0 {
		Y = aa
		Z = ab
		goto E
	}
	ac = aa
D:
	if uint32(l2+6) < 7 {
		k = g
		goto e
	}
	ad = ac + -1
F:
	if g == 0 {
		goto n
	}
	ae = ad + 8
	if ae != 0 {
		ad = ae
		goto F
	}
	k = g
e:
	ba = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[333])))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if aj == 0 {
		goto G
	}
	bc = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, k, ai)
	a = m.M
	c = bc
H:
	if c != 0 {
		goto I
	}
	s = 0
	t = 146
c:
	aT = m.G1
	Fn13461(m, aT+99065, t, aT+2597)
	a = m.M
	p = s
	u = 0
o:
	if p == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		v = u
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		v = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = u
b:
	m.G0 = b + 64
	return v
w:
	S = l2
	goto x
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	a2 = m.G1
	Fn13461(m, a2+99065, 145, a2+2597)
	a = m.M
	v = G
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 125401
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, F+124823, b+32)
	a = m.M
	goto a
m:
	if l2 < 1 {
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	k = w
	goto e
A:
	V = l2
	goto B
C:
	if g == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125401
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+124823, b)
	a = m.M
	goto a
G:
	bd = m.Env.PyObject_GetAttr(m, k, ai)
	a = m.M
	c = bd
	goto H
I:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G20
	if ak == be {
		goto L
	}
	bf = m.G21
	if ak != bf {
		goto M
	}
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al <= 1073741823 {
		goto N
	}
	B = 0
	d = c
	r = 0
h:
	f = 0
	h = B
i:
	if r != 0 {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi != bj {
		goto P
	}
	if aq <= h {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(bk+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if ar < 1073741824 {
		N = K
		at = ar
		goto q
	}
	O = K
r:
	i = O
	C = h + 1
Q:
	if f == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	bo = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[334])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aE == 0 {
		goto R
	}
	bq = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, i, aD)
	a = m.M
	e = bq
S:
	aF = 147
	if e != 0 {
		goto T
	}
	l = i
	n = d
	o = aF
k:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		s = l
		t = o
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		s = l
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = l
	t = o
	goto c
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	Q = 0
	aQ = 146
	if q == Q {
		s = Q
		t = aQ
		goto c
	}
	l = Q
	n = q
	o = aQ
	goto k
u:
	if 1073741823 < J {
		B = y
		d = z
		r = A
		goto h
	}
	ap = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		B = y
		d = z
		r = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = y
	d = z
	r = A
	goto h
M:
	q = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if q == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bg)+112))
	if ao == 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	J = bh
	y = -1
	z = q
	A = ao
	goto u
N:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 0
	J = am
	y = an
	z = c
	A = an
	goto u
d:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		p = f
		u = ay
		goto o
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	p = f
	u = aA
	goto o
O:
	au = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if au != 0 {
		i = au
		C = h
		goto Q
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto d
	}
	bl = m.G22
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = Fn13484(m, av, bm)
	a = m.M
	if bn != 0 {
		goto U
	}
	l = f
	n = d
	o = 146
	goto k
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = at + 1
	O = N
	goto r
P:
	if aq <= h {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < as {
		O = L
		goto r
	}
	N = L
	at = as
	goto q
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
R:
	br = m.Env.PyObject_GetAttr(m, i, aD)
	a = m.M
	e = br
	goto S
T:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
V:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	D = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto l
	}
	P = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		aK = P
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ
W:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if D == 0 {
		l = i
		n = d
		o = aF
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		f = i
		h = C
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		f = i
		h = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = i
	h = C
	goto i
}
func Fn14406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aM, b, aN, z, A, K, B, aO, aP, i, s, aQ, aR, aS, t int32
	var L, d, C, N, aT, f, aU, aV, u, aW, aX, aY, O, P, D, E int32
	var Q, R, S, T, U, o, l, V, W, c, X, Y, Z, aa, aZ, ab int32
	var a0, ac, a1, a2, g, a3, ad, a4, ae, a5, a6, af, ag, ah, ai, a7 int32
	var F, a8, p, aj, ak, a9, ba, bb, al, am, e, bc, bd, G, H, an int32
	var ao, ap, aq, ar, q, n, as, at, j, au, av, aw, ax, be, ay, bf int32
	var az, bg, bh, aA, aB, aC, aD, aE, v, w, aF, aG, k, aH, bi, I int32
	var x, aI, h, y, aJ, aK, aL, r int32
	var bj int64
	_, _ = aS, aY
	J = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aN = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == J {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 56319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125401
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+124823, b)
	a = m.M
a:
	aL = m.G1
	Fn14065(m, aL+56293, 560, aL+2827)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	c = Fn14063(m, o, U, V)
	a = m.M
	if l == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if c == 0 {
		goto v
	}
	aZ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[337])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ac == 0 {
		goto w
	}
	a1 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	g = a1
x:
	if g != 0 {
		goto y
	}
	k = 563
b:
	aH = m.G1
	Fn14065(m, aH+56293, k, aH+2827)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bi
	x = 0
z:
	if 1073741823 < I {
		h = x
		goto d
	}
	aI = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		h = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		r = h
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		r = h
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		r = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = h
	goto c
A:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	U = b + 56
	o = D
	l = E
	V = 1
	goto k
D:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		f = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aT
E:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = m.G43
	if aU == aV {
		goto A
	}
	U = b + 60
	o = f
	l = 0
	V = -2147483648
	goto k
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	d = t
	goto f
j:
	B = 0
	aO = m.G1
	aP = Fn14322(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aO+56319, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < B {
		goto D
	}
	if l2 != 0 {
		d = i
		goto f
	}
	if i != 0 {
		d = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 56319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125401
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+124823, b+32)
	a = m.M
	goto a
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
n:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		k = w
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		k = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = w
	goto b
g:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G43
	if bc == bd {
		goto H
	}
	ar = b + 60
	q = e
	n = 0
	as = -2147483648
I:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	j = Fn14063(m, q, ar, as)
	a = m.M
	if n == at {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j != 0 {
		goto J
	}
	k = 564
	goto b
v:
	am = m.G1
	Fn14065(m, am+56293, 562, am+2827)
	a = m.M
	h = 0
	goto d
w:
	a2 = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	g = a2
	goto x
y:
	a3 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[337])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if ae == 0 {
		goto K
	}
	a5 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, g)
	a = m.M
	af = a5
L:
	if 0 <= af {
		goto M
	}
	v = g
	w = 563
	goto n
K:
	a6 = m.Env.PyObject_SetAttr(m, c, ad, g)
	a = m.M
	af = a6
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ai = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[338])))
	F = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[339])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if p == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		e = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	e = p
	goto g
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto q
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ak, ba)
	a = m.M
	if bb != 0 {
		goto O
	}
	k = 564
	goto b
q:
	al = Fn14068(m, F)
	a = m.M
	if al != 0 {
		e = al
		goto g
	}
	k = 564
	goto b
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ar = b + 56
	q = G
	n = H
	as = 1
	goto I
J:
	be = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[337])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if az == 0 {
		goto R
	}
	bg = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, ay, j)
	a = m.M
	aA = bg
S:
	if 0 <= aA {
		goto T
	}
	v = j
	w = 564
	goto n
R:
	bh = m.Env.PyObject_SetAttr(m, d, ay, j)
	a = m.M
	aA = bh
	goto S
T:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aD <= 1073741823) {
		h = c
		goto d
	}
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	I = aE
	x = c
	goto z
}
