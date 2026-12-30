//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p81"
	"unsafe"
)

func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, b, ar, ck, Y, Z, as, aa, at, ab, cl, cm, au, cn, av, co int32
	var aw, ac, cp, J, cq, cr, cs, K, ax, ay, L, az, ad, ae, aA, ct int32
	var aB, cu, aC, f, c, aD, cv, aE, cw, aF, cx, y, cy, aG, aH, aI int32
	var cz, cA, cB, N, aJ, aK, aL, cC, l, aM, cD, cE, cF, cG, aN, aO int32
	var aP, aQ, aR, aS, cH, s, aT, cI, cJ, j, aU, aV, aW, aX, aY, cK int32
	var cL, cM, cN, aZ, a0, a1, a2, d, cO, a3, cP, af, cQ, B, a4, a5 int32
	var cR, cS, cT, cU, cV, a6, n, cW, cX, ag, ah, a7, a8, a9, ba, C int32
	var z, bb, bc, bd, be, bf, bg, bh, bi, cY, cZ, bj, c0, bk, c1, e int32
	var c2, c3, c4, c5, bl, bm, c6, bn, c7, bo, c8, c9, q, bp, da, ai int32
	var db, D, bq, br, dc, dd, de, bs, t, bt, bu, bv, bw, bx, by, bz int32
	var df, dg, E, bA, bB, bC, bD, bE, dh, aj, di, F, bF, bG, dj, dk int32
	var dl, bH, o, dm, dn, ak, al, bI, bJ, bK, bL, bM, G, A, bN, H int32
	var bO, bP, bQ, bR, bS, bT, bU, g, bV, do, dp, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, O, P, Q, R, S, b7, b8, u, v, w int32
	var x, b9, ca, k, h, i, cb, am, an, ao, T, dq, ap, U, V, aq int32
	var cc, p, r, cd, ce, W, cf, cg, X, ch, ci, I int32
	var dr int64
	_, _, _ = cs, cy, cB
	cj = m.G0
	b = cj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ar = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	dr = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	if l3 == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto h
	}
	if Y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 105981
	cy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aG = y + 6360
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 1 {
		goto Y
	}
	aH = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if l2 < 1 {
		goto aa
	}
	aI = y + 30796
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, y+124823, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	aL = m.G1
	Fn389(m, aL+105962, 1159, aL+2451)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
p:
	if l != 0 {
		goto ac
	}
	aM = m.G1
	Fn389(m, aM+105962, 1164, aM+2451)
	a = m.M
	p = 0
	r = f
c:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		I = p
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		I = p
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		I = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	I = p
	goto e
ad:
	cC = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	l = cC
	goto p
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
ae:
	cv = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[2])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aF == 0 {
		goto ad
	}
	cx = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	l = cx
	goto p
m:
	switch l2 + -1 {
	case 0:
		ad = 0
		goto r
	case 1:
		goto af
	default:
		goto V
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
n:
	ab = 0
	cl = m.G1
	cm = Fn526(m, l3, l1+l2<<2, b+56, ab, b+72, l2, Y, cl+105981, ab)
	a = m.M
	if cm < ab {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au != 0 {
		ac = au
		goto ag
	}
	cn = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < av {
		goto ah
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = av + 1
ah:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ac = aw
ag:
	if l2 != 0 {
		f = ac
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cp != 0 {
		f = ac
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 105981
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 125401
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+124823, b+32)
	a = m.M
	goto h
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto n
U:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto o
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ad != 0 {
		f = ad
		goto f
	}
	ct = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aB {
		goto al
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aB + 1
al:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	f = aC
	goto f
af:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ad = L
	goto r
W:
	aG = y + 7330
	goto X
Y:
	aH = 1
	goto Z
aa:
	aI = y + 125401
	goto ab
ac:
	cD = m.G31
	if l == cD {
		goto s
	}
	cE = m.G30
	if l == cE {
		goto s
	}
	cF = m.G5
	if l != cF {
		goto an
	}
s:
	cG = m.G31
	aP = base.B2i32(l == cG)
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if aP != 0 {
		goto ap
	}
	d = 0
aq:
	cO = m.G5
	if f != cO {
		e = f
		goto u
	}
	a3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[5])))
	af = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[8])))
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cP, af, cQ)
	a = m.M
	if B == 0 {
		goto ar
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		n = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
	n = B
v:
	cW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = m.G43
	if cW == cX {
		goto as
	}
	C = n
	z = 0
	bb = b + 60
	bc = -2147483648
at:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	be = Fn400(m, C, bb, bc)
	a = m.M
	if z == bd {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	cY = m.G5
	if be != 0 {
		goto au
	}
	k = 1170
	h = cY
	i = d
a:
	cb = m.G1
	Fn389(m, cb+105962, k, cb+2451)
	a = m.M
	am = 0
	if i == am {
		p = am
		r = h
		goto c
	}
	an = am
	ao = h
	T = i
x:
	dq = *(*int32)(unsafe.Add(a, uint32(T)))
	ap = dq
	U = an
	V = ao
	aq = T
av:
	if 1073741823 < ap {
		p = U
		r = V
		goto c
	}
	cc = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cc
	if cc != 0 {
		p = U
		r = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	p = U
	r = V
	goto c
g:
	if x == 0 {
		k = u
		h = v
		i = w
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		k = u
		h = v
		i = w
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		k = u
		h = v
		i = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = u
	h = v
	i = w
	goto a
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		u = P
		v = Q
		w = R
		x = S
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		u = P
		v = Q
		w = R
		x = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	u = P
	v = Q
	w = R
	x = S
	goto g
z:
	O = b3
	P = b4
	Q = b5
	R = b6
	S = 0
	goto y
an:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aN <= aO {
		aP = aO
		goto ao
	}
	b3 = l
	b4 = 1164
	b5 = f
	b6 = aN
	goto z
A:
	b3 = q
	b4 = 1172
	b5 = e
	b6 = d
	goto z
B:
	b2 = m.G1
	Fn389(m, b2+105962, bZ, b2+2451)
	a = m.M
	an = 0
	ao = b0
	T = b1
	goto x
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	cH = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[3])))
	if s != 0 {
		goto ax
	}
	aY = c
ay:
	u = 1165
	v = f
	w = 0
	x = aY
	goto g
az:
	cK = m.G31
	if j == cK {
		goto C
	}
	cL = m.G30
	if j == cL {
		goto C
	}
	cM = m.G5
	if j != cM {
		goto aA
	}
C:
	cN = m.G31
	a0 = base.B2i32(j == cN)
aB:
	if a0 == 0 {
		d = j
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 <= 1073741823 {
		goto aC
	}
	p = j
	r = f
	goto c
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aT + 1
aD:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[4])))
	j = m.Env.PyObject_VectorcallMethod(m, cJ, b+56, int32(-2147483647), s)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if j != 0 {
		goto az
	}
	aY = 0
	goto ay
aA:
	aZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aZ {
		a0 = aZ
		goto aB
	}
	bZ = 1166
	b0 = f
	b1 = j
	goto B
aC:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	ap = a2
	U = j
	V = f
	aq = j
	goto av
u:
	c2 = m.G31
	if c == c2 {
		goto F
	}
	c3 = m.G30
	if c == c3 {
		goto F
	}
	c4 = m.G5
	if c != c4 {
		goto aE
	}
F:
	c5 = m.G31
	bm = base.B2i32(c == c5)
aF:
	if bm != 0 {
		goto G
	}
	c6 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[9])))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bo == 0 {
		goto aG
	}
	c8 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	q = c8
aH:
	if q != 0 {
		goto aI
	}
	k = 1172
	h = e
	i = d
	goto a
ar:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto H
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G5
	cU = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cU != 0 {
		goto aJ
	}
	k = 1170
	h = cT
	i = d
	goto a
H:
	cV = m.G5
	a6 = Fn411(m, af)
	a = m.M
	if a6 != 0 {
		n = a6
		goto v
	}
	k = 1170
	h = cV
	i = d
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
as:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8 + 1
aL:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	C = ag
	z = ah
	bb = b + 56
	bc = 1
	goto at
au:
	cZ = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bj {
		goto J
	}
	c0 = m.G5
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = bk
	if bk != 0 {
		goto J
	}
	c1 = m.G5
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
J:
	e = be
	goto u
aE:
	bl = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto aF
	}
	k = 1172
	h = e
	i = d
	goto a
b:
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bV + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bW = m.Env.PyObject_VectorcallMethod(m, dp, b+56, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if bW == 0 {
		goto aN
	}
	an = bW
	ao = e
	T = g
	goto x
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bU
	goto b
G:
	bE = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[5])))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	di = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dh, aj, di)
	a = m.M
	if F == 0 {
		goto aO
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		o = F
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bF + 1
	o = F
M:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dn = m.G43
	if dm == dn {
		goto aP
	}
	bM = b + 60
	G = o
	A = 0
	bN = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	H = Fn400(m, G, bM, bN)
	a = m.M
	if A == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if H != 0 {
		goto aR
	}
	k = 1176
	h = e
	i = d
	goto a
aG:
	c9 = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	q = c9
	goto aH
aI:
	bp = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[5])))
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[10])))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, da, ai, db)
	a = m.M
	if D == 0 {
		goto aS
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		t = D
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bq + 1
	t = D
O:
	bt = Fn632(m, q, t)
	a = m.M
	if 0 <= bt {
		goto aT
	}
	O = q
	P = 1172
	Q = e
	R = d
	S = t
	goto y
aS:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	dc = m.G11
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, br, dd)
	a = m.M
	if de == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bs = Fn411(m, ai)
	a = m.M
	if bs == 0 {
		goto A
	}
	t = bs
	goto O
aT:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if bt == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aV:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, dg, b+56, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if E == 0 {
		k = 1174
		h = e
		i = d
		goto a
	}
	if d == 0 {
		g = E
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		g = E
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD == 0 {
		bU = E
		goto L
	}
	g = E
	goto b
aO:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto S
	}
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bG, dk)
	a = m.M
	if dl != 0 {
		goto aW
	}
	k = 1176
	h = e
	i = d
	goto a
S:
	bH = Fn411(m, aj)
	a = m.M
	if bH != 0 {
		o = bH
		goto M
	}
	k = 1176
	h = e
	i = d
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aP:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bI {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bI + 1
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ + 1
aY:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	bM = b + 56
	G = ak
	A = al
	bN = 2
	goto aQ
aR:
	if d == 0 {
		g = H
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		g = H
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		g = H
		goto b
	}
	bU = H
	goto L
aN:
	bZ = 1178
	b0 = e
	b1 = g
	goto B
}
func Fn1551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, q, bM, E, F, Q, G, R, H, S, I, T, J, U, K int32
	var V, L, bN, bO, W, bP, X, bQ, Y, h, Z, bR, aa, bS, ab, i int32
	var ac, bT, ad, bU, ae, j, af, bV, ag, bW, ah, k, ai, bX, aj, bY int32
	var ak, l, bZ, N, b0, O, b1, b2, b3, b4, r, b5, al, am, b6, b7 int32
	var b8, an, s, b9, ca, cb, n, ao, cc, cd, ce, cf, cg, t, ap, aq int32
	var u, ar, as, v, at, au, w, av, aw, x, ax, ay, y, az, aA, z int32
	var aB, aC, A, aD, aE, aF, ch, g, c, ci, cj, ck, e, cl, aG, cm int32
	var aH, cn, co, f, B, aI, cp, cq, cr, aJ, aK, cs, ct, aL, aM, aN int32
	var cu, aO, cv, aP, cw, cx, cy, cz, aQ, aR, cA, aS, cB, aT, cC, cD int32
	var cE, cF, aU, cG, aV, cH, aW, cI, cJ, aX, cK, aY, cL, aZ, cM, cN int32
	var cO, cP, a0, cQ, a1, cR, a2, cS, cT, cU, cV, a3, cW, a4, cX, a5 int32
	var cY, cZ, a6, c0, a7, c1, a8, c2, c3, a9, c4, ba, c5, bb, c6, c7 int32
	var bc, c8, bd, c9, be, da, db, bf, dc, bg, dd, bh, de, df, bi, dg int32
	var bj, dh, bk, di, dj, bl, dk, bm, dl, bn, dm, dn, do, dp, bo, bp int32
	var bq, br, bs, bt, P, d, bu, o, bv, bw, p, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, C int32
	var D, dq, dr, ds, dt int64
	_, _, _, _, _ = b4, b5, b8, cb, cg
	bL = m.G0
	b = bL - 176
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	q = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	dq = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	if l3 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30796
	b5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	al = r + 6360
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 2 {
		goto K
	}
	am = 6
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, r+124823, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if u == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if v == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if w == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if x == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if y == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if z == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if A == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aF = m.G1
	Fn1374(m, aF+102131, 370, aF+2848)
	a = m.M
	C = 0
m:
	m.G0 = b + 176
	return C
M:
	ch = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[18])))
	if ci == 0 {
		goto c
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[19])))
	e = Fn1361(m, ck)
	a = m.M
	if e == 0 {
		goto e
	}
	cl = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[20])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aH == 0 {
		goto N
	}
	cn = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	f = cn
O:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto P
	}
	if 1073741823 < B {
		goto y
	}
	aI = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cp = m.Env.PyObject_IsInstance(m, g, f)
	a = m.M
	if cp != 0 {
		goto Q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if cr&268435456 != 0 {
		goto c
	}
	cs = m.G23
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aL = 0
	Fn1407(m, ct, aL, aL)
	a = m.M
e:
	bt = m.G1
	Fn1374(m, bt+102131, 383, bt+2848)
	a = m.M
	P = 0
	if c == P {
		p = P
		goto n
	}
	o = P
o:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		p = o
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		p = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
n:
	if g == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto C
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		C = p
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		C = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	C = p
	goto m
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if n != 0 {
		goto M
	}
	ao = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, ao+115467, b+48)
	a = m.M
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 30796
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, s+124823, b+64)
	a = m.M
	goto b
r:
	if uint32(l2+-7) < 4294967291 {
		goto H
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 104311
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, O+115467, b+32)
	a = m.M
	goto b
s:
	L = 0
	bN = m.G1
	bO = Fn1500(m, l3, l1+l2<<2, b+96, L, b+144, l2, E, bN+104311, L)
	a = m.M
	if bO < L {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if W != 0 {
		h = W
		goto R
	}
	bP = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < X {
		goto S
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	h = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Z != 0 {
		i = Z
		goto T
	}
	bR = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aa {
		goto U
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	i = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ac != 0 {
		j = ac
		goto V
	}
	bT = m.G30
	ad = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ad {
		goto W
	}
	bU = m.G30
	*(*int32)(unsafe.Add(a, uint32(bU))) = ad + 1
W:
	ae = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ae
	j = ae
V:
	af = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if af != 0 {
		k = af
		goto X
	}
	bV = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ag {
		goto Y
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ag + 1
Y:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	k = ah
X:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai != 0 {
		l = ai
		goto Z
	}
	bX = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aj {
		goto aa
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aj + 1
aa:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	l = ak
Z:
	if 2 <= uint32(l2) {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if bZ == 0 {
		an = l2
		goto F
	}
	N = l2 + 1
	if N == 2 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+144+N<<2)))
	if b0 != 0 {
		goto q
	}
	an = N
	goto F
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < V {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	goto u
w:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	goto w
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	goto x
I:
	al = r + 7330
	goto J
K:
	am = 2
	goto L
a:
	bu = m.G1
	Fn1374(m, bu+102131, d, bu+2848)
	a = m.M
	o = aR
	goto o
P:
	if 1073741823 < B {
		goto e
	}
	bs = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
c:
	cu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[21])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if aP == 0 {
		goto ah
	}
	cw = m.G5
	cx = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, cw)
	a = m.M
	aQ = cx
ai:
	aR = 0
	if aR <= aQ {
		goto aj
	}
	d = 384
	goto a
N:
	co = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	f = co
	goto O
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
ah:
	cy = m.G5
	cz = m.Env.PyObject_SetAttr(m, c, aO, cy)
	a = m.M
	aQ = cz
	goto ai
aj:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[22])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aT == 0 {
		goto ak
	}
	cC = m.G30
	cD = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, cC)
	a = m.M
	aU = cD
al:
	if 0 <= aU {
		goto am
	}
	d = 385
	goto a
ak:
	cE = m.G30
	cF = m.Env.PyObject_SetAttr(m, c, aS, cE)
	a = m.M
	aU = cF
	goto al
am:
	cG = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[23])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if aW == 0 {
		goto an
	}
	cI = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, j)
	a = m.M
	aX = cI
ao:
	if 0 <= aX {
		goto ap
	}
	d = 386
	goto a
an:
	cJ = m.Env.PyObject_SetAttr(m, c, aV, j)
	a = m.M
	aX = cJ
	goto ao
ap:
	cK = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[24])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cL)+76))
	if aZ == 0 {
		goto aq
	}
	cM = m.G5
	cN = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, cM)
	a = m.M
	a0 = cN
ar:
	if 0 <= a0 {
		goto as
	}
	d = 387
	goto a
aq:
	cO = m.G5
	cP = m.Env.PyObject_SetAttr(m, c, aY, cO)
	a = m.M
	a0 = cP
	goto ar
as:
	cQ = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[25])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if a2 == 0 {
		goto at
	}
	cS = m.G5
	cT = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, cS)
	a = m.M
	a3 = cT
au:
	if 0 <= a3 {
		goto av
	}
	d = 388
	goto a
at:
	cU = m.G5
	cV = m.Env.PyObject_SetAttr(m, c, a1, cU)
	a = m.M
	a3 = cV
	goto au
av:
	cW = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[26])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if a5 == 0 {
		goto aw
	}
	cY = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, g)
	a = m.M
	a6 = cY
ax:
	if 0 <= a6 {
		goto ay
	}
	d = 389
	goto a
aw:
	cZ = m.Env.PyObject_SetAttr(m, c, a4, g)
	a = m.M
	a6 = cZ
	goto ax
ay:
	c0 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[27])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if a8 == 0 {
		goto az
	}
	c2 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, h)
	a = m.M
	a9 = c2
aA:
	if 0 <= a9 {
		goto aB
	}
	d = 390
	goto a
az:
	c3 = m.Env.PyObject_SetAttr(m, c, a7, h)
	a = m.M
	a9 = c3
	goto aA
aB:
	c4 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[28])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if bb == 0 {
		goto aC
	}
	c6 = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, l)
	a = m.M
	bc = c6
aD:
	if 0 <= bc {
		goto aE
	}
	d = 391
	goto a
aC:
	c7 = m.Env.PyObject_SetAttr(m, c, ba, l)
	a = m.M
	bc = c7
	goto aD
aE:
	c8 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[29])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if be == 0 {
		goto aF
	}
	da = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, k)
	a = m.M
	bf = da
aG:
	if 0 <= bf {
		goto aH
	}
	d = 392
	goto a
aF:
	db = m.Env.PyObject_SetAttr(m, c, bd, k)
	a = m.M
	bf = db
	goto aG
aH:
	dc = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[30])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dd)+76))
	if bh == 0 {
		goto aI
	}
	de = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, i)
	a = m.M
	bi = de
aJ:
	if 0 <= bi {
		goto aK
	}
	d = 393
	goto a
aI:
	df = m.Env.PyObject_SetAttr(m, c, bg, i)
	a = m.M
	bi = df
	goto aJ
aK:
	dg = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[31])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if bk == 0 {
		goto aL
	}
	di = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, n)
	a = m.M
	bl = di
aM:
	if 0 <= bl {
		goto aN
	}
	d = 394
	goto a
aL:
	dj = m.Env.PyObject_SetAttr(m, c, bj, n)
	a = m.M
	bl = dj
	goto aM
aN:
	dk = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[32])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bn == 0 {
		goto aO
	}
	dm = m.G5
	dn = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, dm)
	a = m.M
	bo = dn
aP:
	if 0 <= bo {
		goto aQ
	}
	d = 395
	goto a
aO:
	do = m.G5
	dp = m.Env.PyObject_SetAttr(m, c, bm, do)
	a = m.M
	bo = dp
	goto aP
aQ:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		o = bp
		goto o
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	o = br
	goto o
}
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aF, cC, U, aG, am, aH, an, aI, ao, cD, cE, ap, aJ, aq int32
	var aK, V, cF, cG, cH, ar, cI, cJ, aL, as, at, aM, cK, aN, aO, au int32
	var p, q, cL, cM, cN, cO, aP, av, e, aQ, cP, aR, cQ, aS, cR, cS int32
	var d, aT, cT, aU, cU, aV, cV, cW, g, aW, cX, aw, cY, F, aX, aY int32
	var cZ, c0, c1, aZ, r, c2, c3, c, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, c4, ax, c5, G, ba, bb, c6, c7, c8, bc, s, bd, be, bf int32
	var bg, bh, c9, ay, da, H, bi, bj, db, dc, dd, bk, h, de, bl, df int32
	var bm, dg, dh, f, bn, bo, bp, di, az, dj, I, bq, br, dk, dl, dm int32
	var bs, i, dn, do, aA, aB, bt, bu, bv, bw, J, bx, t, by, k, bz int32
	var bA, bB, bC, bD, dp, dq, W, K, bE, bF, bG, bH, dr, bI, aC, ds int32
	var bJ, L, n, N, bK, bL, bM, X, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, j, bX, bY, bZ, b0, aD, b1, b2, b3, b4, Y, b5, b6, b7 int32
	var Z, aa, ab, ac, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, u int32
	var v, w, x, y, z, A, B, cj, ck, O, P, Q, ad, ae, af, cl int32
	var cm, R, ag, cn, aE, C, D, E, co, cp, o, l, cq, cr, ah, cs int32
	var ct, ai, cu, cv, S, aj, dt, du, dv, ak, cw, cx, al, cy, cz, cA int32
	var T int32
	var dw int64
	_, _ = cH, dv
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aF = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	dw = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto s
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto t
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 80510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 30796
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, V+124823, b)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cA = m.G1
	Fn1374(m, cA+80480, 1217, cA+2848)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 80510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 30796
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, aj+124823, b+32)
	a = m.M
	goto c
Y:
	S = p + 2
	goto a
Z:
	S = p + 3
	goto a
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
aa:
	cP = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[35])))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aS == 0 {
		goto ab
	}
	cR = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, av, aR)
	a = m.M
	d = cR
ac:
	if d == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ad:
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[36])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == 0 {
		goto ae
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, aU)
	a = m.M
	g = cV
af:
	if g == 0 {
		goto l
	}
	aW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	aw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	cY = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cX, aw, cY)
	a = m.M
	if F == 0 {
		goto ag
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		r = F
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
	r = F
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ah:
	a9 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[37])))
	ax = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[38])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c4, ax, c5)
	a = m.M
	if G == 0 {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		s = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	s = G
A:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if c != s {
		goto aj
	}
	j = e
m:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if bX <= 1073741823 {
		goto ak
	}
	C = j
	D = c
	E = j
n:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		o = C
		l = E
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		o = C
		l = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = C
	l = E
g:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto D
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		T = l
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		T = l
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		T = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = l
	goto e
E:
	aL = (2 - l2) & 3
	if aL == 0 {
		au = l2
		goto al
	}
	as = l2
	at = b + 56 + l2<<2
	aM = aL
am:
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if cK == 0 {
		S = as
		goto a
	}
	aN = as + 1
	aO = aM + -1
	if aO != 0 {
		as = aN
		at = at + 4
		aM = aO
		goto am
	}
	au = aN
al:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = au
	q = b + 56 + au<<2
an:
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if cL == 0 {
		S = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cM != 0 {
		goto ao
	}
	S = p + 1
	goto a
V:
	ar = 0
	cI = m.G1
	cJ = Fn1500(m, l3, aG, b+64, ar, b+56, l2, U, cI+80510, ar)
	a = m.M
	if cJ < ar {
		goto c
	}
	goto E
s:
	if l2 != 2 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	goto f
t:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = 0
	cD = m.G1
	cE = Fn1500(m, l3, aG, b+64, ao, b+56, l2, U, cD+80510, ao)
	a = m.M
	if cE < ao {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto E
W:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto t
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cN == 0 {
		goto Y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cO == 0 {
		goto Z
	}
	aP = p + 4
	if aP != 2 {
		p = aP
		q = q + 16
		goto an
	}
	goto f
ab:
	cS = m.Env.PyObject_GetAttr(m, av, aR)
	a = m.M
	d = cS
	goto ac
h:
	cn = m.G1
	Fn1374(m, cn+80480, ag, cn+2848)
	a = m.M
	aE = 0
	if R == aE {
		o = e
		l = aE
		goto g
	}
	C = e
	D = R
	E = aE
	goto n
F:
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		R = ad
		ag = af
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		R = ad
		ag = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	R = ad
	ag = af
	goto h
i:
	if P == 0 {
		R = O
		ag = Q
		goto h
	}
	ad = O
	ae = P
	af = Q
	goto F
j:
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		O = y
		P = A
		Q = B
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		O = y
		P = A
		Q = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	O = y
	P = A
	Q = B
	goto i
b:
	if v == 0 {
		O = u
		P = w
		Q = x
		goto i
	}
	y = u
	z = v
	A = w
	B = x
	goto j
G:
	u = cf
	v = cg
	w = ch
	x = ci
	goto b
H:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	cf = ca
	cg = cc
	ch = cd
	ci = ce
	goto G
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		cf = c
		cg = aa
		ch = ab
		ci = ac
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		u = c
		v = aa
		w = ab
		x = ac
		goto b
	}
	ca = c
	cb = Z
	cc = aa
	cd = ab
	ce = ac
	goto H
J:
	b7 = 0
	Z = c
	aa = b7
	ab = b7
	ac = 1218
	goto I
K:
	y = c
	z = f
	A = 0
	B = 1219
	goto j
u:
	b6 = m.G1
	Fn1374(m, b6+80480, 1218, b6+2848)
	a = m.M
	o = e
	l = 0
	goto g
ae:
	cW = m.Env.PyObject_GetAttr(m, e, aU)
	a = m.M
	g = cW
	goto af
p:
	b5 = m.G1
	Fn1374(m, b5+80480, 1219, b5+2848)
	a = m.M
	C = e
	D = c
	E = 0
	goto n
l:
	bY = 1218
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0 <= 1073741823 {
		goto at
	}
	u = bZ
	v = g
	w = 0
	x = bY
	goto b
ag:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto au
	}
	cZ = m.G11
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aY, c0)
	a = m.M
	if c1 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aZ = Fn1377(m, aw)
	a = m.M
	if aZ == 0 {
		goto l
	}
	r = aZ
	goto v
ai:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto av
	}
	c6 = m.G11
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bc = Fn1377(m, ax)
	a = m.M
	if bc == 0 {
		goto J
	}
	s = bc
	goto A
aw:
	Z = K
	aa = W
	ab = k
	ac = 1219
	goto I
aj:
	bh = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[37])))
	ay = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[19])))
	da = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ay, da)
	a = m.M
	if H == 0 {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		h = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bi + 1
	h = H
L:
	de = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[40])))
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bm == 0 {
		goto ay
	}
	dg = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, h, bl)
	a = m.M
	f = dg
az:
	if f != 0 {
		goto aA
	}
	ad = c
	ae = h
	af = 1219
	goto F
ax:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aB
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bj, dc)
	a = m.M
	if dd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bk = Fn1377(m, ay)
	a = m.M
	if bk == 0 {
		goto p
	}
	h = bk
	goto L
ay:
	dh = m.Env.PyObject_GetAttr(m, h, bl)
	a = m.M
	f = dh
	goto az
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bp = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[37])))
	az = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[41])))
	dj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, di, az, dj)
	a = m.M
	if I == 0 {
		goto aC
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		i = I
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bq + 1
	i = I
N:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = m.G43
	if dn == do {
		goto aD
	}
	J = i
	bx = b + 68
	t = 0
	by = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	k = Fn1366(m, J, bx, by)
	a = m.M
	if t == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	bD = 1219
	if k != 0 {
		goto aF
	}
	y = c
	z = f
	A = 0
	B = bD
	goto j
aC:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aG
	}
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, br, dl)
	a = m.M
	if dm == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bs = Fn1377(m, az)
	a = m.M
	if bs == 0 {
		goto K
	}
	i = bs
	goto N
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bt + 1
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bu + 1
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = aA
	bx = b + 64
	t = aB
	by = 2
	goto aE
aF:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = m.G43
	if dp != dq {
		goto aJ
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bE + 1
aK:
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dr = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[42])))
	if bI == 0 {
		goto aw
	}
	L = K
	n = bI
	N = W
	bK = b + 64
	bL = 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
aN:
	X = m.Env.PyObject_Vectorcall(m, N, bK, bL, n)
	a = m.M
	if L == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if X == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		j = X
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		j = X
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = X
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	ds = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[42])))
	if bJ == aC {
		y = c
		z = f
		A = k
		B = bD
		goto j
	}
	L = aC
	n = bJ
	N = f
	bK = b + 68
	bL = -2147483648
	goto aM
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = bX + 1
	C = j
	D = c
	E = j
	goto n
at:
	aD = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		b2 = aD
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1 <= 1073741823 {
		b2 = b1
		goto U
	}
	u = bZ
	v = g
	w = 0
	x = bY
	goto b
U:
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	b4 = 1218
	Y = 0
	if b3 != 0 {
		u = Y
		v = g
		w = Y
		x = b4
		goto b
	}
	ca = Y
	cb = d
	cc = g
	cd = Y
	ce = b4
	goto H
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, aR, b, w, aS, aT, O, aU, aV, aW, F, aX, aY, aZ, k, a0 int32
	var a1, l, P, Q, R, S, T, G, U, a2, g, a3, a4, H, I, V int32
	var W, X, Y, Z, q, o, aa, h, ab, ac, ad, ae, af, a5, J, a6 int32
	var r, ag, ah, a7, a8, a9, ai, e, ba, aj, bb, ak, bc, bd, al, am int32
	var an, ao, ap, be, aq, bf, x, ar, as, bg, n, bh, bi, i, at, bj int32
	var K, bk, s, au, av, bl, bm, bn, aw, bo, ax, bp, ay, bq, br, az int32
	var aA, aB, bs, bt, bu, bv, bw, bx, f, by, aC, bz, aD, bA, bB, aE int32
	var aF, aG, aH, aI, aJ, bC, bD, bE, bF, p, bG, bH, aK, aL, y, z int32
	var A, aM, aN, t, u, v, B, C, D, aO, aP, c, d, L, bI, aQ int32
	var E, N int32
	var bJ int64
	j = 0
	aR = m.G0
	b = aR - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aS {
	case 0:
		goto v
	case 1:
		goto w
	default:
		N = j
	}
g:
	m.G0 = b + 48
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2042(m, l0)
	a = m.M
	N = E
	goto g
a:
	L = 0
	bI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bI == L {
		E = L
		goto b
	}
	aQ = m.G1
	Fn2148(m)
	a = m.M
	Fn2025(m, aQ+91933, d, aQ+2220)
	a = m.M
	E = L
	goto b
h:
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		c = B
		d = C
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		c = B
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = B
	d = C
	goto a
c:
	if v == 0 {
		c = t
		d = u
		goto a
	}
	B = t
	C = u
	D = v
	goto h
i:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		t = l1
		u = z
		v = A
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		t = l1
		u = z
		v = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = l1
	u = z
	v = A
	goto c
j:
	y = aK
	z = aL
	A = 0
	goto i
k:
	aK = h
	aL = 188
	goto j
w:
	if l2 != 0 {
		goto x
	}
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn2143(m, n, b+32, b+28, b+24)
	a = m.M
	Fn2026(m, n, b+44, b+40, b+36)
	a = m.M
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[47])))
	i = Fn2021(m, bi)
	a = m.M
	if i != 0 {
		goto y
	}
z:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2027(m, n, bC, bD, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2009(m, bF)
	a = m.M
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	bG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2009(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2009(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	t = n
	u = 192
	v = i
	goto c
v:
	aT = m.G5
	if l2 == aT {
		goto A
	}
	O = 182
	if l2 == 0 {
		c = l1
		d = O
		goto a
	}
	aU = m.G1
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+34698)
	a = m.M
	c = l1
	d = O
	goto a
A:
	F = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	k = Fn2019(m, aY, b+12, 1, aZ, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k == 0 {
		c = l1
		d = 186
		goto a
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[43])))
	l = Fn2020(m, k, a1)
	a = m.M
	if l == 0 {
		aK = k
		aL = 186
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(w)+8))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		g = G
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	g = a2
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = m.G43
	if a3 == a4 {
		goto D
	}
	Z = b + 16
	q = g
	o = 0
	aa = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	bJ = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ
	h = Fn2028(m, q, Z, aa)
	a = m.M
	if o == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if h != 0 {
		goto F
	}
	c = l1
	d = 188
	goto a
D:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
H:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	Z = b + 12
	q = H
	o = I
	aa = 3
	goto E
F:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	J = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[47])))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a5, J, a6)
	a = m.M
	if r == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
	e = r
p:
	ba = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[48])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if ak == 0 {
		goto J
	}
	bc = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, e, aj, h)
	a = m.M
	al = bc
K:
	if 0 <= al {
		goto L
	}
	y = h
	z = 188
	A = e
	goto i
I:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto M
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ah, a8)
	a = m.M
	if a9 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ai = Fn2032(m, J)
	a = m.M
	if ai == 0 {
		goto k
	}
	e = ai
	goto p
J:
	bd = m.Env.PyObject_SetAttr(m, e, aj, h)
	a = m.M
	al = bd
	goto K
L:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	be = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aq {
		goto N
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = aq + 1
N:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bg = m.G5
	N = bg
	goto g
f:
	by = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[48])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if aD == 0 {
		goto O
	}
	bA = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, f, aC, 0)
	a = m.M
	aE = bA
P:
	if 0 <= aE {
		goto Q
	}
	B = l1
	C = 192
	D = f
	goto h
y:
	bo = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[48])))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if ay == 0 {
		goto R
	}
	bq = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, i, ax, 0)
	a = m.M
	az = bq
S:
	if az < 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2027(m, n, bs, bt, bu)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2058(m, n, bv, bw, bx)
	a = m.M
	c = n
	d = 190
	goto a
x:
	at = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[47])))
	bk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bj, K, bk)
	a = m.M
	if s == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		f = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	f = s
	goto f
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto t
	}
	bl = m.G11
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, av, bm)
	a = m.M
	if bn != 0 {
		goto U
	}
	c = l1
	d = 192
	goto a
t:
	aw = Fn2032(m, K)
	a = m.M
	if aw != 0 {
		f = aw
		goto f
	}
	c = l1
	d = 192
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
R:
	br = m.Env.PyObject_SetAttr(m, i, ax, int32(0))
	a = m.M
	az = br
	goto S
O:
	bB = m.Env.PyObject_SetAttr(m, f, aC, int32(0))
	a = m.M
	aE = bB
	goto P
Q:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		E = aH
		goto b
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	E = aJ
	goto b
}
func Fn7371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, cq, c, b, cr, cs, az, ct, cu, cv, aA, aB, cw, ag, cx, x int32
	var aC, aD, cy, cz, cA, aE, l, y, aF, z, cB, aG, cC, cD, cE, cF int32
	var cG, aH, aI, aJ, aK, cH, aL, aM, cI, n, cJ, cK, ah, ai, aN, aO int32
	var aP, aQ, aR, u, A, aS, cL, i, aT, aU, aV, aW, N, cM, aj, cN int32
	var aX, aY, aZ, a0, cO, cP, cQ, cR, cS, a1, cT, ak, O, a2, h, v int32
	var B, a3, a4, a5, cU, P, a6, a7, al, Q, R, a8, a9, S, C, ba int32
	var T, bb, cV, bc, D, cW, bd, cX, cY, cZ, c0, c1, c2, e, f, am int32
	var be, c3, E, U, bf, bg, c4, bh, bi, bj, bk, c5, c6, bl, bm, bn int32
	var V, w, bo, bp, bq, c7, an, c8, c9, p, da, db, ao, ap, br, bs int32
	var bt, bu, bv, bw, F, aq, G, bx, by, bz, bA, bB, ar, bC, bD, bE int32
	var bF, dc, bG, bH, bI, as, g, W, bJ, dd, de, at, bK, X, bL, bM int32
	var bN, df, au, dg, H, bO, bP, dh, di, dj, bQ, bR, bS, dk, o, dl int32
	var dm, I, J, bT, bU, av, aw, bV, bW, Y, q, r, Z, bX, K, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, aa, ax, b7, b8, ab, b9, ca, ac int32
	var ad, ay, cb, dn, L, ae, cc, cd, do, ce, cf, cg, ch, dp, dq, ci int32
	var cj, ck, s, t, cl, cm, af, cn, co, d, dr, cp, ds, j int32
	_ = cS
	k = 0
	cq = m.G0
	c = cq - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cr {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	default:
		j = k
	}
c:
	m.G0 = c + 16
	return j
f:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = ds
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	goto f
a:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dr == 0 {
		goto g
	}
	Fn7332(m, 1)
	a = m.M
	cp = m.G1
	Fn7068(m, cp+81963, d, cp+1506)
	a = m.M
	goto g
v:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		d = N
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		d = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = N
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	m.Env.PyObject_GC_Track(m, af)
	a = m.M
	j = af
	goto c
d:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		d = s
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		d = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = s
	goto a
h:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cb {
		L = ay
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cb + 1
	dn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = dn
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	do = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[52])))
	if ce == 0 {
		goto W
	}
	cf = m.G1
	cg = ce + -1
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[52]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(cf+966500+cg<<2+2488)))
	m.Env.X_Py_NewReference(m, ch)
	a = m.M
	af = ch
	goto w
x:
	as = bG
	g = bH
	W = bI
y:
	switch as {
	case 0:
		goto X
	default:
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dd <= W {
		goto Y
	}
	de = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(de+W<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
Z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if X == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bL {
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bM
	if bM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	bN = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[49])))
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	dg = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, df, au, dg)
	a = m.M
	if H == 0 {
		goto aa
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		o = H
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bO + 1
	o = H
z:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G43
	if dl == dm {
		goto ab
	}
	Y = c + 8
	q = 0
	r = o
	Z = -2147483648
m:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	K = Fn7060(m, r, Y, Z)
	a = m.M
	if q == bX {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	b2 = 298
	if K == 0 {
		s = b2
		t = g
		goto d
	}
	b3 = Fn7328(m, l0, K, c+12)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b4 {
		goto B
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b5
	if b5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	b6 = 1
	aa = W + b6
	if b3 == b6 {
		goto ac
	}
	if b3 != 0 {
		s = b2
		t = g
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b7 {
		ac = aa
		ad = g
		goto h
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b8
	if b8 != 0 {
		ac = aa
		ad = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ac = aa
	ad = g
	goto h
ad:
	bG = 0
	bH = bq
	bI = k
	goto x
ae:
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto f
i:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		goto g
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bF + 1
	goto g
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if c7 != 0 {
		goto ad
	}
	an = 293
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[53])))
	p = Fn7058(m, c9)
	a = m.M
	if p == 0 {
		d = an
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(p)+4))
	db = m.G43
	if da == db {
		goto af
	}
	bv = c + 8
	bw = -2147483648
	F = p
	aq = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	G = Fn7060(m, F, bv, bw)
	a = m.M
	Fn7023(m, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if G == 0 {
		d = an
		goto a
	}
	bz = Fn7328(m, l0, G, c+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if bz == 1 {
		goto ae
	}
	if bz != 0 {
		d = an
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto i
F:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		E = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = c3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bf {
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bg
	if bg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	c4 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[52])))
	if bh == 0 {
		goto ai
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[52]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(bi+966500+bj<<2+2488)))
	m.Env.X_Py_NewReference(m, bk)
	a = m.M
	V = bk
aj:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = E
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	j = V
	goto c
b:
	if f == 0 {
		d = e
		goto a
	}
	s = e
	t = f
	goto d
G:
	c2 = m.Env.PyList_Append(m, C, S)
	a = m.M
	if c2 != -1 {
		goto F
	}
	e = 289
	f = Q
	goto b
ak:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bc == 0 {
		e = v
		f = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if D == 0 {
		e = v
		f = h
		goto b
	}
	cW = m.G63
	bd = *(*int32)(unsafe.Add(a, uint32(cW)))
	if D == bd {
		w = h
		goto j
	}
	cX = m.G22
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.G29
	if D == cY {
		e = v
		f = h
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if D == c0 {
		e = v
		f = h
		goto b
	}
	c1 = Fn7105(m, D, bd)
	a = m.M
	if c1 != 0 {
		w = h
		goto j
	}
	e = v
	f = h
	goto b
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	if R == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+16))
	T = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ba <= T {
		goto G
	}
	if T <= ba>>1 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb + 1
al:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = T + 1
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(cV+T<<2))) = S
	goto F
e:
	v = 288
	B = Fn7349(m, h)
	a = m.M
	if B == 0 {
		e = v
		f = h
		goto b
	}
	a3 = Fn7328(m, l0, B, c+12)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	if a3 == 1 {
		goto am
	}
	if a3 != 0 {
		goto ak
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	al = cU
	Q = h
	goto p
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cK = m.G43
	if cJ == cK {
		goto an
	}
	aR = c + 8
	u = 0
	A = n
	aS = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cL
	i = Fn7060(m, A, aR, aS)
	a = m.M
	if u == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto I
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	N = 288
	if i == 0 {
		d = N
		goto a
	}
	cM = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[51])))
	if aj != cN {
		goto ap
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX <= 1073741823 {
		goto aq
	}
	h = i
	goto e
ar:
	bG = 1
	bH = aL
	bI = cI
	goto x
as:
	e = 298
	f = aJ
	goto b
U:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	if l2 == aM {
		goto at
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	goto ar
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	if l2 == aK {
		goto as
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = cH
	ad = aJ
	goto h
S:
	if l2 != 0 {
		goto i
	}
	d = 293
	goto a
R:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if l2 != 0 {
		h = aI
		goto e
	}
	e = 290
	f = aI
	goto b
Q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if l2 != 0 {
		goto au
	}
	y = 288
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aF == 0 {
		e = y
		f = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if z == 0 {
		e = y
		f = l
		goto b
	}
	cB = m.G63
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if z == aG {
		w = l
		goto j
	}
	cC = m.G22
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.G29
	if z == cD {
		e = y
		f = l
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if z == cF {
		e = y
		f = l
		goto b
	}
	cG = Fn7105(m, z, aG)
	a = m.M
	if cG == 0 {
		e = y
		f = l
		goto b
	}
	w = l
	goto j
P:
	cs = m.G5
	if l2 == cs {
		goto av
	}
	az = 284
	if l2 == 0 {
		d = az
		goto a
	}
	ct = m.G1
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.Env.PyErr_SetString(m, cv, ct+34790)
	a = m.M
	d = az
	goto a
av:
	aA = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aA == 0 {
		d = 287
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[49])))
	ag = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[50])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ag, cx)
	a = m.M
	if x == 0 {
		goto aw
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		n = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	n = x
	goto r
aw:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto J
	}
	cy = m.G11
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aD, cz)
	a = m.M
	if cA != 0 {
		goto ax
	}
	d = 288
	goto a
J:
	aE = Fn7071(m, ag)
	a = m.M
	if aE != 0 {
		n = aE
		goto r
	}
	d = 288
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
au:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aH {
		al = l2
		Q = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + 1
	al = l2
	Q = l
	goto p
at:
	e = 299
	f = aL
	goto b
an:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ay:
	aO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO + 1
az:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto K
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	aR = c + 4
	u = ai
	A = ah
	aS = 2
	goto ao
L:
	if 1073741823 < ak {
		h = O
		goto e
	}
	a2 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		h = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	h = O
	goto e
ap:
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if aZ == 0 {
		goto aA
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 != 0 {
		goto aB
	}
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	cP = m.G1
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, cP+30653, c)
	a = m.M
	goto v
aq:
	aY = aX + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	ak = aY
	O = i
	goto L
aB:
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if a1 == 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = cT
	O = a1
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
ai:
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[54])))
	bl = m.Env.X_PyObject_GC_New(m, c6)
	a = m.M
	if bl != 0 {
		V = bl
		goto aj
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		j = k
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		j = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = k
	goto c
af:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < br {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = br + 1
aC:
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bs + 1
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bv = c + 4
	bw = 1
	F = ao
	aq = ap
	goto ag
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ + 1
aE:
	as = 1
	W = 0
	goto y
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = 0
	g = dk
	goto y
aa:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto O
	}
	dh = m.G11
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bP, di)
	a = m.M
	if dj != 0 {
		goto aF
	}
	s = 298
	t = g
	goto d
O:
	bQ = Fn7071(m, au)
	a = m.M
	if bQ != 0 {
		o = bQ
		goto z
	}
	s = 298
	t = g
	goto d
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
ab:
	I = *(*int32)(unsafe.Add(a, uint32(o)+8))
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bT + 1
aG:
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bU + 1
aH:
	av = 1
	aw = c + 4
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		Y = aw
		q = J
		r = I
		Z = av
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		Y = aw
		q = J
		r = I
		Z = av
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Y = aw
	q = J
	r = I
	Z = av
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	goto f
W:
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[54])))
	ci = m.Env.X_PyObject_GC_New(m, dq)
	a = m.M
	if ci != 0 {
		af = ci
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		j = k
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		j = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	j = k
	goto c
}
func Fn7416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, cj, b, e, ck, cl, ar, cm, cn, co, as, at, cp, X, cq, z int32
	var au, av, cr, cs, ct, aw, k, A, ax, B, cu, ay, cv, cw, cx, cy int32
	var cz, az, Y, aA, aB, aC, l, cA, cB, Z, aa, aD, aE, aF, aG, aH int32
	var r, C, aI, cC, j, aJ, aK, aL, aM, cD, ab, cE, aN, aO, aP, aQ int32
	var cF, cG, cH, cI, cJ, aR, cK, ac, O, aS, f, s, D, aT, aU, aV int32
	var cL, P, aW, aX, ad, t, Q, aY, aZ, ae, a0, cM, o, cN, cO, a1 int32
	var E, cP, a2, cQ, cR, cS, cT, cU, af, ag, a3, a4, a5, a6, F, u int32
	var a7, a8, cV, G, a9, ba, bb, bc, bd, be, bf, bg, cW, R, bh, bi int32
	var i, g, cX, cY, cZ, c0, bj, bk, bl, bm, c1, bn, c2, ah, c3, H int32
	var bo, bp, c4, c5, c6, bq, ai, br, c7, I, S, bs, bt, c8, bu, bv int32
	var bw, bx, c9, da, by, bz, bA, bB, T, U, V, bC, bD, W, n, db int32
	var dc, aj, ak, bE, bF, bG, bH, J, v, bI, bJ, bK, K, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, al, bT, bU, q, bV, bW, dd, bX, bY, c, d int32
	var bZ, b0, w, b1, b2, de, am, df, dg, p, dh, di, an, ao, b3, b4 int32
	var b5, b6, L, b7, ap, b8, N, b9, ca, cb, cc, cd, aq, ce, cf, cg int32
	var ch, dj, h, dk, ci, dl, x int32
	_ = cJ
	y = 0
	cj = m.G0
	b = cj - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ck {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto T
	case 5:
		goto U
	default:
		x = y
	}
d:
	m.G0 = b + 16
	return x
e:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = dl
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7081(m, l0)
	a = m.M
	goto e
b:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dk == 0 {
		goto c
	}
	Fn7332(m, 1)
	a = m.M
	ci = m.G1
	Fn7068(m, ci+80881, h, ci+1506)
	a = m.M
	goto c
V:
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto e
f:
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		goto c
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = ch + 1
	goto c
i:
	m.Env.PyErr_Clear(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	de = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if de != 0 {
		goto f
	}
	am = 593
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[53])))
	p = Fn7058(m, dg)
	a = m.M
	if p == 0 {
		h = am
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	di = m.G43
	if dh == di {
		goto W
	}
	L = p
	b7 = b + 8
	ap = 0
	b8 = -2147483648
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	N = Fn7060(m, L, b7, b8)
	a = m.M
	Fn7023(m, ap)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto v
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	if N == 0 {
		h = am
		goto b
	}
	cb = Fn7328(m, l0, N, b+12)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if cb == 1 {
		goto V
	}
	if cb != 0 {
		h = am
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cf
	if cf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto f
a:
	if d == 0 {
		h = c
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		h = c
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	Fn7092(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto e
g:
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		goto Z
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = bW + 1
Z:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
j:
	db = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dc = m.G43
	if db == dc {
		goto aa
	}
	J = n
	v = 0
	bI = b + 8
	bJ = -2147483648
ab:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	K = Fn7060(m, J, bI, bJ)
	a = m.M
	if v == bK {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
x:
	bP = 585
	if K == 0 {
		c = bP
		d = g
		goto a
	}
	bQ = Fn7328(m, l0, K, b+12)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if bQ == 1 {
		goto Y
	}
	if bQ != 0 {
		c = bP
		d = g
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bT {
		q = g
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bU
	if bU != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	q = g
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = I
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	x = W
	goto d
A:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		c = U
		d = V
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		c = U
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = U
	d = V
	goto a
l:
	cX = m.G31
	if i == cX {
		goto B
	}
	cY = m.G30
	if i == cY {
		goto B
	}
	cZ = m.G5
	if i != cZ {
		goto ac
	}
B:
	c0 = m.G31
	bk = base.B2i32(i == c0)
ad:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if bk != 0 {
		goto ae
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c1 != 0 {
		q = g
		goto g
	}
	bn = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[49])))
	ah = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[53])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c2, ah, c3)
	a = m.M
	if H == 0 {
		goto af
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		n = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bo + 1
	n = H
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	cV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	G = Fn7060(m, F, a7, a8)
	a = m.M
	if u == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	bd = 583
	if G == 0 {
		c = bd
		d = t
		goto a
	}
	be = Fn7328(m, l0, G, b+12)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if be == 1 {
		goto ag
	}
	if be != 0 {
		c = bd
		d = t
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = cW
	g = t
	goto l
ah:
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a3 + 1
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a4 + 1
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	F = af
	u = ag
	a7 = b + 4
	a8 = 2
	goto D
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == 0 {
		c = s
		d = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if E == 0 {
		c = s
		d = f
		goto a
	}
	cP = m.G63
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if E == a2 {
		w = f
		goto i
	}
	cQ = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.G29
	if E == cR {
		c = s
		d = f
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if E == cT {
		c = s
		d = f
		goto a
	}
	cU = Fn7105(m, E, a2)
	a = m.M
	if cU != 0 {
		w = f
		goto i
	}
	c = s
	d = f
	goto a
n:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ad
	if Q == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		o = ae
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a0 + 1
	cM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = cM
al:
	cN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cO = m.G43
	if cN == cO {
		goto ah
	}
	F = o
	u = 0
	a7 = b + 8
	a8 = -2147483647
	goto D
h:
	s = 582
	D = Fn7349(m, f)
	a = m.M
	if D == 0 {
		c = s
		d = f
		goto a
	}
	aT = Fn7328(m, l0, D, b+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if aT == 1 {
		goto am
	}
	if aT != 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ad = cL
	t = f
	goto n
p:
	cA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cB = m.G43
	if cA == cB {
		goto an
	}
	aH = b + 8
	r = 0
	C = l
	aI = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	cC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	j = Fn7060(m, C, aH, aI)
	a = m.M
	if r == 0 {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto I
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if j != 0 {
		goto ap
	}
	h = 582
	goto b
U:
	if l2 != 0 {
		goto f
	}
	h = 593
	goto b
T:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		f = aC
		goto h
	}
	c = 590
	d = aC
	goto a
S:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		q = aB
		goto g
	}
	c = 585
	d = aB
	goto a
R:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		goto aq
	}
	c = 583
	d = Y
	goto a
Q:
	k = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	if l2 != 0 {
		goto ar
	}
	A = 582
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ax == 0 {
		c = A
		d = k
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if B == 0 {
		c = A
		d = k
		goto a
	}
	cu = m.G63
	ay = *(*int32)(unsafe.Add(a, uint32(cu)))
	if B == ay {
		w = k
		goto i
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.G29
	if B == cw {
		c = A
		d = k
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if B == cy {
		c = A
		d = k
		goto a
	}
	cz = Fn7105(m, B, ay)
	a = m.M
	if cz == 0 {
		c = A
		d = k
		goto a
	}
	w = k
	goto i
P:
	cl = m.G5
	if l2 == cl {
		goto as
	}
	ar = 576
	if l2 == 0 {
		h = ar
		goto b
	}
	cm = m.G1
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+34790)
	a = m.M
	h = ar
	goto b
as:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	at = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[49])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[50])))
	cq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cp, X, cq)
	a = m.M
	if z == as {
		goto at
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		l = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = au + 1
	l = z
	goto p
at:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto J
	}
	cr = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, av, cs)
	a = m.M
	if ct != 0 {
		goto au
	}
	h = 582
	goto b
J:
	aw = Fn7071(m, X)
	a = m.M
	if aw != 0 {
		l = aw
		goto p
	}
	h = 582
	goto b
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < az {
		ad = l2
		t = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + 1
	ad = l2
	t = k
	goto n
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aA {
		i = l2
		g = Y
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA + 1
	i = l2
	g = Y
	goto l
an:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
av:
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto K
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	aH = b + 4
	r = aa
	C = Z
	aI = 2
	goto ao
ap:
	cD = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[51])))
	if ab != cE {
		goto ax
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aN <= 1073741823 {
		goto ay
	}
	f = j
	goto h
L:
	if 1073741823 < ac {
		f = O
		goto h
	}
	aS = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		f = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = O
	goto h
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if aP == 0 {
		goto az
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ != 0 {
		goto aA
	}
az:
	cF = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	cG = m.G1
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, cG+30653, b)
	a = m.M
aB:
	T = j
	U = 582
	V = 0
	goto A
ay:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	ac = aO
	O = j
	goto L
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = cK
	O = aR
	goto L
aA:
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if aR != 0 {
		goto aC
	}
	goto aB
am:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
aD:
	bB = 583
	if i == 0 {
		c = bB
		d = g
		goto a
	}
	T = i
	U = bB
	V = g
	goto A
ac:
	bj = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bj < 0 {
		goto aD
	}
	bk = bj
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	br = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < br {
		I = ai
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = br + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = c7
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	c8 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[52])))
	if bu == 0 {
		goto aF
	}
	bv = m.G1
	bw = bu + -1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[52]))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(bv+966500+bw<<2+2488)))
	m.Env.X_Py_NewReference(m, bx)
	a = m.M
	W = bx
	goto z
af:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto M
	}
	c4 = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bp, c5)
	a = m.M
	if c6 != 0 {
		goto aG
	}
	c = 585
	d = g
	goto a
M:
	bq = Fn7071(m, ah)
	a = m.M
	if bq != 0 {
		n = bq
		goto j
	}
	c = 585
	d = g
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aF:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[54])))
	by = m.Env.X_PyObject_GC_New(m, da)
	a = m.M
	if by != 0 {
		W = by
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		x = y
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		x = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = y
	goto d
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE + 1
aH:
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
aI:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	J = aj
	v = ak
	bI = b + 4
	bJ = 1
	goto ab
W:
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b3 + 1
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = b4 + 1
aK:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	L = an
	b7 = b + 4
	ap = ao
	b8 = 1
	goto X
}
func Fn7580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, aB, ci, aC, ab, ac, aD, ad, aE, cj, ck, aF, L, aG, ae int32
	var cl, N, cm, cn, co, O, aH, aI, P, aJ, af, ag, aK, Q, aL, g int32
	var c, aM, o, cp, ah, v, cq, aN, ai, A, cr, aO, aP, aQ, cs, ct int32
	var cu, R, aR, aS, aT, aU, aj, aV, cv, B, h, i, cw, aW, cx, aX int32
	var cy, cz, e, aY, aZ, a0, a1, cA, cB, cC, cD, w, a2, a3, a4, S int32
	var a5, a6, a7, a8, a9, ba, T, cE, cF, cG, ak, bb, cH, p, cI, bc int32
	var cJ, bd, cK, cL, C, be, bf, bg, bh, bi, al, bj, bk, am, bl, bm int32
	var an, bn, bo, cM, bp, cN, bq, cO, cP, q, ao, cQ, cR, r, cS, br int32
	var cT, bs, cU, cV, D, bt, bu, bv, bw, bx, by, cW, bz, cX, bA, cY int32
	var cZ, H, ap, x, y, z, U, bB, bC, aq, bD, bE, ar, bF, bG, as int32
	var bH, bI, bJ, bK, I, c0, c1, c2, at, c3, bL, c4, bM, c5, c6, d int32
	var bN, au, av, c7, bO, bP, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, V, dj, aw, W, bQ, f, bR, dk, dl, dm, bS, E, bT, bU, ax int32
	var dn, do, F, bV, bW, ay, bX, bY, az, aA, s, t, u, J, X, bZ int32
	var b0, b1, b2, b3, j, k, l, G, Y, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, n, Z, cd, ce, aa, cf, cg, K int32
	var dp int64
	_, _, _ = co, cr, cu
	ch = m.G0
	b = ch - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aB = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	dp = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dp
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto h
	}
	if ab == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 18358
	cr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto V
	}
	aO = A + 6360
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto X
	}
	aP = 2
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto Z
	}
	aQ = A + 30796
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, A+124823, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	aT = m.G1
	Fn7445(m, aT+18269, 166, aT+2426)
	a = m.M
	K = 0
e:
	m.G0 = b + 96
	return K
w:
	cw = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[57])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aX == 0 {
		goto ab
	}
	cy = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	e = cy
ac:
	if e == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+56))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1 == 0 {
		goto y
	}
	cA = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	w = cA
z:
	if w == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	S = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = B
	if S == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i != 0 {
		goto ad
	}
	n = w
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Z == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		K = n
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		K = n
		goto e
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	if cg != 0 {
		K = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = n
	goto e
ae:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + 1
ag:
	cv = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	B = v
	h = aj
	i = cv
	goto w
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ah = cp
ah:
	v = *(*int32)(unsafe.Add(a, uint32(ah)))
	if v == 0 {
		goto ai
	}
	cq = m.G5
	if v != cq {
		goto ae
	}
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aN != 0 {
		ah = aN
		goto ah
	}
	ai = 0
	B = ai
	h = ai
	i = ai
	goto w
t:
	switch l2 + -1 {
	case 0:
		af = 0
		goto B
	case 1:
		goto aj
	default:
		goto U
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
u:
	cj = m.G1
	ck = Fn7566(m, l3, l1+l2<<2, b+72, b+56, l2, ab, cj+18358)
	a = m.M
	if ck < 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		ae = aF
		goto ak
	}
	L = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ae = L
ak:
	if l2 != 0 {
		g = ae
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cl != 0 {
		g = ae
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 18358
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 125401
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, N+124823, b+32)
	a = m.M
	goto h
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	goto u
T:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto v
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	if af != 0 {
		g = af
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	g = Q
	goto f
aj:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	af = P
	goto B
V:
	aO = A + 7330
	goto W
X:
	aP = 1
	goto Y
Z:
	aQ = A + 125401
	goto aa
ab:
	cz = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	e = cz
	goto ac
x:
	Fn7422(m, e)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	cE = m.G54
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = Fn7575(m, o, cF)
	a = m.M
	if cG != 0 {
		goto ar
	}
	Fn7576(m, o, h, B, i)
	a = m.M
	az = 0
	aA = 178
C:
	s = az
	t = 0
	u = aA
g:
	J = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == J {
		j = s
		k = J
		l = t
		G = u
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		j = s
		k = J
		l = t
		G = u
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		j = s
		k = J
		l = t
		G = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	j = s
	k = J
	l = t
	G = u
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	cc = m.G1
	Fn7445(m, cc+18269, G, cc+2426)
	a = m.M
	n = 0
	goto a
y:
	if aZ == 0 {
		goto as
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if cB != 0 {
		cC = Fn7453(m, e, c)
		a = m.M
		w = cC
		goto z
	}
as:
	cD = Fn7454(m, e, c)
	a = m.M
	w = cD
	goto z
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(a9 <= 1073741823) {
		n = w
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		n = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = w
	goto a
D:
	b3 = 0
	j = b3
	k = b3
	l = b1
	G = b2
	goto b
ar:
	ak = m.G1
	Fn7445(m, ak+18269, 178, ak+2426)
	a = m.M
	Fn7556(m, o, b+88, b+92, b+84)
	a = m.M
	bb = 180
	cH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	p = Fn7435(m, cH)
	a = m.M
	if p == 0 {
		ap = bb
		goto q
	}
	cI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[59])))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bd == 0 {
		goto at
	}
	cK = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, p, bc)
	a = m.M
	C = cK
au:
	if C != 0 {
		goto av
	}
	x = 0
	y = p
	z = bb
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7576(m, o, h, B, i)
	a = m.M
	if U == 0 {
		s = x
		t = y
		u = z
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		s = x
		t = y
		u = z
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bC
	if bC != 0 {
		s = x
		t = y
		u = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	s = x
	t = y
	u = z
	goto g
aw:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7422(m, c0)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7422(m, c1)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn7422(m, c2)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	Fn7576(m, o, h, B, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	c3 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[60])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bM == at {
		goto ax
	}
	c5 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	d = c5
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bN = 186
	au = 0
	if d == au {
		b1 = au
		b2 = bN
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G17
	if av != c7 {
		goto az
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO <= 1073741823 {
		goto aA
	}
	f = d
s:
	bR = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	dm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	E = Fn7581(m, b+72, dm+47, bS<<25>>31+int32(uint32(bS)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if E != 0 {
		goto aB
	}
	j = 0
	k = f
	l = au
	G = bN
	goto b
c:
	Fn7576(m, o, h, B, i)
	a = m.M
	n = I
	goto a
E:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	I = bJ
	goto c
aC:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bF {
		goto G
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bG
	if bG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bH {
		I = H
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bI
	if bI != 0 {
		I = H
		goto c
	}
	bJ = H
	bK = as
	goto E
q:
	x = 0
	y = T
	z = ap
	goto r
at:
	cL = m.Env.PyObject_GetAttr(m, p, bc)
	a = m.M
	C = cL
	goto au
av:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	if g == C {
		goto aD
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bi + 1
aE:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
J:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		I = g
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bo
	if bo == 0 {
		bJ = g
		bK = an
		goto E
	}
	I = g
	goto c
aD:
	cM = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[63])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bq == 0 {
		goto aF
	}
	cO = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	q = cO
aG:
	ao = 182
	if q == 0 {
		ap = ao
		goto q
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[58])))
	r = Fn7435(m, cR)
	a = m.M
	if r == 0 {
		x = q
		y = T
		z = ao
		goto r
	}
	cS = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[59])))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if bs == 0 {
		goto aH
	}
	cU = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, r, br)
	a = m.M
	D = cU
aI:
	if D != 0 {
		goto aJ
	}
	x = q
	y = r
	z = ao
	goto r
aF:
	cP = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	q = cP
	goto aG
aH:
	cV = m.Env.PyObject_GetAttr(m, r, br)
	a = m.M
	D = cV
	goto aI
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto L
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto N
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if q == D {
		goto aw
	}
	cW = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[63])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bA == 0 {
		goto aK
	}
	cY = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	H = cY
aL:
	if H != 0 {
		goto aC
	}
	ap = 183
	goto q
aK:
	cZ = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	H = cZ
	goto aL
ax:
	c6 = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	d = c6
	goto ay
O:
	if 1073741823 < aw {
		f = W
		goto s
	}
	bQ = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		f = W
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = W
	goto s
az:
	c8 = m.G36
	if av != c8 {
		goto aM
	}
	c9 = m.G36
	da = *(*int32)(unsafe.Add(a, uint32(c9)+44))
	db = m.T0[da].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	V = db
P:
	if V != 0 {
		goto aN
	}
	az = 0
	aA = 186
	goto C
aA:
	bP = bO + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	aw = bP
	W = d
	goto O
aM:
	dc = m.G35
	if av == dc {
		dd = m.G35
		de = *(*int32)(unsafe.Add(a, uint32(dd)+44))
		df = m.T0[de].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		V = df
		goto P
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[64])))
	di = m.Env.PyObject_Format(m, d, dh)
	a = m.M
	V = di
	goto P
aN:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = dj
	W = V
	goto O
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	dn = m.G48
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	F = Fn7436(m, do, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if F == 0 {
		b1 = ax
		b2 = 185
		goto D
	}
	ay = 0
	Fn7479(m, F, ay, ay)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	az = ay
	aA = 185
	goto C
}
func Fn8544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cv, b, cw, ak, al, aD, cx, cy, x, W, cz, cA, cB, X, aE int32
	var d, aF, cC, am, cD, O, aG, Y, cE, cF, cG, aH, aI, aJ, cH, cI int32
	var cJ, aK, aL, i, cK, aM, cL, aN, cM, cN, j, an, aO, aP, cO, cP int32
	var ao, ap, aQ, aR, aS, aT, P, aU, J, aV, aW, y, aX, aY, aZ, a0 int32
	var cQ, a1, cR, a2, cS, cT, a3, a4, a5, a6, a7, cU, aq, cV, Q, a8 int32
	var a9, cW, cX, cY, ba, k, cZ, bb, c0, bc, c1, c2, c, K, bd, be int32
	var bf, c3, ar, c4, R, bg, bh, c5, c6, c7, bi, f, c8, c9, bj, bk int32
	var bl, da, Z, as, bm, r, db, dc, h, bn, bo, dd, bp, de, df, bq int32
	var dg, dh, di, dj, br, bs, z, bt, bu, bv, bw, dk, bx, dl, by, dm int32
	var dn, bz, bA, bB, bC, bD, do, at, dp, S, bE, bF, dq, dr, ds, bG int32
	var l, dt, bH, du, bI, dv, dw, e, bJ, bK, dx, bL, dy, bM, dz, dA int32
	var n, aa, au, bN, s, dB, bO, dC, bP, dD, dE, A, dF, dG, dH, bQ int32
	var bR, dI, dJ, av, aw, bS, bT, bU, bV, L, T, bW, bX, ab, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, o, p, q, cb, cc int32
	var U, ac, ad, cd, ce, cf, ae, cg, ch, ci, cj, B, C, D, E, F int32
	var ck, cl, ax, ay, az, aA, aB, t, u, v, w, af, ag, ah, ai, cm int32
	var cn, G, H, I, co, cp, cq, cr, g, cs, N, aj, ct, cu, V int32
	var dK int64
	_, _ = cB, cG
	aC = 0
	cv = m.G0
	b = cv - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	cw = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	if l3 == aC {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto b
	}
	if ak == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 125401
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Y+124823, b)
	a = m.M
b:
	aL = m.G1
	Fn8439(m, aL+102062, 103, aL+2142)
	a = m.M
	V = 0
e:
	m.G0 = b + 80
	return V
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		V = N
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		V = N
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cu
	if cu != 0 {
		V = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	V = N
	goto e
a:
	cs = m.G1
	Fn8439(m, cs+102062, g, cs+2142)
	a = m.M
	N = 0
	goto g
h:
	cK = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[68])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aN == 0 {
		goto U
	}
	cM = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i, aM)
	a = m.M
	j = cM
V:
	if j != 0 {
		goto W
	}
	an = 0
	B = an
	C = i
	D = 104
	E = an
	F = an
f:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		t = B
		u = D
		v = E
		w = F
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		t = B
		u = D
		v = E
		w = F
		goto c
	}
	ax = B
	ay = C
	az = D
	aA = E
	aB = F
q:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	t = ax
	u = az
	v = aA
	w = aB
c:
	if t == 0 {
		G = u
		H = v
		I = w
		goto i
	}
	af = t
	ag = u
	ah = v
	ai = w
X:
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		G = ag
		H = ah
		I = ai
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cn
	if cn != 0 {
		G = ag
		H = ah
		I = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	G = ag
	H = ah
	I = ai
i:
	if H == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	if I == 0 {
		g = G
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		g = G
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		g = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	g = G
	goto a
Y:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto r
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aJ, cI)
	a = m.M
	if cJ != 0 {
		goto Z
	}
	g = 104
	goto a
aa:
	if x == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	aF = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[66])))
	am = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[67])))
	cD = *(*int32)(unsafe.Add(a, uint32(am)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, cC, am, cD)
	a = m.M
	if O == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aG {
		i = O
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aG + 1
	i = O
	goto h
o:
	if l2 != 1 {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	d = X
	goto k
p:
	cx = m.G1
	cy = Fn8529(m, l3, l1+l2<<2, b+64, b+60, l2, ak, cx+104311)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cy < 0 {
		goto aa
	}
	if l2 != 0 {
		d = x
		goto k
	}
	if x != 0 {
		d = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 125401
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, W+124823, b+32)
	a = m.M
	goto b
S:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto p
r:
	aK = Fn8441(m, am)
	a = m.M
	if aK != 0 {
		i = aK
		goto h
	}
	g = 104
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
U:
	cN = m.Env.PyObject_GetAttr(m, i, aM)
	a = m.M
	j = cN
	goto V
W:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G43
	if cO == cP {
		goto ad
	}
	P = j
	aU = b + 68
	J = 0
	aV = -2147483648
ae:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	y = Fn8437(m, P, aU, aV)
	a = m.M
	if J == aW {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	if y != 0 {
		goto af
	}
	g = 104
	goto a
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	P = ao
	aU = b + 64
	J = ap
	aV = 1
	goto ae
af:
	cQ = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[69])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if a2 == 0 {
		goto ai
	}
	cS = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, d, a1, y)
	a = m.M
	a3 = cS
aj:
	a4 = 0
	if a4 <= a3 {
		goto ak
	}
	o = 0
	p = y
	q = 104
d:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if cb <= 1073741823 {
		goto al
	}
	t = o
	u = q
	v = 0
	w = a4
	goto c
ai:
	cT = m.Env.PyObject_SetAttr(m, d, a1, y)
	a = m.M
	a3 = cT
	goto aj
v:
	cj = 0
	af = ch
	ag = ci
	ah = cj
	ai = cj
	goto X
w:
	ch = c
	ci = 105
	goto v
x:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cd <= 1073741823 {
		goto am
	}
	ce = 0
	t = ac
	u = 105
	v = ce
	w = ce
	goto c
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	a7 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[66])))
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[70])))
	cV = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aq, cV)
	a = m.M
	if Q == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		k = Q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a8 + 1
	k = Q
z:
	cZ = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[68])))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bc == 0 {
		goto ao
	}
	c1 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, k, bb)
	a = m.M
	c = c1
ap:
	K = 105
	if c != 0 {
		goto aq
	}
	o = 0
	p = k
	q = K
	goto d
an:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto A
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a9, cX)
	a = m.M
	if cY != 0 {
		goto ar
	}
	g = 105
	goto a
A:
	ba = Fn8441(m, aq)
	a = m.M
	if ba != 0 {
		k = ba
		goto z
	}
	g = 105
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ao:
	c2 = m.Env.PyObject_GetAttr(m, k, bb)
	a = m.M
	c = c2
	goto ap
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	bf = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[66])))
	ar = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[71])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ar, c4)
	a = m.M
	if R == 0 {
		goto as
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		f = R
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bg + 1
	f = R
C:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G21
	if c8 != c9 {
		goto at
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj <= 1073741823 {
		goto au
	}
	r = f
m:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[72])))
	h = m.Env.PyNumber_Add(m, dc, r)
	a = m.M
	if h != 0 {
		goto av
	}
	ac = c
	ad = r
	goto x
as:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aw
	}
	c5 = m.G11
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bh, c6)
	a = m.M
	if c7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bi = Fn8441(m, ar)
	a = m.M
	if bi == 0 {
		goto w
	}
	f = bi
	goto C
D:
	if 1073741823 < as {
		r = Z
		goto m
	}
	bm = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		r = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = Z
	goto m
at:
	bl = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if bl == 0 {
		o = c
		p = f
		q = K
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = bl
	as = da
	goto D
au:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	Z = f
	as = bk
	goto D
av:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dd)+64))
	if bp == 0 {
		goto ax
	}
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+19531)
	a = m.M
	if df != 0 {
		o = c
		p = h
		q = K
		goto d
	}
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, h, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bq != 0 {
		z = bq
		goto F
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		o = c
		p = h
		q = K
		goto d
	}
	dh = m.G1
	di = m.G12
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+56327)
	a = m.M
	o = c
	p = h
	q = K
	goto d
F:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	dk = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[73])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if by == 0 {
		goto ay
	}
	dm = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, z)
	a = m.M
	bz = dm
az:
	bA = 0
	if bA <= bz {
		goto aA
	}
	ac = bA
	ad = z
	goto x
ax:
	br = 0
	bs = m.Env.PyObject_Call(m, c, h, br)
	a = m.M
	if bs == br {
		o = c
		p = h
		q = K
		goto d
	}
	z = bs
	goto F
ay:
	dn = m.Env.PyObject_SetAttr(m, d, bx, z)
	a = m.M
	bz = dn
	goto az
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	bD = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[66])))
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[67])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if S == 0 {
		goto aB
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		l = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bE + 1
	l = S
J:
	dt = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[74])))
	du = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bI == 0 {
		goto aC
	}
	dv = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l, bH)
	a = m.M
	e = dv
aD:
	if e != 0 {
		goto aE
	}
	ch = l
	ci = 106
	goto v
aB:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto K
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bF, dr)
	a = m.M
	if ds != 0 {
		goto aF
	}
	g = 106
	goto a
K:
	bG = Fn8441(m, at)
	a = m.M
	if bG != 0 {
		l = bG
		goto J
	}
	g = 106
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aC:
	dw = m.Env.PyObject_GetAttr(m, l, bH)
	a = m.M
	e = dw
	goto aD
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dx = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[69])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bM == 0 {
		goto aG
	}
	dz = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, d, bL)
	a = m.M
	n = dz
aH:
	aa = 107
	au = 0
	if n != 0 {
		goto aI
	}
	bN = 0
	B = bN
	C = e
	D = aa
	E = bN
	F = au
	goto f
aG:
	dA = m.Env.PyObject_GetAttr(m, d, bL)
	a = m.M
	n = dA
	goto aH
aI:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		B = n
		C = e
		D = aa
		E = 0
		F = au
		goto f
	}
	dB = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[73])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bP == 0 {
		goto aJ
	}
	dD = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	A = dD
aK:
	if A == 0 {
		B = n
		C = e
		D = aa
		E = s
		F = au
		goto f
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[75])))
	dH = m.Env.PyDict_SetItem(m, s, dG, A)
	a = m.M
	if 0 <= dH {
		goto aL
	}
	B = n
	C = e
	D = aa
	E = s
	F = A
	goto f
aJ:
	dE = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	A = dE
	goto aK
aL:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dJ = m.G43
	if dI == dJ {
		goto aM
	}
	L = 0
	T = e
	bW = b + 68
	bX = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	ab = Fn8437(m, T, bW, bX)
	a = m.M
	if L == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if ab != 0 {
		goto aO
	}
	g = 106
	goto a
aM:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bT + 1
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	L = aw
	T = av
	bW = b + 64
	bX = 3
	goto aN
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		N = b8
		goto g
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9 + 1
	N = ca
	goto g
al:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	U = 0
	if cc == U {
		ax = o
		ay = p
		az = q
		aA = U
		aB = U
		goto q
	}
	t = o
	u = q
	v = U
	w = U
	goto c
am:
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	ae = 0
	cg = 105
	if cf != 0 {
		t = ac
		u = cg
		v = ae
		w = ae
		goto c
	}
	ax = ac
	ay = ad
	az = cg
	aA = ae
	aB = ae
	goto q
}
func Fn9587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, ch, b, j, q, P, aB, Q, aC, R, aD, S, aE, T, aF, U int32
	var aG, V, aH, W, aI, X, aJ, ci, cj, Y, aK, Z, aa, ab, aL, aM int32
	var aN, ac, ad, ck, aO, aP, cl, cm, ae, aQ, af, aR, cn, aS, co, cp int32
	var aT, cq, aU, cr, aV, r, aW, aX, ag, aY, ah, cs, aZ, a0, ai, g int32
	var h, ct, cu, cv, cw, a1, aj, a2, ak, a3, al, a4, am, a5, an, a6 int32
	var ao, a7, ap, a8, aq, a9, ar, ba, bb, cx, bc, cy, bd, f, be, s int32
	var as, at, au, av, aw, ax, ay, az, bf, cz, bg, bh, d, cA, k, cB int32
	var bi, bj, cC, cD, cE, cF, bk, bl, bm, bn, c, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, cG, l, cH, cI, cJ, cK, cL, t, by, bz, n int32
	var bA, bB, bC, bD, bE, bF, e, u, bG, bH, v, bI, bJ, w, bK, bL int32
	var x, bM, bN, y, bO, bP, z, bQ, bR, A, bS, bT, B, bU, bV, C int32
	var bW, bX, o, D, cM, cN, cO, E, bY, bZ, F, b0, b1, G, b2, b3 int32
	var H, b4, b5, I, b6, b7, J, b8, b9, K, ca, cb, L, cc, cd, N int32
	var ce, cf, cg, p int32
	var O, cP, cQ, cR, cS, cT, i int64
	_, _, _, _ = cA, cB, cE, cO
	aA = 0
	ch = m.G0
	b = ch - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	j = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == aA {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 7873
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30796
	cB = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto O
	}
	bi = k + 6360
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if l2 < 8 {
		goto Q
	}
	bj = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, k+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto h
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if N == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	cg = m.G1
	Fn9193(m, cg+7839, 534, cg+967)
	a = m.M
	p = 0
f:
	m.G0 = b + 160
	return p
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 7873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, D+124823, b+32)
	a = m.M
	goto d
S:
	o = h + 2
	goto a
T:
	o = h + 3
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if C == 0 {
		p = e
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		p = e
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		p = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = e
	goto f
H:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	e = bF
	goto b
w:
	bA = m.G1
	Fn9193(m, bA+7839, 534, bA+967)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		e = 0
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	bD = 0
	if bC != 0 {
		e = bD
		goto b
	}
	bE = n
	bF = bD
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < br {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = av
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bu {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
ac:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	cG = m.G2
	l = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	t = Fn9518(m, cH, cG+5771, cI, c, cJ, cK, cL)
	a = m.M
	if t == bx {
		n = c
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		e = t
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz == 0 {
		bE = c
		bF = t
		goto H
	}
	e = t
	goto b
J:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+152))
	bk = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if bk != 0 {
		c = bk
		goto I
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		n = bl
		goto w
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	n = bn
	goto w
c:
	be = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[86])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	au = *(*int32)(unsafe.Add(a, uint32(b)+132))
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[87])))
	if bf < 1 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if cz != 48 {
		goto J
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[87]))) = bh
	d = *(*int32)(unsafe.Add(a, uint32(bg+981428+bh<<2)+uint32(_consts[88])))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	cA = m.Env.PyObject_Init(m, d, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto I
x:
	switch l2 + -8 {
	case 0:
		goto K
	case 1:
		goto ad
	default:
		goto N
	}
y:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+87)))
	if cj&4 == 0 {
		goto ae
	}
	Y = l2 << 2
	aK = l1 + Y
	Z = b + 64 + Y
	aa = 0
af:
	ab = aa << 2
	aL = *(*int32)(unsafe.Add(a, uint32(l3+16+ab)))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aM == 0 {
		goto ag
	}
	aN = aM
	ac = b + 112 + Y
	ad = Z + 4
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ck == aL {
		goto ai
	}
	aO = 4
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aP != 0 {
		aN = aP
		ac = ac + aO
		ad = ad + aO
		goto ah
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cl = m.G1
	cm = Fn9493(m, aL, b+64, Z, b+156, cl+7873)
	a = m.M
	switch cm + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aj
	}
L:
	aS = aa + 1
	if aS != q {
		aa = aS
		goto af
	}
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aT != 0 {
		r = aT
		goto al
	}
	cq = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aU {
		goto am
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aU + 1
am:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	r = aV
al:
	if 7 < l2 {
		f = r
		goto c
	}
	aW = 0
	aX = (aW - l2) & 3
	if aX == aW {
		ai = l2
		goto an
	}
	ag = b + 112 + l2<<2
	aY = aX
	ah = l2
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cs == 0 {
		o = ah
		goto a
	}
	aZ = ah + 1
	a0 = aY + -1
	if a0 != 0 {
		ag = ag + 4
		aY = a0
		ah = aZ
		goto ao
	}
	ai = aZ
an:
	if uint32(l2+-5) < 3 {
		f = r
		goto c
	}
	g = b + 112 + ai<<2
	h = ai
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if ct == 0 {
		o = h
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cu != 0 {
		goto aq
	}
	o = h + 1
	goto a
z:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	goto y
A:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	goto z
B:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	goto A
C:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto B
D:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	goto C
E:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	goto D
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	goto E
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	goto F
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto G
ae:
	co = m.G1
	cp = Fn9495(m, l3, b+64, b+112, l2, q, co+7873, 1)
	a = m.M
	if cp < 0 {
		goto d
	}
	goto ak
aj:
	af = *(*int32)(unsafe.Add(a, uint32(aK+ab)))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
aA:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+cn<<2))) = af
	goto L
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(aK+ab)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	goto L
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if cv == 0 {
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if cw == 0 {
		goto T
	}
	a1 = h + 4
	if a1 != 8 {
		g = g + 16
		h = a1
		goto ap
	}
	f = r
	goto c
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ba {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb != 0 {
		f = bb
		goto c
	}
	cx = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < bc {
		goto aK
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = bc + 1
aK:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	f = bd
	goto c
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aj
	goto K
O:
	bi = k + 7330
	goto P
Q:
	bj = 8
	goto R
}
func Fn9608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bY, b, bZ, R, S, ah, T, b0, b1, q, B, b2, b3, b4, C int32
	var ai, c, aj, n, b5, b6, k, ak, al, D, b7, b8, b9, am, an, ca int32
	var cb, cc, cd, ao, ap, aq, ar, E, ce, cf, as, cg, ch, v, F, at int32
	var au, av, U, ci, aw, cj, ax, ck, cl, g, cm, cn, co, cp, ay, az int32
	var aA, aB, aC, aD, aE, cq, aF, cr, aG, cs, ct, h, cu, cv, cw, cx int32
	var aH, aI, aJ, aK, aL, cy, V, cz, w, aM, aN, cA, cB, cC, aO, l int32
	var cD, aP, cE, aQ, cF, cG, o, G, aR, cH, cI, W, X, aS, aT, aU int32
	var aV, aW, s, x, aX, cJ, cK, aY, H, aZ, a0, a1, a2, a3, a4, cL int32
	var a5, cM, a6, cN, cO, cP, cQ, a7, Y, cR, a8, cS, a9, cT, cU, i int32
	var ba, bb, I, cV, cW, J, bc, Z, bd, be, bf, bg, bh, cX, bi, cY int32
	var bj, cZ, c0, j, bk, bl, aa, c1, c2, K, bm, ab, bn, bo, bp, bq int32
	var br, c3, bs, c4, bt, c5, c6, c7, c8, bu, ac, c9, bv, da, bw, db int32
	var dc, f, dd, de, bx, df, by, dg, dh, di, dj, bz, ad, bA, ae, dk int32
	var dl, r, bB, dm, dn, L, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, af, bN, bO, y, z, bP, bQ, bR, N, O, P, d, e, bS, t int32
	var u, bT, bU, p, Q, bV, bW, bX, A int32
	var do int64
	_, _ = b4, b9
	ag = 0
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bZ = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	if l3 == ag {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 125401
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, D+124823, b)
	a = m.M
b:
	bX = m.G1
	Fn9193(m, bX+74807, 734, bX+967)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		A = p
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		A = p
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		A = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	A = p
	goto d
h:
	if u == 0 {
		p = t
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		p = t
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		p = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = t
	goto c
a:
	bS = m.G1
	Fn9193(m, bS+74807, e, bS+967)
	a = m.M
	t = 0
	u = d
	goto h
I:
	ca = m.G31
	if k == ca {
		goto p
	}
	cb = m.G30
	if k == cb {
		goto p
	}
	cc = m.G5
	if k != cc {
		goto J
	}
p:
	cd = m.G31
	ap = base.B2i32(k == cd)
K:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ap == 0 {
		goto L
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	as = 743
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	v = Fn9203(m, ch, b+68, -2147483647, E)
	a = m.M
	if v == E {
		d = E
		e = as
		goto a
	}
	F = 0
	Fn9242(m, v, F, F, F)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		d = F
		e = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	av = 743
	U = 0
	if au == U {
		N = U
		O = v
		P = av
		goto e
	}
	d = U
	e = av
	goto a
M:
	if q == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
N:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483647), n)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k != 0 {
		goto I
	}
	d = n
	e = 742
	goto a
n:
	if l2 != 1 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	c = C
	goto i
o:
	T = 0
	b0 = m.G1
	b1 = Fn9492(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, b0+74971, T)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b1 < T {
		goto M
	}
	if l2 != 0 {
		c = q
		goto i
	}
	if q != 0 {
		c = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125401
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, B+124823, b+32)
	a = m.M
	goto b
G:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto o
e:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = N
	e = P
	goto a
j:
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		d = n
		e = z
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	bR = 0
	if bQ != 0 {
		d = bR
		e = z
		goto a
	}
	N = bR
	O = y
	P = z
	goto e
J:
	ao = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto K
	}
	y = k
	z = 742
	goto j
L:
	ci = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[91])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if ax == 0 {
		goto Q
	}
	ck = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	g = ck
R:
	if g != 0 {
		goto S
	}
	d = n
	e = 744
	goto a
Q:
	cl = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	g = cl
	goto R
S:
	cm = m.G31
	if g == cm {
		goto s
	}
	cn = m.G30
	if g == cn {
		goto s
	}
	co = m.G5
	if g != co {
		goto T
	}
s:
	cp = m.G31
	az = base.B2i32(g == cp)
U:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if az == 0 {
		goto V
	}
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		p = aC
		goto c
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	p = aE
	goto c
T:
	ay = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ay {
		az = ay
		goto U
	}
	y = g
	z = 744
	goto j
V:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[92])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto W
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	h = cs
X:
	if h != 0 {
		goto Y
	}
	d = n
	e = 746
	goto a
W:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	h = ct
	goto X
Y:
	cu = m.G31
	if h == cu {
		goto u
	}
	cv = m.G30
	if h == cv {
		goto u
	}
	cw = m.G5
	if h != cw {
		goto Z
	}
u:
	cx = m.G31
	aI = base.B2i32(h == cx)
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aI == 0 {
		goto f
	}
	aL = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[96])))
	V = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[97])))
	cz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cy, V, cz)
	a = m.M
	if w == 0 {
		goto ab
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		l = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	l = w
w:
	cD = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[98])))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aQ == 0 {
		goto ac
	}
	cF = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, l, aP)
	a = m.M
	o = cF
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto ae
	}
	if 1073741823 < G {
		goto x
	}
	aR = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cI = m.G43
	if cH == cI {
		goto af
	}
	aW = b + 68
	s = 0
	x = o
	aX = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	aY = 0
	H = Fn9203(m, x, aW, aX, aY)
	a = m.M
	if s == aY {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if H != 0 {
		goto ah
	}
	d = 0
	e = 747
	goto a
Z:
	aH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto aa
	}
	y = h
	z = 746
	goto j
z:
	d = f
	e = 755
	goto a
ai:
	if 1073741823 < ae {
		goto z
	}
	bN = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	bO = 755
	if bN != 0 {
		d = f
		e = bO
		goto a
	}
	N = f
	O = f
	P = bO
	goto e
ae:
	if G <= 1073741823 {
		goto aj
	}
	d = n
	e = 747
	goto a
f:
	cL = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[91])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if a6 == 0 {
		goto ak
	}
	cN = m.G31
	cO = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, cN)
	a = m.M
	a7 = cO
al:
	Y = 0
	if Y <= a7 {
		goto am
	}
	d = Y
	e = 748
	goto a
ab:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto A
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aN, cB)
	a = m.M
	if cC != 0 {
		goto an
	}
	d = n
	e = 747
	goto a
A:
	aO = Fn9213(m, V)
	a = m.M
	if aO != 0 {
		l = aO
		goto w
	}
	d = n
	e = 747
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ac:
	cG = m.Env.PyObject_GetAttr(m, l, aP)
	a = m.M
	o = cG
	goto ad
af:
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aS + 1
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + 1
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aW = b + 64
	s = X
	x = W
	aX = 3
	goto ag
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
ak:
	cP = m.G31
	cQ = m.Env.PyObject_SetAttr(m, c, a5, cP)
	a = m.M
	a7 = cQ
	goto al
am:
	cR = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[93])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a9 == 0 {
		goto aq
	}
	cT = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	i = cT
ar:
	ba = 749
	if i == 0 {
		d = Y
		e = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
as:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	J = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483647), I)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto l
	}
	Z = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		be = Z
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto l
	}
	be = bd
at:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if J == 0 {
		d = I
		e = ba
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	cX = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[100])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bj == 0 {
		goto au
	}
	cZ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	j = cZ
av:
	bk = 750
	if j == 0 {
		d = I
		e = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
aw:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	K = m.Env.PyObject_VectorcallMethod(m, c2, b+64, int32(-2147483647), aa)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto m
	}
	ab = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		bo = ab
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn
ax:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if K == 0 {
		d = aa
		e = bk
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	c3 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[101])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if bt == 0 {
		goto ay
	}
	c5 = m.G31
	c6 = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, c5)
	a = m.M
	bu = c6
az:
	ac = 0
	if ac <= bu {
		goto aA
	}
	d = ac
	e = 751
	goto a
aq:
	cU = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	i = cU
	goto ar
au:
	c0 = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	j = c0
	goto av
ay:
	c7 = m.G31
	c8 = m.Env.PyObject_SetAttr(m, c, bs, c7)
	a = m.M
	bu = c8
	goto az
aA:
	c9 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[102])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bw == 0 {
		goto aB
	}
	db = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	f = db
aC:
	if f != 0 {
		goto aD
	}
	d = ac
	e = 752
	goto a
aB:
	dc = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	f = dc
	goto aC
aD:
	dd = m.G5
	if f == dd {
		goto g
	}
	de = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[102])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if by == 0 {
		goto aE
	}
	dg = m.G5
	dh = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, dg)
	a = m.M
	bz = dh
aF:
	if 0 <= bz {
		goto aG
	}
	d = f
	e = 754
	goto a
g:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ <= 1073741823 {
		goto aH
	}
	t = bI
	u = f
	goto h
aE:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, c, bx, di)
	a = m.M
	bz = dj
	goto aF
aG:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		ae = ad
		goto aI
	}
	bA = ad + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	ae = bA
aI:
	dk = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	dl = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[103])))
	if r == 0 {
		goto ai
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bB + 1
aJ:
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[104])))
	L = m.Env.PyObject_VectorcallMethod(m, dn, b+64, int32(-2147483647), r)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if L == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto g
aH:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	t = bK
	u = f
	goto h
aj:
	bL = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	bM = 747
	af = 0
	if bL == af {
		N = af
		O = l
		P = bM
		goto e
	}
	d = af
	e = bM
	goto a
}
func Fn9691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b8, b, d, s, J, K, aq, L, ar, N, as, O, at, P, b9 int32
	var ca, cb, cc, au, cd, ce, cf, cg, av, ch, ci, cj, Q, aw, ck, R int32
	var ax, cl, cm, ay, cn, co, az, cp, t, aA, u, aB, cq, aC, cr, aD int32
	var v, aE, cs, aF, ct, aG, w, aH, cu, aI, cv, aJ, x, aK, cw, aL int32
	var cx, aM, y, aN, cy, aO, cz, aP, z, aQ, cA, aR, cB, aS, A, aT int32
	var cC, aU, cD, aV, B, cE, S, cF, T, aW, U, aX, V, aY, W, aZ int32
	var cG, cH, a0, cI, cJ, cK, cL, a1, cM, cN, cO, X, a2, cP, Y, a3 int32
	var cQ, cR, a4, cS, cT, a5, cU, C, a6, Z, a7, cV, a8, cW, a9, aa int32
	var ba, cX, bb, cY, bc, ab, bd, cZ, be, c0, bf, ac, bg, c1, bh, c2 int32
	var bi, ad, bj, c3, bk, c4, bl, ae, bm, c5, bn, c6, bo, af, bp, c7 int32
	var bq, c8, br, o, c9, bs, bt, da, db, dc, e, f, g, h, i, j int32
	var k, l, bu, D, ag, ah, ai, aj, ak, al, am, bv, dd, bw, bx, E int32
	var de, df, by, bz, bA, bB, c, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, dg, p, dh, di, dj, dk, dl, F, bR, bS int32
	var q, bT, bU, bV, bW, bX, bY, r, an, G, bZ, b0, b1, b2, H, dm int32
	var dn, do, ao, I, b3, b4, b5, b6, b7 int32
	var n, dp, dq, dr, ds, dt, du, dv, dw int64
	_, _, _, _ = c9, dc, de, do
	ap = 0
	b8 = m.G0
	b = b8 - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ap
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	d = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ap {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 36430
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30796
	c9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	bs = o + 6360
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	if l2 < 2 {
		goto u
	}
	bt = 4
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, o+124823, b)
	a = m.M
c:
	ao = 0
w:
	I = *(*int32)(unsafe.Add(a, uint32(b+128+ao)))
	if I == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
d:
	b5 = ao + 4
	if b5 != 60 {
		ao = b5
		goto w
	}
	b6 = m.G1
	Fn9193(m, b6+36396, 1540, b6+967)
	a = m.M
	b7 = 0
x:
	m.G0 = b + 192
	return b7
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 36430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30796
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, H+124823, b+32)
	a = m.M
	goto c
a:
	bu = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[114])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	am = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[115])))
	if bv < 1 {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dd != 132 {
		goto m
	}
	bw = m.G1
	bx = bv + -1
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[115]))) = bx
	E = *(*int32)(unsafe.Add(a, uint32(bw+981428+bx<<2)+uint32(_consts[119])))
	base.MemoryFill(m, E, int32(0), int32(132))
	de = m.Env.PyObject_Init(m, E, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	c = E
y:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = am
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bC {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bC + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = al
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bD {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bD + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bG + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ag
	bI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bI {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bI + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = g
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bM + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = j
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bO + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = k
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bP + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ + 1
N:
	dg = m.G2
	p = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	F = Fn9518(m, dh, dg+5794, di, c, dj, dk, dl)
	a = m.M
	if F == 0 {
		q = c
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		r = F
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS == 0 {
		bX = F
		bY = c
		goto n
	}
	r = F
b:
	an = 0
O:
	G = *(*int32)(unsafe.Add(a, uint32(b+128+an)))
	if G == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	if b0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	b1 = an + 4
	if b1 != 60 {
		an = b1
		goto O
	}
	b7 = r
	goto x
g:
	switch l2 + -2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto P
	default:
		goto r
	}
h:
	P = 0
	b9 = m.G1
	ca = Fn9492(m, l3, l1+l2<<2, b+64, P, b+128, l2, J, b9+36430, P)
	a = m.M
	if ca < P {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cb != 0 {
		goto Q
	}
	cc = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < au {
		goto R
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = au + 1
R:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cf != 0 {
		goto S
	}
	cg = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < av {
		goto T
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = av + 1
T:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
S:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cj != 0 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
U:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck != 0 {
		goto W
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
W:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cl != 0 {
		goto Y
	}
	cm = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ay {
		goto Z
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = ay + 1
Z:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
Y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if az != 0 {
		u = az
		goto aa
	}
	cp = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[113])))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	u = t
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB != 0 {
		v = aB
		goto ac
	}
	cq = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aC {
		goto ad
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aC + 1
ad:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	v = aD
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aE != 0 {
		w = aE
		goto ae
	}
	cs = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aF {
		goto af
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aF + 1
af:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	w = aG
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aH != 0 {
		x = aH
		goto ag
	}
	cu = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aI {
		goto ah
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI + 1
ah:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	x = aJ
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aK != 0 {
		y = aK
		goto ai
	}
	cw = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aL {
		goto aj
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aL + 1
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	y = aM
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aN != 0 {
		z = aN
		goto ak
	}
	cy = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aO {
		goto al
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aO + 1
al:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aP
	z = aP
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aQ != 0 {
		A = aQ
		goto am
	}
	cA = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aR {
		goto an
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aR + 1
an:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	A = aS
am:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aT != 0 {
		B = aT
		goto ao
	}
	cC = m.G31
	aU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aU {
		goto ap
	}
	cD = m.G31
	*(*int32)(unsafe.Add(a, uint32(cD))) = aU + 1
ap:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	B = aV
ao:
	if 1 < uint32(l2) {
		e = w
		f = u
		g = v
		h = x
		i = y
		j = z
		k = A
		l = B
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cE == 0 {
		b2 = l2
		goto l
	}
	S = l2 + 1
	if S == 2 {
		e = w
		f = u
		g = v
		h = x
		i = y
		j = z
		k = A
		l = B
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+128+S<<2)))
	if cF == 0 {
		b2 = S
		goto l
	}
	e = w
	f = u
	g = v
	h = x
	i = y
	j = z
	k = A
	l = B
	goto a
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto h
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	goto i
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	goto j
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	goto k
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	cG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cG != 0 {
		goto aw
	}
	cH = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < a0 {
		goto ax
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = a0 + 1
ax:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cJ
aw:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cK != 0 {
		goto ay
	}
	cL = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < a1 {
		goto az
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = a1 + 1
az:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cN
ay:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cO != 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cP != 0 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cQ != 0 {
		goto aE
	}
	cR = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a4 {
		goto aF
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a4 + 1
aF:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cT
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a5 != 0 {
		Z = a5
		goto aG
	}
	cU = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[113])))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	Z = C
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a7 != 0 {
		aa = a7
		goto aI
	}
	cV = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a8 {
		goto aJ
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = a8 + 1
aJ:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	aa = a9
aI:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba != 0 {
		ab = ba
		goto aK
	}
	cX = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bb {
		goto aL
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = bb + 1
aL:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	ab = bc
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bd != 0 {
		ac = bd
		goto aM
	}
	cZ = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < be {
		goto aN
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = be + 1
aN:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	ac = bf
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bg != 0 {
		ad = bg
		goto aO
	}
	c1 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bh {
		goto aP
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bh + 1
aP:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	ad = bi
aO:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bj != 0 {
		ae = bj
		goto aQ
	}
	c3 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bk {
		goto aR
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bk + 1
aR:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	ae = bl
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bm != 0 {
		af = bm
		goto aS
	}
	c5 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bn {
		goto aT
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bn + 1
aT:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bo
	af = bo
aS:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bp != 0 {
		e = ab
		f = Z
		g = aa
		h = ac
		i = ad
		j = ae
		k = af
		l = bp
		goto a
	}
	c7 = m.G31
	bq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bq {
		goto aU
	}
	c8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(c8))) = bq + 1
aU:
	br = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	e = ab
	f = Z
	g = aa
	h = ac
	i = ad
	j = ae
	k = af
	l = br
	goto a
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto o
P:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto p
s:
	bs = o + 7330
	goto t
u:
	bt = 2
	goto v
n:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	r = bX
	goto b
e:
	bT = m.G1
	Fn9193(m, bT+36396, 1540, bT+967)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		r = 0
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	bW = 0
	if bV != 0 {
		r = bW
		goto b
	}
	bX = bW
	bY = q
	goto n
m:
	df = *(*int32)(unsafe.Add(a, uint32(D)+152))
	by = m.T0[df].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if by != 0 {
		c = by
		goto y
	}
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		q = bz
		goto e
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	q = bB
	goto e
}
func Fn11218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cr, b, cs, ag, ah, ay, ct, cu, r, P, cv, cw, cx, Q, az int32
	var j, ai, cy, aA, cz, aB, cA, R, cB, cC, cD, aC, aD, cE, c, cF int32
	var S, cG, aE, aF, aG, aH, F, cH, aj, s, cI, aI, ak, aJ, al, aK int32
	var cJ, t, d, e, aL, aM, cK, cL, D, aN, aO, cM, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, G, cN, aY, cO, am, an, u, k, cP, aZ, cQ int32
	var cR, cS, cT, cU, ao, cV, a0, ap, a1, cW, a2, aq, a3, cX, cY, ar int32
	var a4, a5, cZ, a6, c0, c1, f, c2, a7, c3, c4, c5, c6, c7, a8, a9 int32
	var ba, bb, bc, bd, c8, as, c9, H, be, bf, da, db, dc, dd, de, bg int32
	var g, df, bh, dg, bi, dh, di, h, dj, bj, bk, bl, bm, dk, dl, at int32
	var au, bn, bo, bp, bq, E, v, br, bs, dm, bt, dn, w, bu, T, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, do, bE, bF, bG, U, bH, bI, V int32
	var bJ, bK, W, bL, bM, bN, X, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var av, I, J, bX, bY, bZ, b0, b1, x, y, z, A, B, C, b2, Y int32
	var b3, b4, b5, b6, b7, b8, Z, b9, ca, l, n, o, K, L, p, aa int32
	var cb, cc, ab, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, dp, ac, dq int32
	var aw, ad, ae, cn, q, i, af, co, cp, cq, N, O int32
	var dr int64
	_, _ = cx, cD
	ax = 0
	cr = m.G0
	b = cr - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cs = m.G1
	dr = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	if l3 == ax {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto a
	}
	if ag == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 67270
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 125401
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, R+124823, b)
	a = m.M
a:
	cq = m.G1
	Fn11032(m, cq+67175, 142, cq+933)
	a = m.M
	N = 0
	O = b
d:
	m.G0 = O + 80
	return N
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	cF = m.G1
	if c != 0 {
		goto W
	}
	S = 0
	l = S
	n = S
	o = S
	K = cF + 933
	L = 148
	p = S
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	dp = m.G1
	Fn11032(m, dp+67175, L, K)
	a = m.M
	ac = 0
F:
	if c == 0 {
		q = ac
		i = b
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = dq
	ad = ac
	ae = b
X:
	if 1073741823 < aw {
		q = ad
		i = ae
		goto f
	}
	cn = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		q = ad
		i = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = ad
	i = ae
f:
	af = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if af == 0 {
		N = q
		O = i
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		N = q
		O = i
		goto d
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		N = q
		O = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	N = q
	O = i
	goto d
Y:
	cE = m.Env.PyObject_GetAttr(m, j, aA)
	a = m.M
	c = cE
	goto E
Z:
	if r == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
p:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	cy = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[121])))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aB == ai {
		goto Y
	}
	cA = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, j, aA)
	a = m.M
	c = cA
	goto E
C:
	if l2 != 1 {
		goto V
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	j = Q
	goto p
D:
	ct = m.G1
	cu = Fn11199(m, l3, l1+l2<<2, b+56, b+52, l2, ag, ct+67270)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cu < 0 {
		goto Z
	}
	if l2 != 0 {
		j = r
		goto p
	}
	if r != 0 {
		j = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 67270
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 125401
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, P+124823, b+32)
	a = m.M
	goto a
U:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto D
W:
	cG = m.G5
	if c != cG {
		goto ac
	}
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		q = aE
		i = b
		goto f
	}
	aG = m.G5
	aH = aF + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aw = aH
	ad = aG
	ae = b
	goto X
ac:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aj = cH
ad:
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	if s == 0 {
		goto ae
	}
	cI = m.G5
	if s != cI {
		goto af
	}
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aI != 0 {
		aj = aI
		goto ad
	}
	ak = 0
	t = ak
	d = ak
	e = ak
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ah:
	aM = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cM = m.G1
	if D == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto H
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if d == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if e == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW == 0 {
		goto I
	}
b:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		ac = bU
		goto F
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	ac = bW
	goto F
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
aj:
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
ak:
	cJ = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	d = al
	e = cJ
	goto ag
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = t
	if Y == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		l = x
		n = y
		o = z
		K = A
		L = B
		p = C
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		l = x
		n = y
		o = z
		K = A
		L = B
		p = C
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		l = x
		n = y
		o = z
		K = A
		L = B
		p = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	l = x
	n = y
	o = z
	K = A
	L = B
	p = C
	goto e
J:
	b1 = 0
	x = b1
	y = b1
	z = bX
	A = bY
	B = bZ
	C = b0
	goto g
c:
	bX = 0
	bY = I
	bZ = J
	b0 = G
	goto J
K:
	av = 0
	x = av
	y = av
	z = av
	A = an
	B = am
	C = G
	goto g
I:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
ai:
	aX = 153
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	cN = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(F)+88))
	cO = m.G67
	if aY == 0 {
		I = cN + 933
		J = aX
		goto c
	}
	if D != 0 {
		goto al
	}
	am = 153
am:
	if D != 0 {
		goto an
	}
	an = cM + 933
ao:
	u = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	if u == k {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if aZ&67108864 == 0 {
		goto ap
	}
	cQ = Fn11051(m, u, k)
	a = m.M
	ar = cQ
L:
	if ar == 0 {
		goto K
	}
v:
	a4 = m.G1
	Fn11032(m, a4+67175, am, an)
	a = m.M
	Fn11033(m, F, b+76, b+72, b+68)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[124])))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a6 == 0 {
		goto aq
	}
	c0 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, j, a5)
	a = m.M
	f = c0
ar:
	c2 = m.G1
	a7 = 155
	if f != 0 {
		goto as
	}
	I = c2 + 933
	J = a7
	goto c
al:
	am = 0
	goto am
an:
	an = 0
	goto ao
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	if -1 < cS {
		goto h
	}
	if -1 < aZ {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cT&1073741824 == 0 {
		goto h
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cU&64 == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ao == 0 {
		goto at
	}
	cV = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if 1 <= a0 {
		goto au
	}
	I = cV + 933
	J = aX
	goto c
h:
	cY = m.Env.PyErr_GivenExceptionMatches(m, u, k)
	a = m.M
	ar = cY
	goto L
at:
	aq = u
av:
	if aq == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if a3 != k {
		aq = a3
		goto av
	}
	goto v
au:
	ap = ao + 16
	a1 = a0
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cW == k {
		goto v
	}
	a2 = a1 + -1
	if a2 != 0 {
		ap = ap + 4
		a1 = a2
		goto ax
	}
	goto K
aw:
	cX = m.G14
	ar = base.B2i32(k == cX)
	goto L
aq:
	c1 = m.Env.PyObject_GetAttr(m, j, a5)
	a = m.M
	f = c1
	goto ar
as:
	c3 = m.G31
	if f == c3 {
		goto M
	}
	c4 = m.G30
	if f == c4 {
		goto M
	}
	c5 = m.G5
	if f != c5 {
		goto ay
	}
M:
	c6 = m.G31
	ba = base.B2i32(f == c6)
az:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if ba == 0 {
		goto i
	}
	bd = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[125])))
	as = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[126])))
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c8, as, c9)
	a = m.M
	if H == 0 {
		goto aA
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		g = H
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
	g = H
O:
	df = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[127])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bi == 0 {
		goto aB
	}
	dh = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	h = dh
aC:
	dj = m.G1
	bj = 156
	if h != 0 {
		goto aD
	}
	bk = 0
	x = g
	y = bk
	z = bk
	A = dj + 933
	B = bj
	C = G
	goto g
ay:
	c7 = m.G1
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a8 <= a9 {
		ba = a9
		goto az
	}
	bX = a8
	bY = c7 + 933
	bZ = a7
	b0 = f
	goto J
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(F)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = t
	if X == 0 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto A
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if e == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto b
	}
	goto I
aA:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto P
	}
	da = m.G1
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bf, dc)
	a = m.M
	if dd != 0 {
		goto aE
	}
	I = da + 933
	J = 156
	goto c
P:
	de = m.G1
	bg = Fn11053(m, as)
	a = m.M
	if bg != 0 {
		g = bg
		goto O
	}
	I = de + 933
	J = 156
	goto c
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aB:
	di = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	h = di
	goto aC
aD:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto Q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G43
	if dk == dl {
		goto aF
	}
	E = h
	v = 0
	br = b + 60
	bs = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	dm = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	bt = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dn
	w = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[129])))
	if w == 0 {
		bC = E
		bD = v
		goto aH
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bu + 1
aI:
	T = m.Env.PyObject_Vectorcall(m, E, br, bs, w)
	a = m.M
	if v == 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto S
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if T != 0 {
		goto aJ
	}
	bB = 0
	bC = bB
	bD = bB
aH:
	do = m.G1
	bE = 0
	x = bE
	y = bC
	z = bD
	A = do + 933
	B = bj
	C = bE
	goto g
aF:
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bo + 1
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	E = at
	v = au
	br = b + 56
	bs = 2
	goto aG
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto i
}
func Fn11490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b5, b, aB, b6, P, aC, ac, aD, ad, aE, b7, b8, ae, aF, af, aG int32
	var Q, b9, ca, cb, cc, cd, aH, ag, ah, aI, ce, aJ, aK, ai, z, A int32
	var cf, cg, ch, ci, aL, c, aM, f, h, aN, cj, ck, aO, cl, aP, cm int32
	var aQ, cn, co, d, C, cp, aR, cq, cr, cs, ct, aS, cu, D, aj, aT int32
	var ak, aU, aV, aW, aX, E, al, aY, am, an, ao, cv, cw, ap, aZ, cx int32
	var aq, a0, cy, a1, a2, o, cz, cA, cB, cC, cD, R, a3, a4, cE, cF int32
	var cG, a5, cH, cI, a6, cJ, cK, cL, cM, cN, a7, cO, cP, cQ, cR, p int32
	var cS, cT, cU, cV, cW, S, a8, a9, q, cX, cY, F, ba, T, g, bb int32
	var bc, cZ, bd, c0, be, c1, c2, ar, bf, bg, e, c3, bh, c4, bi, c5 int32
	var c6, s, bj, bk, bl, n, c7, as, bm, c8, G, at, bn, au, bo, bp int32
	var bq, br, H, bs, av, aw, ax, c9, da, ay, bt, db, dc, dd, de, az int32
	var df, dg, I, bu, U, J, bv, bw, dh, t, di, bx, dj, by, dk, dl int32
	var bz, bA, bB, dm, bC, dn, bD, do, dp, u, r, bE, bF, dq, bG, dr int32
	var bH, ds, dt, bI, V, bJ, du, bK, dv, bL, dw, dx, aA, bM, bN, v int32
	var w, x, bO, bP, bQ, bR, bS, i, j, k, l, bT, y, W, K, bU int32
	var bV, X, bW, bX, Y, bY, bZ, L, Z, dy, dz, dA, aa, b0, b1, ab int32
	var b2, b3, b4, N, O int32
	var dB int64
	var dC, dD, B float64
	_, _ = cb, dA
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aB = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	dB = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == 0 {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto h
	}
	if P == 0 {
		goto t
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto u
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 41625
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 30796
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, Q+124823, b)
	a = m.M
i:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	b4 = m.G1
	Fn11358(m, b4+41596, 429, b4+2301)
	a = m.M
	N = b
	O = 0
j:
	m.G0 = N + 80
	return O
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 41625
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30796
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, Z+124823, b+32)
	a = m.M
	goto h
N:
	L = z + 2
	goto f
O:
	L = z + 3
	goto f
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
P:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = 0
	aN = 431
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[132])))
	aO = Fn11472(m, c, ck)
	a = m.M
	if aO < h {
		i = aN
		j = b
		k = c
		l = h
		goto b
	}
	if aO != 0 {
		goto Q
	}
	cl = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[133])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aQ == 0 {
		goto R
	}
	cn = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, f, aP)
	a = m.M
	d = cn
S:
	if d == 0 {
		i = aN
		j = b
		k = c
		l = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G35
	if C != cp {
		goto T
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G35
	if aR != cq {
		goto U
	}
	dC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(dC, dD) == 0 {
		goto c
	}
	g = 1
a:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if g == 0 {
		e = c
		goto w
	}
Q:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[133])))
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto V
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, f, bd)
	a = m.M
	ar = c1
W:
	if ar != 0 {
		goto X
	}
	i = 432
	j = b
	k = c
	l = h
b:
	bT = m.G1
	Fn11358(m, bT+41596, i, bT+2301)
	a = m.M
	y = j
	W = k
	K = l
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto x
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	X = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if X == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(y)+76))
	if Y == 0 {
		N = y
		O = K
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		N = y
		O = K
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		N = y
		O = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	N = y
	O = K
	goto j
y:
	aH = (2 - l2) & 3
	if aH == 0 {
		ai = l2
		goto Z
	}
	ag = l2
	ah = b + 72 + l2<<2
	aI = aH
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ce == 0 {
		L = ag
		goto f
	}
	aJ = ag + 1
	aK = aI + -1
	if aK != 0 {
		ag = aJ
		ah = ah + 4
		aI = aK
		goto aa
	}
	ai = aJ
Z:
	if uint32(l2+1) < 3 {
		goto k
	}
	z = ai
	A = b + 72 + ai<<2
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if cf == 0 {
		L = z
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cg != 0 {
		goto ac
	}
	L = z + 1
	goto f
K:
	cc = m.G1
	cd = Fn11429(m, l3, aC, b+56, b+72, l2, P, cc+41625)
	a = m.M
	if cd < 0 {
		goto h
	}
	goto y
t:
	if l2 != 2 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	goto k
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	b7 = m.G1
	b8 = Fn11429(m, l3, aC, b+56, b+72, l2, P, b7+41625)
	a = m.M
	if b8 < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto y
L:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto u
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ch == 0 {
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if ci == 0 {
		goto O
	}
	aL = z + 4
	if aL != 2 {
		z = aL
		A = A + 16
		goto ab
	}
	goto k
z:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	i = bQ
	j = b
	k = bS
	l = h
	goto b
g:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		i = v
		j = b
		k = x
		l = h
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		i = v
		j = b
		k = x
		l = h
		goto b
	}
	bQ = v
	bR = w
	bS = x
	goto z
w:
	c3 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[134])))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bi == 0 {
		goto ah
	}
	c5 = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, f, bh)
	a = m.M
	s = c5
ai:
	if s != 0 {
		goto aj
	}
	i = 433
	j = b
	k = e
	l = h
	goto b
R:
	co = m.Env.PyObject_GetAttr(m, f, aP)
	a = m.M
	d = co
	goto S
l:
	g = base.B2i32(0 < T)
	goto a
r:
	if F == 0 {
		g = al
		goto a
	}
	if D&2 != 0 {
		goto ak
	}
	ba = F
al:
	T = ba
	goto l
c:
	g = 0
	goto a
m:
	v = 431
	w = d
	x = c
	goto g
am:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = cX - cY
	goto r
d:
	if q < 0 {
		goto m
	}
	g = q
	goto a
e:
	p = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if p == 0 {
		goto m
	}
	cS = m.G31
	if p == cS {
		goto A
	}
	cT = m.G30
	if p == cT {
		goto A
	}
	cU = m.G5
	if p != cU {
		goto an
	}
A:
	cV = m.G31
	S = base.B2i32(p == cV)
ao:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		q = S
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		q = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = S
	goto d
T:
	ct = m.G36
	if C != ct {
		goto ap
	}
	if c == d {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = m.G36
	if aS != cu {
		goto aq
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D != aj {
		goto ar
	}
	E = int32(uint32(D) >> 3)
as:
	al = 0
	if E == al {
		g = al
		goto a
	}
	if E == 1 {
		goto am
	}
	aY = E<<2 + 8
	am = E
	an = c + aY
	ao = d + aY
at:
	cv = *(*int32)(unsafe.Add(a, uint32(an)))
	cw = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = cv - cw
	if uint32(am) < 2 {
		F = ap
		goto r
	}
	aZ = -4
	if ap == 0 {
		am = am + -1
		an = an + aZ
		ao = ao + aZ
		goto at
	}
	F = ap
	goto r
U:
	cr = m.G36
	if aR != cr {
		goto e
	}
	cs = Fn11491(m, c, d)
	a = m.M
	q = cs
	goto d
ap:
	cE = m.G17
	if C != cE {
		goto au
	}
	if c == d {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cG = m.G17
	if cF != cG {
		goto e
	}
	a5 = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if a5 != -1 {
		goto av
	}
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH != 0 {
		goto m
	}
av:
	g = base.B2i32(0 < a5)
	goto a
aq:
	cx = m.G35
	if aS != cx {
		goto e
	}
	B = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aq) {
		goto aw
	}
	a0 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(B, base.F64_convert_i32_s(cy*(a0-aq&3))) != 0 {
		g = a0
		goto a
	}
	goto c
ar:
	aT = 3
	ak = D & aT
	aU = aj & aT
	if !(uint32(ak) <= uint32(aU)) {
		T = -1
		goto l
	}
	if !(uint32(aU) <= uint32(ak)) {
		T = 1
		goto l
	}
	aV = 3
	aW = int32(uint32(D) >> (uint(aV) % 32))
	aX = (aW - int32(uint32(aj)>>(uint(aV)%32))) * (1 - ak)
	if aX != 0 {
		T = aX
		goto l
	}
	E = aW
	goto as
aw:
	if uint64(base.I64_reinterpret_f64(B)<<1) < 18437736874454810624 {
		goto ax
	}
	if base.F64_lt(B, float64(0)) == 0 {
		goto c
	}
	g = 1
	goto a
ax:
	a1 = aq & 3
	if base.F64_ge(B, float64(0)) == 0 {
		goto ay
	}
	a2 = 1
	if uint32(a2) < uint32(a1) {
		goto c
	}
	if base.F64_lt(B, float64(1.073741824e+09)) != 0 {
		g = a2
		goto a
	}
az:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if o == 0 {
		goto m
	}
	cz = m.G31
	if o == cz {
		goto B
	}
	cA = m.G30
	if o == cA {
		goto B
	}
	cB = m.G5
	if o != cB {
		goto aA
	}
B:
	cC = m.G31
	R = base.B2i32(o == cC)
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		q = R
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		q = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = R
	goto d
ay:
	if a1 == 0 {
		g = 1
		goto a
	}
	if base.F64_gt(B, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto az
aA:
	cD = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	R = cD
	goto aB
au:
	cI = m.G37
	if C != cI {
		goto aC
	}
	if c == d {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G37
	if a6 != cJ {
		goto aD
	}
	cK = Fn11492(m, c, d)
	a = m.M
	g = cK
	goto a
aC:
	cN = m.G38
	if C != cN {
		goto e
	}
	if c == d {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G38
	if a7 != cO {
		goto aE
	}
	cP = Fn11494(m, c, d)
	a = m.M
	g = cP
	goto a
aD:
	cL = m.G38
	if a6 != cL {
		goto e
	}
	cM = Fn11493(m, c, d)
	a = m.M
	g = cM
	goto a
aE:
	cQ = m.G37
	if a7 != cQ {
		goto e
	}
	cR = Fn11495(m, c, d)
	a = m.M
	g = cR
	goto a
an:
	cW = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	S = cW
	goto ao
ak:
	ba = 0 - F
	goto al
V:
	c2 = m.Env.PyObject_GetAttr(m, f, bd)
	a = m.M
	ar = c2
	goto W
X:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	e = ar
	goto w
ah:
	c6 = m.Env.PyObject_GetAttr(m, f, bh)
	a = m.M
	s = c6
	goto ai
aj:
	bj = m.Env.PyObject_Size(m, s)
	a = m.M
	if bj == -1 {
		v = 433
		w = s
		x = e
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto D
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	n = m.Env.PyLong_FromSsize_t(m, bj)
	a = m.M
	if n == 0 {
		i = 433
		j = b
		k = e
		l = h
		goto b
	}
	c7 = m.G5
	if n == c7 {
		goto E
	}
	as = 0
	if n == e {
		J = as
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c8 = m.G36
	if bm != c8 {
		goto aF
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != at {
		goto aG
	}
	H = int32(uint32(G) >> 3)
aH:
	if H == 0 {
		J = as
		goto n
	}
	if H == 1 {
		goto aI
	}
	bs = H<<2 + 8
	av = H
	aw = n + bs
	ax = e + bs
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	da = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = c9 - da
	if uint32(av) < 2 {
		I = ay
		goto F
	}
	bt = -4
	if ay == 0 {
		av = av + -1
		aw = aw + bt
		ax = ax + bt
		goto aJ
	}
	I = ay
F:
	if I == 0 {
		J = as
		goto n
	}
	if G&2 != 0 {
		goto aK
	}
	bu = I
aL:
	U = bu
s:
	J = int32(uint32(U) >> 31)
n:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dh = m.G38
	t = Fn11369(m, dh, b+60, -2147483647)
	a = m.M
	if t != 0 {
		goto aM
	}
	i = 434
	j = b
	k = e
	l = h
	goto b
aI:
	df = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = df - dg
	goto F
H:
	if 0 <= az {
		J = az
		goto n
	}
	v = 433
	w = n
	x = e
	goto g
E:
	dd = m.Env.PyObject_RichCompare(m, n, e, int32(0))
	a = m.M
	de = Fn11438(m, dd)
	a = m.M
	az = de
	goto H
aF:
	db = m.G35
	if bm != db {
		goto E
	}
	dc = Fn11496(m, n, e)
	a = m.M
	az = dc
	goto H
aG:
	bn = 3
	au = G & bn
	bo = at & bn
	if !(uint32(au) <= uint32(bo)) {
		U = -1
		goto s
	}
	if !(uint32(bo) <= uint32(au)) {
		U = 1
		goto s
	}
	bp = 3
	bq = int32(uint32(G) >> (uint(bp) % 32))
	br = (bq - int32(uint32(at)>>(uint(bp)%32))) * (1 - au)
	if br != 0 {
		U = br
		goto s
	}
	H = bq
	goto aH
aK:
	bu = 0 - I
	goto aL
aN:
	if V <= 1073741823 {
		goto aO
	}
	i = 435
	j = b
	k = e
	l = h
	goto b
o:
	du = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[135])))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bL == 0 {
		goto aP
	}
	dw = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, f, bK)
	a = m.M
	aA = dw
aQ:
	if aA == 0 {
		goto aR
	}
	y = b
	W = e
	K = aA
	goto Y
aM:
	di = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[134])))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if by == 0 {
		goto aS
	}
	dk = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, f, bx, t)
	a = m.M
	bz = dk
aT:
	if 0 <= bz {
		goto aU
	}
	v = 434
	w = t
	x = e
	goto g
aS:
	dl = m.Env.PyObject_SetAttr(m, f, bx, t)
	a = m.M
	bz = dl
	goto aT
aU:
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	dm = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[134])))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bD == 0 {
		goto aV
	}
	do = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, f, bC)
	a = m.M
	u = do
aW:
	if u != 0 {
		goto aX
	}
	i = 435
	j = b
	k = e
	l = h
	goto b
aV:
	dp = m.Env.PyObject_GetAttr(m, f, bC)
	a = m.M
	u = dp
	goto aW
aX:
	r = m.Env.PyMemoryView_FromObject(m, u)
	a = m.M
	if r == 0 {
		v = 435
		w = u
		x = e
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto J
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dq = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[135])))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bH == 0 {
		goto aY
	}
	ds = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, f, bG, r)
	a = m.M
	bI = ds
aZ:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if bI < 0 {
		goto aN
	}
	if 1073741823 < V {
		goto o
	}
	bJ = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto o
aY:
	dt = m.Env.PyObject_SetAttr(m, f, bG, r)
	a = m.M
	bI = dt
	goto aZ
aP:
	dx = m.Env.PyObject_GetAttr(m, f, bK)
	a = m.M
	aA = dx
	goto aQ
aR:
	i = 436
	j = b
	k = e
	l = h
	goto b
aO:
	bM = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	bN = 435
	if bM != 0 {
		i = bN
		j = b
		k = e
		l = h
		goto b
	}
	bQ = bN
	bR = r
	bS = e
	goto z
}
func Fn11508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bZ, b, b0, R, S, aa, b1, b2, l, G, b3, b4, b5, H, ab int32
	var c, b6, ac, b7, ad, b8, I, b9, ca, cb, ae, af, cc, f, ag, ah int32
	var ai, cd, ce, h, aj, T, ak, al, am, cf, cg, ch, ci, an, ao, ap int32
	var aq, ar, cj, U, ck, w, as, at, cl, cm, cn, au, co, av, cp, aw int32
	var cq, cr, cs, ct, ax, i, cu, ay, cv, az, cw, cx, j, aA, aB, aC int32
	var cy, cz, V, W, aD, aE, aF, aG, s, x, aH, aI, cA, cB, J, aJ int32
	var aK, aL, aM, aN, aO, cC, aP, cD, aQ, cE, cF, g, aR, aS, aT, cG int32
	var cH, n, aU, X, aV, aW, aX, cI, aY, cJ, aZ, cK, cL, a0, a1, a2 int32
	var a3, a4, cM, Y, cN, y, a5, a6, cO, cP, cQ, a7, k, cR, a8, cS int32
	var a9, cT, cU, t, ba, bb, cV, cW, K, bc, bd, be, bf, bg, bh, cX int32
	var bi, cY, bj, cZ, c0, e, bk, c1, bl, c2, bm, c3, c4, o, c5, bn int32
	var c6, bo, c7, c8, u, c9, da, p, bp, bq, br, bs, bt, bu, bv, bw int32
	var db, bx, dc, by, dd, de, bz, bA, bB, bC, bD, df, dg, L, bE, bF int32
	var bG, bH, bI, bJ, bK, z, N, O, P, bL, bM, A, B, C, bN, bO int32
	var q, r, bP, bQ, D, E, bR, bS, bT, bU, d, bV, v, Q, bW, bX int32
	var bY, F int32
	var dh int64
	_, _ = b5, cb
	Z = 0
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	b0 = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	if l3 == Z {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 83001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 125401
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, I+124823, b)
	a = m.M
b:
	bY = m.G1
	Fn11358(m, bY+82972, 536, bY+2301)
	a = m.M
	F = 0
c:
	m.G0 = b + 80
	return F
m:
	ag = 537
	if f == 0 {
		d = ag
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
P:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	h = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto e
	}
	T = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		al = T
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto e
	}
	al = ak
Q:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if h == 0 {
		d = ag
		goto a
	}
	cf = m.G31
	if h == cf {
		goto n
	}
	cg = m.G30
	if h == cg {
		goto n
	}
	ch = m.G5
	if h != ch {
		goto R
	}
n:
	ci = m.G31
	ao = base.B2i32(h == ci)
S:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if ao == 0 {
		goto T
	}
	ar = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[139])))
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[140])))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cj, U, ck)
	a = m.M
	if w == 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		i = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	i = w
p:
	cu = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[141])))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if az == 0 {
		goto V
	}
	cw = m.T0[az].(func(*base.Module, int32, int32) int32)(m, i, ay)
	a = m.M
	j = cw
W:
	if j != 0 {
		goto X
	}
	aA = 0
	z = i
	N = aA
	O = aA
	P = 538
q:
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if O == 0 {
		q = N
		r = P
		goto f
	}
	A = N
	B = O
	C = P
s:
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bN {
		q = A
		r = C
		goto f
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bO
	if bO != 0 {
		q = A
		r = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	q = A
	r = C
f:
	if q == 0 {
		d = r
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		d = r
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ == 0 {
		bT = q
		bU = r
		goto t
	}
	d = r
a:
	bV = m.G1
	Fn11358(m, bV+82972, d, bV+2301)
	a = m.M
	v = 0
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		F = v
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		F = v
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		F = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = v
	goto c
Y:
	cc = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	f = cc
	goto m
Z:
	if l == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	b6 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[137])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if ad == 0 {
		goto Y
	}
	b8 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	f = b8
	goto m
k:
	if l2 != 1 {
		goto O
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	c = H
	goto g
l:
	b1 = m.G1
	b2 = Fn11429(m, l3, l1+l2<<2, b+64, b+60, l2, R, b1+83001)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b2 < 0 {
		goto Z
	}
	if l2 != 0 {
		c = l
		goto g
	}
	if l != 0 {
		c = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 83001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 125401
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, G+124823, b+32)
	a = m.M
	goto b
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aa {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aa + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto l
t:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	d = bU
	goto a
h:
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		d = E
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bS
	if bS != 0 {
		d = E
		goto a
	}
	bT = D
	bU = E
	goto t
R:
	an = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= an {
		ao = an
		goto S
	}
	D = h
	E = 537
	goto h
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ac:
	a4 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[139])))
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[142])))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cM, Y, cN)
	a = m.M
	if y == 0 {
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		k = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
	k = y
v:
	cR = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[143])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a9 == 0 {
		goto ae
	}
	cT = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, k, a8)
	a = m.M
	t = cT
af:
	if t != 0 {
		goto ag
	}
	A = k
	B = c
	C = 543
	goto s
T:
	co = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[144])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aw == 0 {
		goto ah
	}
	cq = m.G5
	cr = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, cq)
	a = m.M
	ax = cr
ai:
	if 0 <= ax {
		goto d
	}
	d = 541
	goto a
U:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	cl = m.G11
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, at, cm)
	a = m.M
	if cn != 0 {
		goto aj
	}
	d = 538
	goto a
w:
	au = Fn11374(m, U)
	a = m.M
	if au != 0 {
		i = au
		goto p
	}
	d = 538
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ah:
	cs = m.G5
	ct = m.Env.PyObject_SetAttr(m, c, av, cs)
	a = m.M
	ax = ct
	goto ai
V:
	cx = m.Env.PyObject_GetAttr(m, i, ay)
	a = m.M
	j = cx
	goto W
X:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cz = m.G43
	if cy == cz {
		goto ak
	}
	s = 0
	x = j
	aH = b + 68
	aI = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	J = Fn11369(m, x, aH, aI)
	a = m.M
	if s == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if J != 0 {
		goto am
	}
	d = 538
	goto a
ak:
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
an:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	s = W
	x = V
	aH = b + 64
	aI = 3
	goto al
am:
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
A:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[137])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto ap
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	g = cE
aq:
	aR = 539
	if g == 0 {
		d = aR
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + 1
ar:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	n = m.Env.PyObject_VectorcallMethod(m, cH, b+64, int32(-2147483647), aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto j
	}
	X = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		aW = X
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV
as:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if n == 0 {
		d = aR
		goto a
	}
	cI = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[144])))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)+76))
	if aZ == 0 {
		goto at
	}
	cK = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, n)
	a = m.M
	a0 = cK
au:
	if 0 <= a0 {
		goto av
	}
	D = n
	E = 539
	goto h
ap:
	cF = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	g = cF
	goto aq
at:
	cL = m.Env.PyObject_SetAttr(m, c, aY, n)
	a = m.M
	a0 = cL
	goto au
av:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
B:
	A = 0
	B = c
	C = 543
	goto s
ad:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aw
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, a6, cP)
	a = m.M
	if cQ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a7 = Fn11374(m, Y)
	a = m.M
	if a7 == 0 {
		goto B
	}
	k = a7
	goto v
ae:
	cU = m.Env.PyObject_GetAttr(m, k, a8)
	a = m.M
	t = cU
	goto af
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	if K == 0 {
		d = 543
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	cX = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[137])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bj == 0 {
		goto ax
	}
	cZ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	e = cZ
ay:
	if e != 0 {
		goto az
	}
	d = 547
	goto a
ax:
	c0 = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	e = c0
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
aA:
	c1 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[148])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bm == 0 {
		goto aB
	}
	c3 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	o = c3
aC:
	if o != 0 {
		goto aD
	}
	z = e
	N = 0
	O = e
	P = 547
	goto q
aB:
	c4 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	o = c4
	goto aC
aD:
	c5 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[149])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bo == 0 {
		goto aE
	}
	c7 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	u = c7
aF:
	if u != 0 {
		goto aG
	}
	z = e
	N = o
	O = e
	P = 548
	goto q
aE:
	c8 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	u = c8
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	p = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483645), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if p == 0 {
		d = 547
		goto a
	}
	db = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[151])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if by == 0 {
		goto aH
	}
	dd = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, p)
	a = m.M
	bz = dd
aI:
	if 0 <= bz {
		goto aJ
	}
	D = p
	E = 546
	goto h
aH:
	de = m.Env.PyObject_SetAttr(m, c, bx, p)
	a = m.M
	bz = de
	goto aI
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aK:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if L == 0 {
		d = 550
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		v = bI
		goto u
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	v = bK
	goto u
}
func Fn11891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b8, c, b9, d, ca, al, cb, cc, cd, ce, am, U, cf, an, cg, ch int32
	var e, ci, cj, ck, cl, ao, ap, aq, ar, G, cm, x, H, cn, co, cp int32
	var as, h, at, cq, cr, cs, au, y, I, av, aw, ct, cu, z, ax, ay int32
	var J, V, az, aA, cv, aB, cw, aC, cx, cy, p, aD, aE, cz, aF, cA int32
	var W, cB, A, aG, aH, cC, cD, cE, aI, aJ, i, cF, aK, cG, aL, cH int32
	var cI, j, aM, aN, cJ, cK, X, Y, aO, aP, aQ, aR, q, aS, B, aT int32
	var Z, n, aU, aV, aW, aX, cL, aY, aa, cM, aZ, cN, cO, a0, a1, a2 int32
	var a3, cP, ab, cQ, C, a4, a5, cR, cS, cT, a6, k, cU, a7, cV, a8 int32
	var cW, cX, g, a9, ba, cY, bb, ac, cZ, bc, c0, c1, r, c2, c3, ad int32
	var ae, bd, be, bf, bg, D, bh, s, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, c4, bq, af, c5, br, c6, c7, bs, bt, bu, c8, bv, ag, c9, bw int32
	var da, db, t, bx, by, dc, K, dd, bz, L, de, df, dg, bA, l, bB int32
	var dh, di, dj, bC, E, bD, bE, bF, dk, dl, F, bG, bH, N, ah, bI int32
	var bJ, dm, bK, dn, bL, do, dp, dq, dr, bM, ds, bN, ai, dt, bO, du int32
	var dv, f, dw, dx, dy, dz, bP, bQ, bR, bS, u, bT, bU, dA, dB, O int32
	var bV, bW, bX, bY, aj, bZ, dC, P, Q, b0, b1, R, S, b2, b3, v int32
	var w, b4, b5, b, ak, dD, b6, T, b7 int32
	b8 = m.G0
	c = b8 - 32
	m.G0 = c
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b9 != 0 {
		b7 = 0
		goto F
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ca = m.G5
	if l2 == ca {
		goto G
	}
	al = 56
	if l2 == 0 {
		b = al
		goto a
	}
	cb = m.G1
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.Env.PyErr_SetString(m, cd, cb+79133)
	a = m.M
	b = al
a:
	ak = 0
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dD == ak {
		T = ak
		goto e
	}
	b6 = m.G1
	Fn11894(m)
	a = m.M
	Fn11780(m, b6+110382, b, b6+1262)
	a = m.M
	T = ak
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11790(m, l0)
	a = m.M
	b7 = T
F:
	m.G0 = c + 32
	return b7
G:
	ce = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[153])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if an == 0 {
		goto H
	}
	cg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, U, am)
	a = m.M
	e = cg
I:
	if e != 0 {
		goto J
	}
	b = 57
	goto a
H:
	ch = m.Env.PyObject_GetAttr(m, U, am)
	a = m.M
	e = ch
	goto I
J:
	ci = m.G31
	if e == ci {
		goto i
	}
	cj = m.G30
	if e == cj {
		goto i
	}
	ck = m.G5
	if e != ck {
		goto K
	}
i:
	cl = m.G31
	ap = base.B2i32(e == cl)
L:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap == 0 {
		goto M
	}
	cm = m.G1
	x = 59
	H = m.Env.PyObject_Repr(m, G)
	a = m.M
	if H == 0 {
		b = x
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[161])))
	co = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cp = m.G17
	if co == cp {
		h = H
		goto N
	}
	as = Fn11893(m, H, cn)
	a = m.M
	if as == 0 {
		b = x
		goto a
	}
	h = as
N:
	at = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = Fn11889(m, c+20, 3, cs+35, au<<25>>31+int32(uint32(au)>>2)&7)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto O
	}
	if 1073741823 < I {
		goto k
	}
	av = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	ct = m.G6
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	z = Fn11806(m, cu, c+16, -2147483647, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	J = 58
	if z == 0 {
		b = J
		goto a
	}
	V = 0
	Fn11812(m, z, V, V, V)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		b = J
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	b = J
	goto a
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		b = w
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		b = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = w
	goto a
K:
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto L
	}
	v = e
	w = 57
	goto b
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		b = S
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		b = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b = S
	goto a
c:
	a3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[155])))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[156])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ab, cQ)
	a = m.M
	if C == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		k = C
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a4 + 1
	k = C
n:
	cU = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[157])))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a8 == 0 {
		goto Q
	}
	cW = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	g = cW
R:
	if g != 0 {
		goto S
	}
	P = k
	Q = 62
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		b = Q
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = Q
	goto a
f:
	cF = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[164])))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aL == 0 {
		goto U
	}
	cH = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = cH
V:
	if j != 0 {
		goto W
	}
	R = i
	S = 61
	goto m
O:
	if 1073741823 < I {
		b = x
		goto a
	}
	aJ = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		b = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = x
	goto a
M:
	cv = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[154])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aC == 0 {
		goto X
	}
	cx = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, G, aB)
	a = m.M
	p = cx
Y:
	if p != 0 {
		goto Z
	}
	b = 60
	goto a
X:
	cy = m.Env.PyObject_GetAttr(m, G, aB)
	a = m.M
	p = cy
	goto Y
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	cz = m.G5
	if p != cz {
		goto c
	}
	aF = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[155])))
	W = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[165])))
	cB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, W, cB)
	a = m.M
	if A == 0 {
		goto aa
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		i = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	i = A
	goto f
aa:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto p
	}
	cC = m.G11
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aH, cD)
	a = m.M
	if cE != 0 {
		goto ab
	}
	b = 61
	goto a
p:
	aI = Fn11823(m, W)
	a = m.M
	if aI != 0 {
		i = aI
		goto f
	}
	b = 61
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
U:
	cI = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = cI
	goto V
W:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = m.G43
	if cJ == cK {
		goto ac
	}
	q = 0
	aS = c + 24
	B = j
	aT = -2147483648
ad:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	n = Fn11806(m, B, aS, aT, Z)
	a = m.M
	if q == Z {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if n != 0 {
		goto ae
	}
	b = 61
	goto a
ac:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	q = Y
	aS = c + 20
	B = X
	aT = 1
	goto ad
ae:
	cL = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[154])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if aZ == 0 {
		goto ah
	}
	cN = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aa, aY, n)
	a = m.M
	a0 = cN
ai:
	if 0 <= a0 {
		goto aj
	}
	v = n
	w = 61
	goto b
ah:
	cO = m.Env.PyObject_SetAttr(m, aa, aY, n)
	a = m.M
	a0 = cO
	goto ai
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
P:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto t
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cT != 0 {
		goto ak
	}
	b = 62
	goto a
t:
	a6 = Fn11823(m, ab)
	a = m.M
	if a6 != 0 {
		k = a6
		goto n
	}
	b = 62
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
Q:
	cX = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	g = cX
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cY = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[154])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bc == 0 {
		goto al
	}
	c0 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	r = c0
am:
	if r != 0 {
		goto an
	}
	R = g
	S = 62
	goto m
al:
	c1 = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	r = c1
	goto am
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c3 = m.G43
	if c2 == c3 {
		goto ao
	}
	D = g
	bh = c + 24
	s = 0
	bi = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	bj = 0
	o = Fn11806(m, D, bh, bi, bj)
	a = m.M
	if s == bj {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if o != 0 {
		goto aq
	}
	b = 62
	goto a
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd + 1
ar:
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
as:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	D = ad
	bh = c + 20
	s = ae
	bi = 2
	goto ap
aq:
	c4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[158])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if br == 0 {
		goto at
	}
	c6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, af, bq, o)
	a = m.M
	bs = c6
au:
	if 0 <= bs {
		goto av
	}
	v = o
	w = 62
	goto b
at:
	c7 = m.Env.PyObject_SetAttr(m, af, bq, o)
	a = m.M
	bs = c7
	goto au
av:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	c8 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[158])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bw == 0 {
		goto aw
	}
	da = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, ag, bv)
	a = m.M
	t = da
ax:
	if t != 0 {
		goto ay
	}
	b = 63
	goto a
aw:
	db = m.Env.PyObject_GetAttr(m, ag, bv)
	a = m.M
	t = db
	goto ax
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	dc = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != dc {
		goto az
	}
	dd = m.G1
	bz = 65
	L = m.Env.PyObject_Repr(m, K)
	a = m.M
	if L == 0 {
		b = bz
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[161])))
	df = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dg = m.G17
	if df == dg {
		l = L
		goto aA
	}
	bA = Fn11893(m, L, de)
	a = m.M
	if bA == 0 {
		b = bz
		goto a
	}
	l = bA
aA:
	bB = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	dj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = Fn11889(m, c+20, 3, dj+43, bC<<25>>31+int32(uint32(bC)>>2)&7)
	a = m.M
	if E != 0 {
		goto aB
	}
	P = l
	Q = 65
	goto T
az:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[153])))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bL == 0 {
		goto aC
	}
	do = m.G31
	dp = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, K, bK, do)
	a = m.M
	bM = dp
aD:
	if 0 <= bM {
		goto aE
	}
	b = 66
	goto a
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto A
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	dk = m.G6
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	F = Fn11806(m, dl, c+16, -2147483647, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto B
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	N = 64
	if F == 0 {
		b = N
		goto a
	}
	ah = 0
	Fn11812(m, F, ah, ah, ah)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		b = N
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		b = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = N
	goto a
aC:
	dq = m.G31
	dr = m.Env.PyObject_SetAttr(m, K, bK, dq)
	a = m.M
	bM = dr
	goto aD
aE:
	ds = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[159])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bO == 0 {
		goto aF
	}
	du = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, ai, bN)
	a = m.M
	f = du
aG:
	if f != 0 {
		goto aH
	}
	b = 67
	goto a
aF:
	dv = m.Env.PyObject_GetAttr(m, ai, bN)
	a = m.M
	f = dv
	goto aG
aH:
	dw = m.G31
	if f == dw {
		goto C
	}
	dx = m.G30
	if f == dx {
		goto C
	}
	dy = m.G5
	if f != dy {
		goto aI
	}
C:
	dz = m.G31
	bQ = base.B2i32(f == dz)
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if bQ == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aK:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bU
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	O = m.Env.PyObject_VectorcallMethod(m, dB, c+20, int32(-2147483647), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if O != 0 {
		goto aL
	}
	b = 68
	goto a
aI:
	bP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bP {
		bQ = bP
		goto aJ
	}
	v = f
	w = 67
	goto b
d:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		T = aj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bZ + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = dC
	goto e
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
}
func Fn13047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cg, b, V, W, X, ap, Y, aq, ch, ci, ar, cj, as, ck, at int32
	var Z, au, cl, av, cm, aw, aa, ax, cn, B, ay, ab, az, co, aA, cp int32
	var aB, ac, cq, C, cr, cs, ct, D, aC, aD, E, aE, ad, ae, aF, cu int32
	var aG, cv, aH, aI, cw, aJ, cx, cy, cz, F, aK, cA, aL, cB, aM, cC int32
	var r, af, ag, ah, k, aN, aO, cD, ai, cE, v, aP, t, cF, aQ, aR int32
	var aS, cG, cH, cI, G, aT, aU, H, aV, aW, I, aX, aY, J, aZ, a0 int32
	var a1, a2, cJ, cK, cL, a3, l, cM, cN, aj, ak, a4, a5, a6, a7, u int32
	var a8, w, a9, c, ba, bb, bc, bd, be, bf, cO, cP, cQ, cR, bg, bh int32
	var bi, bj, cS, cT, K, bk, bl, bm, bn, d, bo, cU, al, cV, x, bp int32
	var bq, cW, cX, cY, br, n, cZ, bs, c0, bt, c1, c2, e, bu, bv, bw int32
	var c3, am, c4, y, bx, by, c5, c6, c7, bz, o, c8, bA, c9, bB, da int32
	var db, h, bC, bD, dc, dd, an, ao, bE, bF, bG, bH, p, bI, i, bJ int32
	var de, s, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, L, bU, bV, bW int32
	var bX, j, q, bY, bZ, N, b0, b1, f, g, b2, O, z, b3, b4, P int32
	var b5, b6, Q, b7, b8, R, b9, ca, S, cb, cc, T, cd, ce, A int32
	var cf, df, dg, dh int64
	_, _, _ = ct, cF, cI
	U = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	V = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	if l3 == U {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto e
	}
	if W == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 83918
	cF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aQ = t + 6360
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 1 {
		goto V
	}
	aR = 2
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	if l2 < 1 {
		goto X
	}
	aS = t + 30796
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, t+124823, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	a1 = m.G1
	Fn12972(m, a1+83911, 256, a1+3058)
	a = m.M
	A = 0
d:
	m.G0 = b + 128
	return A
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		A = z
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		A = z
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		A = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = z
	goto d
a:
	b2 = m.G1
	Fn12972(m, b2+83911, g, b2+3058)
	a = m.M
	O = f
	z = 0
	goto v
n:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cN = m.G43
	if cM == cN {
		goto Z
	}
	u = 0
	a8 = b + 100
	w = l
	a9 = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	c = Fn12971(m, w, a8, a9)
	a = m.M
	if u == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto x
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if c != 0 {
		goto ab
	}
	f = k
	g = 258
	goto a
ac:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto y
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, a2, cK)
	a = m.M
	if cL != 0 {
		goto ad
	}
	f = k
	g = 258
	goto a
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
ae:
	aO = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[171])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[172])))
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ai, cE)
	a = m.M
	if v == 0 {
		goto ac
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		l = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	l = v
	goto n
s:
	switch l2 + -1 {
	case 0:
		ad = U
		goto z
	case 1:
		goto af
	default:
		goto S
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
t:
	ch = m.G1
	ci = Fn13018(m, l3, l1+l2<<2, b+96, b+64, l2, W, ch+83918)
	a = m.M
	if ci < 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar != 0 {
		Z = ar
		goto ag
	}
	cj = m.G30
	as = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < as {
		goto ah
	}
	ck = m.G30
	*(*int32)(unsafe.Add(a, uint32(ck))) = as + 1
ah:
	at = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	Z = at
ag:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au != 0 {
		aa = au
		goto ai
	}
	cl = m.G31
	av = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < av {
		goto aj
	}
	cm = m.G31
	*(*int32)(unsafe.Add(a, uint32(cm))) = av + 1
aj:
	aw = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	aa = aw
ai:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax != 0 {
		ab = ax
		goto ak
	}
	cn = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[170])))
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ab = B
ak:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az != 0 {
		ac = az
		goto am
	}
	co = m.G30
	aA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aA {
		goto an
	}
	cp = m.G30
	*(*int32)(unsafe.Add(a, uint32(cp))) = aA + 1
an:
	aB = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	ac = aB
am:
	if l2 != 0 {
		r = Z
		af = ab
		ag = aa
		ah = ac
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cq != 0 {
		r = Z
		af = ab
		ag = aa
		ah = ac
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 83918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125401
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, C+124823, b+32)
	a = m.M
	goto e
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto t
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto u
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ad != 0 {
		aI = ad
		goto ar
	}
	cu = m.G30
	aG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aG {
		goto as
	}
	cv = m.G30
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG + 1
as:
	aH = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = aH
ar:
	cw = m.G31
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aJ {
		goto at
	}
	cx = m.G31
	*(*int32)(unsafe.Add(a, uint32(cx))) = aJ + 1
at:
	cy = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	cz = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[170])))
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aK + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	cA = m.G30
	aL = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aL {
		goto av
	}
	cB = m.G30
	*(*int32)(unsafe.Add(a, uint32(cB))) = aL + 1
av:
	aM = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	cC = m.G31
	r = aI
	af = F
	ag = cC
	ah = aM
	goto p
af:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	ad = E
	goto z
T:
	aQ = t + 7330
	goto U
V:
	aR = 1
	goto W
X:
	aS = t + 125401
	goto Y
y:
	a3 = Fn12978(m, ai)
	a = m.M
	if a3 != 0 {
		l = a3
		goto n
	}
	f = k
	g = 258
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	u = ak
	a8 = b + 96
	w = aj
	a9 = 2
	goto aa
ab:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	cO = m.G31
	if r == cO {
		goto C
	}
	cP = m.G30
	if r == cP {
		goto C
	}
	cQ = m.G5
	if r != cQ {
		goto az
	}
C:
	cR = m.G31
	bh = base.B2i32(r == cR)
aA:
	if bh != 0 {
		goto aB
	}
	d = c
q:
	bo = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[171])))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[174])))
	cV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cU, al, cV)
	a = m.M
	if x == 0 {
		goto aC
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		n = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
	n = x
D:
	cZ = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[175])))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bt == 0 {
		goto aD
	}
	c1 = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, n, bs)
	a = m.M
	e = c1
aE:
	if e == 0 {
		L = n
		goto E
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	bw = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[171])))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[174])))
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c3, am, c4)
	a = m.M
	if y == 0 {
		goto aF
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		o = y
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bx + 1
	o = y
G:
	c8 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[176])))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bB == 0 {
		goto aG
	}
	da = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, o, bA)
	a = m.M
	h = da
aH:
	if h == 0 {
		L = o
		goto E
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bC {
		goto H
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bD
	if bD != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G43
	if dc == dd {
		goto aI
	}
	p = e
	bI = b + 96 | 4
	i = 0
	bJ = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	de = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[177])))
	if s == 0 {
		goto aK
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bK + 1
aL:
	bL = m.Env.PyObject_Vectorcall(m, p, bI, bJ, s)
	a = m.M
	if i == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	if bL != 0 {
		O = d
		z = bL
		goto v
	}
	f = d
	g = 262
	goto a
az:
	bg = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= bg {
		bh = bg
		goto aA
	}
	f = c
	g = 260
	goto a
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + 1
aM:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cT, b+96, int32(-2147483647), bj)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if K == 0 {
		f = c
		g = 261
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		d = K
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		d = K
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = K
	goto q
aC:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto M
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bq, cX)
	a = m.M
	if cY != 0 {
		goto aN
	}
	f = d
	g = 262
	goto a
M:
	br = Fn12978(m, al)
	a = m.M
	if br != 0 {
		n = br
		goto D
	}
	f = d
	g = 262
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aD:
	c2 = m.Env.PyObject_GetAttr(m, n, bs)
	a = m.M
	e = c2
	goto aE
aO:
	f = d
	g = 262
	goto a
b:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	N = 262
	if j == 0 {
		f = d
		g = N
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		f = d
		g = N
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		f = d
		g = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = d
	g = N
	goto a
aK:
	if i == 0 {
		j = h
		q = p
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		j = h
		q = p
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		j = h
		q = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = h
	q = p
	goto b
E:
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	if e == 0 {
		goto aO
	}
	j = 0
	q = e
	goto b
aF:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	c5 = m.G11
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, by, c6)
	a = m.M
	if c7 != 0 {
		goto aP
	}
	j = 0
	q = e
	goto b
P:
	bz = Fn12978(m, am)
	a = m.M
	if bz != 0 {
		o = bz
		goto G
	}
	j = 0
	q = e
	goto b
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	db = m.Env.PyObject_GetAttr(m, o, bA)
	a = m.M
	h = db
	goto aH
aI:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bE + 1
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bF {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bF + 1
aR:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	p = an
	bI = b + 96
	i = ao
	bJ = 2
	goto aJ
}
func Fn13130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cm, b, ae, af, ag, aw, ah, ax, ai, ay, aj, az, cn, co, aA int32
	var cp, C, aB, D, aC, cq, aD, cr, aE, E, aF, cs, aG, ct, aH, F int32
	var cu, ak, cv, G, aI, aJ, H, aK, al, am, an, aL, ao, aM, cw, I int32
	var aN, aO, cx, aP, cy, aQ, aR, cz, aS, cA, aT, t, cB, aU, aV, cC int32
	var cD, cE, d, u, c, ap, k, aW, cF, aX, cG, J, cH, g, aY, aZ int32
	var cI, cJ, cK, a0, a1, a2, cL, cM, cN, a3, h, a4, cO, cP, v, w int32
	var a5, a6, aq, ar, a7, a8, K, l, L, n, i, a9, ba, bb, bc, cQ int32
	var cR, as, at, bd, be, bf, bg, r, o, bh, bi, cS, p, bj, N, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, O, x, bu, bv, bw, bx, P int32
	var by, bz, j, cT, cU, au, av, bA, bB, bC, bD, bE, y, s, bF, Q int32
	var bG, bH, bI, bJ, bK, bL, bM, q, bN, cV, cW, R, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, e, f, bW, z, S, bX, bY, T, bZ, b0, U, b1 int32
	var b2, V, b3, b4, W, b5, b6, X, b7, b8, b9, Y, cX, cY, cZ, Z int32
	var ca, cb, aa, cc, cd, ab, ce, cf, ac, cg, ch, ad, ci, cj, ck, A int32
	var cl, c0, c1, c2 int64
	_, _, _ = cB, cE, cZ
	B = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	ae = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	if l3 == B {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto f
	}
	if af == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14575
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aU = t + 6360
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto V
	}
	aV = 4
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, t+124823, b)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	ck = m.G1
	Fn13088(m, ck+14568, 4, ck+811)
	a = m.M
	A = 0
d:
	m.G0 = b + 128
	return A
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 14575
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 30796
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, Y+124823, b+32)
	a = m.M
	goto f
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
X:
	cF = m.G5
	aX = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[182])))
	J = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[183])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, cG, J, cH)
	a = m.M
	if d != cF {
		goto Y
	}
	if g == 0 {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		j = g
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
	j = g
z:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G43
	if cT == cU {
		goto aa
	}
	bE = b + 96 | 4
	y = j
	s = 0
	bF = -2147483644
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	Q = Fn13111(m, y, bE, bF)
	a = m.M
	if s == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if Q != 0 {
		goto ac
	}
	e = 15
	f = c
a:
	bW = m.G1
	Fn13088(m, bW+14568, e, bW+811)
	a = m.M
	z = 0
	S = f
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto B
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		A = z
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		A = z
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		A = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	A = z
	goto d
t:
	switch l2 + -2 {
	case 0:
		al = B
		am = 0
		goto C
	case 1:
		aJ = B
		goto D
	case 2:
		goto ae
	default:
		goto S
	}
u:
	cn = m.G1
	co = Fn13131(m, l3, l1+l2<<2, b+96, b+64, l2, af, cn+14575)
	a = m.M
	if co < 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		D = aA
		goto af
	}
	cp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[181])))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = C
af:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		E = aC
		goto ah
	}
	cq = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aD {
		goto ai
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aD + 1
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	E = aE
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aF != 0 {
		F = aF
		goto aj
	}
	cs = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aG {
		goto ak
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	F = aH
aj:
	if 1 < uint32(l2) {
		d = F
		u = E
		c = D
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cu == 0 {
		b9 = l2
		goto y
	}
	ak = l2 + 1
	if ak == 2 {
		d = F
		u = E
		c = D
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+64+ak<<2)))
	if cv == 0 {
		b9 = ak
		goto y
	}
	d = F
	u = E
	c = D
	goto e
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	goto u
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto v
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ax {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ax + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	goto w
R:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto x
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if am != 0 {
		aO = am
		goto ar
	}
	cw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[181])))
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	aO = I
ar:
	if al != 0 {
		aR = al
		goto at
	}
	cx = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aP {
		goto au
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP + 1
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = aQ
at:
	cz = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aS {
		goto av
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS + 1
av:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	d = aT
	u = aR
	c = aO
	goto e
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	al = aJ
	am = H
	goto C
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aJ = G
	goto D
T:
	aU = t + 7330
	goto U
V:
	aV = 2
	goto W
b:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	R = m.Env.PyObject_VectorcallMethod(m, cW, b+96, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R != 0 {
		goto az
	}
	e = 18
	f = q
	goto a
F:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bM
	goto b
Y:
	if g == 0 {
		goto aA
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		h = g
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
	h = g
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G43
	if cO == cP {
		goto aC
	}
	K = b + 100
	l = 0
	L = -2147483647
	n = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	i = Fn13111(m, n, K, L)
	a = m.M
	if l == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if i != 0 {
		goto aD
	}
	O = h
	x = 0
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	if x == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	P = 17
	if i == 0 {
		e = P
		f = c
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		e = P
		f = c
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = P
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = P
	f = c
	goto a
Z:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto J
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aZ, cJ)
	a = m.M
	if cK != 0 {
		goto aF
	}
	e = 15
	f = c
	goto a
J:
	a0 = Fn13096(m, J)
	a = m.M
	if a0 != 0 {
		j = a0
		goto z
	}
	e = 15
	f = c
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aA:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto K
	}
	cL = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, a2, cM)
	a = m.M
	if cN != 0 {
		goto aG
	}
	e = 17
	f = c
	goto a
K:
	a3 = Fn13096(m, J)
	a = m.M
	if a3 != 0 {
		h = a3
		goto G
	}
	e = 17
	f = c
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aC:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
aI:
	aq = 2
	ar = b + 96
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		K = ar
		l = w
		L = aq
		n = v
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		K = ar
		l = w
		L = aq
		n = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = ar
	l = w
	L = aq
	n = v
	goto p
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G43
	if cQ == cR {
		goto aJ
	}
	r = h
	o = 0
	bh = -2147483644
	bi = b + 96 | 4
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	cS = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[184])))
	if p == 0 {
		O = r
		x = o
		goto aE
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bj + 1
aL:
	N = m.Env.PyObject_Vectorcall(m, r, bi, bh, p)
	a = m.M
	if o == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if N != 0 {
		goto aM
	}
	e = 17
	f = c
	goto a
aJ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bd + 1
aN:
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aO:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	r = as
	o = at
	bh = 5
	bi = b + 96
	goto aK
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		q = N
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		q = N
		goto b
	}
	bM = N
	goto F
aa:
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bE = b + 96
	y = au
	s = av
	bF = 5
	goto ab
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		q = Q
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		q = Q
		goto b
	}
	bM = Q
	goto F
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		bV = bS
		goto aR
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	bV = bU
aR:
	z = bV
	S = q
	goto ad
}
func Fn13152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, cm, b, ae, af, ag, aw, ah, ax, ai, ay, aj, az, cn, co, aA int32
	var cp, C, aB, D, aC, cq, aD, cr, aE, E, aF, cs, aG, ct, aH, F int32
	var cu, ak, cv, G, aI, aJ, H, aK, al, am, an, aL, ao, aM, cw, I int32
	var aN, aO, cx, aP, cy, aQ, aR, cz, aS, cA, aT, t, cB, aU, aV, cC int32
	var cD, cE, d, u, c, ap, k, aW, cF, aX, cG, J, cH, g, aY, aZ int32
	var cI, cJ, cK, a0, a1, a2, cL, cM, cN, a3, h, a4, cO, cP, v, w int32
	var a5, a6, aq, ar, a7, a8, K, l, L, n, i, a9, ba, bb, bc, cQ int32
	var cR, as, at, bd, be, bf, bg, r, o, bh, bi, cS, p, bj, N, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, O, x, bu, bv, bw, bx, P int32
	var by, bz, j, cT, cU, au, av, bA, bB, bC, bD, bE, y, s, bF, Q int32
	var bG, bH, bI, bJ, bK, bL, bM, q, bN, cV, cW, R, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, e, f, bW, z, S, bX, bY, T, bZ, b0, U, b1 int32
	var b2, V, b3, b4, W, b5, b6, X, b7, b8, b9, Y, cX, cY, cZ, Z int32
	var ca, cb, aa, cc, cd, ab, ce, cf, ac, cg, ch, ad, ci, cj, ck, A int32
	var cl, c0, c1, c2 int64
	_, _, _ = cB, cE, cZ
	B = 0
	cm = m.G0
	b = cm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	ae = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c2
	if l3 == B {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto f
	}
	if af == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14665
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aU = t + 6360
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	if l2 < 2 {
		goto V
	}
	aV = 4
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, t+124823, b)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	ck = m.G1
	Fn13088(m, ck+14658, 57, ck+811)
	a = m.M
	A = 0
d:
	m.G0 = b + 128
	return A
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 14665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 30796
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, Y+124823, b+32)
	a = m.M
	goto f
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
X:
	cF = m.G5
	aX = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[182])))
	J = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[186])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, cG, J, cH)
	a = m.M
	if d != cF {
		goto Y
	}
	if g == 0 {
		goto Z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		j = g
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aY + 1
	j = g
z:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = m.G43
	if cT == cU {
		goto aa
	}
	bE = b + 96 | 4
	y = j
	s = 0
	bF = -2147483644
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	Q = Fn13111(m, y, bE, bF)
	a = m.M
	if s == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if Q != 0 {
		goto ac
	}
	e = 69
	f = c
a:
	bW = m.G1
	Fn13088(m, bW+14658, e, bW+811)
	a = m.M
	z = 0
	S = f
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto B
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		A = z
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		A = z
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		A = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	A = z
	goto d
t:
	switch l2 + -2 {
	case 0:
		al = B
		am = 0
		goto C
	case 1:
		aJ = B
		goto D
	case 2:
		goto ae
	default:
		goto S
	}
u:
	cn = m.G1
	co = Fn13131(m, l3, l1+l2<<2, b+96, b+64, l2, af, cn+14665)
	a = m.M
	if co < 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA != 0 {
		D = aA
		goto af
	}
	cp = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[181])))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = C
af:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC != 0 {
		E = aC
		goto ah
	}
	cq = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aD {
		goto ai
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aD + 1
ai:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	E = aE
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aF != 0 {
		F = aF
		goto aj
	}
	cs = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aG {
		goto ak
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aG + 1
ak:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	F = aH
aj:
	if 1 < uint32(l2) {
		d = F
		u = E
		c = D
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cu == 0 {
		b9 = l2
		goto y
	}
	ak = l2 + 1
	if ak == 2 {
		d = F
		u = E
		c = D
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+64+ak<<2)))
	if cv == 0 {
		b9 = ak
		goto y
	}
	d = F
	u = E
	c = D
	goto e
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	goto u
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto v
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ax {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ax + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	goto w
R:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aw {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aw + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto x
C:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if am != 0 {
		aO = am
		goto ar
	}
	cw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[181])))
	aN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	aO = I
ar:
	if al != 0 {
		aR = al
		goto at
	}
	cx = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aP {
		goto au
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = aP + 1
au:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = aQ
at:
	cz = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aS {
		goto av
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS + 1
av:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	d = aT
	u = aR
	c = aO
	goto e
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	al = aJ
	am = H
	goto C
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	aJ = G
	goto D
T:
	aU = t + 7330
	goto U
V:
	aV = 2
	goto W
b:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bN + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	R = m.Env.PyObject_VectorcallMethod(m, cW, b+96, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	if R != 0 {
		goto az
	}
	e = 72
	f = q
	goto a
F:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = bM
	goto b
Y:
	if g == 0 {
		goto aA
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		h = g
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
	h = g
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G43
	if cO == cP {
		goto aC
	}
	K = b + 100
	l = 0
	L = -2147483647
	n = d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	i = Fn13111(m, n, K, L)
	a = m.M
	if l == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto H
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if i != 0 {
		goto aD
	}
	O = h
	x = 0
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	if x == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto r
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	P = 71
	if i == 0 {
		e = P
		f = c
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		e = P
		f = c
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = P
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = P
	f = c
	goto a
Z:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto J
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aZ, cJ)
	a = m.M
	if cK != 0 {
		goto aF
	}
	e = 69
	f = c
	goto a
J:
	a0 = Fn13096(m, J)
	a = m.M
	if a0 != 0 {
		j = a0
		goto z
	}
	e = 69
	f = c
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aA:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto K
	}
	cL = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, a2, cM)
	a = m.M
	if cN != 0 {
		goto aG
	}
	e = 71
	f = c
	goto a
K:
	a3 = Fn13096(m, J)
	a = m.M
	if a3 != 0 {
		h = a3
		goto G
	}
	e = 71
	f = c
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aC:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
aI:
	aq = 2
	ar = b + 96
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		K = ar
		l = w
		L = aq
		n = v
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		K = ar
		l = w
		L = aq
		n = v
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = ar
	l = w
	L = aq
	n = v
	goto p
aD:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = m.G43
	if cQ == cR {
		goto aJ
	}
	r = h
	o = 0
	bh = -2147483644
	bi = b + 96 | 4
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	cS = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[184])))
	if p == 0 {
		O = r
		x = o
		goto aE
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bj + 1
aL:
	N = m.Env.PyObject_Vectorcall(m, r, bi, bh, p)
	a = m.M
	if o == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	if N != 0 {
		goto aM
	}
	e = 71
	f = c
	goto a
aJ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bd + 1
aN:
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aO:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	r = as
	o = at
	bh = 5
	bi = b + 96
	goto aK
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		q = N
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		q = N
		goto b
	}
	bM = N
	goto F
aa:
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bE = b + 96
	y = au
	s = av
	bF = 5
	goto ab
ac:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		q = Q
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		q = Q
		goto b
	}
	bM = Q
	goto F
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		bV = bS
		goto aR
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	bV = bU
aR:
	z = bV
	S = q
	goto ad
}
