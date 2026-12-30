//go:build !arm64 && !amd64

package p87

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p86"
	"unsafe"
)

func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 83016
	cy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aG = y + 5792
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
	aI = y + 24710
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, y+98279, b)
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
	Fn393(m, aL+82997, 1159, aL+1936)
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
	Fn393(m, aM+82997, 1164, aM+1936)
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
	cm = Fn529(m, l3, l1+l2<<2, b+56, ab, b+72, l2, Y, cl+83016, ab)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 83016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 98896
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+98279, b+32)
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
	aG = y + 6863
	goto X
Y:
	aH = 1
	goto Z
aa:
	aI = y + 98896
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
	be = Fn404(m, C, bb, bc)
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
	Fn393(m, cb+82997, k, cb+1936)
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
	Fn393(m, b2+82997, bZ, b2+1936)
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
	a6 = Fn415(m, af)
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
	H = Fn404(m, G, bM, bN)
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
	bt = Fn635(m, q, t)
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
	bs = Fn415(m, ai)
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
	bH = Fn415(m, aj)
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
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b7, b, b8, ag, ah, ar, ai, b9, ca, y, P, cb, cc, cd, Q int32
	var as, c, ce, at, cf, au, cg, R, ch, ci, cj, av, aw, ck, h, cl int32
	var cm, cn, co, ax, ay, az, aA, aB, aC, aD, cp, cq, n, aE, aF, cr int32
	var cs, ct, cu, aG, aH, aI, aJ, aK, aL, cv, cw, aM, cx, cy, G, aN int32
	var aO, aP, aQ, aR, aS, cz, cA, o, aT, aU, cB, cC, cD, cE, aV, aW int32
	var aX, aY, aZ, a0, cF, cG, a1, cH, cI, H, a2, a3, a4, a5, cJ, a6 int32
	var cK, a7, cL, cM, z, cN, cO, cP, d, a8, a9, cQ, ba, cR, bb, cS int32
	var cT, A, aj, cU, cV, bc, bd, be, cW, S, cX, T, cY, cZ, g, c0 int32
	var c1, bf, bg, bh, c2, U, ak, bi, u, v, bj, bk, c3, bl, c4, bm int32
	var c5, c6, B, c7, c8, c9, D, bn, bo, V, bp, bq, br, bs, da, db int32
	var i, dc, bt, dd, bu, de, df, q, bv, al, dg, bw, bx, I, dh, e int32
	var by, bz, bA, bB, bC, bD, di, dj, dk, dl, bE, bF, C, bG, dm, am int32
	var bH, dn, do, f, dp, dq, bI, bJ, bK, dr, W, an, bL, w, X, Y int32
	var bM, bN, bO, bP, bQ, ds, dt, du, dv, dw, ao, bR, bS, bT, j, bU int32
	var Z, aa, ab, J, E, K, L, bV, bW, p, r, s, t, bX, bY, ac int32
	var ad, ae, bZ, b0, F, N, b1, ap, k, l, b2, b3, x, af, b4, b5 int32
	var b6, O int32
	var dx int64
	_, _, _ = cd, cj, dw
	aq = 0
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	b8 = m.G1
	dx = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dx
	if l3 == aq {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto d
	}
	if ag == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 77125
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R + 98896
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, R+98279, b+16)
	a = m.M
d:
	b6 = m.G1
	Fn393(m, b6+77106, 1672, b6+1936)
	a = m.M
	O = 0
g:
	m.G0 = b + 80
	return O
p:
	if h != 0 {
		goto U
	}
	j = 1674
a:
	bU = m.G1
	Fn393(m, bU+77106, j, bU+1936)
	a = m.M
	x = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		O = x
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b4 {
		O = x
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b5
	if b5 != 0 {
		O = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	O = x
	goto g
V:
	ck = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	h = ck
	goto p
W:
	if y == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
k:
	ce = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[2])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if au == 0 {
		goto V
	}
	cg = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	h = cg
	goto p
n:
	if l2 != 1 {
		goto T
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	c = Q
	goto k
o:
	ai = 0
	b9 = m.G1
	ca = Fn529(m, l3, l1+l2<<2, b+72, ai, b+68, l2, ag, b9+77125, ai)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ca < ai {
		goto W
	}
	if l2 != 0 {
		c = y
		goto k
	}
	if y != 0 {
		c = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 77125
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 98896
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, P+98279, b+48)
	a = m.M
	goto d
S:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto o
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		x = k
		goto h
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		x = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = k
	goto h
e:
	b1 = m.G1
	Fn393(m, b1+77106, N, b1+1936)
	a = m.M
	ap = 0
	if F == ap {
		x = ap
		goto h
	}
	k = ap
	l = F
	goto b
q:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		F = ad
		N = ae
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b0
	if b0 != 0 {
		F = ad
		N = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	F = ad
	N = ae
	goto e
c:
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if r == 0 {
		F = s
		N = t
		goto e
	}
	ac = r
	ad = s
	ae = t
	goto q
i:
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if J == 0 {
		F = K
		N = L
		goto e
	}
	p = J
	r = 0
	s = K
	t = L
	goto c
j:
	J = 0
	E = Z
	K = aa
	L = ab
	goto i
U:
	cl = m.G31
	if h == cl {
		goto t
	}
	cm = m.G30
	if h == cm {
		goto t
	}
	cn = m.G5
	if h != cn {
		goto Z
	}
t:
	co = m.G31
	az = base.B2i32(h == co)
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if az == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ab:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cq, b+72, int32(-2147483647), aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if n != 0 {
		goto ac
	}
	j = 1675
	goto a
Z:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ax <= ay {
		az = ay
		goto aa
	}
	Z = h
	aa = ax
	ab = 1674
	goto j
x:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	j = bT
	goto a
v:
	cJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[13])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a7 == 0 {
		goto ad
	}
	cL = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, c, a6)
	a = m.M
	z = cL
ae:
	if z != 0 {
		goto af
	}
	j = 1679
	goto a
ac:
	cr = m.G31
	if n == cr {
		goto y
	}
	cs = m.G30
	if n == cs {
		goto y
	}
	ct = m.G5
	if n != ct {
		goto ag
	}
y:
	cu = m.G31
	aI = base.B2i32(n == cu)
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if aI == 0 {
		goto ai
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	aM = 1676
	cx = m.G25
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	G = Fn404(m, cy, b+76, -2147483647)
	a = m.M
	if G == aL {
		j = aM
		goto a
	}
	aN = 0
	Fn406(m, G, aN, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		j = aM
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	aQ = 1676
	if aP != 0 {
		j = aQ
		goto a
	}
	bS = G
	bT = aQ
	goto x
ag:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aG <= aH {
		aI = aH
		goto ah
	}
	Z = n
	aa = aG
	ab = 1675
	goto j
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
aj:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	o = m.Env.PyObject_VectorcallMethod(m, cA, b+72, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if o == 0 {
		j = 1677
		goto a
	}
	cB = m.G31
	if o == cB {
		goto B
	}
	cC = m.G30
	if o == cC {
		goto B
	}
	cD = m.G5
	if o != cD {
		goto ak
	}
B:
	cE = m.G31
	aX = base.B2i32(o == cE)
al:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if aX == 0 {
		goto v
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	a1 = 1678
	cH = m.G44
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	H = Fn404(m, cI, b+76, -2147483647)
	a = m.M
	if H == a0 {
		j = a1
		goto a
	}
	a2 = 0
	Fn406(m, H, a2, a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		j = a1
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	a5 = 1678
	if a4 == 0 {
		bS = H
		bT = a5
		goto x
	}
	j = a5
	goto a
ak:
	aV = 0
	aW = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if aV <= aW {
		aX = aW
		goto al
	}
	Z = o
	aa = aV
	ab = 1677
	goto j
ad:
	cM = m.Env.PyObject_GetAttr(m, c, a6)
	a = m.M
	z = cM
	goto ae
af:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[14])))
	cP = m.G5
	d = m.Env.PyNumber_Power(m, cO, z, cP)
	a = m.M
	if d == 0 {
		Z = z
		aa = 0
		ab = 1679
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	cQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[15])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bb == 0 {
		goto am
	}
	cS = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	A = cS
an:
	if A != 0 {
		goto ao
	}
	ao = 1680
E:
	bR = m.G1
	Fn393(m, bR+77106, ao, bR+1936)
	a = m.M
	k = 0
	l = d
	goto b
am:
	cT = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	A = cT
	goto an
ao:
	aj = 0
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[16])))
	bc = Fn600(m, A, cV)
	a = m.M
	if !(aj <= bc) {
		p = A
		r = aj
		s = d
		t = 1680
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	cW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[17])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bc == 0 {
		goto ap
	}
	if T == 0 {
		goto aq
	}
	cY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = cY
ar:
	if g != 0 {
		goto as
	}
	ao = 1681
	goto E
ap:
	if T == 0 {
		goto at
	}
	da = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	i = da
au:
	if i != 0 {
		goto av
	}
	ao = 1683
	goto E
aq:
	cZ = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = cZ
	goto ar
as:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = m.G36
	if c0 != c1 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if bf <= 1073741823 {
		goto ax
	}
	u = g
l:
	v = Fn672(m, d, u)
	a = m.M
	if v != 0 {
		goto ay
	}
	J = 0
	E = u
	K = d
	L = 1681
	goto i
G:
	if 1073741823 < ak {
		u = U
		goto l
	}
	bi = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		u = U
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = U
	goto l
aw:
	bh = m.Env.PyNumber_Long(m, g)
	a = m.M
	if bh != 0 {
		goto az
	}
	p = g
	r = aj
	s = d
	t = 1681
	goto c
ax:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	U = g
	ak = bg
	goto G
az:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	U = bh
	ak = c2
	goto G
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	c3 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bm == 0 {
		goto aA
	}
	c5 = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	B = c5
aB:
	if B != 0 {
		goto aC
	}
	p = v
	r = 0
	s = d
	t = 1681
	goto c
aA:
	c6 = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	B = c6
	goto aB
aC:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[22])))
	c9 = m.G5
	D = m.Env.PyNumber_Power(m, c8, B, c9)
	a = m.M
	if D == 0 {
		J = v
		E = B
		K = d
		L = 1681
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	V = Fn577(m, v, D, 0)
	a = m.M
	if V == 0 {
		p = v
		r = D
		s = d
		t = 1681
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		k = V
		l = d
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		k = V
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	k = V
	l = d
	goto b
at:
	db = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	i = db
	goto au
av:
	dc = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[15])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bu == 0 {
		goto aD
	}
	de = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	q = de
aE:
	if q != 0 {
		goto aF
	}
	ac = i
	ad = d
	ae = 1683
	goto q
aD:
	df = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	q = df
	goto aE
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bv)+56))
	if al == 0 {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if dg == 0 {
		goto K
	}
	bw = 1683
	bx = m.G5
	I = m.Env.PySlice_New(m, bx, q, bx)
	a = m.M
	if I == 0 {
		p = q
		r = i
		s = d
		t = bw
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(al)+4))
	e = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, i, I)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	if e == 0 {
		p = q
		r = i
		s = d
		t = bw
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	di = m.G31
	if e == di {
		goto O
	}
	dj = m.G30
	if e == dj {
		goto O
	}
	dk = m.G5
	if e != dk {
		goto aG
	}
O:
	dl = m.G31
	bF = base.B2i32(e == dl)
aH:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if bF != 0 {
		goto aI
	}
	if 1073741823 < C {
		goto P
	}
	bG = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[23])))
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bH {
		f = am
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bH + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[23])))
	f = do
f:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = m.G36
	if dp != dq {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if bI <= 1073741823 {
		goto aK
	}
	w = f
m:
	X = Fn672(m, d, w)
	a = m.M
	if X != 0 {
		goto aL
	}
	Y = w
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	bO = m.G1
	Fn393(m, bO+77106, 1683, bO+1936)
	a = m.M
	k = 0
	l = d
	goto b
K:
	ds = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	dt = m.G1
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, dt+67404, b)
	a = m.M
	p = q
	r = i
	s = d
	t = 1683
	goto c
aL:
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		k = X
		l = d
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		k = X
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = X
	l = d
	goto b
aG:
	bE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bE < 0 {
		Y = e
		goto aM
	}
	bF = bE
	goto aH
aI:
	if 1073741823 < C {
		f = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	if C == 1073741823 {
		f = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto f
R:
	if 1073741823 < an {
		w = W
		goto m
	}
	bL = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		w = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	w = W
	goto m
aJ:
	bK = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bK != 0 {
		goto aN
	}
	J = 0
	E = f
	K = d
	L = 1683
	goto i
aK:
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	W = f
	an = bJ
	goto R
aN:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	W = bK
	an = dr
	goto R
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, L, aA, l, N, t, O, u, P, v, aB, aC, w, Q, x int32
	var R, n, aD, aE, aF, y, aG, aH, S, z, A, T, aI, U, V, B int32
	var e, f, aJ, aK, aL, aM, W, X, c, aN, C, aO, h, Y, aP, Z int32
	var aa, aQ, aR, aS, D, aT, i, E, ab, ac, ad, ae, af, ag, F, G int32
	var H, ah, I, aU, aV, ai, g, aW, aX, aj, ak, al, am, an, ao, ap int32
	var aq, J, aY, o, K, ar, d, p, as, at, j, q, aZ, a0, a1, r int32
	var au, av, s, aw, ax, ay, k int32
	var a2 int64
	_, _ = aF, a1
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a2 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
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
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 76306
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+98279, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	ay = m.G1
	Fn393(m, ay+76287, 3818, ay+1936)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 76306
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+98279, b+32)
	a = m.M
	goto b
x:
	j = e + 2
	goto a
y:
	j = e + 3
	goto a
e:
	X = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	C = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	aO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aN, C, aO)
	a = m.M
	if h == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y < 1073741824 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP == h {
		goto i
	}
	G = c + 4
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto B
	}
	ah = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	I = ah
B:
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	aV = m.G17
	if aU != aV {
		goto C
	}
	if 1073741823 < I {
		g = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	g = c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if aj == 0 {
		goto f
	}
	J = aj
p:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	o = J
	K = aY
D:
	if 1073741823 < K {
		d = o
		goto g
	}
	ar = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		d = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = o
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = d
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		k = d
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = d
	goto d
q:
	S = (2 - l2) & 3
	if S == 0 {
		B = l2
		goto E
	}
	z = l2
	A = b + 72 + l2<<2
	T = S
F:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		j = z
		goto a
	}
	U = z + 1
	V = T + -1
	if V != 0 {
		z = U
		A = A + 4
		T = V
		goto F
	}
	B = U
E:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ == 0 {
		j = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aK != 0 {
		goto H
	}
	j = e + 1
	goto a
u:
	y = 0
	aG = m.G1
	aH = Fn529(m, l3, N, b+56, y, b+72, l2, l, aG+76306, y)
	a = m.M
	if aH < y {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	aB = m.G1
	aC = Fn529(m, l3, N, b+56, v, b+72, l2, l, aB+76306, v)
	a = m.M
	if aC < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto k
H:
	aL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aM == 0 {
		goto y
	}
	W = e + 4
	if W != 2 {
		e = W
		f = f + 16
		goto G
	}
	goto e
r:
	ag = m.G1
	Fn393(m, ag+76287, 3819, ag+1936)
	a = m.M
	F = 0
	if c == F {
		d = F
		goto g
	}
	J = F
	goto p
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto M
	}
	d = c
	goto g
s:
	ab = c + 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 1073741823 < E {
		goto t
	}
	ad = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if ac == i {
		goto i
	}
	G = ab
	goto l
z:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto N
	}
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, aa, aR)
	a = m.M
	if aS == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	D = Fn415(m, C)
	a = m.M
	if D == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	i = D
	E = aT
	goto s
A:
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	i = h
	E = Z
	goto s
t:
	if ac != i {
		G = ab
		goto l
	}
	goto i
M:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	o = c
	K = af
	goto D
f:
	aq = m.G1
	Fn393(m, aq+76287, 3821, aq+1936)
	a = m.M
	J = 0
	goto p
O:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
C:
	ai = m.Env.PyObject_Str(m, c)
	a = m.M
	if ai == 0 {
		goto O
	}
	g = ai
	goto m
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, cw, b, aS, Q, aT, aj, aU, ak, aV, al, aW, am, cx, cy, an int32
	var aX, ao, aY, ap, aZ, R, cz, cA, cB, aq, cC, cD, a0, a1, ar, as int32
	var cE, at, au, t, u, cF, cG, cH, cI, a2, c, S, a3, cJ, av, cK int32
	var cL, cM, cN, v, aw, ax, cO, cP, A, a4, a5, ay, a6, a7, az, a8 int32
	var cQ, cR, cS, cT, a9, ba, bb, T, cU, bc, aA, d, U, l, i, cV int32
	var cW, bd, cX, aB, be, aC, bf, bg, aD, aE, bh, bi, cY, cZ, c0, bj int32
	var bk, bl, c1, aF, c2, B, bm, bn, c3, c4, c5, bo, e, bp, c6, c7 int32
	var bq, br, bs, bt, V, c8, bu, c9, W, X, aG, Y, bv, f, Z, C int32
	var n, j, da, db, bw, dc, aH, bx, aI, by, aJ, bz, aK, bA, bB, dd int32
	var de, df, bC, bD, dg, w, bE, dh, di, bF, bG, bH, bI, aa, bJ, bK int32
	var bL, dj, aL, dk, bM, dl, dm, dn, do, x, D, dp, dq, E, bN, bO int32
	var bP, bQ, bR, y, bS, o, bT, bU, bV, dr, aM, ds, F, bW, bX, dt int32
	var du, dv, bY, p, bZ, b0, b1, dw, aN, dx, b2, dy, dz, dA, dB, z int32
	var b3, b4, dC, dD, G, b5, b6, H, b7, b8, ab, aO, aP, aQ, q, r int32
	var s, k, b9, ca, I, J, K, cb, cc, cd, ce, cf, g, h, cg, L int32
	var N, ch, ci, ac, cj, ck, ad, cl, cm, ae, cn, co, O, af, dE, dF int32
	var dG, ag, cp, cq, ah, cr, cs, ai, ct, cu, cv, P int32
	var dH, dI int64
	_, _ = cB, dG
	aR = 0
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aS = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	if l3 == aR {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto u
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 14879
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 24710
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, R+98279, b)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto l
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	cv = m.G1
	Fn393(m, cv+14860, 4019, cv+1936)
	a = m.M
	P = 0
g:
	m.G0 = b + 96
	return P
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 14879
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 24710
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, af+98279, b+32)
	a = m.M
	goto e
Y:
	O = u + 2
	goto b
Z:
	O = u + 3
	goto b
aa:
	O = l2 + as
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if a3&536870912 != 0 {
		goto ab
	}
	cJ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[29])))
	cK = m.G5
	if av == cK {
		goto ac
	}
	cL = m.G17
	if S == cL {
		goto x
	}
	if a3&268435456 == 0 {
		goto x
	}
ac:
	cM = m.Env.PyNumber_Remainder(m, av, c)
	a = m.M
	v = cM
ad:
	aw = 4021
	ax = 0
	if v == ax {
		g = aw
		h = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	A = Fn404(m, cP, b+84, -2147483647)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if A == 0 {
		g = aw
		h = ax
		goto a
	}
	ay = 0
	Fn406(m, A, ay, ay)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		g = aw
		h = ay
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	az = 0
	a8 = 4021
	if a7 == az {
		cd = A
		ce = a8
		cf = az
		goto z
	}
	g = a8
	h = az
a:
	cg = m.G1
	Fn393(m, cg+14860, g, cg+1936)
	a = m.M
	L = 0
	N = h
ae:
	if N == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		P = L
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cn {
		P = L
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = co
	if co != 0 {
		P = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = L
	goto g
A:
	a0 = 3
	a1 = l2 & a0
	if a1 == a0 {
		au = l2
		goto af
	}
	ar = b + 64 + l2<<2
	as = 0
ag:
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cE == 0 {
		goto aa
	}
	at = as + 1
	if a1^at != 3 {
		ar = ar + 4
		as = at
		goto ag
	}
	au = l2 + at
af:
	if uint32(l2) < 3 {
		goto h
	}
	t = b + 64 + au<<2
	u = au
ah:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if cF == 0 {
		O = u
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cG != 0 {
		goto ai
	}
	O = u + 1
	goto b
V:
	aq = 0
	cC = m.G1
	cD = Fn529(m, l3, aT, b+80, aq, b+64, l2, Q, cC+14879, aq)
	a = m.M
	if cD < aq {
		goto e
	}
	goto A
u:
	if l2 != 3 {
		goto X
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aX + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aY {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aY + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aZ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	goto h
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = 0
	cx = m.G1
	cy = Fn529(m, l3, aT, b+80, am, b+64, l2, Q, cx+14879, am)
	a = m.M
	if cy < am {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto A
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto v
W:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto w
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cH == 0 {
		goto Y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cI == 0 {
		goto Z
	}
	a2 = u + 4
	if a2 != 3 {
		t = t + 16
		u = a2
		goto ah
	}
	goto h
z:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	g = ce
	h = cf
	goto a
ab:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cS = m.G20
	if S == cS {
		goto ap
	}
	cT = m.G21
	if S != cT {
		goto aq
	}
ap:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		aA = a9
		d = c
		U = a9
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
	bb = 0
	aA = bb
	d = c
	U = bb
B:
	l = aA
	i = 0
ar:
	if U != 0 {
		goto as
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = m.G20
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV != cW {
		goto at
	}
	if bd <= l {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cX+l<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(aB)))
	if be < 1073741824 {
		bg = be
		aD = aB
		goto C
	}
	aE = aB
D:
	bS = l + 1
	o = aE
au:
	if i == 0 {
		goto p
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto p
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	bV = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[5])))
	aM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[30])))
	ds = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aM, ds)
	a = m.M
	if F == 0 {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		p = F
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bW + 1
	p = F
E:
	bZ = m.Env.PySequence_Contains(m, p, o)
	a = m.M
	if 0 <= bZ {
		goto aw
	}
	q = p
	r = 4023
	s = o
	k = d
c:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto F
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	if q == 0 {
		g = r
		h = s
		goto a
	}
	I = q
	J = r
	K = s
G:
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		g = J
		h = K
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		g = J
		h = K
		goto a
	}
	cd = I
	ce = J
	cf = K
	goto z
x:
	cN = m.Env.PyUnicode_Format(m, av, c)
	a = m.M
	v = cN
	goto ad
q:
	q = 0
	r = aO
	s = aP
	k = aQ
	goto c
aq:
	T = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if T == 0 {
		g = 4022
		h = 0
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cU)+112))
	if bc != 0 {
		aA = -1
		d = T
		U = bc
		goto B
	}
	aO = 4022
	aP = 0
	aQ = T
	goto q
H:
	q = 0
	r = 4023
	s = o
	k = d
	goto c
ax:
	dw = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[31])))
	dx = m.G5
	if aN == dx {
		goto ay
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	dz = m.G17
	if b2 == dz {
		goto I
	}
	if dy&268435456 == 0 {
		goto I
	}
ay:
	dA = m.Env.PyNumber_Remainder(m, aN, c)
	a = m.M
	z = dA
az:
	b3 = 4024
	if z != 0 {
		goto aA
	}
	q = 0
	r = b3
	s = o
	k = d
	goto c
i:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bl = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	aF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[30])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aF, c2)
	a = m.M
	if B == 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		e = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bm + 1
	e = B
K:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c6 = m.G20
	if bp == c6 {
		goto aC
	}
	c7 = m.G21
	if bp != c7 {
		goto aD
	}
aC:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq <= 1073741823 {
		goto aE
	}
	f = e
	Z = 0
	C = 0
r:
	n = Z
	j = i
aF:
	if C != 0 {
		goto aG
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	db = m.G20
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if da != db {
		goto aH
	}
	if bw <= n {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dc+n<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bx < 1073741824 {
		aJ = aH
		bz = bx
		goto L
	}
	aK = aH
M:
	bI = n + 1
	aa = aK
aI:
	if j == 0 {
		goto s
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto s
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	bL = m.Env.PySequence_Contains(m, c, aa)
	a = m.M
	if 0 <= bL {
		goto aJ
	}
	y = 4026
d:
	I = f
	J = y
	K = aa
	goto G
as:
	bh = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bh != 0 {
		bS = l
		o = bh
		goto au
	}
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto i
	}
	cY = m.G22
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn445(m, bi, cZ)
	a = m.M
	if c0 != 0 {
		goto aK
	}
	aO = 4022
	aP = i
	aQ = d
	goto q
C:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bg + 1
	aE = aD
	goto D
at:
	if bd <= l {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+16+l<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bf {
		aE = aC
		goto D
	}
	bg = bf
	aD = aC
	goto C
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aB:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto N
	}
	c3 = m.G11
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bn, c4)
	a = m.M
	if c5 != 0 {
		goto aL
	}
	g = 4025
	h = i
	goto a
N:
	bo = Fn415(m, aF)
	a = m.M
	if bo != 0 {
		e = bo
		goto K
	}
	g = 4025
	h = i
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	if 1073741823 < aG {
		f = W
		Z = X
		C = Y
		goto r
	}
	bv = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv != 0 {
		f = W
		Z = X
		C = Y
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = W
	Z = X
	C = Y
	goto r
aD:
	bt = 4025
	V = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if V == 0 {
		aO = bt
		aP = i
		aQ = e
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	if bu == 0 {
		q = V
		r = bt
		s = i
		k = e
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)))
	W = V
	X = -1
	aG = c9
	Y = bu
	goto O
aE:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = br
	bs = 0
	W = e
	X = bs
	aG = br
	Y = bs
	goto O
aM:
	dj = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[31])))
	dk = m.G5
	if aL == dk {
		goto aN
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(bM)+84))
	dm = m.G17
	if bM == dm {
		goto P
	}
	if dl&268435456 == 0 {
		goto P
	}
aN:
	dn = m.Env.PyNumber_Remainder(m, aL, c)
	a = m.M
	x = dn
aO:
	D = 4027
	if x == 0 {
		y = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	dp = m.G54
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	E = Fn404(m, dq, b+84, -2147483647)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if E == 0 {
		y = D
		goto d
	}
	bP = 0
	Fn406(m, E, bP, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		y = D
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		y = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = D
	goto d
j:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto R
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	dg = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	bF = m.Env.PyObject_VectorcallMethod(m, di, b+80, int32(-2147483644), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bG {
		goto S
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bH
	if bH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if bF != 0 {
		L = bF
		N = j
		goto ae
	}
	g = 4028
	h = j
	goto a
aG:
	bA = m.T0[C].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bA != 0 {
		bI = n
		aa = bA
		goto aI
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto j
	}
	dd = m.G22
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn445(m, bB, de)
	a = m.M
	if df != 0 {
		goto aQ
	}
	I = f
	J = 4025
	K = j
	goto G
L:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bz + 1
	aK = aJ
	goto M
aH:
	if bw <= n {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f+16+n<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < by {
		aK = aI
		goto M
	}
	aJ = aI
	bz = by
	goto L
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aJ:
	if bL != 0 {
		n = bI
		j = aa
		goto aF
	}
	goto aM
P:
	do = m.Env.PyUnicode_Format(m, aL, c)
	a = m.M
	x = do
	goto aO
av:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aR
	}
	dt = m.G11
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bX, du)
	a = m.M
	if dv == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bY = Fn415(m, aM)
	a = m.M
	if bY == 0 {
		goto H
	}
	p = bY
	goto E
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	if bZ != 0 {
		l = bS
		i = o
		goto ar
	}
	goto ax
I:
	dB = m.Env.PyUnicode_Format(m, aN, c)
	a = m.M
	z = dB
	goto az
aA:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	dC = m.G54
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	G = Fn404(m, dD, b+84, -2147483647)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if G == 0 {
		ab = b4
		goto t
	}
	H = 0
	Fn406(m, G, H, H)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		ab = H
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		ab = H
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ab = H
t:
	q = ab
	r = b3
	s = o
	k = d
	goto c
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
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	dq = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24710
	b5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	al = r + 5792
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
	b8 = m.Env.PyErr_Format(m, b7, r+98279, b)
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
	Fn1375(m, aF+80333, 370, aF+2201)
	a = m.M
	C = 0
m:
	m.G0 = b + 176
	return C
M:
	ch = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[40])))
	if ci == 0 {
		goto c
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[41])))
	e = Fn1362(m, ck)
	a = m.M
	if e == 0 {
		goto e
	}
	cl = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[42])))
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
	Fn1408(m, ct, aL, aL)
	a = m.M
e:
	bt = m.G1
	Fn1375(m, bt+80333, 383, bt+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, ao+90986, b+48)
	a = m.M
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 24710
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, s+98279, b+64)
	a = m.M
	goto b
r:
	if uint32(l2+-7) < 4294967291 {
		goto H
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 81865
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, O+90986, b+32)
	a = m.M
	goto b
s:
	L = 0
	bN = m.G1
	bO = Fn1500(m, l3, l1+l2<<2, b+96, L, b+144, l2, E, bN+81865, L)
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
	al = r + 6863
	goto J
K:
	am = 2
	goto L
a:
	bu = m.G1
	Fn1375(m, bu+80333, d, bu+2201)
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
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[43])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[44])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[45])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[46])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[47])))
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
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[48])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[49])))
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
	ba = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[50])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[51])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[52])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[53])))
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
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[54])))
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
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cC, l, cD, aF, aG, aH, aI, cE, aJ, cF, aK, cG, cH, s, cI, cJ int32
	var aL, aM, aN, aO, cK, cL, cM, cN, aP, cO, aQ, cP, cQ, aR, aS, cR int32
	var aT, cS, aU, cT, cU, ai, aV, aW, b, cV, aX, cW, aY, cX, cY, t int32
	var aZ, cZ, c0, a0, a1, a2, c1, c2, c3, c4, aj, c5, a3, a4, c6, ak int32
	var c7, L, al, a5, c8, c9, N, a6, a7, da, db, a8, a9, ba, dc, dd int32
	var am, bb, bc, i, de, bd, df, be, dg, dh, u, bf, di, dj, bg, bh int32
	var bi, bj, dk, dl, dm, dn, bk, do, bl, dp, dq, bm, bn, dr, bo, ds int32
	var bp, dt, du, z, bq, br, j, dv, bs, dw, bt, dx, dy, v, bu, dz int32
	var dA, bv, bw, bx, dB, dC, dD, dE, an, dF, by, bz, dG, ao, dH, O int32
	var ap, bA, dI, dJ, P, bB, bC, dK, dL, bD, bE, bF, dM, dN, A, bG int32
	var bH, o, bI, dO, aq, dP, B, bJ, bK, dQ, dR, dS, bL, p, dT, dU int32
	var ar, as, bM, bN, bO, bP, bQ, bR, C, x, bS, n, bT, bU, bV, bW int32
	var bX, dV, dW, bY, bZ, b0, Q, dX, b1, b2, dY, R, at, S, T, b3 int32
	var U, k, D, q, r, dZ, d0, b4, d1, au, b5, av, b6, aw, b7, ax int32
	var b8, b9, d2, d3, d4, ca, cb, cc, cd, ce, cf, y, V, cg, ch, ci int32
	var cj, d5, d6, d7, W, ck, cl, w, E, F, G, H, I, J, cm, cn int32
	var ay, az, aA, aB, aC, aD, aE, X, Y, Z, aa, ab, ac, ad, co, cp int32
	var c, d, e, f, g, h, cq, ae, af, ag, ah, K, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB int32
	_ = d7
	cC = m.G0
	l = cC - 16
	m.G0 = l
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
I:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG + 1
J:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < aH {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aH + 1
K:
	aI = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < aI {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aI + 1
L:
	cE = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[55])))
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aK == 0 {
		goto M
	}
	cG = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l1, aJ)
	a = m.M
	s = cG
N:
	if s != 0 {
		goto O
	}
	c = l2
	d = l3
	e = l4
	f = l5
	g = 0
	h = 255
a:
	cq = m.G1
	Fn1639(m, cq+3570, h, cq+787)
	a = m.M
	ae = c
	af = d
	ag = e
	ah = f
	K = g
	cr = 0
P:
	if K == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
f:
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
q:
	m.G0 = l + 16
	return cr
M:
	cH = m.Env.PyObject_GetAttr(m, l1, aJ)
	a = m.M
	s = cH
	goto N
O:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[56])))
	aL = m.Env.PySequence_Contains(m, s, cJ)
	a = m.M
	if 0 <= aL {
		goto Q
	}
	w = s
	E = l2
	F = l3
	G = l4
	H = l5
	I = 255
	J = 0
b:
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cm {
		goto r
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cn
	if cn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	ay = E
	az = F
	aA = G
	aB = H
	aC = 0
	aD = I
	aE = J
R:
	if aE == 0 {
		c = ay
		d = az
		e = aA
		f = aB
		g = aC
		h = aD
		goto a
	}
	X = ay
	Y = az
	Z = aA
	aa = aB
	ab = aC
	ac = aD
	ad = aE
S:
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		c = X
		d = Y
		e = Z
		f = aa
		g = ab
		h = ac
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		c = X
		d = Y
		e = Z
		f = aa
		g = ab
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	c = X
	d = Y
	e = Z
	f = aa
	g = ab
	h = ac
	goto a
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if aL != 1 {
		b = l2
		goto g
	}
	aO = 0
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[56])))
	cM = m.Env.PyObject_HasAttrWithError(m, l1, cL)
	a = m.M
	switch cM + 1 {
	case 0:
		c = l2
		d = l3
		e = l4
		f = l5
		g = aO
		h = 256
		goto a
	case 1:
		goto T
	default:
	}
	cR = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[56])))
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aU == 0 {
		goto U
	}
	cT = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l1, aT)
	a = m.M
	ai = cT
V:
	if ai != 0 {
		goto W
	}
	c = l2
	d = l3
	e = l4
	f = l5
	g = aO
	h = 259
	goto a
g:
	cV = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[55])))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aY == 0 {
		goto X
	}
	cX = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, l1, aX)
	a = m.M
	t = cX
Y:
	if t != 0 {
		goto Z
	}
	c = b
	d = l3
	e = l4
	f = l5
	g = 0
	h = 260
	goto a
T:
	cN = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[56])))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if aQ == 0 {
		goto aa
	}
	cP = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l1, aP, l2)
	a = m.M
	aR = cP
ab:
	aS = 0
	if aS <= aR {
		b = l2
		goto g
	}
	c = l2
	d = l3
	e = l4
	f = l5
	g = aS
	h = 257
	goto a
aa:
	cQ = m.Env.PyObject_SetAttr(m, l1, aP, l2)
	a = m.M
	aR = cQ
	goto ab
U:
	cU = m.Env.PyObject_GetAttr(m, l1, aT)
	a = m.M
	ai = cU
	goto V
W:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
t:
	b = ai
	goto g
X:
	cY = m.Env.PyObject_GetAttr(m, l1, aX)
	a = m.M
	t = cY
	goto Y
Z:
	aZ = 0
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[57])))
	a0 = m.Env.PySequence_Contains(m, t, c0)
	a = m.M
	if !(aZ <= a0) {
		w = t
		E = b
		F = l3
		G = l4
		H = l5
		I = 260
		J = aZ
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if a0 != 1 {
		i = l4
		goto h
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[57])))
	c3 = m.Env.PyObject_GetOptionalAttr(m, l1, c2, l+8)
	a = m.M
	if c3 != 0 {
		goto ac
	}
	c4 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aj {
		a4 = aj
		goto ad
	}
	c5 = m.G5
	a3 = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = a3
	a4 = a3
ad:
	c6 = m.G5
	L = c6
	al = a4
ae:
	if 1073741823 < al {
		goto v
	}
	a5 = al + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	c8 = m.G5
	c9 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[57])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L != c8 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if a7 == 0 {
		goto ag
	}
	da = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, l1, N, l4)
	a = m.M
	a8 = da
ah:
	a9 = 0
	if a9 <= a8 {
		i = l4
		goto h
	}
	c = b
	d = l3
	e = l4
	f = l5
	g = a9
	h = 262
	goto a
h:
	de = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[55])))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if be == 0 {
		goto ai
	}
	dg = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l1, bd)
	a = m.M
	u = dg
aj:
	if u != 0 {
		goto ak
	}
	c = b
	d = l3
	e = i
	f = l5
	g = 0
	h = 265
	goto a
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ak == 0 {
		c = b
		d = l3
		e = l4
		f = l5
		g = 0
		h = 261
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	L = ak
	al = c7
	goto ae
af:
	ba = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ba == 0 {
		goto al
	}
	dc = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l1, N)
	a = m.M
	am = dc
am:
	if am != 0 {
		goto an
	}
	c = b
	d = l3
	e = l4
	f = l5
	g = 0
	h = 264
	goto a
ag:
	db = m.Env.PyObject_SetAttr(m, l1, N, l4)
	a = m.M
	a8 = db
	goto ah
al:
	dd = m.Env.PyObject_GetAttr(m, l1, N)
	a = m.M
	am = dd
	goto am
an:
	bb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
w:
	i = am
	goto h
ai:
	dh = m.Env.PyObject_GetAttr(m, l1, bd)
	a = m.M
	u = dh
	goto aj
ak:
	bf = 0
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[58])))
	bg = m.Env.PySequence_Contains(m, u, dj)
	a = m.M
	if !(bf <= bg) {
		w = u
		E = b
		F = l3
		G = i
		H = l5
		I = 265
		J = bf
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	if bg == 1 {
		goto ao
	}
	j = l3
c:
	dv = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[55])))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bt == 0 {
		goto ap
	}
	dx = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, l1, bs)
	a = m.M
	v = dx
aq:
	if v != 0 {
		goto ar
	}
	c = b
	d = j
	e = i
	f = l5
	g = 0
	h = 270
	goto a
ao:
	bj = 0
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	dm = m.Env.PyObject_HasAttrWithError(m, l1, dl)
	a = m.M
	switch dm + 1 {
	case 0:
		c = b
		d = l3
		e = i
		f = l5
		g = bj
		h = 266
		goto a
	case 1:
		goto as
	default:
	}
	dr = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[58])))
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bp == 0 {
		goto at
	}
	dt = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, l1, bo)
	a = m.M
	z = dt
au:
	if z != 0 {
		goto av
	}
	c = b
	d = l3
	e = i
	f = l5
	g = bj
	h = 269
	goto a
as:
	dn = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[58])))
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bl == 0 {
		goto aw
	}
	dp = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, l1, bk, l3)
	a = m.M
	bm = dp
ax:
	bn = 0
	if bm < bn {
		goto ay
	}
	j = l3
	goto c
aw:
	dq = m.Env.PyObject_SetAttr(m, l1, bk, l3)
	a = m.M
	bm = dq
	goto ax
ay:
	c = b
	d = l3
	e = i
	f = l5
	g = bn
	h = 267
	goto a
at:
	du = m.Env.PyObject_GetAttr(m, l1, bo)
	a = m.M
	z = du
	goto au
av:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bq {
		j = z
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = br
	if br != 0 {
		j = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	j = z
	goto c
ap:
	dy = m.Env.PyObject_GetAttr(m, l1, bs)
	a = m.M
	v = dy
	goto aq
ar:
	bu = 0
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[59])))
	bv = m.Env.PySequence_Contains(m, v, dA)
	a = m.M
	if !(bu <= bv) {
		w = v
		E = b
		F = j
		G = i
		H = l5
		I = 270
		J = bu
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto y
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if bv == 1 {
		goto az
	}
	o = l5
d:
	bI = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[60])))
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	dP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aq, dP)
	a = m.M
	if B == 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		p = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ + 1
	p = B
z:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dU = m.G43
	if dT == dU {
		goto aB
	}
	bQ = l + 12
	bR = -2147483647
	C = p
	x = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	bS = 0
	n = Fn1637(m, C, bQ, bR, bS)
	a = m.M
	if x == bS {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bV {
		goto A
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if n == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dV = m.G20
	if bX == dV {
		goto aD
	}
	dW = m.G21
	if bX != dW {
		goto aE
	}
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if bY <= 1073741823 {
		goto aF
	}
	U = 0
	k = n
	D = 0
k:
	q = U
	r = 0
l:
	if D != 0 {
		goto aG
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d0 = m.G20
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dZ != d0 {
		goto aH
	}
	if b4 <= q {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d1+q<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if b5 < 1073741824 {
		aw = au
		b7 = b5
		goto B
	}
	ax = au
C:
	y = ax
	V = q + 1
aI:
	if r == 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ci = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if ci != 0 {
		goto aJ
	}
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj + 3620
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, cj+63452, l)
	a = m.M
D:
	ay = b
	az = j
	aA = i
	aB = o
	aC = y
	aD = 276
	aE = k
	goto R
az:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[59])))
	dD = m.Env.PyObject_GetOptionalAttr(m, l1, dC, l+8)
	a = m.M
	if dD != 0 {
		goto aK
	}
	dE = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < an {
		bz = an
		goto aL
	}
	dF = m.G5
	by = an + 1
	*(*int32)(unsafe.Add(a, uint32(dF))) = by
	bz = by
aL:
	dG = m.G5
	O = dG
	ap = bz
aM:
	if 1073741823 < ap {
		goto E
	}
	bA = ap + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	dI = m.G5
	dJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[59])))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O != dI {
		goto aN
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if bC == 0 {
		goto aO
	}
	dK = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l1, P, l5)
	a = m.M
	bD = dK
aP:
	bE = 0
	if bD < bE {
		goto aQ
	}
	o = l5
	goto d
aK:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ao == 0 {
		c = b
		d = j
		e = i
		f = l5
		g = 0
		h = 271
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ao)))
	O = ao
	ap = dH
	goto aM
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if bF == 0 {
		goto aR
	}
	dM = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, l1, P)
	a = m.M
	A = dM
aS:
	if A != 0 {
		goto aT
	}
	c = b
	d = j
	e = i
	f = l5
	g = 0
	h = 274
	goto a
aO:
	dL = m.Env.PyObject_SetAttr(m, l1, P, l5)
	a = m.M
	bD = dL
	goto aP
aQ:
	c = b
	d = j
	e = i
	f = l5
	g = bE
	h = 272
	goto a
aR:
	dN = m.Env.PyObject_GetAttr(m, l1, P)
	a = m.M
	A = dN
	goto aS
aT:
	bG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < bG {
		o = A
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = bH
	if bH != 0 {
		o = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	o = A
	goto d
j:
	c = b
	d = j
	e = i
	f = o
	g = 0
	h = 275
	goto a
aA:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aU
	}
	dQ = m.G11
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bK, dR)
	a = m.M
	if dS == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bL = Fn1646(m, aq)
	a = m.M
	if bL == 0 {
		goto j
	}
	p = bL
	goto z
aB:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bN {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bN + 1
aW:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto F
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bQ = l + 8
	bR = 2
	C = ar
	x = as
	goto aC
G:
	if 1073741823 < at {
		U = R
		k = S
		D = T
		goto k
	}
	b3 = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		U = R
		k = S
		D = T
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	U = R
	k = S
	D = T
	goto k
aE:
	Q = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if Q != 0 {
		goto aX
	}
	b2 = 0
aY:
	w = n
	E = b
	F = j
	G = i
	H = o
	I = 275
	J = b2
	goto b
aF:
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	b0 = 0
	R = b0
	at = bZ
	S = n
	T = b0
	goto G
aZ:
	dY = *(*int32)(unsafe.Add(a, uint32(n)))
	R = -1
	at = dY
	S = Q
	T = b1
	goto G
aX:
	dX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	if b1 != 0 {
		goto aZ
	}
	b2 = Q
	goto aY
e:
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cb
	if cb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	cc = m.G5
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cd {
		cf = cc
		goto a0
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = cd + 1
	cf = ce
a0:
	ae = b
	af = j
	ag = i
	ah = o
	K = r
	cr = cf
	goto P
aG:
	b8 = m.T0[D].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if b8 != 0 {
		y = b8
		V = q
		goto aI
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto e
	}
	d2 = m.G22
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = Fn1661(m, b9, d3)
	a = m.M
	if d4 != 0 {
		goto a1
	}
	X = b
	Y = j
	Z = i
	aa = o
	ab = r
	ac = 275
	ad = k
	goto S
B:
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7 + 1
	ax = aw
	goto C
aH:
	if b4 <= q {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(k+16+q<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b6 {
		ax = av
		goto C
	}
	aw = av
	b7 = b6
	goto B
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		q = V
		r = y
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		q = V
		r = y
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	q = V
	r = y
	goto l
aJ:
	W = Fn1804(m, ci, y, b, j, i, o)
	a = m.M
	if W != 0 {
		goto a2
	}
	goto D
	goto D
}
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	do = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 98896
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, D+98279, b)
	a = m.M
b:
	bX = m.G1
	Fn1958(m, bX+61445, 734, bX+1003)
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
	Fn1958(m, bS+61445, e, bS+1003)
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	as = 743
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	v = Fn1968(m, ch, b+68, -2147483647, E)
	a = m.M
	if v == E {
		d = E
		e = as
		goto a
	}
	F = 0
	Fn2007(m, v, F, F, F)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[63])))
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
	b1 = Fn2256(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, b0+61545, T)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 98896
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, B+98279, b+32)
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
	aw = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[64])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[65])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[69])))
	V = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[70])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[71])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	aY = 0
	H = Fn1968(m, x, aW, aX, aY)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[64])))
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
	aO = Fn1978(m, V)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[66])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[67])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[73])))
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
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[67])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[74])))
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
	bv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[75])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[75])))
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
	r = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[76])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[77])))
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
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dp = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 31497
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	c9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	bs = o + 5792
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
	dc = m.Env.PyErr_Format(m, db, o+98279, b)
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
	Fn1958(m, b6+31463, 1540, b6+1003)
	a = m.M
	b7 = 0
x:
	m.G0 = b + 192
	return b7
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 31497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24710
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, H+98279, b+32)
	a = m.M
	goto c
a:
	bu = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[87])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	am = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[88])))
	if bv < 1 {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dd != 132 {
		goto m
	}
	bw = m.G1
	bx = bv + -1
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[88]))) = bx
	E = *(*int32)(unsafe.Add(a, uint32(bw+787972+bx<<2)+uint32(_consts[94])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	F = Fn2282(m, dh, dg+1085, di, c, dj, dk, dl)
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
	ca = Fn2256(m, l3, l1+l2<<2, b+64, P, b+128, l2, J, b9+31497, P)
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
	t = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[86])))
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
	C = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[86])))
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
	bs = o + 6863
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
	Fn1958(m, bT+31463, 1540, bT+1003)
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
func Fn3977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dr = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[95])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 55356
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 98896
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, R+98279, b)
	a = m.M
a:
	cq = m.G1
	Fn3792(m, cq+55261, 142, cq+969)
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
	K = cF + 969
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
	Fn3792(m, dp+55261, L, K)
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
	aA = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[96])))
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
	cu = Fn3958(m, l3, l1+l2<<2, b+56, b+52, l2, ag, ct+55356)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 55356
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 98896
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, P+98279, b+32)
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
	cK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[98])))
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
	cO = m.G63
	if aY == 0 {
		I = cN + 969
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
	an = cM + 969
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
	cQ = Fn3811(m, u, k)
	a = m.M
	ar = cQ
L:
	if ar == 0 {
		goto K
	}
v:
	a4 = m.G1
	Fn3792(m, a4+55261, am, an)
	a = m.M
	Fn3793(m, F, b+76, b+72, b+68)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[99])))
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
	I = c2 + 969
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
	I = cV + 969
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
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[100])))
	as = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[101])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[102])))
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
	A = dj + 969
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
	bY = c7 + 969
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
	I = da + 969
	J = 156
	goto c
P:
	de = m.G1
	bg = Fn3813(m, as)
	a = m.M
	if bg != 0 {
		g = bg
		goto O
	}
	I = de + 969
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
	dn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dn
	w = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[104])))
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
	A = do + 969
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
func Fn3978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b0, b, j, p, O, P, aq, Q, ar, R, as, S, at, T, au int32
	var U, av, V, aw, W, ax, X, ay, b1, b2, b3, b4, az, b5, b6, b7 int32
	var b8, aA, b9, ca, cb, cc, Y, aB, cd, Z, aC, aD, q, aE, k, aF int32
	var ce, aG, cf, aH, l, cg, aa, ch, ab, ci, ac, aI, ad, aJ, ae, aK int32
	var af, aL, ag, aM, ah, aN, ai, aO, aj, aP, ak, aQ, cj, ck, aR, cl int32
	var cm, cn, co, aS, cp, cq, cr, cs, al, aT, ct, am, aU, aV, r, aW int32
	var an, aX, cu, aY, cv, aZ, n, cw, a0, a1, cx, cy, cz, f, g, cA int32
	var cB, cC, cD, e, cE, c, a2, a3, a4, cF, cG, d, a5, a6, cH, a7 int32
	var cI, a8, cJ, cK, h, cL, cM, s, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, i, t, bp, bq, u, br, bs, v int32
	var bt, bu, w, bv, bw, x, bx, by, y, bz, bA, z, bB, bC, A, bD int32
	var bE, B, bF, bG, ao, C, cN, cO, cP, D, bH, bI, E, bJ, bK, F int32
	var bL, bM, G, bN, bO, H, bP, bQ, I, bR, bS, J, bT, bU, K, bV int32
	var bW, L, bX, bY, bZ, o int32
	var N, cQ, cR, cS, cT, cU int64
	_, _, _ = cw, cz, cP
	ap = 0
	b0 = m.G0
	b = b0 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	j = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ap {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 51440
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	cw = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto W
	}
	a0 = n + 5792
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 3 {
		goto Y
	}
	a1 = 9
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, n+98279, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto f
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto h
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bO
	if bO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto i
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	bZ = m.G1
	Fn3792(m, bZ+51394, 160, bZ+969)
	a = m.M
	o = 0
d:
	m.G0 = b + 160
	return o
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 51440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 24710
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, C+98279, b+32)
	a = m.M
	goto e
a:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
ab:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, cG, b+112, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if d == 0 {
		goto H
	}
	cH = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[112])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a8 == 0 {
		goto ac
	}
	cJ = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	h = cJ
ad:
	if h == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = m.Env.PyObject_VectorcallMethod(m, cM, b+112, int32(-2147483637), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if s == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		i = bh
		goto M
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	i = bj
M:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		goto v
	}
	bD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		o = i
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		o = i
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		o = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	o = i
	goto d
w:
	switch l2 + -3 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto ae
	default:
		goto V
	}
x:
	b1 = m.G1
	b2 = Fn3958(m, l3, l1+l2<<2, b+112, b+64, l2, O, b1+51440)
	a = m.M
	if b2 < 0 {
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if b3 != 0 {
		goto af
	}
	b4 = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < az {
		goto ag
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = az + 1
ag:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b6
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 != 0 {
		goto ah
	}
	b8 = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aA {
		goto ai
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aA + 1
ai:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cb != 0 {
		goto aj
	}
	cc = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[110])))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cd != 0 {
		goto al
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
al:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD != 0 {
		k = aD
		goto an
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	k = q
an:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aF != 0 {
		l = aF
		goto ap
	}
	ce = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < aG {
		goto aq
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = aG + 1
aq:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	l = aH
ap:
	if 2 < uint32(l2) {
		f = k
		g = l
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cg != 0 {
		goto ar
	}
	ao = l2
	goto n
y:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	goto x
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto y
A:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto z
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto A
C:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	goto B
D:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < at {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = at + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto C
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto D
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	goto E
U:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto F
ar:
	aa = l2 + 1
	if aa == 3 {
		f = k
		g = l
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+64+aa<<2)))
	if ch == 0 {
		ao = aa
		goto n
	}
	ab = l2 + 2
	if ab == 3 {
		f = k
		g = l
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b+64+ab<<2)))
	if ci == 0 {
		ao = ab
		goto n
	}
	f = k
	g = l
	goto a
N:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cj != 0 {
		goto aE
	}
	ck = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aR {
		goto aF
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aR + 1
aF:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cn != 0 {
		goto aG
	}
	co = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aS {
		goto aH
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aS + 1
aH:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cr != 0 {
		goto aI
	}
	cs = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[110])))
	aT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aT + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
aI:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ct != 0 {
		goto aK
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
aK:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aV != 0 {
		an = aV
		goto aM
	}
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aW + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	an = r
aM:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX != 0 {
		f = an
		g = aX
		goto a
	}
	cu = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aY {
		goto aO
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aY + 1
aO:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	f = an
	g = aZ
	goto a
O:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto N
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	goto O
Q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	goto P
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	goto Q
S:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto R
ae:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto S
W:
	a0 = n + 6863
	goto X
Y:
	a1 = 3
	goto Z
b:
	bo = m.G1
	Fn3792(m, bo+51394, 164, bo+969)
	a = m.M
	i = 0
	goto M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto T
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if d == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
ac:
	cK = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	h = cK
	goto ad
}
func Fn3989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b7, b, i, o, Q, R, ax, S, ay, T, az, U, aA, V, aB int32
	var W, aC, X, aD, Y, aE, Z, aF, b8, b9, ca, cb, aG, cc, cd, ce int32
	var cf, aH, cg, ch, ci, aa, aI, aJ, p, aK, g, aL, cj, aM, ck, aN int32
	var h, cl, ab, cm, ac, cn, ad, co, ae, aO, af, aP, ag, aQ, ah, aR int32
	var ai, aS, aj, aT, ak, aU, al, aV, am, aW, cp, cq, aX, cr, cs, ct int32
	var cu, aY, cv, cw, cx, an, aZ, a0, q, a1, ao, a2, cy, a3, cz, a4 int32
	var j, cA, a5, a6, cB, cC, cD, d, e, a7, r, ap, aq, ar, as, at int32
	var au, av, a8, cE, a9, ba, s, cF, cG, bb, bc, bd, be, c, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, cH, k, cI, cJ, cK, cL, cM, t, bo int32
	var bp, l, bq, br, bs, bt, bu, bv, f, u, bw, bx, v, by, bz, w int32
	var bA, bB, x, bC, bD, y, bE, bF, z, bG, bH, A, bI, bJ, B, bK int32
	var bL, C, bM, bN, D, E, cN, cO, cP, F, bO, bP, G, bQ, bR, H int32
	var bS, bT, I, bU, bV, J, bW, bX, K, bY, bZ, L, b0, b1, N, b2 int32
	var b3, O, b4, b5, b6, n int32
	var P, cQ, cR, cS, cT, cU int64
	_, _, _, _ = cA, cD, cF, cP
	aw = 0
	b7 = m.G0
	b = b7 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aw
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	i = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cU
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aw {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto f
	}
	if Q == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 91460
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24710
	cA = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto Q
	}
	a5 = j + 5792
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 4 {
		goto S
	}
	a6 = 9
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, j+98279, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if G == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if I == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if J == 0 {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if K == 0 {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto k
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if L == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if N == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if O == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	b6 = m.G1
	Fn3792(m, b6+91414, 219, b6+969)
	a = m.M
	n = 0
c:
	m.G0 = b + 160
	return n
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 91460
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24710
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, E+98279, b+32)
	a = m.M
	goto f
a:
	a7 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[119])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	as = *(*int32)(unsafe.Add(a, uint32(b)+124))
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[120])))
	if a8 < 1 {
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if cE != 84 {
		goto H
	}
	a9 = m.G1
	ba = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[120]))) = ba
	s = *(*int32)(unsafe.Add(a, uint32(a9+802388+ba<<2)+2828))
	base.MemoryFill(m, s, int32(0), int32(84))
	cF = m.Env.PyObject_Init(m, s, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
U:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	bf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bf {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bf + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = au
	bg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bg {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bg + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	bh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bh {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bh + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bi {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bi + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bk {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ap
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bl {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bl + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bm + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
ad:
	cH = m.G2
	k = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	t = Fn3991(m, cI, cH+2145, cJ, c, cK, cL, cM)
	a = m.M
	if t == 0 {
		l = c
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		f = t
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp == 0 {
		bu = c
		bv = t
		goto I
	}
	f = t
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bz
	if bz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bB
	if bB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	C = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if C == 0 {
		n = f
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		n = f
		goto c
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = f
	goto c
x:
	switch l2 + -4 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto ae
	default:
		goto P
	}
y:
	b8 = m.G1
	b9 = Fn3958(m, l3, l1+l2<<2, b+64, b+112, l2, Q, b8+91460)
	a = m.M
	if b9 < 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ca != 0 {
		goto af
	}
	cb = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aG {
		goto ag
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aG + 1
ag:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
af:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ce != 0 {
		goto ah
	}
	cf = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aH {
		goto ai
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = aH + 1
ai:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ch
ah:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ci != 0 {
		goto aj
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ != 0 {
		g = aJ
		goto al
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aK + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	g = p
al:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aL != 0 {
		h = aL
		goto an
	}
	cj = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aM {
		goto ao
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = aM + 1
ao:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	h = aN
an:
	if 3 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cl != 0 {
		goto ap
	}
	D = l2
	goto d
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto y
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto z
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto A
C:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	goto B
D:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	goto C
E:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	goto D
F:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	goto E
G:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	goto F
O:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ax {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	goto G
ap:
	ab = l2 + 1
	if ab == 4 {
		d = h
		e = g
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if cm == 0 {
		D = ab
		goto d
	}
	ac = l2 + 2
	if ac == 4 {
		d = h
		e = g
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+112+ac<<2)))
	if cn == 0 {
		D = ac
		goto d
	}
	ad = l2 + 3
	if ad == 4 {
		d = h
		e = g
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+112+ad<<2)))
	if co == 0 {
		D = ad
		goto d
	}
	d = h
	e = g
	goto a
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aU {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aV + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aW + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	cp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cp != 0 {
		goto aD
	}
	cq = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aX {
		goto aE
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aX + 1
aE:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cs
aD:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ct != 0 {
		goto aF
	}
	cu = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aY {
		goto aG
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aY + 1
aG:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cx != 0 {
		goto aH
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
aH:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a0 != 0 {
		ao = a0
		goto aJ
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	ao = q
aJ:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a2 != 0 {
		d = a2
		e = ao
		goto a
	}
	cy = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < a3 {
		goto aL
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = a3 + 1
aL:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	d = a4
	e = ao
	goto a
K:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aS {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	goto J
L:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aR {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aR + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	goto K
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aQ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aQ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	goto L
N:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	goto M
ae:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aO + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	goto N
Q:
	a5 = j + 6863
	goto R
S:
	a6 = 4
	goto T
I:
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	f = bv
	goto e
o:
	bq = m.G1
	Fn3792(m, bq+91414, 219, bq+969)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		f = 0
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	bt = 0
	if bs != 0 {
		f = bt
		goto e
	}
	bu = l
	bv = bt
	goto I
H:
	cG = *(*int32)(unsafe.Add(a, uint32(r)+152))
	bb = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if bb != 0 {
		c = bb
		goto U
	}
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		l = bc
		goto o
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	l = be
	goto o
}
func Fn4249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	dB = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 34975
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 24710
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, Q+98279, b)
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
	Fn4117(m, b4+34946, 429, b4+1880)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 34975
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24710
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, Z+98279, b+32)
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[128])))
	aO = Fn4231(m, c, ck)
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
	aP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[129])))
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
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[129])))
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
	Fn4117(m, bT+34946, i, bT+1880)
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
	cd = Fn4188(m, l3, aC, b+56, b+72, l2, P, cc+34975)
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
	b8 = Fn4188(m, l3, aC, b+56, b+72, l2, P, b7+34975)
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
	bh = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[130])))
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
	cs = Fn4250(m, c, d)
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
	cK = Fn4251(m, c, d)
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
	cP = Fn4253(m, c, d)
	a = m.M
	g = cP
	goto a
aD:
	cL = m.G38
	if a6 != cL {
		goto e
	}
	cM = Fn4252(m, c, d)
	a = m.M
	g = cM
	goto a
aE:
	cQ = m.G37
	if a7 != cQ {
		goto e
	}
	cR = Fn4254(m, c, d)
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
	t = Fn4128(m, dh, b+60, -2147483647)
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
	de = Fn4197(m, dd)
	a = m.M
	az = de
	goto H
aF:
	db = m.G35
	if bm != db {
		goto E
	}
	dc = Fn4255(m, n, e)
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
	bK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[131])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[130])))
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
	bC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[130])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[131])))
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
func Fn4267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dh = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 67568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 98896
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, I+98279, b)
	a = m.M
b:
	bY = m.G1
	Fn4117(m, bY+67539, 536, bY+1880)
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[134])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[135])))
	U = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[136])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[137])))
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
	Fn4117(m, bV+67539, d, bV+1880)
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
	ac = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[133])))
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
	b2 = Fn4188(m, l3, l1+l2<<2, b+64, b+60, l2, R, b1+67568)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 67568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 98896
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, G+98279, b+32)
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
	cM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[135])))
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[138])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[139])))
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
	av = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[140])))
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
	au = Fn4133(m, U)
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	J = Fn4128(m, x, aH, aI)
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
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[133])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[142])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[140])))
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
	a7 = Fn4133(m, Y)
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[143])))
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
	bi = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[133])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[144])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[145])))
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
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[146])))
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
	bx = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[147])))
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
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[148])))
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
func Fn5800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	df = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 68729
	cF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aQ = t + 5792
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
	aS = t + 24710
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, t+98279, b)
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
	Fn5725(m, a1+68722, 256, a1+2436)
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
	Fn5725(m, b2+68722, g, b2+2436)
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
	c = Fn5724(m, w, a8, a9)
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
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[153])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[154])))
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
	ci = Fn5771(m, l3, l1+l2<<2, b+96, b+64, l2, W, ch+68729)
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
	B = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[152])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 68729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 98896
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, C+98279, b+32)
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
	F = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[152])))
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
	aQ = t + 6863
	goto U
V:
	aR = 1
	goto W
X:
	aS = t + 98896
	goto Y
y:
	a3 = Fn5731(m, ai)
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
	cU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[153])))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[156])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[157])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[153])))
	am = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[156])))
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
	bA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[158])))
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
	s = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[159])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[155])))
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
	br = Fn5731(m, al)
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
	bz = Fn5731(m, am)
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
func Fn5883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[162])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 13569
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aU = t + 5792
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
	cE = m.Env.PyErr_Format(m, cD, t+98279, b)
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
	Fn5841(m, ck+13562, 4, ck+847)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 13569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 24710
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, Y+98279, b+32)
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
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[164])))
	J = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[165])))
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
	Q = Fn5864(m, y, bE, bF)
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
	Fn5841(m, bW+13562, e, bW+847)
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
	co = Fn5884(m, l3, l1+l2<<2, b+96, b+64, l2, af, cn+13569)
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
	C = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[163])))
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
	I = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[163])))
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
	aU = t + 6863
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[167])))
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
	i = Fn5864(m, n, K, L)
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
	a0 = Fn5849(m, J)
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
	a3 = Fn5849(m, J)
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
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[166])))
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
func Fn5905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[162])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 13659
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 24710
	cB = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	aU = t + 5792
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
	cE = m.Env.PyErr_Format(m, cD, t+98279, b)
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
	Fn5841(m, ck+13652, 57, ck+847)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 13659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 24710
	cX = m.G10
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, Y+98279, b+32)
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
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[164])))
	J = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[168])))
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
	Q = Fn5864(m, y, bE, bF)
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
	Fn5841(m, bW+13652, e, bW+847)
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
	co = Fn5884(m, l3, l1+l2<<2, b+96, b+64, l2, af, cn+13659)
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
	C = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[163])))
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
	I = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[163])))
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
	aU = t + 6863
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[167])))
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
	i = Fn5864(m, n, K, L)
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
	a0 = Fn5849(m, J)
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
	a3 = Fn5849(m, J)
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
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[166])))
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
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, cK, b, a3, Z, a4, az, a5, aA, a6, aB, a7, aC, cL, cM, aD int32
	var a8, aE, a9, aF, ba, aa, cN, cO, cP, aG, cQ, cR, bb, bc, aH, aI int32
	var cS, aJ, aK, x, y, cT, cU, cV, cW, bd, ab, z, cX, aL, cY, cZ int32
	var be, c0, h, bf, bg, c1, c2, c, G, d, H, bh, bi, aM, bj, c3 int32
	var g, bk, bl, n, c4, aN, o, c5, bm, aO, bn, aP, bo, c6, e, p int32
	var f, bp, c7, c8, I, J, bq, br, aQ, aR, bs, bt, j, ac, ad, q int32
	var A, bu, bv, bw, bx, c9, by, bz, bA, bB, bC, bD, bE, da, db, K int32
	var dc, r, k, dd, bF, de, df, dg, dh, di, aS, bG, aT, bH, dj, bI int32
	var aU, bJ, dk, dl, aV, dm, ae, bK, af, bL, bM, bN, bO, ag, bP, bQ int32
	var bR, bS, ah, bT, bU, bV, ai, bW, bX, bY, bZ, L, N, aj, b0, b1 int32
	var O, P, b2, b3, aW, aX, b4, b5, l, s, ak, al, b6, b7, b8, b9 int32
	var ca, dn, do, cb, cc, dp, cd, ce, am, aY, aZ, a0, a1, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, Q, R, S, T, U, V, dq, B, C int32
	var D, E, F, an, ao, ap, aq, ar, cp, cq, i, t, u, v, w, cr int32
	var cs, ct, cu, cv, cw, as, cx, cy, at, cz, cA, au, cB, cC, W, av int32
	var dr, ds, dt, aw, cD, cE, ax, cF, cG, ay, cH, cI, cJ, X, Y int32
	var du, dv int64
	_, _ = cP, dt
	a2 = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a3 = m.G1
	du = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	if l3 == a2 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto b
	}
	if Z == 0 {
		goto F
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 48035
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 24710
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aa+98279, b)
	a = m.M
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cF {
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG
	if cG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
k:
	cJ = m.G1
	Fn6817(m, cJ+48024, 534, cJ+2180)
	a = m.M
	X = b
	Y = 0
d:
	m.G0 = X + 96
	return Y
b:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 48035
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 24710
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+98279, b+32)
	a = m.M
	goto b
U:
	W = y + 2
	goto a
V:
	W = y + 3
	goto a
W:
	W = l2 + aI
	goto a
e:
	ab = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	be = 536
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	h = Fn6806(m, c0, b+64, 2)
	a = m.M
	if h != 0 {
		goto X
	}
	bf = 0
	aY = bf
	aZ = ab + 2180
	a0 = bf
	a1 = be
I:
	ck = aY
	cl = aZ
	cm = a0
	cn = a1
	co = 0
Y:
	Q = ck
	R = cl
	S = cm
	T = 0
	U = cn
	V = co
f:
	dq = m.G1
	Fn6817(m, dq+48024, U, R)
	a = m.M
	B = Q
	C = S
	D = T
	E = V
	F = 0
g:
	if B == 0 {
		i = b
		t = C
		u = D
		v = E
		w = F
		goto l
	}
	an = B
	ao = C
	ap = D
	aq = E
	ar = F
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		i = b
		t = ao
		u = ap
		v = aq
		w = ar
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		i = b
		t = ao
		u = ap
		v = aq
		w = ar
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	i = b
	t = ao
	u = ap
	v = aq
	w = ar
l:
	if t == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if v == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if as == 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cx {
		goto p
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cy
	if cy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if at == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if au == 0 {
		X = i
		Y = w
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		X = i
		Y = w
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		X = i
		Y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	X = i
	Y = w
	goto d
J:
	bb = 3
	bc = l2 & bb
	if bc == bb {
		aK = l2
		goto aa
	}
	aH = b + 80 + l2<<2
	aI = 0
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cS == 0 {
		goto W
	}
	aJ = aI + 1
	if bc^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto ab
	}
	aK = l2 + aJ
aa:
	if uint32(l2) < 3 {
		goto e
	}
	x = b + 80 + aK<<2
	y = aK
ac:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if cT == 0 {
		W = y
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cU != 0 {
		goto ad
	}
	W = y + 1
	goto a
R:
	aG = 0
	cQ = m.G1
	cR = Fn7073(m, l3, a4, b+64, aG, b+80, l2, Z, cQ+48035, aG)
	a = m.M
	if cR < aG {
		goto b
	}
	goto J
F:
	if l2 != 3 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	goto e
G:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = 0
	cL = m.G1
	cM = Fn7073(m, l3, a4, b+64, aC, b+80, l2, Z, cL+48035, aC)
	a = m.M
	if cM < aC {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto J
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a6 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a6 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	goto G
S:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a5 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a5 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	goto H
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cV == 0 {
		goto U
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cW == 0 {
		goto V
	}
	bd = y + 4
	if bd != 3 {
		x = x + 16
		y = bd
		goto ac
	}
	goto e
K:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	ck = c
	cl = cg
	cm = ch
	cn = ci
	co = cj
	goto Y
X:
	bg = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[172])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[171])))
	c = Fn6807(m, h, c2)
	a = m.M
	if c == 0 {
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	d = Fn6807(m, h, c1)
	a = m.M
	if d == 0 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	if H == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bj {
		g = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bj + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	g = c3
ak:
	if h != 0 {
		goto al
	}
	bk = 536
am:
	bl = b + 68
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aN = c4
an:
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	if o == 0 {
		goto ao
	}
	c5 = m.G5
	if o != c5 {
		goto ap
	}
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bm != 0 {
		aN = bm
		goto an
	}
	aO = 0
	e = aO
	p = aO
	f = aO
aq:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = m.G43
	if c7 == c8 {
		goto as
	}
	j = 0
	ac = bl
	ad = -2147483646
	q = c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	A = Fn6815(m, q, ac, ad)
	a = m.M
	if j == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	c9 = m.G1
	if A == 0 {
		goto at
	}
	if f == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
au:
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G43
	if da == db {
		goto av
	}
	l = 0
	s = d
	ak = -2147483646
	al = bl
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	b6 = Fn6815(m, s, al, ak)
	a = m.M
	if l == 0 {
		goto z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dn = m.G1
	if b6 == 0 {
		goto aw
	}
	an = c
	ao = d
	ap = A
	aq = g
	ar = b6
	goto Z
L:
	do = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if cb <= 1073741823 {
		goto ax
	}
	aY = c
	aZ = do + 2180
	a0 = 0
	a1 = be
	goto I
al:
	bk = 0
	goto am
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bn + 1
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bo + 1
az:
	c6 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	e = c6
	p = o
	f = aP
	goto aq
as:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bq + 1
aA:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = br + 1
aB:
	aQ = 3
	aR = b + 64
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		j = J
		ac = aR
		ad = aQ
		q = I
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		j = J
		ac = aR
		ad = aQ
		q = I
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = J
	ac = aR
	ad = aQ
	q = I
	goto t
av:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
aC:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b3 + 1
aD:
	aW = 3
	aX = b + 64
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		l = P
		s = O
		ak = aW
		al = aX
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		l = P
		s = O
		ak = aW
		al = aX
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = P
	s = O
	ak = aW
	al = aX
	goto y
at:
	K = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dc = m.G4
	if K == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	if r != k {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	af = K
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = p
	if ag == 0 {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ah = 0
	if e != 0 {
		goto aH
	}
	B = c
	C = d
	D = ah
	E = g
	F = z
	goto g
h:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = p
	if ai == 0 {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if A != 0 {
		goto aI
	}
	L = 539
aJ:
	if A != 0 {
		goto aK
	}
	N = c9 + 2180
aL:
	aj = 0
	if e == aj {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	cf = e
	cg = N
	ch = d
	ci = L
	cj = g
	goto K
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if bF&67108864 == 0 {
		goto aM
	}
	de = Fn7119(m, r, k)
	a = m.M
	aV = de
P:
	if aV == 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+88))
	ae = dm
Q:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bK
	if ae == bK {
		goto A
	}
	af = ae
	goto aF
aM:
	df = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	if -1 < dg {
		goto i
	}
	if -1 < bF {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if dh&1073741824 == 0 {
		goto i
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if di&64 == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if aS == 0 {
		goto aN
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if bG < 1 {
		goto h
	}
	aT = aS + 16
	bH = bG
aO:
	dj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dj == k {
		ae = K
		goto Q
	}
	bI = bH + -1
	if bI == 0 {
		goto h
	}
	aT = aT + 4
	bH = bI
	goto aO
i:
	dl = m.Env.PyErr_GivenExceptionMatches(m, r, k)
	a = m.M
	aV = dl
	goto P
aN:
	aU = r
aP:
	if aU == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if bJ != k {
		aU = bJ
		goto aP
	}
	ae = K
	goto Q
aQ:
	dk = m.G14
	aV = base.B2i32(k == dk)
	goto P
aH:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(bT <= 1073741823) {
		B = c
		C = d
		D = ah
		E = g
		F = z
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		B = c
		C = d
		D = ah
		E = g
		F = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	B = c
	C = d
	D = ah
	E = g
	F = z
	goto g
aI:
	L = bk
	goto aJ
aK:
	N = 0
	goto aL
aw:
	Q = c
	R = dn + 2180
	S = d
	T = A
	U = 542
	V = g
	goto f
ax:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	dp = m.G1
	cd = dp + 2180
	ce = 536
	am = 0
	if cc == am {
		cf = h
		cg = cd
		ch = am
		ci = ce
		cj = am
		goto K
	}
	aY = c
	aZ = cd
	a0 = am
	a1 = ce
	goto I
}
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cs, b, ct, ad, ae, az, af, cu, cv, l, F, cw, cx, cy, G int32
	var aA, f, aB, aC, cz, ag, cA, s, aD, H, cB, cC, cD, aE, aF, aG int32
	var cE, cF, cG, aH, i, cH, cI, ah, ai, aI, aJ, aK, aL, aM, t, q int32
	var aN, aO, c, aP, aQ, aR, aS, aT, cJ, aj, cK, u, aU, aV, cL, cM int32
	var cN, aW, j, cO, cP, ak, al, aX, aY, aZ, a0, a1, v, r, a2, d int32
	var a3, a4, a5, a6, a7, cQ, cR, a8, a9, I, ba, cS, bb, am, bc, bd int32
	var w, cT, cU, cV, cW, be, bf, bg, cX, cY, cZ, J, bh, an, bi, bj int32
	var ao, bk, x, y, bl, bm, h, bn, bo, c0, ap, n, z, c1, c2, bp int32
	var bq, br, bs, bt, e, g, bu, bv, bw, bx, by, bz, c3, c4, c5, c6 int32
	var c7, c8, c9, A, da, db, K, bA, bB, bC, bD, bE, bF, dc, bG, dd int32
	var bH, de, df, k, bI, bJ, bK, dg, dh, di, dj, dk, dl, dm, o, bL int32
	var bM, dn, bN, do, bO, dp, dq, bP, bQ, bR, bS, L, bT, bU, bV, B int32
	var aq, ar, as, bW, bX, bY, bZ, b0, b1, dr, b2, b3, ds, dt, du, b4 int32
	var b5, b6, b7, at, au, av, N, aw, ax, b8, b9, O, P, Q, R, S int32
	var ca, cb, T, U, p, V, cc, cd, ce, cf, W, X, Y, cg, Z, aa int32
	var ch, C, ci, cj, ck, cl, cm, D, ab, cn, co, ac, cp, cq, cr, E int32
	var dv int64
	_, _, _, _, _, _, _ = cy, cD, cW, cZ, c7, dk, du
	ay = 0
	cs = m.G0
	b = cs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	ct = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	if l3 == ay {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 65397
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 98896
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, H+98279, b+80)
	a = m.M
a:
	cr = m.G1
	Fn7966(m, cr+65370, 1791, cr+1698)
	a = m.M
	E = 0
b:
	m.G0 = b + 144
	return E
r:
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac == 0 {
		E = D
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		E = D
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		E = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	E = D
	goto b
t:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if C == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = ch
	ab = ci
	goto r
c:
	ch = 0
	C = Z
	ci = aa
	goto t
d:
	cg = m.G1
	Fn7966(m, cg+65370, W, cg+1698)
	a = m.M
	Z = X
	aa = Y
	goto c
h:
	W = 1800
	X = 0
	Y = f
	goto d
W:
	cf = m.G1
	Fn7966(m, cf+65370, 1800, cf+1698)
	a = m.M
	Z = 0
	aa = f
	goto c
e:
	if p == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ce = m.G1
	Fn7966(m, ce+65370, V, ce+1698)
	a = m.M
	Z = T
	aa = U
	goto c
v:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		T = P
		U = Q
		p = R
		V = S
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		T = P
		U = Q
		p = R
		V = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = P
	U = Q
	p = R
	V = S
	goto e
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if at == 0 {
		T = au
		U = av
		p = aw
		V = ax
		goto e
	}
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	goto v
y:
	at = b5
	au = 0
	av = f
	N = n
	aw = b6
	ax = b7
	goto w
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	dr = Fn8220(m)
	a = m.M
	if dr != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b2 = m.G1
	if n != 0 {
		goto Y
	}
	b3 = 24710
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2 + b3
	ds = m.G25
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, b2+49421, b+64)
	a = m.M
X:
	if n == 0 {
		goto W
	}
	b4 = 0
	b5 = b4
	b6 = b4
	b7 = 1800
	goto y
j:
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	bY = m.G1
	Fn7966(m, bY+65370, as, bY+1698)
	a = m.M
	Z = aq
	aa = ar
	goto c
C:
	B = k
	aq = e
	ar = g
	as = 1802
	goto j
k:
	bV = m.G1
	Fn7966(m, bV+65370, 1799, bV+1698)
	a = m.M
	D = 0
	ab = f
	goto r
l:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cI = m.G43
	if cH == cI {
		goto aa
	}
	aM = b + 140
	t = i
	q = 0
	aN = -2147483648
ab:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = q
	c = Fn7958(m, t, aM, aN)
	a = m.M
	if q == aO {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if c == 0 {
		goto k
	}
	aT = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[175])))
	aj = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[177])))
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, aj, cK)
	a = m.M
	if u == 0 {
		goto ac
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		j = u
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
	j = u
E:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G43
	if cO == cP {
		goto ad
	}
	a1 = b + 140
	v = j
	r = 0
	a2 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	d = Fn7958(m, v, a1, a2)
	a = m.M
	if r == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if d == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G21
	if a7 == cQ {
		goto af
	}
	cR = m.G20
	if a7 != cR {
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != 2 {
		w = a8
		goto G
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		bb = a9
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ba + 1
	cS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = cS
ah:
	am = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if bc <= 1073741823 {
		bj = I
		ao = am
		bk = bc
		goto H
	}
	x = I
	y = am
I:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		e = x
		g = y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm == 0 {
		br = d
		bs = x
		bt = y
		goto J
	}
	e = x
	g = y
f:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if by == 0 {
		goto aj
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz != 0 {
		goto ak
	}
aj:
	c3 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	c4 = m.G1
	c5 = m.G10
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+67404, b)
	a = m.M
al:
	O = c
	P = e
	Q = g
	R = 0
	S = 1801
	goto v
am:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto an
	}
	cE = m.G11
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aG, cF)
	a = m.M
	if cG == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aH = Fn7969(m, ag)
	a = m.M
	if aH == 0 {
		goto k
	}
	i = aH
	goto l
ao:
	if l == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
o:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
ap:
	aC = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[175])))
	ag = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[176])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ag, cA)
	a = m.M
	if s == 0 {
		goto am
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		i = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aD + 1
	i = s
	goto l
p:
	if l2 != 1 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	f = G
	goto o
q:
	af = 0
	cu = m.G1
	cv = Fn8112(m, l3, l1+l2<<2, b+136, af, b+132, l2, ad, cu+65397, af)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cv < af {
		goto ao
	}
	if l2 != 0 {
		f = l
		goto o
	}
	if l != 0 {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F + 65397
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F + 98896
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, F+98279, b+112)
	a = m.M
	goto a
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	goto q
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
at:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto L
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	aM = b + 136
	t = ah
	q = ai
	aN = 1
	goto ab
ac:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto au
	}
	cL = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aV, cM)
	a = m.M
	if cN == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aW = Fn7969(m, aj)
	a = m.M
	if aW == 0 {
		goto h
	}
	j = aW
	goto E
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	a1 = b + 136
	v = ak
	r = al
	a2 = 2
	goto ae
J:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = bs
	g = bt
	goto f
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	n = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if n != 0 {
		goto ay
	}
	bZ = 0
	goto z
O:
	B = d
	aq = 0
	ar = f
	as = 1800
	goto j
ag:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto ax
	}
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk + 1
	x = bj
	y = ao
	goto I
az:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bh + 1
aA:
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741824 <= bi {
		x = J
		y = an
		goto I
	}
	bj = J
	ao = an
	bk = bi
	goto H
G:
	if w < 3 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cT = m.G1
	cU = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, cT+98363, b+32)
	a = m.M
	goto O
af:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bd == 2 {
		goto az
	}
	w = bd
	goto G
aB:
	be = 0
	if w < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	bf = m.G1
	if w == 1 {
		goto aD
	}
	bg = 24710
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf + bg
	cX = m.G25
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, bf+49421, b+48)
	a = m.M
aC:
	B = d
	aq = be
	ar = f
	as = 1800
	goto j
aD:
	bg = 98896
	goto aE
ay:
	z = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		bZ = 1
		goto z
	}
	c1 = m.T0[ap].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c2 = Fn8223(m, c1, 2)
	a = m.M
	if !(0 <= c2) {
		b5 = z
		b6 = h
		b7 = 1800
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		e = n
		g = z
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		e = n
		g = z
		goto f
	}
	br = h
	bs = n
	bt = z
	goto J
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	K = m.Env.PyObject_VectorcallMethod(m, db, b+136, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto P
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if K != 0 {
		goto aG
	}
	W = 1801
	X = e
	Y = g
	goto d
ak:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[179])))
	A = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, e, c9)
	a = m.M
	if A != 0 {
		goto aF
	}
	goto al
aG:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	dc = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[180])))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bH == 0 {
		goto aH
	}
	de = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, e, bG)
	a = m.M
	k = de
aI:
	if k != 0 {
		goto aJ
	}
	W = 1802
	X = e
	Y = g
	goto d
aH:
	df = m.Env.PyObject_GetAttr(m, e, bG)
	a = m.M
	k = df
	goto aI
aJ:
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+56))
	if bJ == 0 {
		goto aK
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK != 0 {
		goto aL
	}
aK:
	dg = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	dh = m.G1
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+67404, b+16)
	a = m.M
	goto C
aL:
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[179])))
	o = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, k, dm)
	a = m.M
	if o == 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	dn = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[180])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bO == 0 {
		goto aM
	}
	dp = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, o)
	a = m.M
	bP = dp
aN:
	bQ = 0
	if bQ <= bP {
		goto aO
	}
	at = 0
	au = e
	av = g
	N = o
	aw = bQ
	ax = 1802
	goto w
aM:
	dq = m.Env.PyObject_SetAttr(m, c, bN, o)
	a = m.M
	bP = dq
	goto aN
aO:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if L == 0 {
		W = 1803
		X = e
		Y = g
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = g
	ch = L
	C = e
	ci = g
	goto t
Y:
	b3 = 98896
	goto Z
}
