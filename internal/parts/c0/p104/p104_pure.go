//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p103"
	"unsafe"
)

func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 24427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+24408, 4210, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 24427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4228
a:
	aK = m.G1
	Fn393(m, aK+24408, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+24427, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+24427, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4228
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4228
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4228
	goto c
V:
	i = d
	j = d
	k = 4229
	goto c
G:
	R = 4228
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[6])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4229
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 36586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+36544, 4522, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 36586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4543
a:
	aK = m.G1
	Fn393(m, aK+36544, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+36586, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+36586, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4543
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4543
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4543
	goto c
V:
	i = d
	j = d
	k = 4544
	goto c
G:
	R = 4543
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[7])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4544
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 47932
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+47884, 4635, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 47932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4655
a:
	aK = m.G1
	Fn393(m, aK+47884, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+47932, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+47932, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4655
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4655
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4655
	goto c
V:
	i = d
	j = d
	k = 4656
	goto c
G:
	R = 4655
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[8])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4656
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 47871
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+47820, 4706, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 47871
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4725
a:
	aK = m.G1
	Fn393(m, aK+47820, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+47871, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+47871, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4725
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4725
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4725
	goto c
V:
	i = d
	j = d
	k = 4726
	goto c
G:
	R = 4725
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[9])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4726
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 42451
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+42410, 4745, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 42451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4764
a:
	aK = m.G1
	Fn393(m, aK+42410, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+42451, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+42451, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4764
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4764
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4764
	goto c
V:
	i = d
	j = d
	k = 4765
	goto c
G:
	R = 4764
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4765
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 91932
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+91888, 4767, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 91932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4792
a:
	aK = m.G1
	Fn393(m, aK+91888, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+91932, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+91932, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4792
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4792
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4792
	goto c
V:
	i = d
	j = d
	k = 4793
	goto c
G:
	R = 4792
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[11])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4793
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 75460
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+75417, 4795, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 75460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4818
a:
	aK = m.G1
	Fn393(m, aK+75417, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+75460, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+75460, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4818
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4818
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4818
	goto c
V:
	i = d
	j = d
	k = 4819
	goto c
G:
	R = 4818
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4819
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 8844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+8791, 4848, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 8844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 4864
a:
	aK = m.G1
	Fn393(m, aK+8791, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+8844, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+8844, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 4864
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 4864
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 4864
	goto c
V:
	i = d
	j = d
	k = 4865
	goto c
G:
	R = 4864
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 4865
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 16423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+16404, 5009, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 16423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5023
a:
	aK = m.G1
	Fn393(m, aK+16404, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+16423, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+16423, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5023
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5023
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5023
	goto c
V:
	i = d
	j = d
	k = 5024
	goto c
G:
	R = 5023
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5024
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, S, aX, x, T, F, U, G, V, H, aY, aZ, I, W, J int32
	var X, y, a0, a1, a2, K, a3, a4, Y, L, N, Z, a5, aa, ab, O int32
	var o, p, a6, a7, a8, a9, ac, c, ad, ba, ae, bb, P, bc, r, af int32
	var ag, bd, be, bf, ah, e, bg, bh, q, f, ai, aj, ak, al, bi, bj int32
	var am, bk, Q, bl, an, s, g, t, ao, ap, aq, d, ar, as, at, au int32
	var av, aw, ax, ay, az, bm, h, aA, bn, bo, aB, aC, aD, aE, aF, R int32
	var aG, aH, i, j, k, aI, aJ, l, n, aK, z, u, aL, aM, A, aN int32
	var aO, B, aP, aQ, v, C, bp, bq, br, D, aR, aS, E, aT, aU, aV int32
	var w int32
	var bs int64
	_, _ = a2, br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	bs = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto l
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 16393
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24710
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, y+98279, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aV = m.G1
	Fn393(m, aV+16344, 5058, aV+1936)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 16393
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+98279, b+32)
	a = m.M
	goto d
z:
	v = o + 2
	goto b
A:
	v = o + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bb, P, bc)
	a = m.M
	if r == 0 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	e = r
m:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = m.G43
	if bg != bh {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
E:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
F:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bi = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if am == 0 {
		goto G
	}
	s = q
	g = am
	t = f
	ao = b + 64
	ap = 2
H:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
I:
	d = m.Env.PyObject_Vectorcall(m, s, ao, ap, g)
	a = m.M
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if d != 0 {
		goto J
	}
	l = c
	n = 5075
a:
	aK = m.G1
	Fn393(m, aK+16344, n, aK+1936)
	a = m.M
	z = l
	u = 0
K:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto q
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		w = u
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		w = u
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto f
r:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto L
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a5 == 0 {
		v = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto M
	}
	O = aa
L:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = O
	p = b + 56 + O<<2
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a6 == 0 {
		v = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a7 != 0 {
		goto O
	}
	v = o + 1
	goto b
w:
	K = 0
	a3 = m.G1
	a4 = Fn529(m, l3, T, b+64, K, b+56, l2, x, a3+16393, K)
	a = m.M
	if a4 < K {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aY = m.G1
	aZ = Fn529(m, l3, T, b+64, H, b+56, l2, x, aY+16393, H)
	a = m.M
	if aZ < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto l
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a8 == 0 {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a9 == 0 {
		goto A
	}
	ac = o + 4
	if ac != 2 {
		o = ac
		p = p + 16
		goto N
	}
	goto g
C:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ag, be)
	a = m.M
	if bf != 0 {
		goto T
	}
	l = c
	n = 5075
	goto a
s:
	ah = Fn415(m, P)
	a = m.M
	if ah != 0 {
		e = ah
		goto m
	}
	l = c
	n = 5075
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		l = i
		n = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		l = i
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = i
	n = k
	goto a
U:
	i = c
	j = e
	k = 5075
	goto c
V:
	i = d
	j = d
	k = 5076
	goto c
G:
	R = 5075
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG <= 1073741823 {
		goto W
	}
	i = c
	j = q
	k = R
	goto c
D:
	bk = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bl = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	if an == Q {
		goto U
	}
	s = e
	g = an
	t = Q
	ao = b + 68
	ap = -2147483647
	goto H
J:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[5])))
	if h == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aA + 1
Y:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[15])))
	aB = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), h)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aB != 0 {
		z = d
		u = aB
		goto K
	}
	l = d
	n = 5076
	goto a
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		i = c
		j = q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = c
	j = q
	k = R
	goto c
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, a6, N, O, Y, a7, a8, f, y, a9, ba, bb, z, Z int32
	var t, u, l, aa, n, A, bc, P, g, bd, ab, Q, ac, R, ad, be int32
	var o, p, q, bf, ae, bg, af, bh, bi, d, bj, bk, ag, bl, ah, bm int32
	var bn, bo, bp, c, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bq, br, av, bs, bt, bu, bv, S, aw, bw, B, bx, by, v, ax int32
	var bz, ay, az, w, r, s, aA, aB, T, U, aC, aD, h, e, C, D int32
	var aE, i, aF, aG, aH, aI, aJ, aK, aL, aM, aN, V, aO, E, aP, aQ int32
	var F, aR, aS, G, aT, aU, aV, W, H, I, J, aW, aX, j, k, aY int32
	var aZ, K, a0, a1, a2, a3, L, bA, bB, bC, a4, x int32
	var bD int64
	_, _ = bb, bC
	X = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a6 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == X {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 37228
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 98896
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, L+98279, b)
	a = m.M
a:
	a4 = m.G1
	Fn941(m, a4+37178, 54, a4+825)
	a = m.M
	x = 0
b:
	m.G0 = b + 80
	return x
z:
	if f == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	l = u
	aa = 1
	n = u
A:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)+92))
	P = bc
B:
	g = *(*int32)(unsafe.Add(a, uint32(P)))
	if g == 0 {
		goto C
	}
	bd = m.G5
	if g != bd {
		goto D
	}
C:
	ab = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ab != 0 {
		P = ab
		goto B
	}
	Q = 0
	o = Q
	p = Q
	q = Q
E:
	bf = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[17])))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if af == 0 {
		goto F
	}
	bh = m.T0[af].(func(*base.Module, int32, int32) int32)(m, t, ae)
	a = m.M
	d = bh
G:
	if d == 0 {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G20
	if bj != bk {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag <= bl>>1 {
		goto I
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ah
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+ah<<2)))
	c = bn
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if c == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	if l == ak {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	if p == an {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G43
	if bq == br {
		goto K
	}
	h = c
	e = 0
	C = -2147483648
	D = b + 60
i:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = Fn966(m, h, D, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	if e == aE {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto v
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if i != 0 {
		goto L
	}
	V = c
	aO = 60
M:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	aV = m.G1
	Fn941(m, aV+37178, aO, aV+825)
	a = m.M
	W = 0
	if V == W {
		j = W
		k = n
		goto n
	}
	H = W
	I = V
	J = n
N:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		j = H
		k = J
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		j = H
		k = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	j = H
	k = J
n:
	if k == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		x = j
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		x = j
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		x = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = j
	goto b
q:
	if l2 != 1 {
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	t = z
	goto d
r:
	a7 = m.G1
	a8 = Fn1073(m, l3, l1+l2<<2, b+56, b+52, l2, N, a7+37228)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a8 < 0 {
		goto z
	}
	if l2 != 0 {
		t = f
		goto d
	}
	if f != 0 {
		t = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 37228
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+98279, b+32)
	a = m.M
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Y {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Y + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto r
w:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aN + 1
Q:
	H = i
	I = c
	J = i
	goto N
D:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
R:
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
S:
	be = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	o = g
	p = R
	q = be
	goto E
F:
	bi = m.Env.PyObject_GetAttr(m, t, ae)
	a = m.M
	d = bi
	goto G
K:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
T:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	T = 1
	U = b + 56
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		h = s
		e = r
		C = T
		D = U
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		h = s
		e = r
		C = T
		D = U
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = s
	e = r
	C = T
	D = U
	goto i
s:
	Fn917(m, d)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	bs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn917(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	bt = m.G54
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn1088(m, A, bu)
	a = m.M
	if bv != 0 {
		goto V
	}
	w = 57
c:
	Fn1089(m, A, p, o, q)
	a = m.M
	V = l
	aO = w
	goto M
H:
	bp = Fn1096(m, d)
	a = m.M
	c = bp
	goto t
I:
	bo = Fn1095(m, d)
	a = m.M
	c = bo
	goto t
V:
	S = m.G1
	Fn941(m, S+37178, 57, S+825)
	a = m.M
	Fn1084(m, A, b+72, b+76, b+68)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	bw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	B = 59
	bx = m.G54
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	v = Fn966(m, by, b+60, -2147483647)
	a = m.M
	if v == aw {
		w = B
		goto c
	}
	ax = 0
	bz = m.G5
	Fn975(m, v, ax, ax, bz)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		w = B
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		w = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = B
	goto c
L:
	if aa&1 != 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = m.G5
	if i == aM {
		l = c
		aa = aL
		n = aM
		goto A
	}
	goto w
	goto w
}
func Fn1837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, V, a2, t, W, H, X, I, Y, J, a3, a4, K, Z, L int32
	var aa, u, a5, a6, a7, N, a8, a9, ab, O, P, ac, ba, ad, ae, Q int32
	var j, k, bb, bc, bd, be, af, bf, ag, v, w, bg, ah, bh, bi, d int32
	var ai, bj, aj, bk, ak, bl, bm, f, al, am, bn, bo, n, x, an, bp int32
	var ao, bq, ap, br, bs, e, bt, aq, ar, as, at, c, au, av, aw, bu int32
	var bv, o, p, ax, ay, R, S, az, aA, h, g, y, z, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, A, T, aL, aM, aN, B, l, q, U int32
	var aO, aP, aQ, aR, i, C, aS, aT, D, aU, aV, r, E, bw, bx, by int32
	var F, aW, aX, G, aY, aZ, a0, s int32
	var bz int64
	_, _ = a7, by
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	bz = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto m
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 12038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24710
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+98279, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	a0 = m.G1
	Fn1639(m, a0+12022, 538, a0+787)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 12038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24710
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, E+98279, b+32)
	a = m.M
	goto b
A:
	r = j + 2
	goto a
B:
	r = j + 3
	goto a
e:
	bf = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[21])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ah == 0 {
		goto C
	}
	bh = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, w, ag)
	a = m.M
	d = bh
D:
	if d != 0 {
		goto E
	}
	ai = m.G1
	Fn1639(m, ai+12022, 540, ai+787)
	a = m.M
	i = 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		s = i
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		s = i
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		s = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = i
	goto d
n:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto F
	}
	O = l2
	P = b + 72 + l2<<2
	ac = ab
G:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	if ba == 0 {
		r = O
		goto a
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto G
	}
	Q = ad
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = Q
	k = b + 72 + Q<<2
H:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb == 0 {
		r = j
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bc != 0 {
		goto I
	}
	r = j + 1
	goto a
x:
	N = 0
	a8 = m.G1
	a9 = Fn1757(m, l3, W, b+56, N, b+72, l2, t, a8+12038, N)
	a = m.M
	if a9 < N {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto e
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	a3 = m.G1
	a4 = Fn1757(m, l3, W, b+56, J, b+72, l2, t, a3+12038, J)
	a = m.M
	if a4 < J {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto m
I:
	bd = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bd == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if be == 0 {
		goto B
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto H
	}
	goto e
C:
	bi = m.Env.PyObject_GetAttr(m, w, ag)
	a = m.M
	d = bi
	goto D
E:
	bj = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[22])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ak == 0 {
		goto N
	}
	bl = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, d, aj)
	a = m.M
	f = bl
O:
	if f != 0 {
		goto P
	}
	aK = 540
	A = d
	T = 0
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	aN = m.G1
	Fn1639(m, aN+12022, aK, aN+787)
	a = m.M
	B = 0
	if T == B {
		i = B
		goto g
	}
	l = B
	q = T
	U = B
p:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if l == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	i = U
	goto g
N:
	bm = m.Env.PyObject_GetAttr(m, d, aj)
	a = m.M
	f = bm
	goto O
P:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	n = m.Env.PyNumber_Add(m, bo, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto R
	}
	if 1073741823 < x {
		goto s
	}
	an = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[24])))
	bq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ap == 0 {
		goto S
	}
	br = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, v, ao)
	a = m.M
	e = br
T:
	if e != 0 {
		goto U
	}
	aH = 0
	aI = 541
V:
	aJ = m.G1
	Fn1639(m, aJ+12022, aI, aJ+787)
	a = m.M
	l = aH
	q = n
	U = 0
	goto p
t:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
W:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G43
	if bu == bv {
		goto X
	}
	h = c
	g = 0
	y = b + 60
	z = -2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aB = 0
	aC = Fn1637(m, h, y, z, aB)
	a = m.M
	if g == aB {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aC == 0 {
		goto Y
	}
	l = c
	q = n
	U = aC
	goto p
R:
	if 1073741823 < x {
		goto w
	}
	as = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	at = m.G1
	Fn1639(m, at+12022, 540, at+787)
	a = m.M
	i = 0
	goto g
S:
	bs = m.Env.PyObject_GetAttr(m, v, ao)
	a = m.M
	e = bs
	goto T
U:
	bt = m.Env.PyObject_GetOptionalAttr(m, v, n, b+56)
	a = m.M
	if bt != 0 {
		goto Z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
aa:
	c = e
	goto t
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar != 0 {
		c = ar
		goto t
	}
	aK = 541
	A = e
	T = n
	goto Q
X:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
ac:
	R = 2
	S = b + 56
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		h = o
		g = p
		y = S
		z = R
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		h = o
		g = p
		y = S
		z = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = o
	g = p
	y = S
	z = R
	goto j
Y:
	aH = c
	aI = 542
	goto V
}
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, B, k, Y, C, Z, D, aa, E, ab, F, ac, G, ad int32
	var H, a6, a7, I, ae, J, af, K, ag, L, ah, N, ai, l, a8, a9 int32
	var ba, O, bb, bc, aj, P, ak, Q, bd, al, am, R, e, f, be, bf int32
	var bg, bh, an, ao, n, S, T, U, V, W, ap, bi, aq, ar, o, bj int32
	var bk, as, at, au, av, c, aw, ax, ay, az, aA, bl, g, bm, bn, bo int32
	var bp, bq, p, aB, aC, h, aD, aE, aF, aG, aH, aI, d, q, aJ, aK int32
	var r, aL, aM, s, aN, aO, t, aP, aQ, u, aR, aS, i, v, br, bs int32
	var bt, w, aT, aU, x, aV, aW, y, aX, aY, z, aZ, a0, A, a1, a2 int32
	var a3, j int32
	var a4, bu, bv, bw int64
	_, _, _ = ba, bj, bt
	X = 0
	a5 = m.G0
	b = a5 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a4
	B = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == X {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto p
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49679
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, l+98279, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a3 = m.G1
	Fn1958(m, a3+49645, 1301, a3+1003)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 49679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+98279, b+32)
	a = m.M
	goto b
A:
	i = f + 2
	goto a
B:
	i = f + 3
	goto a
e:
	ao = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[28])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[29])))
	if ap < 1 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bi != 88 {
		goto u
	}
	aq = m.G1
	ar = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[29]))) = ar
	o = *(*int32)(unsafe.Add(a, uint32(aq+787972+ar<<2)+uint32(_consts[30])))
	base.MemoryFill(m, o, int32(0), int32(88))
	bj = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
C:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
H:
	bl = m.G2
	g = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	p = Fn2282(m, bm, bl+1079, bn, c, bo, bp, bq)
	a = m.M
	if p == 0 {
		h = c
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		d = p
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aH = c
		aI = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		j = d
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aR {
		j = d
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	if aS != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto d
w:
	aj = (1 - l2) & 3
	if aj == 0 {
		R = l2
		goto I
	}
	P = b + 96 + l2<<2
	ak = aj
	Q = l2
J:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if bd == 0 {
		i = Q
		goto a
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		P = P + 4
		ak = am
		Q = al
		goto J
	}
	R = al
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	e = b + 96 + R<<2
	f = R
K:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be == 0 {
		i = f
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bf != 0 {
		goto L
	}
	i = f + 1
	goto a
x:
	O = 0
	bb = m.G1
	bc = Fn2256(m, l3, Y, b+64, O, b+96, l2, k, bb+49679, O)
	a = m.M
	if bc < O {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = 0
	a6 = m.G1
	a7 = Fn2256(m, l3, Y, b+64, H, b+96, l2, k, a6+49679, H)
	a = m.M
	if a7 < H {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	bg = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bg == 0 {
		goto A
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bh == 0 {
		goto B
	}
	an = f + 4
	if an != 5 {
		e = e + 16
		f = an
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = aI
	goto f
k:
	aD = m.G1
	Fn1958(m, aD+49645, 1301, aD+1003)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		d = 0
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	aG = 0
	if aF != 0 {
		d = aG
		goto f
	}
	aH = h
	aI = aG
	goto v
u:
	bk = *(*int32)(unsafe.Add(a, uint32(n)+152))
	as = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if as != 0 {
		c = as
		goto C
	}
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		h = at
		goto k
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	h = av
	goto k
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a6, b, a7, L, N, W, a8, a9, k, y, ba, bb, bc, z, X int32
	var g, bd, Y, be, Z, bf, A, bg, bh, bi, aa, ab, bj, h, bk, bl int32
	var bm, bn, ac, ad, ae, af, ag, bo, ah, bp, ai, bq, br, bs, bt, aj int32
	var O, bu, ak, bv, al, bw, bx, e, am, by, bz, an, ao, ap, aq, P int32
	var B, bA, ar, bB, Q, C, D, E, as, F, d, t, f, i, bC, bD int32
	var at, bE, R, au, S, av, T, aw, U, ax, ay, bF, bG, bH, az, aA int32
	var c, u, aB, aC, aD, aE, bI, bJ, j, aF, aG, bK, bL, bM, bN, aH int32
	var aI, aJ, aK, aL, bO, bP, bQ, G, aM, aN, aO, aP, v, aQ, aR, aS int32
	var aT, aU, aV, H, w, I, J, aW, aX, o, p, q, aY, aZ, l, n int32
	var a0, r, s, a1, a2, K, a3, a4, a5, x int32
	var bR int64
	_, _ = bc, bi
	V = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	a7 = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == V {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 14274
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 98896
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+98279, b)
	a = m.M
a:
	a5 = m.G1
	Fn3033(m, a5+14254, 182, a5+1449)
	a = m.M
	x = 0
c:
	m.G0 = b + 64
	return x
o:
	if h != 0 {
		goto D
	}
	l = 0
	n = 187
b:
	a0 = m.G1
	Fn3033(m, a0+14254, n, a0+1449)
	a = m.M
	r = l
	s = 0
p:
	if r == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		x = s
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		x = s
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		x = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = s
	goto c
E:
	bj = m.Env.PyObject_GetAttr(m, g, Y)
	a = m.M
	h = bj
	goto o
F:
	if k == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	bd = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[37])))
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if Z == 0 {
		goto E
	}
	bf = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, Y)
	a = m.M
	h = bf
	goto o
m:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	g = z
	goto i
n:
	a8 = m.G1
	a9 = Fn3205(m, l3, l1+l2<<2, b+56, b+52, l2, L, a8+14274)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 < 0 {
		goto F
	}
	if l2 != 0 {
		g = k
		goto i
	}
	if k != 0 {
		g = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 14274
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 98896
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, y+98279, b+32)
	a = m.M
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto n
D:
	bk = m.G31
	if h == bk {
		goto q
	}
	bl = m.G30
	if h == bl {
		goto q
	}
	bm = m.G5
	if h != bm {
		goto I
	}
q:
	bn = m.G31
	ae = base.B2i32(h == bn)
J:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ae != 0 {
		v = 0
		goto d
	}
	bo = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[37])))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if ai == 0 {
		goto K
	}
	bq = m.G31
	br = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, g, ah, bq)
	a = m.M
	aj = br
L:
	O = 0
	if O <= aj {
		goto M
	}
	l = O
	n = 188
	goto b
e:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		l = o
		n = p
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		l = o
		n = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = o
	n = p
	goto b
j:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if J == 0 {
		l = H
		n = I
		goto b
	}
	o = H
	p = I
	q = J
	goto e
t:
	H = aT
	w = aU
	I = aV
	J = 0
	goto j
I:
	ac = 0
	ad = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ac <= ad {
		ae = ad
		goto J
	}
	aT = ac
	aU = h
	aV = 187
	goto t
d:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		r = v
		s = aQ
		goto p
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	r = v
	s = aS
	goto p
K:
	bs = m.G31
	bt = m.Env.PyObject_SetAttr(m, g, ah, bs)
	a = m.M
	aj = bt
	goto L
M:
	bu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[38])))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if al == 0 {
		goto N
	}
	bw = m.T0[al].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	e = bw
O:
	if e != 0 {
		goto P
	}
	l = O
	n = 190
	goto b
N:
	bx = m.Env.PyObject_GetAttr(m, g, ak)
	a = m.M
	e = bx
	goto O
P:
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G20
	if am == by {
		goto Q
	}
	bz = m.G21
	if am != bz {
		goto R
	}
Q:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an <= 1073741823 {
		goto S
	}
	F = 0
	d = e
	t = 0
k:
	f = 0
	i = F
f:
	if t != 0 {
		goto T
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bC != bD {
		goto U
	}
	if at <= i {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(bE+i<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if au < 1073741824 {
		T = R
		aw = au
		goto u
	}
	U = R
v:
	c = U
	u = i + 1
V:
	if f == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
W:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bJ, b+56, int32(-2147483647), aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if j != 0 {
		goto X
	}
	o = c
	p = 191
	q = d
	goto e
x:
	if 1073741823 < Q {
		F = C
		d = D
		t = E
		goto k
	}
	as = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		F = C
		d = D
		t = E
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = C
	d = D
	t = E
	goto k
R:
	aq = 190
	P = 0
	B = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if B == P {
		aT = P
		aU = e
		aV = aq
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bA)+112))
	if ar == 0 {
		H = P
		w = e
		I = aq
		J = B
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bB
	C = -1
	D = B
	E = ar
	goto x
S:
	ao = an + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = 0
	Q = ao
	C = ap
	D = e
	E = ap
	goto x
g:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		v = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		v = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = f
	goto d
T:
	ax = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ax != 0 {
		c = ax
		u = i
		goto V
	}
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto g
	}
	bF = m.G22
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = Fn3067(m, ay, bG)
	a = m.M
	if bH != 0 {
		goto Y
	}
	o = f
	p = 190
	q = d
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
	U = T
	goto v
U:
	if at <= i {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		U = S
		goto v
	}
	T = S
	aw = av
	goto u
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	bK = m.G31
	if j == bK {
		goto y
	}
	bL = m.G30
	if j == bL {
		goto y
	}
	bM = m.G5
	if j != bM {
		goto Z
	}
y:
	bN = m.G31
	aI = base.B2i32(j == bN)
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if aI != 0 {
		f = c
		i = u
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ab:
	bO = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	G = m.Env.PyObject_VectorcallMethod(m, bQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if G != 0 {
		goto ac
	}
	o = c
	p = 192
	q = d
	goto e
Z:
	aH = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto aa
	}
	H = c
	w = j
	I = 191
	J = d
	goto j
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		f = c
		i = u
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		f = c
		i = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = c
	i = u
	goto f
}
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, R, c, q, S, T, r, U, V, W, X, s, j, Y, t, Z int32
	var aa, e, g, ab, ac, u, h, v, ad, w, k, ae, x, af, ag, b int32
	var l, y, z, ah, ai, f, A, n, B, C, D, E, F, G, o, H int32
	var I, i, J, K, L, d, aj, N, O, P, ak, al, Q int32
	p = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch S {
	case 0:
		goto i
	case 1:
		goto j
	default:
		Q = p
	}
k:
	m.G0 = c + 16
	return Q
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = al
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3481(m, l0)
	a = m.M
	goto f
b:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto c
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = P + 1
	goto c
a:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aj == 0 {
		goto c
	}
	N = m.G1
	Fn3609(m)
	a = m.M
	Fn3470(m, N+42516, d, N+1529)
	a = m.M
	goto c
l:
	if 1073741823 < h {
		d = g
		goto a
	}
	L = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
	goto a
j:
	if l2 != 0 {
		goto b
	}
	d = 250
	goto a
i:
	T = m.G5
	if l2 == T {
		goto m
	}
	r = 240
	if l2 == 0 {
		d = r
		goto a
	}
	U = m.G1
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.Env.PyErr_SetString(m, W, U+64609)
	a = m.M
	d = r
	goto a
m:
	X = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
	j = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if t == 0 {
		goto n
	}
	Z = m.T0[t].(func(*base.Module, int32, int32) int32)(m, j, s)
	a = m.M
	e = Z
o:
	g = 249
	if e == 0 {
		d = g
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[42])))
	u = Fn3619(m, e, ac)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if u < 0 {
		goto l
	}
	if 1073741823 < h {
		goto g
	}
	v = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if u == 0 {
		goto b
	}
	ad = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	k = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if x == 0 {
		goto p
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, k, w)
	a = m.M
	b = af
q:
	l = 250
	if b == 0 {
		d = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
r:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	f = m.Env.PyObject_VectorcallMethod(m, ai, c+4, int32(-2147483647), z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	n = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		C = n
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto d
	}
	C = B
s:
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if f == 0 {
		d = l
		goto a
	}
	E = Fn3604(m, l0, f, c+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if E == 1 {
		goto t
	}
	if E != 0 {
		d = l
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
n:
	aa = m.Env.PyObject_GetAttr(m, j, s)
	a = m.M
	e = aa
	goto o
p:
	ag = m.Env.PyObject_GetAttr(m, k, w)
	a = m.M
	b = ag
	goto q
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn4003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aZ, b, P, Q, h, R, B, C, S, D, T, E, U, V, W int32
	var a0, a1, X, Y, F, G, a2, H, I, l, n, a3, a4, a5, a6, Z int32
	var J, aa, K, ab, L, ac, t, a7, a8, a9, i, c, ad, k, ba, bb int32
	var u, ae, af, ag, ah, bc, ai, bd, aj, be, bf, d, p, j, ak, al int32
	var am, e, an, ao, bg, ap, bh, bi, N, aq, bj, bk, bl, bm, O, ar int32
	var v, as, at, au, av, aw, ax, ay, az, aA, f, g, aB, aC, aD, aE int32
	var aF, aG, o, aH, q, aI, aJ, aK, aL, aM, aN, aO, aP, r, w, bn int32
	var bo, bp, x, aQ, aR, y, aS, aT, z, aU, aV, aW, aX, aY, s int32
	var bq, br int64
	_, _ = a9, bp
	A = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = 3
	if P < l2 {
		goto y
	}
	Q = P
z:
	h = m.Env.PyTuple_FromArray(m, l1+12, Q+-3)
	a = m.M
	if h == 0 {
		s = A
		goto c
	}
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto m
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
A:
	V = 3
	if l2 < V {
		goto G
	}
	W = V
H:
	a0 = m.G1
	a1 = Fn3958(m, l3, l1+l2<<2, b+64, b+80, W, B, a0+35534)
	a = m.M
	if a1 < 0 {
		goto m
	}
	if 2 < l2 {
		goto d
	}
	X = 3
	Y = l2 & X
	if Y == X {
		I = l2
		goto I
	}
	F = b + 80 + l2<<2
	G = 0
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		goto K
	}
	H = G + 1
	if Y^H != 3 {
		F = F + 4
		G = H
		goto J
	}
	I = l2 + H
I:
	if uint32(l2) < 3 {
		goto d
	}
	l = I
	n = b + 80 + I<<2
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 == 0 {
		r = l
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a4 != 0 {
		goto M
	}
	r = l + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 35534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+98279, b+32)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aY = m.G1
	Fn3792(m, aY+35488, 351, aY+969)
	a = m.M
	s = A
c:
	m.G0 = b + 96
	return s
y:
	Q = l2
	goto z
N:
	r = l + 2
	goto e
O:
	r = l + 3
	goto e
K:
	r = l2 + G
	goto e
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
P:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if u != 0 {
		goto Q
	}
	o = 353
a:
	aH = m.G1
	Fn3792(m, aH+35488, o, aH+969)
	a = m.M
	q = 0
p:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aO {
		s = q
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		s = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = q
	goto c
l:
	if l2 < 3 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto d
G:
	W = l2
	goto H
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a5 == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a6 == 0 {
		goto O
	}
	Z = l + 4
	if Z != 3 {
		l = Z
		n = n + 16
		goto L
	}
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 35534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+98279, b)
	a = m.M
	goto f
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[48])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto V
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = be
W:
	p = 354
	if d == 0 {
		o = p
		goto a
	}
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j != 0 {
		goto X
	}
	ak = 0
	f = ak
	g = ak
b:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if f == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		o = p
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		o = p
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		o = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = p
	goto a
V:
	bf = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bf
	goto W
X:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = k
	e = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	if e == 0 {
		f = j
		g = 0
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	if ap == 0 {
		goto aa
	}
	bh = m.G1
	bi = m.Env.Py_EnterRecursiveCall(m, bh+15237)
	a = m.M
	if bi == 0 {
		goto ab
	}
	f = 0
	g = e
	goto b
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		q = ay
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	q = aA
	goto p
aa:
	O = 0
	ar = m.Env.PyObject_Call(m, d, e, O)
	a = m.M
	if ar == O {
		f = O
		g = e
		goto b
	}
	v = ar
	goto u
ab:
	N = 0
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, e, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		v = aq
		goto u
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj != 0 {
		f = N
		g = e
		goto b
	}
	bk = m.G1
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+46857)
	a = m.M
	f = N
	g = e
	goto b
}
func Fn4005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aZ, b, P, Q, h, R, B, C, S, D, T, E, U, V, W int32
	var a0, a1, X, Y, F, G, a2, H, I, l, n, a3, a4, a5, a6, Z int32
	var J, aa, K, ab, L, ac, t, a7, a8, a9, i, c, ad, k, ba, bb int32
	var u, ae, af, ag, ah, bc, ai, bd, aj, be, bf, d, p, j, ak, al int32
	var am, e, an, ao, bg, ap, bh, bi, N, aq, bj, bk, bl, bm, O, ar int32
	var v, as, at, au, av, aw, ax, ay, az, aA, f, g, aB, aC, aD, aE int32
	var aF, aG, o, aH, q, aI, aJ, aK, aL, aM, aN, aO, aP, r, w, bn int32
	var bo, bp, x, aQ, aR, y, aS, aT, z, aU, aV, aW, aX, aY, s int32
	var bq, br int64
	_, _ = a9, bp
	A = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = 3
	if P < l2 {
		goto y
	}
	Q = P
z:
	h = m.Env.PyTuple_FromArray(m, l1+12, Q+-3)
	a = m.M
	if h == 0 {
		s = A
		goto c
	}
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	if l3 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto m
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
A:
	V = 3
	if l2 < V {
		goto G
	}
	W = V
H:
	a0 = m.G1
	a1 = Fn3958(m, l3, l1+l2<<2, b+64, b+80, W, B, a0+31981)
	a = m.M
	if a1 < 0 {
		goto m
	}
	if 2 < l2 {
		goto d
	}
	X = 3
	Y = l2 & X
	if Y == X {
		I = l2
		goto I
	}
	F = b + 80 + l2<<2
	G = 0
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		goto K
	}
	H = G + 1
	if Y^H != 3 {
		F = F + 4
		G = H
		goto J
	}
	I = l2 + H
I:
	if uint32(l2) < 3 {
		goto d
	}
	l = I
	n = b + 80 + I<<2
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a3 == 0 {
		r = l
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a4 != 0 {
		goto M
	}
	r = l + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 31981
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24710
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+98279, b+32)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aY = m.G1
	Fn3792(m, aY+31935, 361, aY+969)
	a = m.M
	s = A
c:
	m.G0 = b + 96
	return s
y:
	Q = l2
	goto z
N:
	r = l + 2
	goto e
O:
	r = l + 3
	goto e
K:
	r = l2 + G
	goto e
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
P:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bb, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if u != 0 {
		goto Q
	}
	o = 363
a:
	aH = m.G1
	Fn3792(m, aH+31935, o, aH+969)
	a = m.M
	q = 0
p:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aO {
		s = q
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		s = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = q
	goto c
l:
	if l2 < 3 {
		goto R
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto d
G:
	W = l2
	goto H
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a5 == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a6 == 0 {
		goto O
	}
	Z = l + 4
	if Z != 3 {
		l = Z
		n = n + 16
		goto L
	}
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 31981
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+98279, b)
	a = m.M
	goto f
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[49])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if aj == 0 {
		goto V
	}
	be = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = be
W:
	p = 364
	if d == 0 {
		o = p
		goto a
	}
	j = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if j != 0 {
		goto X
	}
	ak = 0
	f = ak
	g = ak
b:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if f == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		o = p
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		o = p
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		o = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = p
	goto a
V:
	bf = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bf
	goto W
X:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = k
	e = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	if e == 0 {
		f = j
		g = 0
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+64))
	if ap == 0 {
		goto aa
	}
	bh = m.G1
	bi = m.Env.Py_EnterRecursiveCall(m, bh+15237)
	a = m.M
	if bi == 0 {
		goto ab
	}
	f = 0
	g = e
	goto b
u:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		q = ay
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	q = aA
	goto p
aa:
	O = 0
	ar = m.Env.PyObject_Call(m, d, e, O)
	a = m.M
	if ar == O {
		f = O
		g = e
		goto b
	}
	v = ar
	goto u
ab:
	N = 0
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, e, N)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		v = aq
		goto u
	}
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj != 0 {
		f = N
		g = e
		goto b
	}
	bk = m.G1
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+46857)
	a = m.M
	f = N
	g = e
	goto b
}
func Fn4040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a4, b, C, l, X, D, Y, E, Z, F, aa, G, ab, H, ac int32
	var a5, a6, I, ad, J, ae, K, af, L, ag, N, ah, n, a7, a8, a9 int32
	var ba, bb, ai, O, aj, P, bc, ak, al, Q, f, g, bd, be, bf, bg int32
	var am, an, o, R, S, T, U, V, ao, bh, ap, aq, e, bi, bj, ar int32
	var as, at, au, c, av, aw, ax, ay, az, bk, h, bl, bm, bn, bo, bp int32
	var p, aA, aB, i, aC, aD, aE, aF, aG, aH, d, q, aI, aJ, r, aK int32
	var aL, s, aM, aN, t, aO, aP, u, aQ, aR, j, v, bq, br, bs, w int32
	var aS, aT, x, aU, aV, y, aW, aX, z, aY, aZ, A, a0, a1, a2, k int32
	var a3, bt, bu, bv, B int64
	_, _, _ = a9, bi, bs
	W = 0
	a4 = m.G0
	b = a4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	C = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == W {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, n+98279, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a2 = m.G1
	Fn3792(m, a2+56958, 735, a2+969)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 57055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24710
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, v+98279, b+32)
	a = m.M
	goto b
A:
	j = g + 2
	goto a
B:
	j = g + 3
	goto a
e:
	an = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[53])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(b)+100))
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[54])))
	if ao < 1 {
		goto u
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bh != 32 {
		goto u
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[54]))) = aq
	e = *(*int32)(unsafe.Add(a, uint32(ap+802388+aq<<2)+3152))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	bi = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = V
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	az = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < az {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = az + 1
H:
	bk = m.G2
	h = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	p = Fn3991(m, bl, bk+2154, bm, c, bn, bo, bp)
	a = m.M
	if p == 0 {
		i = c
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		d = p
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB == 0 {
		aG = c
		aH = p
		goto v
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		k = d
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		k = d
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = d
	goto d
w:
	ai = (1 - l2) & 3
	if ai == 0 {
		Q = l2
		goto I
	}
	O = b + 96 + l2<<2
	aj = ai
	P = l2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if bc == 0 {
		j = P
		goto a
	}
	ak = P + 1
	al = aj + -1
	if al != 0 {
		O = O + 4
		aj = al
		P = ak
		goto J
	}
	Q = ak
I:
	if uint32(l2+-2) < 3 {
		goto e
	}
	f = b + 96 + Q<<2
	g = Q
K:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd == 0 {
		j = g
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 0 {
		goto L
	}
	j = g + 1
	goto a
x:
	ba = m.G1
	bb = Fn3958(m, l3, X, b+64, b+96, l2, l, ba+57055)
	a = m.M
	if bb < 0 {
		goto b
	}
	goto w
p:
	if l2 != 5 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto e
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	a5 = m.G1
	a6 = Fn3958(m, l3, X, b+64, b+96, l2, l, a5+57055)
	a = m.M
	if a6 < 0 {
		goto b
	}
	if 4 < uint32(l2) {
		goto e
	}
	goto w
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto s
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	goto t
L:
	bf = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bf == 0 {
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bg == 0 {
		goto B
	}
	am = g + 4
	if am != 5 {
		f = f + 16
		g = am
		goto K
	}
	goto e
v:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	d = aH
	goto f
k:
	aC = m.G1
	Fn3792(m, aC+56958, 735, aC+969)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		d = 0
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aF = 0
	if aE != 0 {
		d = aF
		goto f
	}
	aG = i
	aH = aF
	goto v
u:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ar = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto C
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		i = as
		goto k
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	i = au
	goto k
}
func Fn4061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a7, b, S, T, h, U, a8, F, G, V, H, W, X, Y, a9 int32
	var ba, Z, I, J, aa, bb, ab, ac, K, q, r, bc, bd, be, bf, ad int32
	var L, ae, N, af, z, bg, bh, bi, bj, ag, O, i, bk, ah, bl, bm int32
	var f, bn, ai, bo, aj, bp, bq, e, ak, al, l, am, an, c, ao, ap int32
	var d, br, aq, bs, ar, bt, bu, n, bv, bw, bx, as, at, by, au, P int32
	var bz, bA, av, bB, bC, bD, bE, aw, A, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, g, j, k, aK, aL, t, u, aM, aN, o int32
	var p, aO, aP, aQ, aR, aS, Q, aT, v, w, aU, aV, s, B, aW, aX int32
	var aY, aZ, x, C, bF, bG, bH, D, a0, a1, E, a2, a3, a4, a5, a6 int32
	var y int32
	var bI int64
	_, _ = bi, bH
	R = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = 2
	if S < l2 {
		goto A
	}
	T = S
B:
	h = m.Env.PyTuple_FromArray(m, l1+8, T+-2)
	a = m.M
	if h == 0 {
		y = R
		goto b
	}
	U = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bI = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto m
	}
	if F == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
C:
	X = 2
	if l2 < X {
		goto G
	}
	Y = X
H:
	a9 = m.G1
	ba = Fn3958(m, l3, l1+l2<<2, b+56, b+72, Y, F, a9+40594)
	a = m.M
	if ba < 0 {
		goto m
	}
	if 1 < l2 {
		goto c
	}
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto I
	}
	I = b + 72 + l2<<2
	J = l2
	aa = Z
J:
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if bb == 0 {
		x = J
		goto d
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		I = I + 4
		J = ab
		aa = ac
		goto J
	}
	K = ab
I:
	if uint32(l2+1) < 3 {
		goto c
	}
	q = b + 72 + K<<2
	r = K
K:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if bc == 0 {
		x = r
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bd != 0 {
		goto L
	}
	x = r + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 40594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, C+98279, b+32)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	a6 = m.G1
	Fn3792(m, a6+40506, 936, a6+969)
	a = m.M
	y = R
b:
	m.G0 = b + 80
	return y
A:
	T = l2
	goto B
M:
	x = r + 2
	goto d
N:
	x = r + 3
	goto d
c:
	bj = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[62])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ah == 0 {
		goto O
	}
	bl = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, i, ag)
	a = m.M
	f = bl
P:
	if f == 0 {
		goto f
	}
	bn = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[63])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aj == 0 {
		goto Q
	}
	bp = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	e = bp
R:
	if e == 0 {
		aI = f
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto S
	}
	am = 0
	t = am
	u = am
q:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		o = t
		p = u
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		o = t
		p = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = t
	p = u
h:
	if p == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if o == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aS = m.G1
	Fn3792(m, aS+40506, 937, aS+969)
	a = m.M
	Q = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aT == Q {
		s = Q
		goto j
	}
	v = aT
	w = Q
r:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		s = w
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		s = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	s = w
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aY {
		y = s
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		y = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = s
	goto b
l:
	if l2 < 2 {
		goto T
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto c
G:
	Y = l2
	goto H
L:
	be = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if be == 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bf == 0 {
		goto N
	}
	ad = r + 4
	if ad != 2 {
		q = q + 16
		r = ad
		goto K
	}
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 40594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+98279, b)
	a = m.M
	goto e
O:
	bm = m.Env.PyObject_GetAttr(m, i, ag)
	a = m.M
	f = bm
	goto P
Q:
	bq = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	e = bq
	goto R
a:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if e == 0 {
		o = j
		p = k
		goto h
	}
	t = j
	u = k
	goto q
o:
	aJ = 0
	g = aI
	j = aJ
	k = aJ
	goto a
S:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	c = m.Env.PyNumber_Add(m, l, h)
	a = m.M
	if c == 0 {
		aI = l
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		t = 0
		u = c
		goto q
	}
	br = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[64])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ar == 0 {
		goto X
	}
	bt = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, i, aq)
	a = m.M
	n = bt
Y:
	if n != 0 {
		goto Z
	}
	g = d
	j = 0
	k = c
	goto a
X:
	bu = m.Env.PyObject_GetAttr(m, i, aq)
	a = m.M
	n = bu
	goto Y
Z:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[65])))
	bx = m.Env.PyDict_SetItem(m, d, bw, n)
	a = m.M
	if bx < 0 {
		g = d
		j = n
		k = c
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if au == 0 {
		goto aa
	}
	P = 0
	bz = m.G1
	bA = m.Env.Py_EnterRecursiveCall(m, bz+15237)
	a = m.M
	if bA != 0 {
		g = d
		j = P
		k = c
		goto a
	}
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, e, c, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if av != 0 {
		A = av
		goto v
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB != 0 {
		g = d
		j = P
		k = c
		goto a
	}
	bC = m.G1
	bD = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+46857)
	a = m.M
	g = d
	j = P
	k = c
	goto a
v:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		v = i
		w = aF
		goto r
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	v = i
	w = aH
	goto r
aa:
	aw = m.Env.PyObject_Call(m, e, c, d)
	a = m.M
	if aw != 0 {
		A = aw
		goto v
	}
	g = d
	j = 0
	k = c
	goto a
}
func Fn4187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, s, P, C, Q, D, R, aU, aV, E, S, F, T int32
	var t, aW, aX, aY, aZ, a0, U, G, H, V, a1, W, X, I, h, i int32
	var a2, a3, a4, a5, Y, a6, k, l, a7, a8, a9, Z, aa, ab, ba, bb int32
	var u, bc, bd, n, ac, ad, ae, be, J, bf, o, af, ag, bg, bh, bi int32
	var ah, d, bj, ai, bk, aj, bl, bm, e, v, ak, bn, bo, K, L, al int32
	var am, an, ao, p, ap, j, aq, ar, c, as, at, au, av, bp, bq, br int32
	var bs, aw, ax, ay, az, bt, aA, bu, aB, bv, bw, bx, by, aC, aD, aE int32
	var bz, aF, aG, w, N, aH, f, aI, g, x, aJ, aK, y, aL, aM, q int32
	var z, bA, bB, bC, A, aN, aO, B, aP, aQ, aR, r int32
	var bD int64
	_, _ = aY, bC
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bD = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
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
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto l
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 4532
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+98279, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aR = m.G1
	Fn4117(m, aR+4515, 47, aR+1880)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 4532
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24710
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, z+98279, b+32)
	a = m.M
	goto c
C:
	q = h + 2
	goto b
D:
	q = h + 3
	goto b
f:
	a6 = m.G31
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == l {
		goto m
	}
	a7 = m.G30
	if l == a7 {
		goto m
	}
	a8 = m.G5
	if l != a8 {
		goto E
	}
m:
	a9 = m.G31
	aa = base.B2i32(l == a9)
F:
	if aa == 0 {
		goto G
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	u = 49
	bc = m.G25
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = Fn4128(m, bd, b+60, -2147483647)
	a = m.M
	if n == ab {
		f = u
		goto a
	}
	Fn4189(m, n)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		f = u
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = u
a:
	aI = m.G1
	Fn4117(m, aI+4515, f, aI+1880)
	a = m.M
H:
	g = 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		r = g
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		r = g
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = g
	goto e
n:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto I
	}
	G = l2
	H = b + 72 + l2<<2
	V = U
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a1 == 0 {
		q = G
		goto b
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto J
	}
	I = W
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = I
	i = b + 72 + I<<2
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2 == 0 {
		q = h
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a3 != 0 {
		goto L
	}
	q = h + 1
	goto b
z:
	aZ = m.G1
	a0 = Fn4188(m, l3, P, b+56, b+72, l2, s, aZ+4532)
	a = m.M
	if a0 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aU = m.G1
	aV = Fn4188(m, l3, P, b+56, b+72, l2, s, aU+4532)
	a = m.M
	if aV < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto l
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a4 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a5 == 0 {
		goto D
	}
	Y = h + 4
	if Y != 2 {
		h = Y
		i = i + 16
		goto K
	}
	goto f
E:
	Z = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= Z {
		aa = Z
		goto F
	}
	f = 48
	goto a
G:
	ae = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[70])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, be, J, bf)
	a = m.M
	if o == 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = af + 1
	d = o
o:
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[71])))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if aj == 0 {
		goto R
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, d, ai)
	a = m.M
	e = bl
S:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto T
	}
	if 1073741823 < v {
		goto p
	}
	ak = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = m.G43
	if bn == bo {
		goto U
	}
	p = e
	ap = b + 60
	j = 0
	aq = -2147483648
V:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn4128(m, p, ap, aq)
	a = m.M
	if j == ar {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if c != 0 {
		goto W
	}
	f = 55
	goto a
Q:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto r
	}
	bg = m.G11
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ag, bh)
	a = m.M
	if bi != 0 {
		goto X
	}
	f = 55
	goto a
r:
	ah = Fn4133(m, J)
	a = m.M
	if ah != 0 {
		d = ah
		goto o
	}
	f = 55
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
R:
	bm = m.Env.PyObject_GetAttr(m, d, ai)
	a = m.M
	e = bm
	goto S
s:
	if 1073741823 < N {
		g = w
		goto g
	}
	aH = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		g = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = w
	goto g
t:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF <= 1073741823 {
		goto Y
	}
	g = c
	goto g
u:
	aE = m.G1
	Fn4117(m, aE+4515, aD, aE+1880)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	N = bz
	goto s
v:
	if az != 0 {
		goto t
	}
	bt = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[72])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if aB == 0 {
		goto Z
	}
	bv = m.G30
	bw = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, bv)
	a = m.M
	aC = bw
aa:
	if 0 <= aC {
		goto t
	}
	aD = 57
	goto u
T:
	if 1073741823 < v {
		goto w
	}
	ax = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ay = m.G1
	Fn4117(m, ay+4515, 55, ay+1880)
	a = m.M
	goto H
U:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
ab:
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
ac:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	p = K
	ap = b + 56
	j = L
	aq = 1
	goto V
W:
	bp = m.G31
	if k == bp {
		goto y
	}
	bq = m.G30
	if k == bq {
		goto y
	}
	br = m.G5
	if k != br {
		goto ad
	}
y:
	bs = m.G31
	az = base.B2i32(k == bs)
	goto v
ad:
	aw = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aw {
		az = aw
		goto v
	}
	aD = 56
	goto u
Z:
	bx = m.G30
	by = m.Env.PyObject_SetAttr(m, c, aA, bx)
	a = m.M
	aC = by
	goto aa
Y:
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	w = c
	N = aG
	goto s
}
func Fn5581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a4, b, a5, J, K, Y, L, a6, a7, l, w, a8, a9, ba, x int32
	var Z, g, i, bb, N, n, bc, aa, O, y, bd, be, bf, ab, ac, ad int32
	var P, ae, bg, z, c, d, af, bh, Q, bi, q, ag, ah, bj, bk, bl int32
	var ai, f, bm, aj, bn, ak, bo, bp, h, A, al, bq, br, r, s, am int32
	var an, R, S, ao, ap, j, o, B, C, aq, t, ar, as, at, au, av int32
	var D, aw, ax, ay, az, aA, aB, aC, u, bs, p, k, bt, aD, bu, bv int32
	var bw, bx, by, T, aE, aF, U, bz, aG, V, aH, bA, bB, W, bC, E int32
	var aI, F, aJ, aK, aL, aM, G, aN, aO, aP, aQ, aR, aS, aT, H, aU int32
	var aV, aW, aX, aY, aZ, a0, e, I, a1, a2, a3, v int32
	var bD int64
	_, _ = ba, bf
	X = 0
	a4 = m.G0
	b = a4 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	a5 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == X {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 68099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 98896
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, y+98279, b)
	a = m.M
b:
	a3 = m.G1
	Fn5456(m, a3+68079, 44, a3+939)
	a = m.M
	v = 0
d:
	m.G0 = b + 64
	return v
t:
	af = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[74])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[75])))
	bi = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, Q, bi)
	a = m.M
	if q == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		f = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
	f = q
u:
	bm = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[76])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ak == 0 {
		goto C
	}
	bo = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, f, aj)
	a = m.M
	h = bo
D:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto E
	}
	if 1073741823 < A {
		goto v
	}
	al = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G43
	if bq == br {
		goto F
	}
	j = 0
	o = h
	B = b + 60
	C = -2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	aq = 0
	t = Fn5445(m, o, B, C, aq)
	a = m.M
	if j == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if t == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+92))
	D = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = z
	if D == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if c == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		e = t
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		e = t
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = t
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		v = e
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		v = e
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		v = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = e
	goto d
G:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ad + 1
H:
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ae + 1
I:
	bg = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	z = n
	c = P
	d = bg
	goto t
J:
	if l == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
k:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(i)+92))
	N = bb
K:
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	if n == 0 {
		goto L
	}
	bc = m.G5
	if n != bc {
		goto G
	}
L:
	aa = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aa != 0 {
		N = aa
		goto K
	}
	O = 0
	z = O
	c = O
	d = O
	goto t
r:
	if l2 != 1 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	g = x
	goto k
s:
	L = 0
	a6 = m.G1
	a7 = Fn5575(m, l3, l1+l2<<2, b+56, L, b+52, l2, J, a6+68099, L)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a7 < L {
		goto J
	}
	if l2 != 0 {
		g = l
		goto k
	}
	if l != 0 {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 68099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 98896
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+98279, b+32)
	a = m.M
	goto b
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto s
c:
	u = *(*int32)(unsafe.Add(a, uint32(i)+88))
	bs = m.G25
	if u == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(u)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bs)))
	if p != k {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = 0
	F = u
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+92))
	G = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	if G == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d != 0 {
		goto R
	}
	e = g
	goto a
B:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto S
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ah, bk)
	a = m.M
	if bl == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ai = Fn5459(m, Q)
	a = m.M
	if ai == 0 {
		goto c
	}
	f = ai
	goto u
C:
	bp = m.Env.PyObject_GetAttr(m, f, aj)
	a = m.M
	h = bp
	goto D
E:
	if 1073741823 < A {
		goto c
	}
	aC = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
F:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
T:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
U:
	R = 2
	S = b + 56
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = s
		o = r
		B = S
		C = R
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = s
		o = r
		B = S
		C = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = s
	o = r
	B = S
	C = R
	goto g
e:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+92))
	H = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = z
	if H == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a0 = m.G1
	Fn5456(m, a0+68079, 46, a0+939)
	a = m.M
	e = 0
	goto a
O:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bt)+84))
	if aD&67108864 == 0 {
		goto V
	}
	bu = Fn5582(m, p, k)
	a = m.M
	W = bu
x:
	if W == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)+88))
	E = bC
y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aI
	if E == aI {
		goto l
	}
	F = E
	goto P
V:
	bv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+84))
	if -1 < bw {
		goto f
	}
	if -1 < aD {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bx&1073741824 == 0 {
		goto f
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if by&64 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if T == 0 {
		goto W
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if aE < 1 {
		goto e
	}
	aF = aE
	U = T + 16
X:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if bz == k {
		E = u
		goto y
	}
	aG = aF + -1
	if aG == 0 {
		goto e
	}
	aF = aG
	U = U + 4
	goto X
f:
	bB = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	W = bB
	goto x
W:
	V = p
Y:
	if V == 0 {
		goto Z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(V)+128))
	if aH != k {
		V = aH
		goto Y
	}
	E = u
	goto y
Z:
	bA = m.G14
	W = base.B2i32(k == bA)
	goto x
R:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aR <= 1073741823) {
		e = g
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
	goto a
}
func Fn5810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, a1, b, O, B, C, P, a2, a3, Q, a4, q, R, D, S, a5 int32
	var T, a6, U, E, a7, r, a8, a9, ba, s, V, W, F, X, bb, t int32
	var Y, bc, Z, bd, aa, G, H, ab, be, bf, I, bg, l, ac, u, bh int32
	var bi, bj, v, ad, ae, w, af, ag, ah, ai, bk, bl, bm, aj, f, bn int32
	var ak, bo, al, bp, bq, c, am, an, ao, br, J, bs, n, ap, aq, bt int32
	var bu, bv, ar, g, bw, as, bx, at, by, bz, d, au, av, bA, bB, K int32
	var L, aw, ax, ay, az, h, e, aA, aB, bC, j, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, x, aO, aP, i, k, aQ, aR, aS, aT int32
	var aU, o, y, aV, aW, z, aX, aY, A, aZ, a0, p int32
	var bD, bE int64
	_, _ = ba, bj
	N = 0
	a1 = m.G0
	b = a1 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	O = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	if l3 == N {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 68766
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+98279, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	ah = m.G1
	Fn5725(m, ah+68759, 398, ah+2436)
	a = m.M
	p = 0
d:
	m.G0 = b + 112
	return p
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		p = o
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		p = o
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = o
	goto d
a:
	aU = m.G1
	Fn5725(m, aU+68759, 405, aU+2436)
	a = m.M
	o = 0
	goto p
j:
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[82])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if al == 0 {
		goto C
	}
	bp = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, ak)
	a = m.M
	c = bp
D:
	if c == 0 {
		x = f
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ao = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[80])))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[81])))
	bs = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, br, J, bs)
	a = m.M
	if n == 0 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		g = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	g = n
s:
	bw = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[83])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if at == 0 {
		goto F
	}
	by = m.T0[at].(func(*base.Module, int32, int32) int32)(m, g, as)
	a = m.M
	d = by
G:
	if d == 0 {
		x = g
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G43
	if bA == bB {
		goto H
	}
	h = c
	e = 0
	aA = b + 80 | 4
	aB = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bC = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
	if j == 0 {
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aC + 1
K:
	aD = m.Env.PyObject_Vectorcall(m, h, aA, aB, j)
	a = m.M
	if e == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aD == 0 {
		goto a
	}
	o = aD
	goto p
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto M
	}
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ai, bl)
	a = m.M
	if bm == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aj = Fn5731(m, I)
	a = m.M
	if aj == 0 {
		goto a
	}
	f = aj
	goto j
l:
	ab = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[80])))
	I = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[81])))
	bg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bf, I, bg)
	a = m.M
	if l == 0 {
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	f = l
	goto j
n:
	if l2 != 1 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[79])))
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	bc = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Z {
		goto P
	}
	bd = m.G30
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z + 1
P:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	G = t
	H = aa
	goto l
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
o:
	a2 = m.G1
	a3 = Fn5771(m, l3, l1+l2<<2, b+80, b+64, l2, B, a2+68766)
	a = m.M
	if a3 < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q != 0 {
		D = Q
		goto Q
	}
	a4 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[79])))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	D = q
Q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S != 0 {
		E = S
		goto S
	}
	a5 = m.G30
	T = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < T {
		goto T
	}
	a6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a6))) = T + 1
T:
	U = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	E = U
S:
	if l2 != 0 {
		G = D
		H = E
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a7 != 0 {
		G = D
		H = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 68766
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, r+98279, b+32)
	a = m.M
	goto e
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	goto o
C:
	bq = m.Env.PyObject_GetAttr(m, f, ak)
	a = m.M
	c = bq
	goto D
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if i == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
m:
	i = 0
	k = c
	goto b
q:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if c == 0 {
		goto a
	}
	goto m
E:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto V
	}
	bt = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, aq, bu)
	a = m.M
	if bv == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ar = Fn5731(m, J)
	a = m.M
	if ar == 0 {
		goto m
	}
	g = ar
	goto s
F:
	bz = m.Env.PyObject_GetAttr(m, g, as)
	a = m.M
	d = bz
	goto G
H:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aw + 1
W:
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto z
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	h = K
	e = L
	aA = b + 80
	aB = 2
	goto I
J:
	if e == 0 {
		i = d
		k = h
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		i = d
		k = h
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		i = d
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	goto b
}
func Fn6752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aZ, b, Q, D, E, R, F, S, G, T, a0, a1, U, a2, V int32
	var a3, W, q, a4, H, a5, r, X, I, J, Y, K, Z, a6, aa, a7 int32
	var ab, l, a8, ac, ad, a9, ba, bb, d, s, t, ae, bc, bd, be, bf int32
	var af, ag, bg, bh, bi, ah, bj, L, bk, n, ai, aj, bl, bm, bn, bo int32
	var bp, ak, e, bq, br, N, O, al, am, an, ao, o, i, ap, aq, ar int32
	var as, at, au, av, bs, bt, aw, bu, ax, bv, f, c, ay, az, bw, aA int32
	var bx, aB, by, bz, aC, aD, aE, aF, aG, bA, u, P, aH, j, k, aI int32
	var g, h, aJ, aK, v, aL, aM, w, aN, aO, x, aP, aQ, aR, y, bB int32
	var bC, bD, z, aS, aT, A, aU, aV, B, aW, aX, aY, p int32
	var bE, bF int64
	_, _, _ = a8, bb, bD
	C = 0
	aZ = m.G0
	b = aZ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == C {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70125
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	a8 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	ac = l + 5792
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto E
	}
	ad = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, l+98279, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aY = m.G1
	Fn6668(m, aY+70087, 135, aY+1487)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 70125
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24710
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+98279, b+32)
	a = m.M
	goto f
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[87])))
	if bd == 0 {
		goto q
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[88])))
	af = m.Env.PyObject_HasAttrWithError(m, t, bf)
	a = m.M
	if af == 0 {
		goto q
	}
	ag = 136
	if af == -1 {
		j = ag
		k = d
		goto b
	}
	bg = m.G23
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	Fn6730(m, bh, 0)
	a = m.M
	j = ag
	k = d
b:
	aI = m.G1
	Fn6668(m, aI+70087, j, aI+1487)
	a = m.M
	g = 0
	h = k
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		p = g
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		p = g
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		p = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = g
	goto d
l:
	switch l2 + -2 {
	case 0:
		I = C
		goto s
	case 1:
		goto H
	default:
		goto B
	}
m:
	a0 = m.G1
	a1 = Fn6714(m, l3, l1+l2<<2, b+64, b+80, l2, D, a0+70125)
	a = m.M
	if a1 < 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U != 0 {
		q = U
		goto I
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto J
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
J:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	q = W
I:
	if 1 < uint32(l2) {
		d = q
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if a4 == 0 {
		aR = l2
		goto p
	}
	H = l2 + 1
	if H == 2 {
		d = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+80+H<<2)))
	if a5 == 0 {
		aR = H
		goto p
	}
	d = q
	goto a
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto m
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto n
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto o
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if I != 0 {
		d = I
		goto a
	}
	a6 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aa {
		goto P
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	d = ab
	goto a
H:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	I = r
	goto s
C:
	ac = l + 6863
	goto D
E:
	ad = 2
	goto F
q:
	bi = m.G5
	if d != bi {
		f = d
		goto t
	}
	ah = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[89])))
	L = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[90])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if n == 0 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		e = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
	e = n
u:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq == br {
		goto S
	}
	o = e
	i = 0
	ap = b + 68
	aq = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ar = Fn6663(m, o, ap, aq)
	a = m.M
	if i == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bs = m.G5
	if ar != 0 {
		goto U
	}
	j = 138
	k = bs
	goto b
t:
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c != 0 {
		goto V
	}
	j = 139
	k = f
	goto b
R:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto w
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.G5
	bo = m.Env.PyErr_GivenExceptionMatches(m, aj, bm)
	a = m.M
	if bo != 0 {
		goto W
	}
	j = 138
	k = bn
	goto b
w:
	bp = m.G5
	ak = Fn6670(m, L)
	a = m.M
	if ak != 0 {
		e = ak
		goto u
	}
	j = 138
	k = bp
	goto b
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
Y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	o = N
	i = O
	ap = b + 64
	aq = 2
	goto T
U:
	bt = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aw {
		goto y
	}
	bu = m.G5
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ax
	if ax != 0 {
		goto y
	}
	bv = m.G5
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
y:
	f = ar
	goto t
V:
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	bw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[88])))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aB == 0 {
		goto ab
	}
	by = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, t, aA, c)
	a = m.M
	aC = by
ac:
	aD = 0
	if aC < aD {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto ae
	}
	g = c
	h = f
	goto e
ab:
	bz = m.Env.PyObject_SetAttr(m, t, aA, c)
	a = m.M
	aC = bz
	goto ac
z:
	if 1073741823 < P {
		g = u
		h = f
		goto e
	}
	aH = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		g = u
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = u
	h = f
	goto e
ad:
	aG = m.G1
	Fn6668(m, aG+70087, 140, aG+1487)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aD
	P = bA
	goto z
ae:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	u = c
	P = aF
	goto z
}
func Fn7125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, bp, b, c, bq, br, af, bs, bt, bu, bv, ag, J, bw, ah, bx int32
	var by, ai, K, bz, aj, L, bA, ak, bB, bC, al, bD, am, N, bE, an int32
	var bF, bG, ao, bH, O, l, bI, ap, P, aq, Q, ar, bJ, d, e, f int32
	var as, bK, R, bL, u, at, au, bM, bN, bO, S, j, bP, av, T, bQ int32
	var aw, bR, bS, n, q, ax, ay, az, aA, aB, aC, aD, aE, bT, A, aF int32
	var aG, U, V, W, aH, aI, X, r, Y, s, aJ, B, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, v, w, x, o, C, p, aT, D, aU, aV, aW int32
	var aX, bU, aY, k, g, bV, aZ, bW, bX, bY, bZ, b0, a0, Z, a1, aa int32
	var ab, a2, a3, ac, a4, b1, y, a5, b2, ad, ae, a6, b3, E, b4, b5 int32
	var z, a7, b6, a8, a9, h, ba, F, bb, bc, bd, be, bf, bg, i, G int32
	var bh, bi, H, bj, bk, I, bl, bm, b7, bn, b8, bo int32
	t = 0
	bp = m.G0
	b = bp - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bq {
	case 0:
		goto x
	case 1:
		goto y
	default:
		bo = t
	}
z:
	m.G0 = b + 32
	return bo
r:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = b8
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6828(m, l0)
	a = m.M
	goto r
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b7 == 0 {
		goto b
	}
	Fn7084(m, 0)
	a = m.M
	bn = m.G1
	Fn6817(m, bn+86594, i, bn+2180)
	a = m.M
	goto b
f:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D == aT {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bU = m.G82
	aY = 276
	if aX == aW {
		h = aY
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	if k == g {
		goto A
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+84))
	if aZ&67108864 == 0 {
		goto B
	}
	bW = Fn7119(m, k, g)
	a = m.M
	ad = bW
s:
	if ad == 0 {
		h = aY
		goto c
	}
A:
	ae = m.G1
	Fn6817(m, ae+86349, 276, ae+2180)
	a = m.M
	Fn7085(m, l1, b+24, b+20, b+16)
	a = m.M
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	E = 278
	b4 = m.G6
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	z = Fn6815(m, b5, b+12, -2147483647)
	a = m.M
	if z == a6 {
		h = E
		goto c
	}
	a7 = 0
	b6 = m.G5
	Fn6850(m, z, a7, a7, b6)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		h = E
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		h = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = E
c:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	F = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = C
	if F == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if p == 0 {
		i = h
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		i = h
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		i = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = h
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = v
	C = w
	p = x
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		o = d
		C = e
		p = f
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		o = d
		C = e
		p = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = d
	C = e
	p = f
	goto f
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Y
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = X
	if B == aK {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if s == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
y:
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	if l2 == aH {
		v = V
		w = U
		x = W
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aI {
		X = l2
		r = V
		Y = U
		s = W
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aI + 1
	X = l2
	r = V
	Y = U
	s = W
	goto n
x:
	br = m.G5
	if l2 == br {
		goto D
	}
	af = 271
	if l2 == 0 {
		i = af
		goto a
	}
	bs = m.G1
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+64609)
	a = m.M
	i = af
	goto a
D:
	bv = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[92])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if ah == 0 {
		goto E
	}
	bx = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, J, ag, 0)
	a = m.M
	ai = bx
F:
	K = 274
	if ai < 0 {
		i = K
		goto a
	}
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[93])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if ak == 0 {
		goto G
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, L, aj, 0)
	a = m.M
	al = bB
H:
	if al < 0 {
		i = K
		goto a
	}
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[94])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if an == 0 {
		goto I
	}
	bF = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, N, am, 0)
	a = m.M
	ao = bF
J:
	if ao < 0 {
		i = K
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	O = bH
K:
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if l == 0 {
		goto L
	}
	bI = m.G5
	if l != bI {
		goto M
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if ap != 0 {
		O = ap
		goto K
	}
	P = 0
	d = P
	e = P
	f = P
N:
	as = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[95])))
	R = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[96])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bK, R, bL)
	a = m.M
	if u == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	j = u
Q:
	bP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[97])))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aw == 0 {
		goto R
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, T, av)
	a = m.M
	n = bR
S:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if n == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	q = Fn6815(m, j, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	if q == aB {
		v = d
		w = e
		x = f
		goto d
	}
	aC = Fn7094(m, l0, q, b+28)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if aC == 1 {
		goto T
	}
	if aC != 0 {
		v = d
		w = e
		x = f
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = bT
	r = d
	Y = e
	s = f
	goto n
E:
	by = m.Env.PyObject_SetAttr(m, J, ag, int32(0))
	a = m.M
	ai = by
	goto F
G:
	bC = m.Env.PyObject_SetAttr(m, L, aj, int32(0))
	a = m.M
	al = bC
	goto H
I:
	bG = m.Env.PyObject_SetAttr(m, N, am, int32(0))
	a = m.M
	ao = bG
	goto J
M:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
U:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
V:
	bJ = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	d = Q
	e = l
	f = bJ
	goto N
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto w
	}
	bM = m.G11
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, au, bN)
	a = m.M
	if bO != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	v = d
	w = e
	x = f
	goto d
w:
	S = Fn6820(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	if S == 0 {
		v = d
		w = e
		x = f
		goto d
	}
	j = S
	goto Q
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
R:
	bS = m.Env.PyObject_GetAttr(m, T, av)
	a = m.M
	n = bS
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto r
B:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if -1 < bY {
		goto g
	}
	if -1 < aZ {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if bZ&1073741824 == 0 {
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if b0&64 == 0 {
		goto g
	}
	a0 = 1
	if k == g {
		y = a0
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if Z == 0 {
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 <= a1 {
		goto Y
	}
	a5 = 0
Z:
	ad = a5
	goto s
g:
	b2 = m.Env.PyErr_GivenExceptionMatches(m, k, g)
	a = m.M
	ad = b2
	goto s
e:
	a5 = y
	goto Z
X:
	ac = k
aa:
	if ac == 0 {
		goto ab
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if a4 != g {
		ac = a4
		goto aa
	}
	y = a0
	goto e
Y:
	aa = Z + 16
	ab = a1 + -1
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = base.B2i32(a2 == g)
	if a2 == g {
		y = a3
		goto e
	}
	if ab != 0 {
		aa = aa + 4
		ab = ab + -1
		goto ac
	}
	y = a3
	goto e
ab:
	b1 = m.G14
	y = base.B2i32(g == b1)
	goto e
}
func Fn7142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, F, a4, u, X, G, Y, H, Z, I, aa, J, ab, K, a5 int32
	var a6, L, ac, N, ad, O, ae, P, af, v, a7, a8, a9, Q, ba, bb int32
	var ag, ah, R, ai, S, bc, aj, ak, T, i, j, bd, be, bf, bg, al int32
	var am, an, f, bh, U, bi, k, ao, ap, bj, bk, bl, aq, d, bm, ar int32
	var bn, as, bo, bp, e, V, at, bq, au, br, av, bs, bt, c, bu, bv int32
	var aw, bw, ax, bx, by, bz, bA, g, ay, az, bB, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, w, l, n, o, p, aJ, W, aK, q, r, aL, aM int32
	var h, x, aN, aO, y, aP, aQ, z, aR, aS, s, A, bC, bD, bE, B int32
	var aT, aU, C, aV, aW, D, aX, aY, E, aZ, a0, a1, t int32
	var a2, bF, bG int64
	_, _ = a9, bE
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	F = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	bF = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto m
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+98279, b)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a1 = m.G1
	Fn6817(m, a1+78351, 469, a1+2180)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 78436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24710
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, A+98279, b+32)
	a = m.M
	goto b
C:
	s = j + 2
	goto a
D:
	s = j + 3
	goto a
e:
	an = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[95])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bh, U, bi)
	a = m.M
	if k == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		d = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
	d = k
q:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[102])))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if as == 0 {
		goto F
	}
	bo = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	e = bo
G:
	V = 0
	if e != 0 {
		goto H
	}
	at = 0
	l = at
	n = at
	o = d
	p = V
f:
	Fn6772(m, o)
	a = m.M
	Fn6772(m, n)
	a = m.M
	Fn6772(m, l)
	a = m.M
	Fn6772(m, p)
	a = m.M
	aJ = m.G1
	Fn6817(m, aJ+78351, 470, aJ+2180)
	a = m.M
	W = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == W {
		h = W
		goto j
	}
	q = W
	r = aK
r:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		h = q
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		h = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = q
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		t = h
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		t = h
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		t = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = h
	goto d
s:
	ag = 0
	ah = (ag - l2) & 3
	if ah == ag {
		T = l2
		goto I
	}
	R = b + 96 + l2<<2
	ai = ah
	S = l2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if bc == 0 {
		s = S
		goto a
	}
	aj = S + 1
	ak = ai + -1
	if ak != 0 {
		R = R + 4
		ai = ak
		S = aj
		goto J
	}
	T = aj
I:
	if uint32(l2+-1) < 3 {
		goto e
	}
	i = b + 96 + T<<2
	j = T
K:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd == 0 {
		s = j
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if be != 0 {
		goto L
	}
	s = j + 1
	goto a
z:
	Q = 0
	ba = m.G1
	bb = Fn7073(m, l3, X, b+64, Q, b+96, l2, u, ba+78436, Q)
	a = m.M
	if bb < Q {
		goto b
	}
	goto s
m:
	if l2 != 4 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto e
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	K = 0
	a5 = m.G1
	a6 = Fn7073(m, l3, X, b+64, K, b+96, l2, u, a5+78436, K)
	a = m.M
	if a6 < K {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto o
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto p
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bg == 0 {
		goto D
	}
	al = 4
	am = j + al
	if am != al {
		i = i + 16
		j = am
		goto K
	}
	goto e
t:
	w = 0
	l = w
	n = w
	o = w
	p = w
	goto f
E:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto U
	}
	bj = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ap, bk)
	a = m.M
	if bl == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aq = Fn6820(m, U)
	a = m.M
	if aq == 0 {
		goto t
	}
	d = aq
	goto q
F:
	bp = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	e = bp
	goto G
H:
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[103])))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto V
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	c = bs
W:
	if c != 0 {
		goto X
	}
	l = 0
	n = e
	o = d
	p = V
	goto f
V:
	bt = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	c = bt
	goto W
X:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G20
	if bu != bv {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aw <= bw>>1 {
		goto Z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(bx+ax<<2)))
	g = by
u:
	if g == 0 {
		l = c
		n = e
		o = d
		p = V
		goto f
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
	bB = m.Env.PyObject_SetAttr(m, d, e, g)
	a = m.M
	if bB != -1 {
		goto aa
	}
	l = 0
	n = e
	o = d
	p = g
	goto f
Y:
	bA = Fn7144(m, c)
	a = m.M
	g = bA
	goto u
Z:
	bz = Fn7143(m, c)
	a = m.M
	g = bz
	goto u
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		q = aG
		r = f
		goto r
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	q = aI
	r = f
	goto r
}
func Fn8138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bh, b, T, U, f, bi, H, I, V, W, X, bj, Y, bk, h int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, w, aj, x, bl, bm, bn int32
	var d, bo, ak, bp, al, bq, br, l, am, an, ao, ap, aq, ar, as, at int32
	var au, av, bs, bt, aw, ax, ay, az, y, aA, aB, J, K, bu, aC, c int32
	var L, z, j, n, bv, bw, aD, bx, N, aE, O, aF, aG, P, Q, aH int32
	var aI, by, bz, bA, aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR, bB, aS int32
	var bC, aT, bD, bE, i, R, A, bF, aU, bG, bH, aV, bI, bJ, bK, bL int32
	var S, aW, g, aX, aY, bM, bN, bO, bP, aZ, a0, a1, a2, a3, bQ, a4 int32
	var bR, a5, bS, a6, bT, bU, B, o, p, q, r, s, a7, C, D, t int32
	var u, a8, a9, k, E, ba, bb, bc, bd, F, bV, bW, bX, be, bf, bg int32
	var v int32
	var bY int64
	_, _ = bn, bX
	G = 0
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	T = 1
	if T < l2 {
		goto x
	}
	U = T
y:
	f = m.Env.PyTuple_FromArray(m, l1+4, U+-1)
	a = m.M
	if f == 0 {
		v = G
		goto d
	}
	bi = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto l
	}
	if l2 == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
z:
	W = 1
	if l2 < W {
		goto B
	}
	X = W
C:
	bj = m.G1
	Y = 0
	bk = Fn8112(m, l3, l1+l2<<2, b+64, 0, b+76, X, H, bj+63135, Y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bk < Y {
		goto D
	}
	if 0 < l2 {
		d = h
		goto g
	}
	Z = (1 - l2) & 7
	if Z == 0 {
		ae = l2
		goto E
	}
	aa = l2
	ab = Z
F:
	if h == 0 {
		goto m
	}
	ac = aa + 1
	ad = ab + -1
	if ad != 0 {
		aa = ac
		ab = ad
		goto F
	}
	ae = ac
E:
	if uint32(l2+6) < 7 {
		d = h
		goto g
	}
	af = ae + -1
G:
	if h == 0 {
		goto m
	}
	ag = af + 8
	if ag != 0 {
		af = ag
		goto G
	}
	d = h
g:
	bo = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[105])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if al == 0 {
		goto H
	}
	bq = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	l = bq
I:
	am = 170
	if l != 0 {
		goto J
	}
	aA = 0
	aB = am
K:
	J = 0
	o = J
	p = J
	q = J
	r = aA
	s = aB
b:
	Fn7932(m, q)
	a = m.M
	Fn7932(m, o)
	a = m.M
	Fn7932(m, r)
	a = m.M
	a7 = m.G1
	Fn7966(m, a7+63042, s, a7+1698)
	a = m.M
	C = p
	D = 0
n:
	if C == 0 {
		k = D
		goto c
	}
	t = C
	u = D
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a8 {
		k = u
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	if a9 != 0 {
		k = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = u
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		v = k
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		v = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = k
d:
	m.G0 = b + 80
	return v
x:
	U = l2
	goto y
a:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bg = m.G1
	Fn7966(m, bg+63042, 169, bg+1698)
	a = m.M
	v = G
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 63135
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	bV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, F+98279, b+32)
	a = m.M
	goto a
l:
	if l2 < 1 {
		goto L
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	d = w
	goto g
B:
	X = l2
	goto C
D:
	if h == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 63135
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 98896
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+98279, b)
	a = m.M
	goto a
H:
	br = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	l = br
	goto I
j:
	j = 0
	n = L
N:
	if z != 0 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G20
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bv != bw {
		goto P
	}
	if aD <= n {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bx+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE < 1073741824 {
		aG = aE
		P = N
		goto p
	}
	Q = N
q:
	e = Q
	aP = n + 1
Q:
	if j == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	bB = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[106])))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aT == 0 {
		goto R
	}
	bD = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, aS)
	a = m.M
	i = bD
S:
	R = 173
	A = 0
	if i != 0 {
		goto T
	}
	o = 0
	p = e
	q = c
	r = A
	s = R
	goto b
U:
	K = 0
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if aC == K {
		o = K
		p = K
		q = y
		r = az
		s = ay
		goto b
	}
	c = y
	L = -1
	z = aC
	goto j
J:
	an = 0
	ao = m.Env.PySequence_Contains(m, f, l)
	a = m.M
	if !(an <= ao) {
		ap = 0
		o = ap
		p = ap
		q = l
		r = an
		s = am
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao != 1 {
		goto V
	}
	as = m.G31
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		k = as
		goto c
	}
	au = m.G31
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	k = au
	goto c
V:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = m.G20
	if av == bs {
		goto W
	}
	bt = m.G21
	if av != bt {
		goto X
	}
W:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw <= 1073741823 {
		goto Y
	}
	c = d
	L = 0
	z = 0
	goto j
X:
	ay = 172
	az = 0
	y = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if y != 0 {
		goto U
	}
	aA = az
	aB = ay
	goto K
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
	ax = 0
	c = d
	L = ax
	z = ax
	goto j
f:
	o = i
	p = e
	q = c
	r = B
	s = R
	goto b
Z:
	bQ = m.G31
	a4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < a4 {
		goto aa
	}
	bR = m.G31
	*(*int32)(unsafe.Add(a, uint32(bR))) = a4 + 1
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = m.G31
	if a5 <= 1073741823 {
		goto ab
	}
	t = e
	u = bS
	goto h
e:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aM = m.G30
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		C = j
		D = aM
		goto n
	}
	aO = m.G30
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	C = j
	D = aO
	goto n
O:
	aH = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		e = aH
		aP = n
		goto Q
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto e
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn7990(m, aI, bz)
	a = m.M
	if bA != 0 {
		goto ac
	}
	aJ = 0
	o = aJ
	p = j
	q = c
	r = aJ
	s = 172
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	Q = P
	goto q
P:
	if aD <= n {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		Q = O
		goto q
	}
	aG = aF
	P = O
	goto p
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
R:
	bE = m.Env.PyObject_GetAttr(m, e, aS)
	a = m.M
	i = bE
	goto S
T:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aU == 0 {
		goto ad
	}
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+15237)
	a = m.M
	if bH != 0 {
		B = A
		goto f
	}
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, i, f, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aV != 0 {
		g = aV
		goto t
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		B = A
		goto f
	}
	bJ = m.G1
	bK = m.G12
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+46857)
	a = m.M
	B = A
	goto f
t:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bM = m.G31
	if g == bM {
		goto v
	}
	bN = m.G30
	if g == bN {
		goto v
	}
	bO = m.G5
	if g != bO {
		goto ae
	}
v:
	bP = m.G31
	a1 = base.B2i32(g == bP)
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if a1 == 0 {
		j = e
		n = aP
		goto N
	}
	goto Z
ad:
	S = 0
	aW = m.Env.PyObject_Call(m, i, f, S)
	a = m.M
	if aW == S {
		B = S
		goto f
	}
	g = aW
	goto t
ae:
	aZ = 0
	a0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aZ <= a0 {
		a1 = a0
		goto af
	}
	o = aZ
	p = e
	q = c
	r = g
	s = R
	goto b
ab:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	bT = m.G31
	if a6 != 0 {
		t = e
		u = bT
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bU = m.G31
	t = e
	u = bU
	goto h
}
func Fn8170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aU, c, aV, H, I, X, J, aW, aX, t, A, aY, aZ, a0, B int32
	var Y, r, Z, f, C, a1, a2, a3, aa, ab, ac, a4, a5, ad, ae, af int32
	var ag, D, a6, ah, K, e, E, h, g, a7, a8, ai, a9, L, aj, N int32
	var ak, O, al, P, am, an, ba, bb, bc, ao, ap, aq, ar, as, at, F int32
	var d, au, av, bd, aw, be, ax, bf, bg, b, Q, u, bh, v, bi, bj int32
	var R, bk, bl, bm, bn, i, bo, bp, bq, br, bs, S, ay, az, aA, bt int32
	var w, bu, bv, T, bw, bx, by, j, bz, bA, bB, bC, bD, U, aB, aC int32
	var bE, x, aD, aE, aF, aG, bF, V, aH, bG, bH, k, l, n, aI, aJ int32
	var o, p, q, aK, aL, aM, aN, aO, aP, y, aQ, s, G, aR, aS, aT int32
	var z int32
	var bI int64
	_, _ = a0, a3
	W = 0
	aU = m.G0
	c = aU - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = W
	aV = m.G1
	bI = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bI
	if l3 == W {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 22485
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C + 98896
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, C+98279, c)
	a = m.M
b:
	aT = m.G1
	Fn7966(m, aT+22246, 363, aT+1698)
	a = m.M
	z = 0
f:
	m.G0 = c + 80
	return z
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G == 0 {
		z = s
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		z = s
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		z = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = s
	goto f
e:
	aQ = m.G1
	Fn7966(m, aQ+22246, y, aQ+1698)
	a = m.M
	s = Z
	goto d
G:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = m.G20
	if ac == a4 {
		goto H
	}
	a5 = m.G21
	if ac != a5 {
		goto I
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad <= 1073741823 {
		goto J
	}
	K = 0
	e = r
	E = 0
s:
	h = K
	g = 0
k:
	if E != 0 {
		goto K
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G20
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a7 != a8 {
		goto L
	}
	if ai <= h {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a9+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj < 1073741824 {
		O = L
		al = aj
		goto t
	}
	P = L
u:
	F = h + 1
	d = P
M:
	if g == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	bd = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[105])))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ax == 0 {
		goto N
	}
	bf = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	b = bf
O:
	Q = 0
	u = 366
	if b == Q {
		k = d
		l = u
		n = Q
		goto a
	}
	bh = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[107])))
	bi = m.G5
	if v != bi {
		goto P
	}
	bj = m.G5
	if b != bj {
		goto h
	}
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bF <= V {
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V + 1
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bG+V<<2))) = d
	h = F
	g = d
	goto k
S:
	if t == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	Z = 0
	f = m.Env.PyList_New(m, Z)
	a = m.M
	if f != 0 {
		goto G
	}
	y = 365
	goto e
q:
	if l2 != 1 {
		goto F
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	r = B
	goto o
r:
	J = 0
	aW = m.G1
	aX = Fn8112(m, l3, l1+l2<<2, c+64, J, c+76, l2, H, aW+22485, J)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aX < J {
		goto S
	}
	if l2 != 0 {
		r = t
		goto o
	}
	if t != 0 {
		r = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + 22485
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A + 98896
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, A+98279, c+32)
	a = m.M
	goto b
E:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	goto r
c:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if o == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if q == 0 {
		y = p
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		y = p
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		y = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = p
	goto e
I:
	af = 365
	ag = 0
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if D != 0 {
		goto V
	}
	o = 0
	p = af
	q = ag
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + 1
	ae = 0
	K = ae
	e = r
	E = ae
	goto s
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ah == 0 {
		o = D
		p = af
		q = ag
		goto c
	}
	K = -1
	e = D
	E = ah
	goto s
a:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		o = e
		p = l
		q = n
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		o = e
		p = l
		q = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = e
	p = l
	q = n
	goto c
w:
	k = d
	l = 365
	n = Q
	goto a
W:
	as = 365
	at = 0
	if g != 0 {
		k = g
		l = as
		n = at
		goto a
	}
	o = e
	p = as
	q = at
	goto c
g:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if g != 0 {
		goto X
	}
	s = f
	goto d
K:
	am = m.T0[E].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if am != 0 {
		F = h
		d = am
		goto M
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto g
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = Fn7990(m, an, bb)
	a = m.M
	if bc == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
	P = O
	goto u
L:
	if ai <= h {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+16+h<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		P = N
		goto u
	}
	O = N
	al = ak
	goto t
X:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(aq <= 1073741823) {
		s = f
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		s = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = f
	goto d
N:
	bg = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	b = bg
	goto O
y:
	if aA != 0 {
		goto m
	}
	bt = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[108])))
	bu = m.G5
	if w != bu {
		goto Y
	}
	bv = m.G5
	if b != bv {
		goto i
	}
	x = 1
j:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	if x == 0 {
		h = F
		g = d
		goto k
	}
	goto n
h:
	i = m.Env.PyObject_RichCompare(m, b, v, int32(2))
	a = m.M
	if i != 0 {
		goto Z
	}
	k = d
	l = u
	n = b
	goto a
P:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = m.G35
	if R == bk {
		goto h
	}
	bl = m.G36
	if R != bl {
		goto aa
	}
	if b == v {
		goto m
	}
	goto h
aa:
	bm = m.G17
	if R != bm {
		goto h
	}
	if b == v {
		goto m
	}
	bn = m.Env.PyUnicode_Equal(m, b, v)
	a = m.M
	aA = base.B2i32(bn != 0)
	goto y
Z:
	bo = m.G31
	if i == bo {
		goto A
	}
	bp = m.G30
	if i == bp {
		goto A
	}
	bq = m.G5
	if i != bq {
		goto ab
	}
A:
	br = m.G31
	S = base.B2i32(i == br)
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if 0 <= S {
		aA = S
		goto y
	}
	k = d
	l = u
	n = b
	goto a
ab:
	bs = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	S = bs
	goto ac
ad:
	bE = m.Env.PyUnicode_Equal(m, b, w)
	a = m.M
	x = base.B2i32(bE != 0)
	goto j
i:
	j = m.Env.PyObject_RichCompare(m, b, w, int32(2))
	a = m.M
	if j != 0 {
		goto ae
	}
	k = d
	l = u
	n = b
	goto a
Y:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = m.G35
	if T == bw {
		goto i
	}
	bx = m.G36
	if T != bx {
		goto af
	}
	if b != w {
		goto i
	}
	x = 1
	goto j
af:
	by = m.G17
	if T != by {
		goto i
	}
	if b != w {
		goto ad
	}
	x = 1
	goto j
ae:
	bz = m.G31
	if j == bz {
		goto C
	}
	bA = m.G30
	if j == bA {
		goto C
	}
	bB = m.G5
	if j != bB {
		goto ag
	}
C:
	bC = m.G31
	U = base.B2i32(j == bC)
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if 0 <= U {
		x = U
		goto j
	}
	k = d
	l = u
	n = b
	goto a
ag:
	bD = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	U = bD
	goto ah
Q:
	bH = m.Env.PyList_Append(m, f, d)
	a = m.M
	if bH == 0 {
		h = F
		g = d
		goto k
	}
	goto w
	goto w
}
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, c, N, aS, t, O, A, P, B, Q, aT, aU, C, R, D, S int32
	var u, aV, aW, aX, aY, aZ, T, E, F, U, a0, V, W, G, h, i int32
	var a1, a2, a3, a4, X, b, Y, Z, a5, a6, d, aa, ab, a7, a8, a9 int32
	var ba, ac, ad, g, ae, af, bb, ag, bc, bd, be, bf, k, H, ah, ai int32
	var bg, aj, bh, bi, bj, bk, bl, ak, bm, al, bn, l, bo, I, bp, am int32
	var an, bq, ao, br, bs, bt, bu, n, J, ap, aq, bv, ar, bw, bx, by int32
	var bz, bA, as, bB, at, bC, o, bD, K, bE, au, bF, bG, bH, p, L int32
	var av, aw, bI, ax, bJ, bK, bL, bM, bN, ay, bO, az, bP, q, aA, bQ int32
	var aB, e, aC, aD, bR, bS, r, aE, j, aF, aG, aH, f, v, aI, aJ int32
	var aK, aL, s, w, bT, bU, bV, x, aM, aN, y, aO, aP, aQ, z int32
	var bW int64
	_, _ = aX, bV
	aR = m.G0
	c = aR - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	N = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aS
	bW = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bW
	if l3 == 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto q
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto r
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 4920
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u + 24710
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+98279, c)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if y == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	aQ = m.G1
	Fn9254(m, aQ+4900, 313, aQ+1766)
	a = m.M
	z = 0
m:
	m.G0 = c + 80
	return z
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if x == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 4920
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 24710
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, w+98279, c+32)
	a = m.M
	goto d
A:
	s = h + 2
	goto c
B:
	s = h + 3
	goto c
f:
	b = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
C:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Z
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	d = m.Env.PyObject_VectorcallMethod(m, a6, c+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	if d == 0 {
		goto g
	}
	a7 = m.G31
	if d == a7 {
		goto t
	}
	a8 = m.G30
	if d == a8 {
		goto t
	}
	a9 = m.G5
	if d != a9 {
		goto D
	}
t:
	ba = m.G31
	ad = base.B2i32(d == ba)
E:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad != 0 {
		goto F
	}
	if 1073741823 < g {
		goto u
	}
	ae = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 1
G:
	bb = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[112])))
	if b != ag {
		goto H
	}
	e = 1
a:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	bR = m.G30
	bS = m.G31
	if e != 0 {
		goto I
	}
	r = bR
J:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		f = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	f = r
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if v == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		z = f
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		z = f
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	z = f
	goto m
w:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto K
	}
	E = l2
	F = c + 72 + l2<<2
	U = T
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a0 == 0 {
		s = E
		goto c
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto L
	}
	G = V
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = c + 72 + G<<2
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == 0 {
		s = h
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a2 != 0 {
		goto N
	}
	s = h + 1
	goto c
x:
	aY = m.G1
	aZ = Fn9343(m, l3, O, c+56, c+72, l2, t, aY+4920)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto w
q:
	if l2 != 2 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	goto f
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = B
	aT = m.G1
	aU = Fn9343(m, l3, O, c+56, c+72, l2, t, aT+4920)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = A
	goto r
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a3 == 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a4 == 0 {
		goto B
	}
	X = h + 4
	if X != 2 {
		h = X
		i = i + 16
		goto M
	}
	goto f
g:
	aH = m.G1
	Fn9254(m, aH+4900, 316, aH+1766)
	a = m.M
	f = 0
	goto b
h:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto g
D:
	ac = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ac < 0 {
		j = d
		goto h
	}
	ad = ac
	goto E
H:
	bc = m.G5
	if b == bc {
		goto S
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = m.G17
	if bd != be {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = k & 32
	ah = int32(uint32(k)>>2) & 7
	if ah == 1 {
		goto U
	}
	if ah != 2 {
		goto V
	}
	if H == 0 {
		goto W
	}
	if k&64 != 0 {
		goto X
	}
	ai = 28
Y:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b+ai))))
	l = bg
i:
	if l != 40 {
		goto o
	}
	e = 1
	goto a
F:
	if 1073741823 < g {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	if g == 1073741823 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto b
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = m.G17
	if bs != bt {
		goto aa
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bu != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = n & 32
	ap = int32(uint32(n)>>2) & 7
	if ap == 1 {
		goto ab
	}
	if ap != 2 {
		goto ac
	}
	if J == 0 {
		goto ad
	}
	if n&64 != 0 {
		goto ae
	}
	aq = 28
af:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b+aq))))
	o = bv
j:
	if o != 41 {
		goto p
	}
	e = 1
	goto a
S:
	an = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[113])))
	ao = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[114])))
	e = base.B2i32(bq == ao) | base.B2i32(ao == br)
	goto a
o:
	bp = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	if b != am {
		goto Z
	}
	e = 1
	goto a
T:
	bo = m.Env.PyObject_RichCompare(m, b, ag, int32(2))
	a = m.M
	I = Fn9355(m, bo)
	a = m.M
	if I < 0 {
		j = b
		goto h
	}
	if I != 0 {
		e = I
		goto a
	}
	goto o
V:
	if H == 0 {
		goto ag
	}
	if k&64 != 0 {
		goto ah
	}
	ak = 28
ai:
	al = b + ak
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	l = bn
	goto i
W:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	l = bl
	goto i
U:
	if H == 0 {
		goto ak
	}
	if k&64 != 0 {
		goto al
	}
	aj = 28
am:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+aj))))
	l = bh
	goto i
X:
	ai = 20
	goto Y
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	l = bj
	goto i
al:
	aj = 20
	goto am
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = bm
	goto aj
ah:
	ak = 20
	goto ai
p:
	bE = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[114])))
	if b == au {
		e = 1
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = m.G17
	if bF != bG {
		goto an
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bH != 1 {
		goto ao
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = p & 32
	av = int32(uint32(p)>>2) & 7
	if av == 1 {
		goto ap
	}
	if av != 2 {
		goto aq
	}
	if L == 0 {
		goto ar
	}
	if p&64 != 0 {
		goto as
	}
	aw = 28
at:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b+aw))))
	q = bI
k:
	if q == 92 {
		aA = 1
		goto au
	}
ao:
	aA = 0
au:
	e = aA
	goto a
aa:
	bD = m.Env.PyObject_RichCompare(m, b, am, int32(2))
	a = m.M
	K = Fn9355(m, bD)
	a = m.M
	if K < 0 {
		j = b
		goto h
	}
	if K != 0 {
		e = K
		goto a
	}
	goto p
ac:
	if J == 0 {
		goto av
	}
	if n&64 != 0 {
		goto aw
	}
	as = 28
ax:
	at = b + as
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	o = bC
	goto j
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	o = bA
	goto j
ab:
	if J == 0 {
		goto az
	}
	if n&64 != 0 {
		goto aA
	}
	ar = 28
aB:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b+ar))))
	o = bw
	goto j
ae:
	aq = 20
	goto af
az:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	o = by
	goto j
aA:
	ar = 20
	goto aB
av:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	at = bB
	goto ay
aw:
	as = 20
	goto ax
an:
	bQ = m.Env.PyObject_RichCompare(m, b, au, int32(2))
	a = m.M
	aB = Fn9355(m, bQ)
	a = m.M
	if aB < 0 {
		j = b
		goto h
	}
	e = aB
	goto a
aq:
	if L == 0 {
		goto aC
	}
	if p&64 != 0 {
		goto aD
	}
	ay = 28
aE:
	az = b + ay
aF:
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	q = bP
	goto k
ar:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	q = bN
	goto k
ap:
	if L == 0 {
		goto aG
	}
	if p&64 != 0 {
		goto aH
	}
	ax = 28
aI:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+ax))))
	q = bJ
	goto k
as:
	aw = 20
	goto at
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	q = bL
	goto k
aH:
	ax = 20
	goto aI
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = bO
	goto aF
aD:
	ay = 20
	goto aE
I:
	r = bS
	goto J
}
func Fn9571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, ac, a8, C, ad, K, ae, L, af, N, a9, ba, O, ag, P int32
	var ah, D, bb, bc, bd, Q, be, bf, ai, R, S, aj, bg, ak, al, T int32
	var q, r, bh, bi, bj, bk, am, an, k, d, bl, U, bm, t, ao, ap int32
	var bn, bo, bp, aq, l, ar, as, at, bq, E, au, br, av, bs, aw, bt int32
	var bu, g, F, s, bv, ax, bw, ay, bx, by, n, c, az, aA, aB, aC int32
	var bz, bA, bB, bC, aD, aE, aF, o, aG, bD, aH, bE, aI, bF, bG, h int32
	var V, bH, aJ, bI, aK, bJ, bK, p, aL, i, aM, aN, aO, aP, u, W int32
	var aQ, X, Y, Z, aR, aa, aS, aT, aU, aV, v, w, x, y, z, aW int32
	var ab, aX, e, f, aY, aZ, j, G, a0, a1, A, H, bL, bM, bN, I int32
	var a2, a3, J, a4, a5, a6, B int32
	var bO int64
	_, _ = bd, bN
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bO = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bO
	if l3 == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto j
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24710
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, D+98279, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	a6 = m.G1
	Fn9448(m, a6+87749, 145, a6+741)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, H+98279, b+32)
	a = m.M
	goto c
C:
	A = q + 2
	goto b
D:
	A = q + 3
	goto b
f:
	an = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bl = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[117])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if t == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		l = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	l = t
l:
	ar = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if ar != -1 {
		goto F
	}
	X = l
	Y = 0
	Z = 146
m:
	aR = 0
	v = X
	w = aR
	x = Y
	y = aR
	z = Z
g:
	Fn9425(m, v)
	a = m.M
	Fn9425(m, x)
	a = m.M
	Fn9425(m, w)
	a = m.M
	Fn9425(m, y)
	a = m.M
	aW = m.G1
	Fn9448(m, aW+87749, z, aW+741)
	a = m.M
	ab = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX == ab {
		j = ab
		goto h
	}
	e = ab
	f = aX
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		j = e
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		j = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		B = j
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		B = j
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		B = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	B = j
	goto e
n:
	ai = (2 - l2) & 3
	if ai == 0 {
		T = l2
		goto G
	}
	R = l2
	S = b + 72 + l2<<2
	aj = ai
H:
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if bg == 0 {
		A = R
		goto b
	}
	ak = R + 1
	al = aj + -1
	if al != 0 {
		R = ak
		S = S + 4
		aj = al
		goto H
	}
	T = ak
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = T
	r = b + 72 + T<<2
I:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if bh == 0 {
		A = q
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bi != 0 {
		goto J
	}
	A = q + 1
	goto b
z:
	Q = 0
	be = m.G1
	bf = Fn9537(m, l3, ad, b+56, Q, b+72, l2, C, be+87864, Q)
	a = m.M
	if bf < Q {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto f
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = 0
	a9 = m.G1
	ba = Fn9537(m, l3, ad, b+56, N, b+72, l2, C, a9+87864, N)
	a = m.M
	if ba < N {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto k
J:
	bj = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bj == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bk == 0 {
		goto D
	}
	am = q + 4
	if am != 2 {
		q = am
		r = r + 16
		goto I
	}
	goto f
o:
	v = 0
	w = aS
	x = aT
	y = aU
	z = aV
	goto g
p:
	aa = 0
	aS = aa
	aT = aa
	aU = aa
	aV = 146
	goto o
E:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto O
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ap, bo)
	a = m.M
	if bp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aq = Fn9455(m, U)
	a = m.M
	if aq == 0 {
		goto p
	}
	l = aq
	goto l
F:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ar != 0 {
		goto P
	}
	bq = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[119])))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
Q:
	if d != 0 {
		e = E
		f = d
		goto a
	}
	j = E
	goto h
P:
	br = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[120])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if aw == 0 {
		goto R
	}
	bt = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, av)
	a = m.M
	g = bt
S:
	F = 148
	s = 0
	if g == s {
		aQ = F
		goto r
	}
	bv = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ay == 0 {
		goto T
	}
	bx = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, k, ax)
	a = m.M
	n = bx
U:
	if n == 0 {
		X = s
		Y = g
		Z = F
		goto m
	}
	c = Fn9557(m, g, n)
	a = m.M
	if c != 0 {
		goto V
	}
	v = s
	w = n
	x = g
	y = 0
	z = F
	goto g
R:
	bu = m.Env.PyObject_GetAttr(m, d, av)
	a = m.M
	g = bu
	goto S
r:
	X = s
	Y = 0
	Z = aQ
	goto m
T:
	by = m.Env.PyObject_GetAttr(m, k, ax)
	a = m.M
	n = by
	goto U
V:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bz = m.G31
	if c == bz {
		goto u
	}
	bA = m.G30
	if c == bA {
		goto u
	}
	bB = m.G5
	if c != bB {
		goto W
	}
u:
	bC = m.G31
	aF = base.B2i32(c == bC)
X:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto Y
	}
	if 1073741823 < o {
		goto v
	}
	aG = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bD = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[121])))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aI == 0 {
		goto Z
	}
	bF = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	h = bF
aa:
	V = 149
	if h == 0 {
		aQ = V
		goto r
	}
	bH = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[121])))
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aK == 0 {
		goto ab
	}
	bJ = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, k, aJ)
	a = m.M
	p = bJ
ac:
	if p != 0 {
		goto ad
	}
	aL = 0
	v = s
	w = aL
	x = aL
	y = h
	z = V
	goto g
W:
	aD = 0
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aD <= aE {
		aF = aE
		goto X
	}
	aS = 0
	aT = aD
	aU = c
	aV = F
	goto o
w:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	e = W
	f = d
	goto a
ab:
	bK = m.Env.PyObject_GetAttr(m, k, aJ)
	a = m.M
	p = bK
	goto ac
Y:
	if 1073741823 < o {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		W = c
		goto w
	}
	e = c
	f = d
	goto a
Z:
	bG = m.Env.PyObject_GetAttr(m, d, aH)
	a = m.M
	h = bG
	goto aa
ad:
	i = Fn9557(m, h, p)
	a = m.M
	if i == 0 {
		v = s
		w = p
		x = 0
		y = h
		z = V
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	if u == 1073741823 {
		e = i
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		e = i
		f = d
		goto a
	}
	W = i
	goto w
}
func Fn9986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, a7, b, e, U, V, i, W, X, Y, a8, J, K, Z, aa, ab int32
	var a9, ba, ac, bb, ad, bc, ae, B, af, L, N, ag, bd, ah, ai, O int32
	var u, v, be, bf, bg, bh, aj, P, ak, bi, al, bj, am, q, w, an int32
	var bk, bl, ao, bm, ap, bn, C, bo, bp, bq, br, h, bs, aq, Q, bt int32
	var ar, bu, as, bv, bw, z, bx, at, au, by, av, bz, aw, bA, c, bB int32
	var ax, bC, ay, bD, bE, d, j, r, az, f, aA, aB, g, bF, aC, bG int32
	var bH, aD, bI, bJ, bK, bL, aE, D, aF, aG, aH, aI, aJ, aK, R, S int32
	var T, aL, k, l, n, o, p, aM, x, y, aN, aO, E, aP, aQ, F int32
	var aR, aS, aT, aU, aV, aW, aX, A, G, bM, bN, bO, H, aY, aZ, I int32
	var a0, a1, a2, a3, a4, a5, a6, s int32
	var bP int64
	_, _ = bq, bO
	t = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == t {
		s = t
		goto b
	}
	U = 1
	if U < l2 {
		goto y
	}
	V = U
z:
	i = m.Env.PyTuple_FromArray(m, l1+4, V+-1)
	a = m.M
	if i != 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		s = t
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X == 0 {
		aX = t
		goto m
	}
	s = t
b:
	m.G0 = b + 80
	return s
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a6 = m.G1
	Fn9771(m, a6+10478, 1137, a6+2156)
	a = m.M
	s = t
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 10549
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 98896
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, G+98279, b+32)
	a = m.M
	goto i
B:
	A = v + 2
	goto d
C:
	A = v + 3
	goto d
m:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = aX
	goto b
A:
	Y = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bP = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto i
	}
	if J == 0 {
		goto p
	}
	if l2 == 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
D:
	aa = 1
	if l2 < aa {
		goto F
	}
	ab = aa
G:
	a9 = m.G1
	ba = Fn9873(m, l3, l1+l2<<2, b+56, e, b+72, ab, J, a9+10549, 1)
	a = m.M
	if ba < 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		B = ac
		goto H
	}
	bb = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ad {
		goto I
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ad + 1
I:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	B = ae
H:
	if 0 < l2 {
		q = B
		goto e
	}
	af = (1 - l2) & 3
	if af == 0 {
		O = l2
		goto J
	}
	L = l2
	N = b + 72 + l2<<2
	ag = af
K:
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if bd == 0 {
		A = L
		goto d
	}
	ah = L + 1
	ai = ag + -1
	if ai != 0 {
		L = ah
		N = N + 4
		ag = ai
		goto K
	}
	O = ah
J:
	if uint32(l2+2) < 3 {
		q = B
		goto e
	}
	u = b + 72 + O<<2
	v = O
L:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if be == 0 {
		A = v
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bf != 0 {
		goto M
	}
	A = v + 1
	goto d
y:
	V = l2
	goto z
f:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		s = y
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		s = y
		goto b
	}
	aX = y
	goto m
a:
	Fn9747(m, l)
	a = m.M
	Fn9747(m, n)
	a = m.M
	Fn9747(m, o)
	a = m.M
	aM = m.G1
	Fn9771(m, aM+10478, p, aM+2156)
	a = m.M
	x = k
	y = 0
	goto f
l:
	aL = 0
	k = R
	l = aL
	n = S
	o = aL
	p = T
	goto a
g:
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[124])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto N
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	d = bD
O:
	j = 1140
	if d != 0 {
		goto P
	}
	R = c
	S = 0
	T = j
	goto l
s:
	bs = m.G5
	aq = 1139
	Q = 0
	if h == Q {
		R = bs
		S = Q
		T = aq
		goto l
	}
	bt = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[125])))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if as == 0 {
		goto Q
	}
	bv = m.T0[as].(func(*base.Module, int32, int32) int32)(m, h, ar)
	a = m.M
	z = bv
R:
	bx = m.G5
	if z != 0 {
		goto S
	}
	k = bx
	l = h
	n = Q
	o = 0
	p = aq
	goto a
T:
	br = m.Env.PyObject_GetAttr(m, w, ao)
	a = m.M
	h = br
	goto s
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 10549
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 98896
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, C+98279, b)
	a = m.M
	goto c
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
V:
	bk = m.G5
	if q != bk {
		c = q
		goto g
	}
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[126])))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ap == 0 {
		goto T
	}
	bn = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, w, ao)
	a = m.M
	h = bn
	goto s
p:
	if l2 < 1 {
		goto U
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	bi = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < al {
		goto X
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = al + 1
X:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	q = am
	goto e
F:
	ab = l2
	goto G
M:
	bg = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if bh == 0 {
		goto C
	}
	aj = v + 4
	if aj != 1 {
		u = u + 16
		v = aj
		goto L
	}
	q = B
	goto e
Q:
	bw = m.Env.PyObject_GetAttr(m, h, ar)
	a = m.M
	z = bw
	goto R
S:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	by = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < av {
		c = z
		goto g
	}
	bz = m.G5
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = aw
	if aw != 0 {
		c = z
		goto g
	}
	bA = m.G5
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	c = z
	goto g
N:
	bE = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	d = bE
	goto O
P:
	r = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if r == 0 {
		R = c
		S = d
		T = j
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = w
	f = m.Env.PyNumber_Add(m, r, i)
	a = m.M
	if f == 0 {
		k = c
		l = r
		n = d
		o = 0
		p = j
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		k = c
		l = 0
		n = d
		o = f
		p = j
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aC == 0 {
		goto Z
	}
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+15237)
	a = m.M
	if bH != 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		D = aD
		goto v
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	bJ = m.G1
	bK = m.G12
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+46857)
	a = m.M
	k = c
	l = g
	n = d
	o = f
	p = j
	goto a
v:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		x = c
		y = D
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		x = c
		y = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = c
	y = D
	goto f
Z:
	aE = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aE == 0 {
		k = c
		l = g
		n = d
		o = f
		p = j
		goto a
	}
	D = aE
	goto v
}
