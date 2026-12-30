//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p64"
	"unsafe"
)

func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, dD, b, dE, ao, ap, a3, dF, dG, t, Y, dH, dI, dJ, Z, a4 int32
	var g, a5, a6, a7, dK, aq, dL, E, a8, aa, dM, dN, dO, a9, ba, bb int32
	var dP, dQ, dR, ar, bc, F, bd, be, bf, bg, bh, dS, as, dT, G, bi int32
	var bj, dU, dV, dW, at, H, bk, bl, bm, bn, bo, dX, dY, bp, bq, dZ int32
	var d0, ab, br, bs, c, bt, d1, au, d2, ac, bu, bv, d3, d4, d5, bw int32
	var bx, by, d6, av, d7, I, bz, bA, d8, d9, ea, bB, n, eb, ec, aw int32
	var ax, bC, bD, bE, bF, A, J, bG, bH, ed, bI, bJ, bK, bL, ay, K int32
	var u, ee, ef, ad, az, bM, bN, bO, bP, bQ, B, L, bR, k, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, eg, eh, ei, ej, b0, b1, b2, b3, b4, b5 int32
	var ek, b6, el, aA, em, N, b7, b8, en, eo, ep, aB, b9, ca, eq, aC int32
	var er, O, cb, cc, es, et, eu, cd, aD, ev, aE, ew, P, ce, cf, ex int32
	var ey, ez, cg, aF, ch, ci, aG, cj, ck, cl, eA, eB, cm, aH, s, eC int32
	var aI, v, eD, cn, aJ, co, aK, cp, eE, C, o, p, eF, cq, eG, cr int32
	var eH, eI, D, eJ, Q, eK, eL, eM, eN, cs, ae, ct, cu, cv, cw, cx int32
	var cy, cz, cA, eO, eP, cB, cC, w, cD, eQ, eR, cE, cF, cG, aL, cH int32
	var cI, aM, cJ, cK, aN, cL, cM, cN, cO, eS, eT, aO, aP, cP, cQ, cR int32
	var R, af, aQ, S, cS, cT, q, aR, eU, aS, eV, cU, eW, eX, cV, aT int32
	var eY, eZ, e0, e1, cW, aU, T, cX, cY, e2, e3, h, cZ, c0, c1, aV int32
	var U, V, e4, c2, c3, c4, c5, aW, e5, i, x, c6, c7, e6, ag, ah int32
	var aX, r, aY, c8, e7, c9, da, aZ, e8, W, a0, db, e9, dc, dd, fa int32
	var de, ai, aj, a1, df, fb, dg, dh, fc, di, fd, fe, ff, dj, dk, dl int32
	var dm, dn, do, dp, d, e, f, ak, dq, dr, ds, dt, y, z, al, du int32
	var dv, am, dw, dx, dy, l, j, dz, dA, an, dB, dC, X int32
	var fg int64
	_, _ = dJ, dO
	a2 = 0
	dD = m.G0
	b = dD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	dE = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	if l3 == a2 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto e
	}
	if ao == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 47656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 89434
	dM = m.G13
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, aa+88888, b)
	a = m.M
e:
	bc = m.G1
	Fn762(m, bc+47637, 379, bc+2085)
	a = m.M
	X = 0
f:
	m.G0 = b + 80
	return X
b:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto y
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	if dA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		X = j
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		X = j
		goto f
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		X = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	X = j
	goto f
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < du {
		goto j
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dv
	if dv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if am == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	dy = m.G1
	Fn762(m, dy+47637, z, dy+2085)
	a = m.M
	l = y
	j = 0
	goto b
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	if d == 0 {
		y = e
		z = f
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		y = e
		z = f
		goto c
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		y = e
		z = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	y = e
	z = f
	goto c
z:
	d = 0
	e = g
	f = 380
	goto a
g:
	y = g
	z = 380
	goto c
A:
	bd = m.Env.PyObject_IsInstance(m, g, F)
	a = m.M
	if bd == -1 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	if bd == bg {
		goto ak
	}
	c = g
m:
	bt = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	au = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[2])))
	d2 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, d1, au, d2)
	a = m.M
	if ac == 0 {
		goto al
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bu {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
an:
	by = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	av = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[3])))
	d7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d6, av, d7)
	a = m.M
	if I == 0 {
		goto ao
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		n = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	n = I
C:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = m.G28
	if eb == ec {
		goto ap
	}
	A = 0
	J = n
	bG = b + 76
	bH = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	ed = Fn768(m, J, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ed
	if A == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	ay = 383
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K != 0 {
		goto ar
	}
	d = 0
	e = c
	f = ay
	goto a
as:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto E
	}
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bb, dQ)
	a = m.M
	if dR != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
au:
	if t == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
o:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
av:
	a7 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
	dL = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dK, aq, dL)
	a = m.M
	if E == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	F = E
	goto A
w:
	if l2 != 1 {
		goto aj
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	g = Z
	goto o
x:
	dF = m.G1
	dG = Fn860(m, l3, l1+l2<<2, b+72, b+56, l2, ao, dF+47656)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dG < 0 {
		goto au
	}
	if l2 != 0 {
		g = t
		goto o
	}
	if t != 0 {
		g = t
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 47656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 89434
	dH = m.G13
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, Y+88888, b+32)
	a = m.M
	goto e
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	goto x
E:
	ar = Fn774(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	if ar != 0 {
		F = ar
		goto A
	}
	goto g
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ak:
	bh = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5])))
	dT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dS, as, dT)
	a = m.M
	if G == 0 {
		goto az
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	H = G
aB:
	bk = m.Env.PyObject_IsInstance(m, g, H)
	a = m.M
	if bk == -1 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	if bk == bn {
		goto aC
	}
	c = g
	goto m
az:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto G
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bj, dV)
	a = m.M
	if dW != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
G:
	at = Fn774(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	if at == 0 {
		goto g
	}
	H = at
	goto aB
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	if !(0 <= dX) {
		c = g
		goto m
	}
	dY = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[6])))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if bq == 0 {
		goto aE
	}
	dZ = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, g, bp)
	a = m.M
	ab = dZ
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	if ab != 0 {
		goto aG
	}
	y = g
	z = 381
	goto c
aE:
	d0 = m.Env.PyObject_GetAttr(m, g, bp)
	a = m.M
	ab = d0
	goto aF
aG:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	c = ab
	goto m
I:
	d = dp
	e = c
	f = 383
	goto a
p:
	dp = 0
	goto I
al:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto J
	}
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bv, d4)
	a = m.M
	if d5 != 0 {
		goto aH
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	dp = bw
	goto I
J:
	bx = Fn774(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	if bx == 0 {
		goto p
	}
	goto an
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ao:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aI
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bA, d9)
	a = m.M
	if ea == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bB = Fn774(m, av)
	a = m.M
	if bB == 0 {
		goto p
	}
	n = bB
	goto C
ap:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bC + 1
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bD + 1
aK:
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	A = ax
	J = aw
	bG = b + 72
	bH = 2
	goto aq
ar:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ef = m.G28
	if ee == ef {
		goto aL
	}
	bQ = b + 76
	B = 0
	L = u
	bR = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	k = Fn768(m, L, bQ, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	if B == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	if k == bZ {
		d = bW
		e = c
		f = ay
		goto a
	}
	eg = m.G11
	if k == eg {
		goto N
	}
	eh = m.G12
	if k == eh {
		goto N
	}
	ei = m.G5
	if k != ei {
		goto aN
	}
N:
	ej = m.G11
	b2 = base.B2i32(k == ej)
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	ek = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	if b2 == b5 {
		goto aP
	}
	el = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[7])))
	em = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aA, em)
	a = m.M
	if N == 0 {
		goto aQ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b7 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	b9 = N
aS:
	ca = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	aC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[8])))
	er = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aC, er)
	a = m.M
	if O == 0 {
		goto aT
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cb + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	R = O
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	aQ = Fn768(m, R, b+76, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	S = 384
	if aQ == af {
		d = af
		e = c
		f = S
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto P
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cT
	if cT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	if q == 0 {
		d = af
		e = c
		f = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = b9
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	eU = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[9])))
	eV = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eV)+64))
	if cU == aR {
		goto aW
	}
	eW = m.G1
	eX = m.Env.Py_EnterRecursiveCall(m, eW+9520)
	a = m.M
	if eX != 0 {
		goto d
	}
	cV = 0
	aT = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, aS, q, cV)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aT == cV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	T = aT
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto Q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[10])))
	h = m.Env.PyUnicode_Join(m, e3, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h != 0 {
		goto aZ
	}
	d = 0
	e = c
	f = S
	goto a
aL:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	az = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bM {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
a0:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bN + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	bQ = b + 72
	B = az
	L = ad
	bR = 2
	goto aM
aN:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b1 < b0 {
		d = b0
		e = c
		f = ay
		goto a
	}
	b2 = b1
	goto aO
S:
	y = c
	z = 384
	goto c
aP:
	ev = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[5])))
	ew = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aE, ew)
	a = m.M
	if P == 0 {
		goto a2
	}
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ce {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ce + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ch = P
a4:
	ci = m.Env.PyObject_IsInstance(m, c, ch)
	a = m.M
	if ci == -1 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	if ci == cl {
		goto a5
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G10
	if eA != eB {
		goto a6
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	cN = c
a8:
	cO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[11])))
	eT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[12])))
	aO = m.Env.PyUnicode_Replace(m, cN, eS, eT, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	if aO == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cP {
		goto W
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cQ
	if cQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	l = c
	j = aO
	goto b
aQ:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto X
	}
	en = m.G15
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, b8, eo)
	a = m.M
	if ep != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto S
X:
	aB = Fn774(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	if aB == 0 {
		goto S
	}
	b9 = aB
	goto aS
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aT:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto Y
	}
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, cc, et)
	a = m.M
	if eu != 0 {
		goto ba
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	d = cd
	e = c
	f = 384
	goto a
Y:
	aD = Fn774(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	if aD != 0 {
		R = aD
		goto aV
	}
	d = 0
	e = c
	f = 384
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
V:
	d = 0
	e = c
	f = 388
	goto a
a5:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aI = eC
bb:
	v = *(*int32)(unsafe.Add(a, uint32(aI)))
	if v == 0 {
		goto bc
	}
	eD = m.G5
	if v != eD {
		goto bd
	}
bc:
	cn = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if cn != 0 {
		aI = cn
		goto bb
	}
	aJ = 0
	C = aJ
	o = aJ
	p = aJ
be:
	eF = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[13])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cr == 0 {
		goto bf
	}
	eH = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	D = eH
bg:
	if D != 0 {
		goto bh
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn748(m, eJ)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn748(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	eL = m.G4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = Fn761(m, s, eM)
	a = m.M
	if eN != 0 {
		goto bi
	}
	Fn764(m, s, o, C, p)
	a = m.M
	d = Q
	e = c
	f = 391
	goto a
a6:
	aH = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	if aH != 0 {
		cN = aH
		goto a8
	}
	goto V
T:
	d = 0
	e = c
	f = 386
	goto a
a2:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto Z
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cf, ey)
	a = m.M
	if ez != 0 {
		goto bj
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	d = cg
	e = c
	f = 386
	goto a
Z:
	aF = Fn774(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	if aF == 0 {
		goto T
	}
	ch = aF
	goto a4
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bd:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = co + 1
bk:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cp {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cp + 1
bl:
	eE = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	C = v
	o = aK
	p = eE
	goto be
bf:
	eI = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	D = eI
	goto bg
bi:
	cA = m.G1
	Fn762(m, cA+47637, 391, cA+2085)
	a = m.M
	Fn763(m, s, b+64, b+60, b+68)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = m.G10
	if eO != eP {
		goto bm
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		w = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
	w = c
aa:
	cD = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[11])))
	eR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[12])))
	cE = m.Env.PyUnicode_Replace(m, w, eQ, eR, int32(-1))
	a = m.M
	if cE != 0 {
		goto bn
	}
	Fn764(m, s, o, C, p)
	a = m.M
	d = w
	e = c
	f = 394
	goto a
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = C
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	if ae == ct {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if o == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if p == 0 {
		l = c
		j = D
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		l = c
		j = D
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		l = c
		j = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = c
	j = D
	goto b
bm:
	cC = m.Env.PyObject_Str(m, c)
	a = m.M
	if cC != 0 {
		w = cC
		goto aa
	}
	Fn764(m, s, o, C, p)
	a = m.M
	d = Q
	e = c
	f = 394
	goto a
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto ac
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cI
	if cI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cJ {
		goto ad
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK
	if cK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto ae
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = cM
	if cM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Fn764(m, s, o, C, p)
	a = m.M
	l = c
	j = cE
	goto b
d:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	d = do
	e = c
	f = S
	goto a
aW:
	cW = 0
	aU = m.Env.PyObject_Call(m, aS, q, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	if aU == cW {
		d = aR
		e = c
		f = S
		goto a
	}
	T = aU
	goto aY
aX:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto d
	}
	eZ = m.G1
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+36487)
	a = m.M
	goto d
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto af
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c0
	if c0 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[14])))
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15])))
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c2 = 7
	c3 = e4 + c2
	c4 = c1<<25>>31 + int32(uint32(c1)>>2)&c2
	c5 = 4
	if c4 < c5 {
		goto bo
	}
	aW = c5
bp:
	e5 = *(*int32)(unsafe.Add(a, uint32(aV+107568+aW<<2)))
	i = m.Env.PyUnicode_New(m, c3, e5)
	a = m.M
	if i == 0 {
		goto d
	}
	x = aW >> 1
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c6&32 == 0 {
		goto bq
	}
	if c6&64 != 0 {
		goto br
	}
	c7 = 28
bs:
	ag = i + c7
bt:
	ah = int32(base.Ui32(int32(2147483647)) >> (uint(x) % 32))
	if ah < c3 {
		goto h
	}
	aX = int32(1) << (uint(x) % 32)
	r = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if r == 0 {
		goto t
	}
	if ah < r {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if aY&32 == 0 {
		goto bu
	}
	if aY&64 != 0 {
		goto bv
	}
	c8 = 28
bw:
	c9 = V + c8
bx:
	if int32(uint32(aY)>>2)&7 != aX {
		goto by
	}
	da = r << (uint(x) % 32)
	if da == 0 {
		goto t
	}
	base.MemoryCopy(m, ag, c9, da)
t:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W == 0 {
		ai = r
		goto ag
	}
	if ah-W < r {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a0&32 == 0 {
		goto bz
	}
	if a0&64 != 0 {
		goto bA
	}
	db = 28
bB:
	dc = h + db
bC:
	if int32(uint32(a0)>>2)&7 == aX {
		goto bD
	}
	dd = 0
	fa = m.Env.PyUnicode_CopyCharacters(m, i, r, h, dd, W)
	a = m.M
	if dd <= fa {
		goto u
	}
v:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto d
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
bo:
	aW = c4
	goto bp
bq:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ag = e6
	goto bt
br:
	c7 = 20
	goto bs
i:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto ah
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dn
	l = c
	j = i
	goto b
h:
	fd = m.G1
	fe = m.G23
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	m.Env.PyErr_SetString(m, ff, fd+39618)
	a = m.M
	goto v
bu:
	e7 = *(*int32)(unsafe.Add(a, uint32(V)+28))
	c9 = e7
	goto bx
bv:
	c8 = 20
	goto bw
by:
	aZ = 0
	e8 = m.Env.PyUnicode_CopyCharacters(m, i, aZ, V, aZ, r)
	a = m.M
	if e8 < aZ {
		goto v
	}
	goto t
ag:
	aj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aj == 0 {
		goto i
	}
	if ah-aj < ai {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if a1&32 == 0 {
		goto bE
	}
	if a1&64 != 0 {
		goto bF
	}
	df = 28
bG:
	dg = U + df
bH:
	if int32(uint32(a1)>>2)&7 == aX {
		goto bI
	}
	dh = 0
	fc = m.Env.PyUnicode_CopyCharacters(m, i, ai, U, dh, aj)
	a = m.M
	if fc < dh {
		goto v
	}
	goto i
bz:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dc = e9
	goto bC
bA:
	db = 20
	goto bB
u:
	ai = W + r
	goto ag
bD:
	de = W << (uint(x) % 32)
	if de == 0 {
		goto u
	}
	base.MemoryCopy(m, int32(int64(ag)+int64(r<<(uint(x)%32))), dc, de)
	goto u
bE:
	fb = *(*int32)(unsafe.Add(a, uint32(U)+28))
	dg = fb
	goto bH
bF:
	df = 20
	goto bG
bI:
	di = aj << (uint(x) % 32)
	if di == 0 {
		goto i
	}
	base.MemoryCopy(m, int32(int64(ag)+int64(ai<<(uint(x)%32))), dg, di)
	goto i
}
func Fn923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, el, b, em, aT, aU, bx, en, eo, J, aA, ep, eq, er, aB, by int32
	var F, bz, es, aV, et, ae, bA, aC, eu, ev, ew, bB, bC, bD, ex, ey int32
	var ez, bE, w, eA, eB, aW, aX, bF, bG, bH, bI, U, af, bJ, bK, c int32
	var bL, bM, bN, bO, bP, eC, aY, eD, ag, bQ, bR, bS, eE, eF, eG, aZ int32
	var eH, a0, ah, bT, bU, eI, a1, eJ, ai, bV, bW, eK, eL, eM, bX, j int32
	var bY, eN, a2, eO, aj, bZ, b0, eP, eQ, eR, b1, x, eS, eT, a3, a4 int32
	var b2, b3, b4, b5, V, ak, b6, b7, W, b8, b9, ca, cb, a5, al, cc int32
	var cd, eU, eV, a6, a7, ce, cf, cg, ch, ci, X, cj, am, ck, cl, cm int32
	var cn, co, cp, cq, aD, cr, cs, ct, cu, cv, eW, a8, eX, an, cw, cx int32
	var eY, eZ, e0, cy, y, e1, e2, a9, ba, cz, cA, cB, cC, cD, ao, Y int32
	var cE, t, cF, cG, cH, cI, e3, e4, e5, e6, cJ, cK, cL, cM, cN, d int32
	var cO, e7, bb, e8, ap, cP, cQ, e9, fa, fb, cR, z, fc, fd, bc, bd int32
	var cS, cT, cU, cV, aq, Z, cW, cX, k, cY, cZ, c0, c1, K, be, c2 int32
	var c3, fe, ff, c4, c5, c6, aE, fg, c7, fh, bf, aF, aG, aH, c8, e int32
	var aI, ar, c9, l, h, A, fi, fj, da, fk, bg, db, bh, dc, dd, bi int32
	var bj, de, df, fl, fm, fn, dg, dh, di, dj, dk, dl, aJ, o, dm, dn int32
	var do, fo, bk, fp, as, dp, dq, fq, fr, fs, dr, B, ft, fu, bl, bm int32
	var ds, dt, du, dv, aa, at, dw, dx, n, dy, dz, dA, dB, dC, fv, fw int32
	var dD, dE, dF, aK, fx, dG, fy, aL, bn, aM, aN, dH, aO, i, au, G int32
	var u, fz, fA, dI, fB, bo, dJ, bp, dK, bq, dL, br, dM, dN, fC, fD int32
	var fE, dO, dP, bs, H, dQ, dR, fF, bt, dS, fG, fH, bu, dT, fI, dU int32
	var aP, aQ, aR, bv, L, N, O, P, dV, dW, Q, R, S, dX, dY, dZ int32
	var d0, d1, d2, p, v, q, r, s, d3, d4, d5, d6, d7, d8, d9, ea int32
	var C, D, E, eb, ec, ed, ee, f, g, ef, ab, ac, ad, av, aw, ax int32
	var eg, eh, T, I, aS, ei, ej, ek, ay, az int32
	var fJ int64
	_, _ = er, ew
	bw = 0
	el = m.G0
	b = el - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bw
	em = m.G1
	fJ = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fJ
	if l3 == bw {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto c
	}
	if aT == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 16868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 89434
	eu = m.G13
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, aC+88888, b)
	a = m.M
c:
	ek = m.G1
	Fn762(m, ek+16849, 616, ek+2085)
	a = m.M
	ay = 0
	az = b
g:
	m.G0 = az + 64
	return ay
h:
	aS = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if aS == 0 {
		ay = T
		az = I
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ei {
		ay = T
		az = I
		goto g
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej
	if ej != 0 {
		ay = T
		az = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ay = T
	az = I
	goto g
l:
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		T = av
		I = aw
		goto h
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		T = av
		I = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	T = av
	I = aw
	goto h
e:
	if ad == 0 {
		T = ab
		I = ac
		goto h
	}
	av = ab
	aw = ac
	ax = ad
	goto l
a:
	ef = m.G1
	Fn762(m, ef+16849, g, ef+2085)
	a = m.M
	ab = 0
	ac = b
	ad = f
	goto e
m:
	f = 0
	g = 621
	goto a
n:
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eB = m.G28
	if eA == eB {
		goto ay
	}
	U = 0
	af = w
	bJ = b + 60
	bK = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	c = Fn768(m, af, bJ, bK)
	a = m.M
	if U == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		goto H
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
H:
	if c == 0 {
		goto m
	}
	bP = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	aY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[17])))
	eD = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eC, aY, eD)
	a = m.M
	if ag == 0 {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bQ < 1073741824 {
		goto aB
	}
	if c == ag {
		goto p
	}
I:
	cv = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[1])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[2])))
	eX = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, eW, a8, eX)
	a = m.M
	if an == 0 {
		goto aC
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		y = an
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cw + 1
	y = an
J:
	e1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e2 = m.G28
	if e1 == e2 {
		goto aD
	}
	cD = b + 60
	ao = y
	Y = 0
	cE = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	t = Fn768(m, ao, cD, cE)
	a = m.M
	if Y == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto K
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	if t != 0 {
		goto aF
	}
	f = c
	g = 624
	goto a
aG:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto aH
	}
	ex = m.G15
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, bD, ey)
	a = m.M
	if ez == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bE = Fn774(m, aV)
	a = m.M
	if bE == 0 {
		goto m
	}
	w = bE
	goto n
aI:
	if J == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
r:
	bz = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	aV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	et = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, es, aV, et)
	a = m.M
	if ae == 0 {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bA {
		w = ae
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bA + 1
	w = ae
	goto n
F:
	if l2 != 1 {
		goto ax
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < by {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = by + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	F = aB
	goto r
G:
	en = m.G1
	eo = Fn860(m, l3, l1+l2<<2, b+56, b+52, l2, aT, en+16868)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eo < 0 {
		goto aI
	}
	if l2 != 0 {
		F = J
		goto r
	}
	if J != 0 {
		F = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 16868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 89434
	ep = m.G13
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, aA+88888, b+32)
	a = m.M
	goto c
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bx {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bx + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	goto G
ay:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bG + 1
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	U = aX
	af = aW
	bJ = b + 56
	bK = 2
	goto az
d:
	if D == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if C == 0 {
		f = c
		g = E
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		f = c
		g = E
		goto a
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		f = c
		g = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = c
	g = E
	goto a
M:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	C = d7
	D = d8
	E = d9
	goto d
p:
	bU = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[18])))
	eJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eI, a1, eJ)
	a = m.M
	if ai == 0 {
		goto aN
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bV {
		j = ai
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bV + 1
	j = ai
N:
	bY = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[8])))
	eO = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, eN, a2, eO)
	a = m.M
	if aj == 0 {
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		x = aj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bZ + 1
	x = aj
O:
	eS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eT = m.G28
	if eS == eT {
		goto aP
	}
	V = 0
	ak = x
	b6 = b + 60
	b7 = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = Fn768(m, ak, b6, b7)
	a = m.M
	if V == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	if W == 0 {
		goto u
	}
	a5 = 0
	al = Fn870(m, W, a5, a5)
	a = m.M
	if al == a5 {
		aD = W
		goto Q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	eU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eV = m.G28
	if eU == eV {
		goto aR
	}
	ci = b + 60
	X = 0
	cj = -2147483647
	am = j
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	ck = Fn768(m, am, ci, cj)
	a = m.M
	if X == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	if ck != 0 {
		av = ck
		aw = b
		ax = c
		goto l
	}
	f = c
	g = 623
	goto a
U:
	if 1073741823 < a0 {
		goto V
	}
	bT = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	if c != ah {
		goto I
	}
	goto p
aA:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto W
	}
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_GivenExceptionMatches(m, bS, eF)
	a = m.M
	if eG != 0 {
		goto aT
	}
	f = c
	g = 622
	goto a
aB:
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bR
	a0 = bR
	ah = ag
	goto U
W:
	aZ = Fn774(m, aY)
	a = m.M
	if aZ != 0 {
		goto aU
	}
	f = c
	g = 622
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aU:
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = eH
	ah = aZ
	goto U
V:
	if c != ah {
		goto I
	}
	goto p
aN:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto X
	}
	eK = m.G15
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, bW, eL)
	a = m.M
	if eM != 0 {
		goto aV
	}
	f = c
	g = 623
	goto a
X:
	bX = Fn774(m, a1)
	a = m.M
	if bX != 0 {
		j = bX
		goto N
	}
	f = c
	g = 623
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
Q:
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if cr <= 1073741823 {
		goto aW
	}
	C = 0
	D = aD
	E = 623
	goto d
u:
	aD = 0
	goto Q
aO:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, b0, eQ)
	a = m.M
	if eR == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn774(m, a2)
	a = m.M
	if b1 == 0 {
		goto u
	}
	x = b1
	goto O
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	V = a4
	ak = a3
	b6 = b + 56
	b7 = 2
	goto aQ
aR:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ce + 1
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cf + 1
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	ci = b + 56
	X = a7
	cj = 2
	am = a6
	goto aS
aW:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	ct = 623
	cu = 0
	if cs != 0 {
		C = cu
		D = aD
		E = ct
		goto d
	}
	d7 = cu
	d8 = aD
	d9 = ct
	ea = j
	goto M
aC:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto aa
	}
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cx, eZ)
	a = m.M
	if e0 != 0 {
		goto a2
	}
	f = c
	g = 624
	goto a
aa:
	cy = Fn774(m, a8)
	a = m.M
	if cy != 0 {
		y = cy
		goto J
	}
	f = c
	g = 624
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cz + 1
a3:
	cA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cA {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA + 1
a4:
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	cD = b + 56
	ao = a9
	Y = ba
	cE = 2
	goto aE
aF:
	e3 = m.G11
	if t == e3 {
		goto ac
	}
	e4 = m.G12
	if t == e4 {
		goto ac
	}
	e5 = m.G5
	if t != e5 {
		goto a5
	}
ac:
	e6 = m.G11
	cL = base.B2i32(t == e6)
a6:
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	if cL == 0 {
		goto a7
	}
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto a8
	}
	f = c
	g = 625
	goto a
b:
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d3 {
		goto ae
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if s == 0 {
		C = p
		D = q
		E = r
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		C = p
		D = q
		E = r
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d6
	if d6 != 0 {
		C = p
		D = q
		E = r
		goto d
	}
	d7 = p
	d8 = q
	d9 = r
	ea = s
	goto M
af:
	d2 = 0
	p = d2
	v = dZ
	q = d2
	r = d0
	s = d1
	goto b
a5:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if cJ <= cK {
		cL = cK
		goto a6
	}
	dZ = t
	d0 = 624
	d1 = cJ
	goto af
ag:
	dZ = d
	d0 = 625
	d1 = 0
	goto af
i:
	if S == 0 {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		p = Q
		v = d
		q = R
		r = K
		s = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = Q
	v = d
	q = R
	r = K
	s = e
	goto b
f:
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dV {
		Q = L
		R = O
		S = P
		goto i
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dW
	if dW != 0 {
		Q = L
		R = O
		S = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	Q = L
	R = O
	S = P
	goto i
w:
	bv = 0
	if aP == bv {
		Q = bv
		R = aQ
		S = aR
		goto i
	}
	L = bv
	N = aP
	O = aQ
	P = aR
	goto f
ah:
	dU = 0
	L = dU
	N = o
	O = dU
	P = h
	goto f
a7:
	bu = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bu != 0 {
		goto a9
	}
	f = c
	g = 627
	goto a
a8:
	cO = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	bb = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[8])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bb, e8)
	a = m.M
	if ap == 0 {
		goto ba
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cP {
		z = ap
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP + 1
	z = ap
ai:
	fc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fd = m.G28
	if fc == fd {
		goto bb
	}
	aq = z
	Z = 0
	cW = b + 60
	cX = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	k = Fn768(m, aq, cW, cX)
	a = m.M
	if Z == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cY {
		goto x
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cZ
	if cZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	K = 625
	be = 0
	if k != 0 {
		goto bd
	}
	c2 = 0
	p = c2
	v = d
	q = be
	r = K
	s = c2
	goto b
ba:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto be
	}
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cQ, fa)
	a = m.M
	if fb == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cR = Fn774(m, bb)
	a = m.M
	if cR == 0 {
		goto ag
	}
	z = cR
	goto ai
bb:
	bc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cS {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cS + 1
bf:
	cT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cT {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cT + 1
bg:
	cU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cU {
		goto ak
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cV
	if cV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	aq = bc
	Z = bd
	cW = b + 56
	cX = 2
	goto bc
bd:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fe = m.G20
	if c3 == fe {
		goto bh
	}
	ff = m.G21
	if c3 != ff {
		goto bi
	}
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c4 <= 1073741823 {
		goto bj
	}
	e = k
	aI = 0
	ar = 0
y:
	c9 = 0
	l = c9
	h = c9
	A = aI
z:
	if ar != 0 {
		goto bk
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = m.G20
	da = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fi != fj {
		goto bl
	}
	if da <= A {
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(fk+A<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bg)))
	if db < 1073741824 {
		dd = db
		bi = bg
		goto al
	}
	bj = bg
am:
	aJ = A + 1
	o = bj
bm:
	if l == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	do = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	bk = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[18])))
	fp = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fo, bk, fp)
	a = m.M
	if as == 0 {
		goto bn
	}
	dp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dp {
		B = as
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dp + 1
	B = as
an:
	ft = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fu = m.G28
	if ft == fu {
		goto bo
	}
	aa = 0
	at = B
	dw = -2147483647
	dx = b + 60
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	n = Fn768(m, at, dx, dw)
	a = m.M
	if aa == 0 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dy {
		goto B
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dz
	if dz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	if n != 0 {
		goto bq
	}
	L = 0
	N = o
	O = 0
	P = h
	goto f
ap:
	if 1073741823 < bf {
		e = aF
		aI = aG
		ar = aH
		goto y
	}
	c8 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c8
	if c8 != 0 {
		e = aF
		aI = aG
		ar = aH
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = aF
	aI = aG
	ar = aH
	goto y
bi:
	aE = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aE != 0 {
		goto br
	}
	p = k
	v = d
	q = be
	r = K
	s = 0
	goto b
bj:
	c5 = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	c6 = 0
	bf = c5
	aF = k
	aG = c6
	aH = c6
	goto ap
br:
	fg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	if c7 == 0 {
		p = k
		v = d
		q = be
		r = K
		s = aE
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = fh
	aF = aE
	aG = -1
	aH = c7
	goto ap
bs:
	aP = o
	aQ = i
	aR = H
	goto w
j:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	if l == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	if h == 0 {
		ab = d
		ac = b
		ad = c
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		ab = d
		ac = b
		ad = c
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		ab = d
		ac = b
		ad = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ab = d
	ac = b
	ad = c
	goto e
bk:
	de = m.T0[ar].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if de != 0 {
		aJ = A
		o = de
		goto bm
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto j
	}
	fl = m.G37
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = Fn795(m, df, fm)
	a = m.M
	if fn != 0 {
		goto bt
	}
	aP = l
	aQ = 0
	aR = h
	goto w
al:
	*(*int32)(unsafe.Add(a, uint32(bi))) = dd + 1
	bj = bi
	goto am
bl:
	if da <= A {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+16+A<<2)))
	dc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dc {
		bj = bh
		goto am
	}
	dd = dc
	bi = bh
	goto al
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bn:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bu
	}
	fq = m.G15
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, dq, fr)
	a = m.M
	if fs == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	dr = Fn774(m, bk)
	a = m.M
	if dr == 0 {
		goto ah
	}
	B = dr
	goto an
bo:
	bl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ds {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ds + 1
bv:
	dt = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dt + 1
bw:
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	aa = bm
	at = bl
	dw = 2
	dx = b + 56
	goto bp
bq:
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fv = m.G20
	if dC == fv {
		goto bx
	}
	fw = m.G21
	if dC != fw {
		goto by
	}
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	if dD <= 1073741823 {
		goto bz
	}
	aO = 0
	i = n
	au = 0
D:
	G = aO
	u = h
as:
	if au != 0 {
		goto bA
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fA = m.G20
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fz != fA {
		goto bB
	}
	if dI <= G {
		goto k
	}
	fB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fB+G<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dJ < 1073741824 {
		bq = bo
		dL = dJ
		goto at
	}
	br = bo
au:
	bs = G + 1
	H = br
bC:
	if u == 0 {
		goto E
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fF <= bt {
		goto bD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bt + 1
	fG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fG+bt<<2))) = H
	G = bs
	u = H
	goto as
av:
	if 1073741823 < bn {
		aO = aL
		i = aM
		au = aN
		goto D
	}
	dH = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		aO = aL
		i = aM
		au = aN
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aO = aL
	i = aM
	au = aN
	goto D
by:
	aK = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aK != 0 {
		goto bF
	}
	L = n
	N = o
	O = 0
	P = h
	goto f
bz:
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	dF = 0
	aL = dF
	bn = dE
	aM = n
	aN = dF
	goto av
bF:
	fx = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fx)+112))
	if dG == 0 {
		L = n
		N = o
		O = aK
		P = h
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = -1
	bn = fy
	aM = aK
	aN = dG
	goto av
k:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dO {
		l = o
		h = u
		A = aJ
		goto z
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dP
	if dP != 0 {
		l = o
		h = u
		A = aJ
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = o
	h = u
	A = aJ
	goto z
bA:
	dM = m.T0[au].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dM != 0 {
		bs = G
		H = dM
		goto bC
	}
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto k
	}
	fC = m.G37
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = Fn795(m, dN, fD)
	a = m.M
	if fE != 0 {
		goto bG
	}
	aP = o
	aQ = i
	aR = u
	goto w
at:
	*(*int32)(unsafe.Add(a, uint32(bq))) = dL + 1
	br = bq
	goto au
bB:
	if dI <= G {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i+16+G<<2)))
	dK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dK {
		br = bp
		goto au
	}
	bq = bp
	dL = dK
	goto at
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bD:
	fH = m.Env.PyList_Append(m, d, H)
	a = m.M
	if fH == 0 {
		G = bs
		u = H
		goto as
	}
	goto bs
a9:
	dT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dT {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dT + 1
bH:
	fI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(fI))) = F
	av = bu
	aw = b
	ax = c
	goto l
}
func Fn2489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, aO, eb, bo, aP, aQ, bp, aR, bq, aS, br, aT, bs, ec, ed int32
	var bt, ai, bu, O, ee, aU, ef, aV, eg, aj, bv, aW, aX, bw, aY, bx int32
	var aZ, by, ak, bz, P, eh, bA, bB, ei, ej, ek, J, K, bC, el, em int32
	var bD, en, eo, f, bE, bF, bG, ep, eq, er, es, k, bH, et, bI, eu int32
	var bJ, ev, ew, h, al, bK, ex, ey, ez, Q, bL, eA, eB, a0, a1, bM int32
	var bN, bO, bP, R, a2, bQ, bR, i, bS, bT, bU, bV, bW, eC, bX, bY int32
	var bZ, eD, eE, b0, am, b1, a3, b2, b3, b4, eF, b5, b6, b7, an, eG int32
	var eH, eI, eJ, S, eK, T, b8, eL, b9, eM, eN, ao, ap, ca, eO, a4 int32
	var eP, U, cb, cc, eQ, eR, eS, cd, l, eT, eU, a5, a6, ce, cf, cg int32
	var ch, ci, V, L, cj, ck, c, cl, cm, cn, co, cp, cq, cr, eV, eW int32
	var cs, ct, aq, cu, eX, cv, a7, cw, cx, W, eY, eZ, e0, e1, cy, cz int32
	var e2, e3, e4, ar, cA, a8, cB, cC, a9, cD, X, Y, cE, cF, g, cG int32
	var cH, e5, ba, y, Z, cI, e6, e7, cJ, cK, cL, cM, cN, d, e, cO int32
	var cP, cQ, cR, e8, e9, r, cS, cT, cU, cV, fa, fb, z, cW, cX, cY int32
	var cZ, c0, fc, bb, fd, aa, c1, c2, fe, ff, fg, c3, c4, c5, bc, fh int32
	var n, fi, fj, bd, be, c6, c7, c8, c9, da, db, N, A, fk, B, dc int32
	var ab, dd, de, df, dg, dh, di, dj, dk, dl, dm, s, t, u, v, dn int32
	var do, dp, dq, fl, dr, ds, fm, fn, fo, dt, bf, bg, bh, bi, bj, bk int32
	var bl, as, at, au, av, aw, ax, ay, du, dv, ac, ad, ae, af, ag, C int32
	var dw, dx, az, aA, aB, aC, aD, dy, dz, dA, dB, dC, aE, dD, dE, dF int32
	var dG, dH, dI, o, w, p, q, dJ, bm, D, E, F, G, dK, dL, j int32
	var H, I, dM, dN, dO, dP, dQ, dR, x, aF, dS, dT, aG, dU, dV, aH int32
	var dW, dX, aI, dY, dZ, bn, aJ, fp, fq, fr, aK, d0, d1, aL, d2, d3 int32
	var aM, d4, d5, aN, d6, d7, d8, ah int32
	var d9, fs, ft int64
	_, _, _, _, _, _ = eh, ek, e1, e4, fo, fr
	ea = m.G0
	b = ea - 160
	m.G0 = b
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d9
	aO = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eb
	fs = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ft
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto k
	}
	if aP == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 27279
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 18628
	eh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto an
	}
	bA = P + 4318
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	if l2 < 3 {
		goto ap
	}
	bB = 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bB
	ei = m.G13
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, P+88888, b)
	a = m.M
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto l
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d2 {
		goto l
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d3
	if d3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == 0 {
		goto m
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d4 {
		goto m
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d5
	if d5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aN == 0 {
		goto n
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	d8 = m.G1
	Fn2215(m, d8+27252, 2146, d8+741)
	a = m.M
	ah = 0
e:
	m.G0 = b + 160
	return ah
k:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d0 {
		goto d
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d1
	if d1 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 27279
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 18628
	fp = m.G13
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, aJ+88888, b+80)
	a = m.M
	goto k
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bC + 1
ar:
	el = *(*int32)(unsafe.Add(a, uint32(b)+120))
	em = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bD = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	f = m.Env.PyObject_VectorcallMethod(m, eo, b+128, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if f != 0 {
		goto as
	}
	bG = m.G1
	Fn2215(m, bG+27252, 2164, bG+741)
	a = m.M
	x = 0
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF == 0 {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dS {
		goto p
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dT
	if dT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aG == 0 {
		goto q
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dU {
		goto q
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dV
	if dV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aH == 0 {
		goto r
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dW {
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dX
	if dX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aI == 0 {
		ah = x
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		ah = x
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ
	if dZ != 0 {
		ah = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ah = x
	goto e
B:
	switch l2 + -3 {
	case 0:
		aW = 0
		goto H
	case 1:
		goto at
	default:
		goto am
	}
C:
	ec = m.G1
	ed = Fn2322(m, l3, l1+l2<<2, b+128, b+112, l2, aP, ec+27279)
	a = m.M
	if ed < 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bt != 0 {
		O = bt
		goto au
	}
	ai = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bu {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bu + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	O = ai
au:
	if 2 < uint32(l2) {
		J = O
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if ee != 0 {
		goto aw
	}
	bn = l2
	goto o
D:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bs + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	goto C
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = br + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	goto D
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bq + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	goto E
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	goto F
aw:
	aU = l2 + 1
	if aU == 3 {
		J = O
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b+112+aU<<2)))
	if ef == 0 {
		bn = aU
		goto o
	}
	aV = l2 + 2
	if aV == 3 {
		J = O
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b+112+aV<<2)))
	if eg == 0 {
		bn = aV
		goto o
	}
	J = O
	goto c
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bw + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = by + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	if aW != 0 {
		J = aW
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bz + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	J = ak
	goto c
at:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	aW = aj
	goto H
an:
	bA = P + 5029
	goto ao
ap:
	bB = 3
	goto aq
as:
	ep = m.G5
	if f != ep {
		goto aG
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[31])))
	es = m.G5
	k = Fn2197(m, er)
	a = m.M
	if k != 0 {
		goto aH
	}
	bH = 0
	s = es
	t = 2166
	u = bH
	v = bH
b:
	dn = m.G1
	Fn2215(m, dn+27252, t, dn+741)
	a = m.M
	D = s
	E = 0
	F = u
	G = v
g:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		j = E
		H = F
		I = G
		goto s
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		j = E
		H = F
		I = G
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = E
	H = F
	I = G
s:
	if H == 0 {
		goto t
	}
	dM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dM {
		goto t
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
t:
	if I == 0 {
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto u
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if j != 0 {
		goto aI
	}
	x = 0
	goto f
a:
	dJ = m.G1
	Fn2215(m, dJ+27252, w, dJ+741)
	a = m.M
	bm = 0
	if o == bm {
		j = bm
		H = p
		I = q
		goto s
	}
	D = o
	E = bm
	F = p
	G = q
	goto g
I:
	dI = 0
	o = f
	w = 2171
	p = dI
	q = dI
	goto a
J:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	o = dE
	w = dF
	p = dH
	q = dG
	goto a
h:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if dA <= 1073741823 {
		goto aJ
	}
	o = f
	w = cp
	p = cq
	q = 0
	goto a
K:
	dy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dy {
		o = aA
		w = aB
		p = aC
		q = aD
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dz
	if dz == 0 {
		dD = az
		dE = aA
		dF = aB
		dG = aD
		dH = aC
		goto J
	}
	o = aA
	w = aB
	p = aC
	q = aD
	goto a
i:
	if C == 0 {
		goto v
	}
	dw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dw {
		goto v
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dx
	if dx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if ac == 0 {
		o = ad
		w = ae
		p = af
		q = ag
		goto a
	}
	az = ac
	aA = ad
	aB = ae
	aC = af
	aD = ag
	goto K
L:
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		ac = as
		ad = at
		ae = au
		af = av
		ag = ax
		C = ay
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dv
	if dv != 0 {
		ac = as
		ad = at
		ae = au
		af = av
		ag = ax
		C = ay
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ac = as
	ad = at
	ae = au
	af = av
	ag = ax
	C = ay
	goto i
M:
	bl = 0
	if bi == bl {
		ac = bl
		ad = bf
		ae = bg
		af = bh
		ag = bj
		C = bk
		goto i
	}
	as = bl
	at = bf
	au = bg
	av = bh
	aw = bi
	ax = bj
	ay = bk
	goto L
N:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto O
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	fl = Fn2337(m)
	a = m.M
	if fl != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	dr = m.G1
	if y != 0 {
		goto aL
	}
	ds = 18628
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr + ds
	fm = m.G38
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, dr+37992, b+64)
	a = m.M
aK:
	dt = 0
	bf = f
	bg = 2171
	bh = 0
	bi = y
	bj = dt
	bk = dt
	goto M
w:
	fi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fj = m.G28
	if fi == fj {
		goto aN
	}
	da = -2147483645
	db = b + 128 | 4
	N = n
	A = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	fk = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[30])))
	if B == 0 {
		dk = N
		dl = A
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dc {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dc + 1
aQ:
	ab = m.Env.PyObject_Vectorcall(m, N, db, da, B)
	a = m.M
	if A == 0 {
		goto x
	}
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
x:
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dh {
		goto Q
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = di
	if di != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	if ab != 0 {
		goto aR
	}
	dj = 0
	dk = dj
	dl = dj
aP:
	bf = z
	bg = 2178
	bh = d
	bi = dk
	bj = r
	bk = dl
	goto M
aS:
	if 1073741823 < al {
		goto R
	}
	c4 = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	c5 = m.G1
	Fn2215(m, c5+27252, 2166, c5+741)
	a = m.M
	bc = 0
	fh = m.G5
	D = fh
	E = bc
	F = bc
	G = bc
	goto g
aG:
	ca = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[24])))
	a4 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[25])))
	eP = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eO, a4, eP)
	a = m.M
	if U == 0 {
		goto aT
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		l = U
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb + 1
	l = U
S:
	eT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eU = m.G28
	if eT == eU {
		goto aU
	}
	ci = b + 132
	V = l
	L = 0
	cj = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	ck = 0
	c = Fn2205(m, V, ci, cj, ck)
	a = m.M
	if L == ck {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	cp = 2171
	cq = 0
	if c != 0 {
		goto aW
	}
	o = f
	w = cp
	p = cq
	q = 0
	goto a
aH:
	et = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[32])))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if bJ == 0 {
		goto aX
	}
	ev = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, k, bI)
	a = m.M
	h = ev
aY:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto aS
	}
	if 1073741823 < al {
		goto U
	}
	bK = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33])))
	ez = m.G5
	Q = Fn2197(m, ey)
	a = m.M
	if Q != 0 {
		goto aZ
	}
	bL = 0
	az = h
	aA = ez
	aB = 2166
	aC = bL
	aD = bL
	goto K
aX:
	ew = m.Env.PyObject_GetAttr(m, k, bI)
	a = m.M
	h = ew
	goto aY
aZ:
	eA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eB = m.G28
	if eA == eB {
		goto a0
	}
	R = h
	a2 = 0
	bQ = -2147483647
	bR = b + 132
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	i = Fn2205(m, R, bR, bQ, 0)
	a = m.M
	Fn2183(m, a2)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto W
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	bW = 2166
	eC = m.G5
	if i != 0 {
		goto a2
	}
	bX = 0
	s = eC
	t = bW
	u = bX
	v = bX
	goto b
a0:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bM {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bM + 1
a3:
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	R = a0
	a2 = a1
	bQ = 2
	bR = b + 128
	goto a1
a2:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bY + 1
a5:
	bZ = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	b0 = 0
	am = m.Env.PyObject_VectorcallMethod(m, eE, b+128, int32(-2147483646), b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto z
	}
	a3 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		b3 = a3
		goto a6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto z
	}
	b3 = b2
a6:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	eF = m.G5
	b5 = 0
	if am == b5 {
		s = eF
		t = bW
		u = b0
		v = b5
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
	eI = m.G38
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	S = Fn2205(m, eJ, b+132, -2147483647, an)
	a = m.M
	eK = m.G5
	if S == an {
		ao = eK
		ap = an
		goto A
	}
	T = 0
	Fn2252(m, S, T, T)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	eL = m.G5
	if 1073741823 < b8 {
		ao = eL
		ap = T
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	eM = m.G5
	if b9 != 0 {
		ao = eM
		ap = T
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	eN = m.G5
	ao = eN
	ap = T
A:
	s = ao
	t = 2167
	u = ap
	v = 0
	goto b
aT:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto a7
	}
	eQ = m.G15
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cc, eR)
	a = m.M
	if eS == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cd = Fn2218(m, a4)
	a = m.M
	if cd == 0 {
		goto I
	}
	l = cd
	goto S
aU:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce + 1
a8:
	cf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cf {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cf + 1
a9:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ci = b + 128
	V = a5
	L = a6
	cj = 2
	goto aV
aW:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = m.G21
	if cr == eV {
		goto ba
	}
	eW = m.G20
	if cr != eW {
		goto bb
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cs != 2 {
		W = cs
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cu {
		cv = ct
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cu + 1
	eX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cv = eX
bc:
	a7 = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cw <= 1073741823 {
		cC = cw
		a9 = a7
		cD = aq
		goto ab
	}
	X = a7
	Y = aq
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		d = X
		e = Y
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cF
	if cF == 0 {
		cL = c
		cM = X
		cN = Y
		goto ad
	}
	d = X
	e = Y
j:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		goto ae
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
bd:
	cR = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	r = m.Env.PyObject_VectorcallMethod(m, e9, b+128, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto af
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	if r != 0 {
		goto be
	}
	s = e
	t = 2172
	u = d
	v = 0
	goto b
ad:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	d = cM
	e = cN
	goto j
bb:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(e5)+112))
	y = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if y != 0 {
		goto bf
	}
	do = 0
	goto N
ab:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cC + 1
	X = a9
	Y = cD
	goto ac
bg:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cA + 1
bh:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741824 <= cB {
		X = a8
		Y = ar
		goto ac
	}
	cC = cB
	a9 = a8
	cD = ar
	goto ab
aa:
	if W < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eY = m.G1
	eZ = m.G38
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, eY+88972, b+32)
	a = m.M
	goto h
ba:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cx == 2 {
		goto bg
	}
	W = cx
	goto aa
bi:
	if W < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	cy = m.G1
	if W == 1 {
		goto bj
	}
	cz = 18628
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy + cz
	e2 = m.G38
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, cy+37992, b+48)
	a = m.M
	goto h
bj:
	cz = 89434
	goto bk
bf:
	Z = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Z == 0 {
		do = 1
		goto N
	}
	cI = 0
	e6 = m.T0[ba].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	e7 = Fn2335(m, e6, 2)
	a = m.M
	if !(cI <= e7) {
		as = g
		at = f
		au = 2171
		av = 0
		aw = y
		ax = cI
		ay = Z
		goto L
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		d = Z
		e = y
		goto j
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		d = Z
		e = y
		goto j
	}
	cL = g
	cM = Z
	cN = y
	goto ad
be:
	cU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cU + 1
bl:
	cV = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	z = m.Env.PyObject_VectorcallMethod(m, fb, b+128, int32(-2147483646), int32(0))
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if z == 0 {
		s = e
		t = 2175
		u = d
		v = r
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cY {
		goto ai
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cZ
	if cZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	c0 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[24])))
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[29])))
	fd = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bb, fd)
	a = m.M
	if aa == 0 {
		goto bm
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c1 {
		n = aa
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = c1 + 1
	n = aa
	goto w
bm:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aj
	}
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, c2, ff)
	a = m.M
	if fg != 0 {
		goto bn
	}
	s = z
	t = 2178
	u = d
	v = r
	goto b
aj:
	c3 = Fn2218(m, bb)
	a = m.M
	if c3 != 0 {
		n = c3
		goto w
	}
	s = z
	t = 2178
	u = d
	v = r
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aN:
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c6 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c6 + 1
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c7 + 1
bp:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto ak
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ak:
	da = 4
	db = b + 128
	N = bd
	A = be
	goto aO
aR:
	dm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dm {
		D = z
		E = ab
		F = d
		G = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm + 1
	D = z
	E = ab
	F = d
	G = r
	goto g
aL:
	ds = 89434
	goto aM
aJ:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	dC = 2171
	aE = 0
	if dB != 0 {
		o = f
		w = dC
		p = aE
		q = aE
		goto a
	}
	dD = c
	dE = f
	dF = dC
	dG = aE
	dH = aE
	goto J
aI:
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		x = j
		goto f
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		x = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = j
	goto f
}
func Fn3171(m *base.Module) int32 {
	a := m.M
	var aY, b, aa, c, A, aZ, a0, a1, a2, a3, a4, ab, B, a5, a6, a7 int32
	var a8, a9, ba, ac, F, bb, bc, bd, be, bf, ad, p, bg, bh, bi, bj int32
	var bk, bl, bm, bn, ae, q, bo, bp, bq, br, bs, bt, bu, bv, af, G int32
	var bw, bx, by, bz, bA, ag, r, bB, bC, bD, bE, bF, bG, bH, bI, ah int32
	var C, bJ, bK, bL, bM, bN, bO, ai, s, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, aj, D, bX, bY, bZ, b0, b1, b2, ak, H, b3, b4, b5, b6, b7 int32
	var al, u, b8, b9, ca, cb, cc, cd, ce, am, I, cf, cg, ch, ci, cj int32
	var an, J, ck, cl, cm, cn, co, ao, E, cp, cq, cr, cs, ct, cu, ap int32
	var K, cv, cw, cx, cy, cz, aq, v, cA, cB, cC, cD, cE, cF, cG, ar int32
	var l, cH, cI, cJ, cK, cL, cM, cN, cO, cP, as, w, cQ, cR, cS, cT int32
	var cU, cV, cW, at, n, cX, cY, cZ, c0, c1, c2, c3, c4, c5, au, L int32
	var c6, c7, c8, c9, da, av, N, db, dc, dd, de, df, aw, O, dg, dh int32
	var di, dj, dk, ax, o, dl, dm, dn, do, dp, dq, dr, ds, dt, ay, x int32
	var du, dv, dw, dx, dy, dz, dA, az, i, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, aA, d, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, aB, P, d0, d1, d2, d3, d4, aC, j, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, aD, y, ef, eg, eh, ei, ej, ek, el int32
	var aE, h, em, en, eo, ep, eq, er, es, et, eu, ev, ew, aF, f, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aG, Q, eK, eL int32
	var eM, eN, eO, aH, g, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, aI, R, e1, e2, e3, e4, e5, aJ, S, e6, e7, e8, e9, fa, aK int32
	var T, fb, fc, fd, fe, ff, aL, U, fg, fh, fi, fj, fk, aM, V, fl int32
	var fm, fn, fo, fp, aN, k, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var aO, t, fA, fB, fC, fD, fE, fF, fG, fH, aP, e, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, aQ, W, fX, fY, fZ int32
	var f0, f1, aR, z, f2, f3, f4, f5, f6, f7, f8, aS, aT, aU, Y, aV int32
	var Z, aW, aX, X int32
	var f9 int64
	aY = m.G0
	b = aY - 224
	m.G0 = b
	aa = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		X = aa
		goto b
	}
	A = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[41])))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[42])))
	ab = Fn3186(m, b+172, b+176, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[48])))
	ac = Fn3186(m, b+168, b+176, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49]))) = ac
	if ac == 0 {
		goto a
	}
	F = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	be = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[51])))
	bf = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	ad = Fn3186(m, b+164, b+176, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	ae = Fn3186(m, b+160, b+176, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58]))) = ae
	if ae == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[61])))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	af = Fn3186(m, b+156, b+176, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63]))) = af
	if af == 0 {
		goto a
	}
	G = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	bA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	ag = Fn3186(m, b+152, b+176, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67]))) = ag
	if ag == 0 {
		goto a
	}
	r = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71])))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[72])))
	ah = Fn3186(m, b+148, b+176, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73]))) = ah
	if ah == 0 {
		goto a
	}
	C = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[40])))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	bO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	ai = Fn3186(m, b+144, b+176, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[77]))) = ai
	if ai == 0 {
		goto a
	}
	s = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	aj = Fn3186(m, b+140, b+176, bU, bV, bW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81]))) = aj
	if aj == 0 {
		goto a
	}
	D = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[85])))
	ak = Fn3186(m, b+136, b+176, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[86]))) = ak
	if ak == 0 {
		goto a
	}
	H = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[89])))
	al = Fn3186(m, b+132, b+176, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[90]))) = al
	if al == 0 {
		goto a
	}
	u = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
	am = Fn3186(m, b+128, b+176, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[95]))) = am
	if am == 0 {
		goto a
	}
	I = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	an = Fn3186(m, b+124, b+176, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99]))) = an
	if an == 0 {
		goto a
	}
	J = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102])))
	ao = Fn3186(m, b+120, b+176, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[103]))) = ao
	if ao == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	ap = Fn3186(m, b+116, b+176, cs, ct, cu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108]))) = ap
	if ap == 0 {
		goto a
	}
	K = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[47])))
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[110])))
	aq = Fn3186(m, b+112, b+176, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111]))) = aq
	if aq == 0 {
		goto a
	}
	v = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	ar = Fn3186(m, b+108, b+176, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115]))) = ar
	if ar == 0 {
		goto a
	}
	l = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	cP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	as = Fn3186(m, b+104, b+176, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118]))) = as
	if as == 0 {
		goto a
	}
	w = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[75])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	at = Fn3186(m, b+100, b+176, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121]))) = at
	if at == 0 {
		goto a
	}
	n = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	au = Fn3186(m, b+96, b+176, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124]))) = au
	if au == 0 {
		goto a
	}
	L = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88])))
	da = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[126])))
	av = Fn3186(m, b+92, b+176, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[127]))) = av
	if av == 0 {
		goto a
	}
	N = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	de = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	df = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[129])))
	aw = Fn3186(m, b+88, b+176, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130]))) = aw
	if aw == 0 {
		goto a
	}
	O = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	dj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	dk = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[132])))
	ax = Fn3186(m, b+84, b+176, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	ds = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	dt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	ay = Fn3186(m, b+80, b+176, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136]))) = ay
	if ay == 0 {
		goto a
	}
	x = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[138])))
	az = Fn3186(m, b+76, b+176, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[139]))) = az
	if az == 0 {
		goto a
	}
	i = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	aA = Fn3186(m, b+72, b+176, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	aB = Fn3186(m, b+68, b+176, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = aB
	if aB == 0 {
		goto a
	}
	P = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	d3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[155])))
	aC = Fn3186(m, b+64, b+176, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[156]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	aD = Fn3186(m, b+60, b+176, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160]))) = aD
	if aD == 0 {
		goto a
	}
	y = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	ek = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[75])))
	el = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	aE = Fn3186(m, b+56, b+176, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163]))) = aE
	if aE == 0 {
		goto a
	}
	h = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = er
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	aF = Fn3186(m, b+52, b+176, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168]))) = aF
	if aF == 0 {
		goto a
	}
	f = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	aG = Fn3186(m, b+48, b+176, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))) = aG
	if aG == 0 {
		goto a
	}
	Q = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	eO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[176])))
	aH = Fn3186(m, b+44, b+176, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[177]))) = aH
	if aH == 0 {
		goto a
	}
	g = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eS
	f9 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f9
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	aI = Fn3186(m, b+40, b+176, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))) = aI
	if aI == 0 {
		goto a
	}
	R = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	e4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[88])))
	e5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[183])))
	aJ = Fn3186(m, b+36, b+176, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184]))) = aJ
	if aJ == 0 {
		goto a
	}
	S = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	fa = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[176])))
	aK = Fn3186(m, b+32, b+176, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[186]))) = aK
	if aK == 0 {
		goto a
	}
	T = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	fe = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[88])))
	ff = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[183])))
	aL = Fn3186(m, b+28, b+176, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[188]))) = aL
	if aL == 0 {
		goto a
	}
	U = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	fj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47])))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[190])))
	aM = Fn3186(m, b+24, b+176, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191]))) = aM
	if aM == 0 {
		goto a
	}
	V = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	fo = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[175])))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[176])))
	aN = Fn3186(m, b+20, b+176, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[193]))) = aN
	if aN == 0 {
		goto a
	}
	k = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	fy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	fz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196])))
	aO = Fn3186(m, b+16, b+176, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197]))) = aO
	if aO == 0 {
		goto a
	}
	t = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	fG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	fH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	aP = Fn3186(m, b+12, b+176, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200]))) = aP
	if aP == 0 {
		goto a
	}
	e = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	aQ = Fn3186(m, b+8, b+176, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	f0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[88])))
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[183])))
	aR = Fn3186(m, b+4, b+176, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[207]))) = aR
	if aR == 0 {
		goto a
	}
	z = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	f7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212])))
	aS = Fn3186(m, b, b+176, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213]))) = aS
	if aS == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		X = 0
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	Y = 0
	if aU == Y {
		aX = Y
		goto c
	}
	X = Y
b:
	m.G0 = b + 224
	return X
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = aX
	goto b
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		X = aa
		goto b
	}
	Z = -1
	aW = aV + Z
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		X = Z
		goto b
	}
	aX = Z
	goto c
}
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, av, dC, aw, ax, a6, ay, a7, az, a8, aA, a9, dD, dE, ba int32
	var dF, bb, dG, bc, I, dH, aB, dI, aC, dJ, V, bd, aD, aE, be, aF int32
	var bf, aG, bg, dK, bh, dL, bi, J, dM, bj, bk, dN, dO, dP, C, aH int32
	var bl, g, aI, u, dQ, dR, dS, bm, bn, bo, W, aJ, dT, dU, dV, bp int32
	var bq, dW, dX, f, br, bs, bt, bu, bv, bw, bx, by, dY, dZ, bz, h int32
	var bA, aK, bB, bC, bD, X, bE, bF, d0, aL, d1, K, bG, bH, d2, d3 int32
	var d4, aM, aN, L, aO, c, bI, bJ, d5, d6, d7, d8, bK, bL, bM, x int32
	var bN, d9, bO, ea, bP, eb, ec, i, N, aP, l, bQ, ed, aQ, ee, O int32
	var bR, bS, ef, eg, eh, aR, aS, P, e, Y, bT, bU, ei, ej, ek, el int32
	var bV, bW, bX, y, bY, em, bZ, en, b0, eo, ep, n, Q, aT, j, r int32
	var b1, b2, b3, b4, aU, eq, aV, z, er, b5, aW, b6, aX, b7, es, D int32
	var s, t, et, b8, eu, b9, ev, ew, d, ca, ex, cb, ey, cc, ez, eA int32
	var E, eB, eC, R, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, aY, cv, cw, cx, Z, cy, cz, cA, cB, A int32
	var eD, eE, eF, cC, cD, cE, aa, aZ, eG, eH, eI, cF, cG, eJ, eK, k int32
	var cH, cI, cJ, cK, eL, eM, ab, cL, a0, cM, cN, cO, cP, cQ, cR, F int32
	var ac, ad, eN, eO, ae, cS, cT, cU, cV, cW, cX, a1, B, cY, af, cZ int32
	var c0, c1, c2, S, c3, c4, c5, G, c6, o, p, q, H, T, ag, a2 int32
	var ah, c7, c8, c9, da, ai, db, dc, aj, dd, de, df, eP, ak, a3, al int32
	var a4, dg, v, w, dh, di, am, dj, dk, an, dl, dm, ao, dn, do, ap int32
	var dp, dq, a5, aq, eQ, eR, eS, ar, dr, ds, as, dt, du, at, dv, dw int32
	var au, dx, dy, dz, U int32
	var dA, eT, eU int64
	_, _, _, _ = dM, dP, eO, eS
	dB = m.G0
	b = dB - 128
	m.G0 = b
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	av = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	eT = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	if l3 == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto j
	}
	if aw == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto am
	default:
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 26826
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 18628
	dM = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ao
	}
	bj = J + 4318
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if l2 < 3 {
		goto aq
	}
	bk = 4
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	dN = m.G13
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, J+88888, b)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if at == 0 {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dv {
		goto l
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dw
	if dw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dy
	if dy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	dz = m.G1
	Fn3185(m, dz+26761, 340, dz+1049)
	a = m.M
	U = 0
h:
	m.G0 = b + 128
	return U
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar == 0 {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		goto g
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ds
	if ds != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 26826
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 18628
	eQ = m.G13
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aq+88888, b+32)
	a = m.M
	goto j
c:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if u != 0 {
		goto as
	}
	dQ = m.G1
	dR = m.G6
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	m.Env.PyErr_SetString(m, dS, dQ+36336)
	a = m.M
	bv = aI
	bw = 341
at:
	bx = 0
	H = bv
	T = bx
	ag = bx
	a2 = bw
M:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto o
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		goto o
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	if c8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	if H == 0 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		goto p
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = da
	if da != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj == 0 {
		goto r
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto r
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	if de != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	df = m.G1
	Fn3185(m, df+26761, a2, df+1049)
	a = m.M
	if T != 0 {
		goto au
	}
	v = 0
	w = ag
i:
	if w == 0 {
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dh {
		goto s
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = di
	if di != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if am == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap == 0 {
		U = v
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dp {
		U = v
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dq
	if dq != 0 {
		U = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	U = v
	goto h
H:
	switch l2 + -3 {
	case 0:
		aD = 0
		goto N
	case 1:
		goto av
	default:
		goto an
	}
I:
	dD = m.G1
	dE = Fn3225(m, l3, l1+l2<<2, b+64, b+96, l2, aw, dD+26826)
	a = m.M
	if dE < 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ba != 0 {
		I = ba
		goto aw
	}
	dF = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < bb {
		goto ax
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = bb + 1
ax:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	I = bc
aw:
	if 2 < uint32(l2) {
		C = I
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if dH != 0 {
		goto ay
	}
	a5 = l2
	goto n
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	goto I
K:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	goto J
L:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	goto K
am:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto L
ay:
	aB = l2 + 1
	if aB == 3 {
		C = I
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+96+aB<<2)))
	if dI == 0 {
		a5 = aB
		goto n
	}
	aC = l2 + 2
	if aC == 3 {
		C = I
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if dJ == 0 {
		a5 = aC
		goto n
	}
	C = I
	goto c
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < be {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = be + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aD != 0 {
		C = aD
		goto c
	}
	dK = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bh {
		goto aG
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bh + 1
aG:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	C = bi
	goto c
av:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bd + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	aD = V
	goto N
ao:
	bj = J + 5029
	goto ap
aq:
	bk = 3
	goto ar
O:
	if 1073741823 < a4 {
		v = ak
		w = al
		goto i
	}
	dg = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dg
	if dg != 0 {
		v = ak
		w = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	v = ak
	w = al
	goto i
aI:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = by + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bz = 0
	h = m.Env.PyObject_VectorcallMethod(m, dZ, b+64, int32(-2147483644), bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto w
	}
	aK = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		bC = aK
		goto aK
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB
aK:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	if h == X {
		H = bz
		T = X
		ag = X
		a2 = bu
		goto M
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	bF = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[217])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[218])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aL, d1)
	a = m.M
	if K == bE {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bG + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = K
aN:
	aO = 342
	c = Fn3265(m, aH, L)
	a = m.M
	if c == 0 {
		G = aO
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto P
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d5 = m.G11
	if c == d5 {
		goto Q
	}
	d6 = m.G12
	if c == d6 {
		goto Q
	}
	d7 = m.G5
	if c != d7 {
		goto aO
	}
Q:
	d8 = m.G11
	bM = base.B2i32(c == d8)
aP:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if bM == 0 {
		goto aQ
	}
	if 1073741823 < x {
		goto R
	}
	bN = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	d9 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[219])))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bP == 0 {
		goto aR
	}
	eb = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, g, bO)
	a = m.M
	i = eb
aS:
	if i == 0 {
		G = aO
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N < 1073741824 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	l = i
e:
	bQ = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[217])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[220])))
	ee = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aQ, ee)
	a = m.M
	if O == 0 {
		goto aU
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bR + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	P = O
aW:
	e = Fn3265(m, aH, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	Y = 343
	if e == 0 {
		G = Y
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ei = m.G11
	if e == ei {
		goto T
	}
	ej = m.G12
	if e == ej {
		goto T
	}
	ek = m.G5
	if e != ek {
		goto aX
	}
T:
	el = m.G11
	bX = base.B2i32(e == el)
aY:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if bX == 0 {
		goto aZ
	}
	if 1073741823 < y {
		goto U
	}
	bY = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	em = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[221])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if b0 == 0 {
		goto a0
	}
	eo = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, g, bZ)
	a = m.M
	n = eo
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	if n == 0 {
		G = Y
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		j = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	if Q == 1073741823 {
		j = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q == 0 {
		aT = n
		goto V
	}
	j = n
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	r = Fn3264(m, l, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	if r != 0 {
		goto a2
	}
	o = j
	p = 0
	q = Y
a:
	H = o
	T = h
	ag = p
	a2 = q
	goto M
as:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bm + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bn = b + 68
	bo = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[222])))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[223])))
	if aJ != dT {
		goto a4
	}
	bp = 24
a5:
	bq = *(*int32)(unsafe.Add(a, uint32(W+bp)))
	if bq == 0 {
		goto W
	}
	dW = m.T0[bq].(func(*base.Module, int32, int32, int32, int32) int32)(m, W, bn, -2147483646, 0)
	a = m.M
	f = dW
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto X
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	bu = 341
	if f != 0 {
		goto aI
	}
	bv = bt
	bw = bu
	goto at
W:
	dX = m.Env.PyObject_VectorcallDict(m, W, bn, int32(-2147483646), int32(0))
	a = m.M
	f = dX
	goto a6
a4:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+85)))
	if dU&8 == 0 {
		goto W
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	bp = dV
	goto a5
d:
	c6 = 0
	o = c6
	p = c6
	q = G
	goto a
aL:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto Y
	}
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bH, d3)
	a = m.M
	if d4 != 0 {
		goto a7
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	o = aM
	p = aM
	q = 342
	goto a
Y:
	aN = Fn3191(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	if aN != 0 {
		L = aN
		goto aN
	}
	G = 342
	goto d
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aO:
	bK = 0
	bL = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bL < bK {
		o = c
		p = bK
		q = aO
		goto a
	}
	bM = bL
	goto aP
Z:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	l = aP
	goto e
aT:
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	if N == 1073741823 {
		l = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		l = i
		goto e
	}
	aP = i
	goto Z
aQ:
	if x < 1073741824 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	l = c
	goto e
aR:
	ec = m.Env.PyObject_GetAttr(m, g, bO)
	a = m.M
	i = ec
	goto aS
a8:
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	if x == 1073741823 {
		l = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x == 0 {
		aP = c
		goto Z
	}
	l = c
	goto e
aU:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aa
	}
	ef = m.G15
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bS, eg)
	a = m.M
	if eh != 0 {
		goto a9
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	o = aR
	p = aR
	q = 343
	goto a
aa:
	aS = Fn3191(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	if aS != 0 {
		P = aS
		goto aW
	}
	G = 343
	goto d
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aX:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bV <= bW {
		bX = bW
		goto aY
	}
	o = 0
	p = bV
	q = Y
	goto a
V:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	j = aT
	goto f
aZ:
	if 1073741823 < y {
		j = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	if y == 1073741823 {
		j = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		j = e
		goto f
	}
	aT = e
	goto V
a0:
	ep = m.Env.PyObject_GetAttr(m, g, bZ)
	a = m.M
	n = ep
	goto a1
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto ab
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto ac
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	aV = eq
ba:
	z = *(*int32)(unsafe.Add(a, uint32(aV)))
	if z == 0 {
		goto bb
	}
	er = m.G5
	if z != er {
		goto bc
	}
bb:
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if b5 != 0 {
		aV = b5
		goto ba
	}
	aW = 0
	D = aW
	s = aW
	t = aW
bd:
	et = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[224])))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if b9 == 0 {
		goto be
	}
	ev = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, g, b8)
	a = m.M
	d = ev
bf:
	if d == 0 {
		goto bg
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
bh:
	ex = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[38])))
	ey = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cc == 0 {
		goto bi
	}
	ez = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, h, cb)
	a = m.M
	E = ez
bj:
	if E == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	R = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ch {
		goto af
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ci
	if ci != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	if R == cj {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	if s == cm {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if D == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	if t == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	if ct <= 1073741823 {
		goto bl
	}
	v = h
	w = r
	goto i
bc:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b6 + 1
bm:
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b7 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b7 + 1
bn:
	es = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	D = z
	s = aX
	t = es
	goto bd
be:
	ew = m.Env.PyObject_GetAttr(m, g, b8)
	a = m.M
	d = ew
	goto bf
bl:
	c5 = ct + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	ak = h
	a3 = h
	al = r
	a4 = c5
	goto O
b:
	cB = m.G1
	Fn3185(m, cB+26761, 345, cB+1049)
	a = m.M
	Fn3228(m, aU, b+116, b+124, b+120)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto bo
	}
	eD = m.G1
	eE = m.G6
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetString(m, eF, eD+36336)
	a = m.M
	B = 347
A:
	cY = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = D
	if af == 0 {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if s == 0 {
		goto C
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	S = 0
	if t == S {
		o = S
		p = r
		q = B
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		o = S
		p = r
		q = B
		goto a
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		o = S
		p = r
		q = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = S
	p = r
	q = B
	goto a
ah:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto b
bg:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto b
	}
	cA = Z
	goto ah
bi:
	eA = m.Env.PyObject_GetAttr(m, h, cb)
	a = m.M
	E = eA
	goto bj
bk:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto b
	}
	aY = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cw = aY
bq:
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	if cx == 0 {
		cA = d
		goto ah
	}
	goto b
bp:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto b
	}
	cw = cv
	goto bq
bo:
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cC + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cD = b + 68
	cE = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[222])))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[223])))
	if aZ != eG {
		goto bs
	}
	cF = 24
bt:
	cG = *(*int32)(unsafe.Add(a, uint32(aa+cF)))
	if cG == 0 {
		goto ai
	}
	eJ = m.T0[cG].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, cD, -2147483646, 0)
	a = m.M
	k = eJ
bu:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto aj
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	cJ = 347
	if k == 0 {
		B = cJ
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cK {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cK + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ab = m.Env.PyObject_VectorcallMethod(m, eM, b+64, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cL {
		goto D
	}
	a0 = cL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		cN = a0
		goto bw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM
bw:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if ab == 0 {
		B = cJ
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	cR = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad == 0 {
		goto al
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if eN == F {
		goto al
	}
	eO = m.Env.PyException_SetTraceback(m, ad, F)
	a = m.M
al:
	ae = *(*int32)(unsafe.Add(a, uint32(cR)+88))
	*(*int32)(unsafe.Add(a, uint32(cR)+88)) = ad
	if ae == 0 {
		goto E
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if ac == 0 {
		goto F
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	if F == 0 {
		goto G
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto G
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	B = 348
	goto A
ai:
	eK = m.Env.PyObject_VectorcallDict(m, aa, cD, int32(-2147483646), int32(0))
	a = m.M
	k = eK
	goto bu
bs:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+85)))
	if eH&8 == 0 {
		goto ai
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	cF = eI
	goto bt
au:
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	ak = 0
	a3 = T
	al = ag
	a4 = eP
	goto O
}
func Fn4051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, eq, b, bv, bw, aU, aV, bx, aW, by, aX, bz, er, es, y, et int32
	var bA, eu, bB, am, bC, an, bD, ao, bE, ev, ap, bF, aq, bG, bH, ar int32
	var bI, aY, aZ, O, bJ, ew, bK, ex, bL, bM, bN, as, bO, at, a0, au int32
	var ey, av, bP, P, ez, bQ, bR, eA, eB, eC, bS, bT, aw, bU, bV, ax int32
	var bW, bX, bY, ay, Q, az, z, R, S, a1, bZ, eD, T, eE, a2, l int32
	var eF, b0, a3, b1, a4, b2, eG, n, o, p, b3, eH, a5, eI, U, b4 int32
	var b5, eJ, eK, eL, b6, b7, eM, eN, eO, a6, eP, b8, eQ, b9, eR, ca int32
	var eS, eT, eU, eV, cb, eW, A, eX, cc, eY, cd, eZ, ce, cf, cg, ch int32
	var ci, cj, ck, c, cl, cm, e0, a7, e1, V, cn, co, e2, e3, e4, cp int32
	var a8, q, e5, cq, e6, cr, e7, e8, i, aA, cs, ct, cu, cv, e9, fa int32
	var aB, a9, cw, cx, cy, cz, W, cA, cB, cC, fb, aC, cD, cE, ba, cF int32
	var cG, f, cH, fc, fd, cI, cJ, aD, cK, fe, cL, bb, cM, cN, X, ff int32
	var fg, fh, fi, bc, cO, cP, fj, fk, fl, aE, cQ, bd, cR, cS, cT, be int32
	var Y, Z, cU, g, cV, cW, cX, cY, cZ, c0, c1, bf, fm, bg, r, aa int32
	var c2, c3, c4, bh, fn, c5, fo, fp, c6, c7, c8, c9, da, fq, fr, fs int32
	var db, dc, dd, de, df, dg, ab, e, d, bi, dh, ft, bj, fu, ac, di int32
	var dj, fv, fw, fx, dk, h, dl, dm, fy, fz, dn, do, dp, fA, bk, dq int32
	var fB, fC, fD, aF, bl, dr, ds, dt, du, ad, dv, dw, dx, fE, aG, dy int32
	var dz, bm, dA, dB, dC, dD, j, dE, dF, dG, dH, fF, bn, fG, ae, dI int32
	var dJ, fH, fI, fJ, dK, bo, s, dL, bp, fK, fL, B, dM, dN, fM, fN int32
	var fO, C, af, dO, dP, bq, br, dQ, dR, k, aH, t, aI, u, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, ag, d1, d2, bs, bt, d3, d4, D, E int32
	var F, G, H, I, J, K, L, aJ, d5, d6, ah, v, ai, aj, aK, aL int32
	var d7, d8, aM, d9, ea, eb, ec, ed, bu, aN, aO, aP, aQ, ee, ef, N int32
	var w, x, eg, eh, ei, ej, aR, ek, el, aS, em, en, aT, eo, ep, ak int32
	var fP, fQ int64
	_, _, _, _, _ = ez, eC, fi, fl, fs
	al = 0
	eq = m.G0
	b = eq - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bv = m.G1
	fP = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fQ
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == al {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU <= -1 {
		goto a
	}
	if aU == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 26291
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 18628
	ez = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto an
	}
	bQ = P + 4318
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	if l2 < 0 {
		goto ap
	}
	bR = 3
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bR
	eA = m.G13
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, P+88888, b)
	a = m.M
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	bY = m.G1
	Fn3895(m, bY+26284, 672, bY+820)
	a = m.M
	ak = 0
f:
	m.G0 = b + 128
	return ak
j:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ + 1
ar:
	eD = m.G5
	if z != eD {
		c = z
		goto b
	}
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(T)+92))
	a2 = eE
as:
	l = *(*int32)(unsafe.Add(a, uint32(a2)))
	if l == 0 {
		goto at
	}
	eF = m.G5
	if l != eF {
		goto au
	}
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if b0 != 0 {
		a2 = b0
		goto as
	}
	a3 = 0
	n = a3
	o = a3
	p = a3
av:
	b3 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[227])))
	a5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[228])))
	eI = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a5, eI)
	a = m.M
	if U == 0 {
		goto aw
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		A = U
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	A = U
E:
	eX = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < cc {
		goto F
	}
	eY = m.G5
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = cd
	if cd != 0 {
		goto F
	}
	eZ = m.G5
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
F:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ce
	if n == ce {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if p == 0 {
		c = A
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		c = A
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		c = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = A
b:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	cm = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[227])))
	a7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[229])))
	e1 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, e0, a7, e1)
	a = m.M
	if V == cl {
		goto ax
	}
	cn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cn + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	q = V
az:
	e5 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[230])))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cr == 0 {
		goto aA
	}
	e7 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, q, cq)
	a = m.M
	i = e7
aB:
	aA = 678
	if i != 0 {
		goto aC
	}
	cs = 0
	D = cs
	E = c
	F = cs
	G = aA
c:
	H = D
	I = E
	J = 0
	K = F
	L = G
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d5 {
		goto m
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d6
	if d6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	ah = J
	v = H
	ai = I
	aj = K
	aK = L
n:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d7 {
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d8
	if d8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ed = m.G1
	Fn3895(m, ed+26284, aK, ed+820)
	a = m.M
	bu = 0
	if ah == bu {
		N = ai
		w = bu
		x = aj
		goto r
	}
	aN = ah
	aO = ai
	aP = bu
	aQ = aj
aD:
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		N = aO
		w = aP
		x = aQ
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		N = aO
		w = aP
		x = aQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	N = aO
	w = aP
	x = aQ
r:
	if x == 0 {
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eg {
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
u:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		ak = w
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eo {
		ak = w
		goto f
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ep
	if ep != 0 {
		ak = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = w
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	z = ay
	R = Q
	S = az
	goto j
aE:
	if y == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
A:
	switch l2 {
	case 0:
		goto aF
	case 1:
		aY = al
		aZ = 0
		goto H
	case 2:
		bH = al
		goto I
	case 3:
		goto aG
	default:
		goto am
	}
B:
	er = m.G1
	es = Fn3974(m, l3, l1+l2<<2, b+96, b+80, l2, aU, er+26291)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if es < 0 {
		goto aE
	}
	if y != 0 {
		am = y
		goto aH
	}
	et = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < bA {
		goto aI
	}
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(eu))) = bA + 1
aI:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	am = bB
aH:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bC != 0 {
		ao = bC
		goto aJ
	}
	an = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = an
aJ:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bE != 0 {
		z = am
		R = bE
		S = ao
		goto j
	}
	ev = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[231])))
	bF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bF {
		ay = am
		Q = ap
		az = ao
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bF + 1
	ay = am
	Q = ap
	az = ao
	goto g
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	goto B
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	goto C
al:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bx + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	goto D
J:
	if a0 != 0 {
		z = at
		R = a0
		S = au
		goto j
	}
	ey = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[231])))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		ay = at
		Q = av
		az = au
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
	ay = at
	Q = av
	az = au
	goto g
K:
	as = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = bM
	a0 = bN
	au = as
	goto J
aF:
	ew = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < bK {
		goto aP
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = bK + 1
aP:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = bL
	bN = 0
	goto K
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	if aZ == 0 {
		bM = O
		bN = aY
		goto K
	}
	at = O
	a0 = aY
	au = aZ
	goto J
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	aY = bH
	aZ = ar
	goto H
aG:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bG {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bG + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bH = aq
	goto I
an:
	bQ = P + 5029
	goto ao
ap:
	bR = 0
	goto aq
au:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b1 + 1
aT:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b2 + 1
aU:
	eG = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	n = a4
	o = l
	p = eG
	goto av
aw:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aV
	}
	eJ = m.G15
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b5, eK)
	a = m.M
	if eL == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	b6 = Fn3919(m, a5)
	a = m.M
	if b6 != 0 {
		A = b6
		goto E
	}
aW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	eM = m.G19
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = Fn3894(m, T, eN)
	a = m.M
	if eO != 0 {
		goto aX
	}
	cb = 675
aY:
	Fn3897(m, T, n, o, p)
	a = m.M
	eW = m.G5
	D = b7
	E = eW
	F = 0
	G = cb
	goto c
aX:
	a6 = m.G1
	Fn3895(m, a6+26284, 675, a6+820)
	a = m.M
	Fn3896(m, T, b+124, b+120, b+116)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[232])))
	b8 = Fn3898(m, eP)
	a = m.M
	if b8 == 0 {
		cb = 677
		goto aY
	}
	eQ = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < b9 {
		goto L
	}
	eR = m.G5
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = ca
	if ca != 0 {
		goto L
	}
	eS = m.G5
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
L:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3881(m, eT)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3881(m, eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3881(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn3897(m, T, n, o, p)
	a = m.M
	c = b8
	goto b
M:
	D = d4
	E = c
	F = 0
	G = aA
	goto c
N:
	D = r
	E = c
	F = d3
	G = 678
	goto c
e:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	dh = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[227])))
	bj = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[233])))
	fu = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bj, fu)
	a = m.M
	if ac == bi {
		goto aZ
	}
	di = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < di {
		h = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = di + 1
	h = ac
O:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dl + 1
a0:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dm
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	dn = m.Env.PyObject_VectorcallMethod(m, fz, b+96, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < do {
		bk = dn
		goto a1
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dp
	if dp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bk = fA
a1:
	dq = 679
	if bk != 0 {
		goto a3
	}
	H = h
	I = c
	J = e
	K = d
	L = dq
	goto d
P:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	ab = de
	e = df
	d = dg
	goto e
a4:
	db = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	dc = b + 116
	if db != 0 {
		ab = dc
		e = Y
		d = Z
		goto e
	}
	dd = f
	de = dc
	df = Y
	dg = Z
	goto P
a5:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto Q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	fm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	r = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r == bf {
		c2 = bf
		goto a6
	}
	aa = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	if aa != 0 {
		goto a7
	}
	c2 = 1
a6:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bh
	fn = Fn3998(m)
	a = m.M
	if fn == bh {
		goto a8
	}
	ah = bh
	v = r
	ai = c
	aj = 0
	aK = cV
	goto n
S:
	cZ = 0
	ah = cX
	v = cZ
	ai = c
	aj = cZ
	aK = cY
	goto n
T:
	cX = 0
	cY = cW
	goto S
ax:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto U
	}
	e2 = m.G15
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_GivenExceptionMatches(m, co, e3)
	a = m.M
	if e4 != 0 {
		goto a9
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	cX = cp
	cY = 678
	goto S
U:
	a8 = Fn3919(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	if a8 != 0 {
		q = a8
		goto az
	}
	cW = 678
	goto T
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aA:
	e8 = m.Env.PyObject_GetAttr(m, q, cq)
	a = m.M
	i = e8
	goto aB
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cv
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fa = m.G28
	if e9 == fa {
		goto ba
	}
	W = i
	cA = b + 96 | 4
	cB = cv
	cC = -2147483645
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	fb = Fn3901(m, W, cA, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fb
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == 0 {
		goto v
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	cF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f == 0 {
		d4 = ba
		goto M
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fc = m.G21
	if cH == fc {
		goto bc
	}
	fd = m.G20
	if cH != fd {
		goto bd
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cI != 2 {
		X = cI
		goto X
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cK {
		cL = cJ
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cK + 1
	fe = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = fe
be:
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cM <= 1073741823 {
		cS = cM
		cT = aD
		be = bb
		goto Y
	}
	Y = aD
	Z = bb
Z:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if cU <= 1073741823 {
		goto a4
	}
	ab = b + 116
	e = Y
	d = Z
	goto e
ba:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cw {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw + 1
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cx + 1
bg:
	cy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	W = a9
	cA = b + 96
	cB = aB
	cC = 4
	goto bb
bd:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	cV = 678
	if g != 0 {
		goto a5
	}
	cW = cV
	goto T
Y:
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
	Y = cT
	Z = be
	goto Z
bh:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cQ + 1
bi:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741824 <= cR {
		Y = aE
		Z = bd
		goto Z
	}
	cS = cR
	cT = aE
	be = bd
	goto Y
X:
	if X < 3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ff = m.G1
	fg = m.G38
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, ff+88972, b+32)
	a = m.M
	D = ba
	E = c
	F = 0
	G = aA
	goto c
bc:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cN == 2 {
		goto bh
	}
	X = cN
	goto X
bj:
	bc = 0
	if X < bc {
		d4 = bc
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	cO = m.G1
	if X == 1 {
		goto bk
	}
	cP = 18628
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO + cP
	fj = m.G38
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, cO+37992, b+48)
	a = m.M
	D = bc
	E = c
	F = 0
	G = aA
	goto c
bk:
	cP = 89434
	goto bl
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c2
	c9 = m.G1
	if r != 0 {
		goto bm
	}
	da = 18628
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9 + da
	fq = m.G38
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, c9+37992, b+64)
	a = m.M
	d3 = 0
	goto N
a7:
	c5 = 0
	fo = m.T0[bg].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	fp = Fn3997(m, fo, 2)
	a = m.M
	if fp < c5 {
		d3 = c5
		goto N
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(c6 <= 1073741823) {
		ab = b + 124
		e = r
		d = aa
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	c8 = b + 124
	if c7 == 0 {
		dd = g
		de = c8
		df = r
		dg = aa
		goto P
	}
	ab = c8
	e = r
	d = aa
	goto e
bm:
	da = 89434
	goto bn
ab:
	H = 0
	I = c
	J = e
	K = d
	L = 679
	goto d
aZ:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bo
	}
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, dj, fw)
	a = m.M
	if fx == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dk = Fn3919(m, bj)
	a = m.M
	if dk == 0 {
		goto ab
	}
	h = dk
	goto O
a3:
	fB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fC = m.G28
	if fB == fC {
		goto bp
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ad = h
	dv = fD
	dw = b + 96 | 4
	dx = -2147483644
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dv
	fE = Fn3901(m, ad, dw, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fE
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dy {
		goto w
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dz
	if dz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j != 0 {
		goto br
	}
	H = 0
	I = c
	J = e
	K = d
	L = dq
	goto d
bp:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dr {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dr + 1
bs:
	ds = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ds {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ds + 1
bt:
	dt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dt {
		goto ae
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = du
	if du != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	ad = bl
	dv = aF
	dw = b + 96
	dx = 5
	goto bq
br:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		goto af
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	dH = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[227])))
	bn = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[233])))
	fG = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bn, fG)
	a = m.M
	if ae == dG {
		goto bu
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	s = ae
bw:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dL {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
bx:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	B = m.Env.PyObject_VectorcallMethod(m, fL, b+96, int32(-2147483647), bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto ag
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	if B != 0 {
		goto by
	}
	H = bp
	I = c
	J = j
	K = d
	L = 680
	goto d
x:
	ah = j
	v = bs
	ai = c
	aj = d
	aK = bt
	goto n
bu:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto ah
	}
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, dJ, fI)
	a = m.M
	if fJ != 0 {
		goto bz
	}
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	bs = dK
	bt = 680
	goto x
ah:
	bo = Fn3919(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	if bo != 0 {
		s = bo
		goto bw
	}
	bs = 0
	bt = 680
	goto x
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
by:
	fM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fN = m.G28
	if fM == fN {
		goto bA
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	k = 0
	aH = b + 96 | 4
	t = fO
	aI = -2147483644
y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	u = Fn3901(m, t, aH, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	if k == 0 {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	dU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dU {
		goto ai
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dV
	if dV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ai:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		goto aj
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if u != 0 {
		goto bB
	}
	bs = dW
	bt = 680
	goto x
bA:
	C = *(*int32)(unsafe.Add(a, uint32(s)+8))
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dO {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dO + 1
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dP + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	bq = 5
	br = b + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		k = af
		aH = br
		t = C
		aI = bq
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		k = af
		aH = br
		t = C
		aI = bq
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = af
	aH = br
	t = C
	aI = bq
	goto y
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		goto ak
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	ag = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if ag == 0 {
		H = 0
		I = c
		J = j
		K = u
		L = 681
		goto d
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d1 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = j
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d2 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aN = j
	aO = c
	aP = ag
	aQ = u
	goto aD
}
func Fn4053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ec, b, bj, ed, Z, bk, aC, bl, aD, bm, ee, ef, aE, bn, aF, bo int32
	var aa, eg, eh, ei, ej, ek, bp, aG, aH, bq, el, br, bs, aI, A, B int32
	var em, en, eo, ep, bt, eq, c, v, bu, bv, er, es, K, bw, bx, by int32
	var bz, bA, bB, et, eu, L, bC, bD, bE, bF, ev, bG, ew, bH, ex, ey int32
	var n, ez, eA, eB, eC, bI, bJ, bK, bL, bM, bN, eD, eE, eF, eG, N int32
	var bO, bP, bQ, i, eH, aJ, y, eI, bR, aK, bS, aL, bT, eJ, ab, j int32
	var k, eK, bU, eL, bV, eM, eN, o, bW, eO, eP, O, bX, aM, bY, bZ int32
	var b0, b1, ac, b2, b3, b4, b5, b6, b7, w, aN, b8, C, b9, D, ca int32
	var s, d, cb, eQ, aO, eR, P, cc, cd, eS, eT, eU, ce, f, eV, eW int32
	var eX, eY, cf, eZ, cg, aP, ch, aQ, aR, ci, cj, aS, ck, e0, Q, cl int32
	var aT, aU, cm, e1, cn, aV, E, e2, e3, e4, ad, aW, co, aX, cp, e5 int32
	var cq, aY, cr, e6, cs, R, aZ, e7, ae, ct, cu, e8, e9, af, cv, cw int32
	var cx, cy, cz, cA, cB, a0, cC, fa, cD, fb, fc, fd, fe, cE, cF, F int32
	var ag, ah, ff, fg, ai, cG, cH, cI, cJ, cK, cL, a1, x, cM, cN, G int32
	var cO, H, cP, t, e, cQ, fh, a2, fi, S, cR, cS, fj, fk, fl, cT int32
	var g, fm, fn, fo, fp, cU, fq, cV, a3, cW, a4, a5, cX, cY, a6, cZ int32
	var fr, T, c0, a7, a8, c1, fs, c2, a9, I, ft, fu, fv, aj, ba, c3 int32
	var bb, c4, fw, c5, bc, c6, fx, c7, U, bd, fy, ak, c8, c9, fz, fA int32
	var al, da, db, dc, dd, de, df, be, dg, h, dh, fB, di, fC, dj, fD int32
	var fE, u, am, dk, fF, bf, fG, V, dl, dm, fH, fI, fJ, dn, z, do int32
	var dp, dq, dr, ds, fK, dt, fL, bg, du, dv, bh, dw, dx, dy, bi, dz int32
	var dA, dB, dC, an, dD, dE, dF, dG, fM, dH, fN, dI, fO, fP, fQ, fR int32
	var fS, ao, dJ, dK, ap, aq, ar, as, J, dL, dM, fT, fU, fV, fW, fX int32
	var fY, p, dN, at, dO, dP, dQ, dR, dS, dT, q, au, dU, dV, dW, dX int32
	var r, av, dY, dZ, W, aw, d0, d1, d2, l, ax, d3, d4, ay, d5, d6 int32
	var X, az, fZ, f0, f1, aA, d7, d8, aB, d9, ea, eb, Y int32
	var f2 int64
	_, _, _, _, _ = ei, e9, fg, fA, f1
	ec = m.G0
	b = ec - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bj = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	f2 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f2
	if l3 == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto l
	}
	if Z == 0 {
		goto R
	}
	bk = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto S
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 30278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 18628
	eg = m.G13
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, aa+88888, b)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto q
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d9 {
		goto q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ea
	if ea != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	eb = m.G1
	Fn3895(m, eb+30262, 725, eb+820)
	a = m.M
	Y = 0
n:
	m.G0 = b + 128
	return Y
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == 0 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d7 {
		goto m
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8
	if d8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az + 30278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az + 18628
	fZ = m.G13
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, az+88888, b+32)
	a = m.M
	goto l
ay:
	X = A + 2
	goto e
az:
	X = A + 3
	goto e
o:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
aA:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, es, b+64, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if K != 0 {
		goto aB
	}
	q = 733
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		r = q
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		r = q
		goto d
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		r = q
		goto d
	}
	dW = q
	dX = au
aC:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	r = dW
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av == 0 {
		W = r
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dY {
		W = r
		goto p
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		W = r
		goto p
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	W = r
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	d2 = m.G1
	Fn3895(m, d2+30262, W, d2+820)
	a = m.M
	l = 0
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax == 0 {
		goto s
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d3 {
		goto s
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d4
	if d4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ay == 0 {
		Y = l
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d5 {
		Y = l
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d6
	if d6 != 0 {
		Y = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	Y = l
	goto n
U:
	bp = (2 - l2) & 3
	if bp == 0 {
		aI = l2
		goto aD
	}
	aG = l2
	aH = b + 80 + l2<<2
	bq = bp
aE:
	el = *(*int32)(unsafe.Add(a, uint32(aH)))
	if el == 0 {
		X = aG
		goto e
	}
	br = aG + 1
	bs = bq + -1
	if bs != 0 {
		aG = br
		aH = aH + 4
		bq = bs
		goto aE
	}
	aI = br
aD:
	if uint32(l2+1) < 3 {
		goto o
	}
	A = aI
	B = b + 80 + aI<<2
aF:
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if em == 0 {
		X = A
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if en != 0 {
		goto aG
	}
	X = A + 1
	goto e
av:
	ej = m.G1
	ek = Fn3974(m, l3, bk, b+64, b+80, l2, Z, ej+30278)
	a = m.M
	if ek < 0 {
		goto l
	}
	goto U
R:
	if l2 != 2 {
		goto ax
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bo + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	goto o
S:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bm {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bm + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	ee = m.G1
	ef = Fn3974(m, l3, bk, b+64, b+80, l2, Z, ee+30278)
	a = m.M
	if ef < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto U
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	goto S
aG:
	eo = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if eo == 0 {
		goto ay
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if ep == 0 {
		goto az
	}
	bt = A + 4
	if bt != 2 {
		A = bt
		B = B + 16
		goto aF
	}
	goto o
aB:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
aL:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, eu, b+64, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if L == 0 {
		q = 734
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	ev = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[239])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bH == 0 {
		goto aM
	}
	ex = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	n = ex
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	if n != 0 {
		goto aO
	}
	r = 735
	goto d
aM:
	ey = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	n = ey
	goto aN
aO:
	ez = m.G11
	if n == ez {
		goto Y
	}
	eA = m.G12
	if n == eA {
		goto Y
	}
	eB = m.G5
	if n != eB {
		goto aP
	}
Y:
	eC = m.G11
	bJ = base.B2i32(n == eC)
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bK {
		goto Z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bL
	if bL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	if bJ == bM {
		goto aR
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	eF = m.G54
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	N = Fn3901(m, eG, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	if N != 0 {
		goto aS
	}
	W = 736
	goto p
aP:
	bI = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bI {
		bJ = bI
		goto aQ
	}
	q = 735
	goto c
aR:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aJ = eH
aT:
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if y == 0 {
		goto aU
	}
	eI = m.G5
	if y != eI {
		goto aV
	}
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bR != 0 {
		aJ = bR
		goto aT
	}
	aK = 0
	ab = aK
	j = aK
	k = aK
aW:
	eK = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[241])))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bV == 0 {
		goto aX
	}
	eM = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, c, bU)
	a = m.M
	o = eM
aY:
	if o == 0 {
		goto aa
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bW + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eq
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	O = m.Env.PyObject_VectorcallMethod(m, eP, b+64, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto t
	}
	aM = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bZ = aM
a1:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if O == 0 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = ab
	if ac == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto v
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		l = O
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		l = O
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		l = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = O
	goto a
aS:
	Fn3994(m, N, 0)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(bO <= 1073741823) {
		r = 736
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	bQ = 736
	if bP == 0 {
		dW = bQ
		dX = N
		goto aC
	}
	r = bQ
	goto d
aV:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bS + 1
a2:
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bT {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bT + 1
a3:
	eJ = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	ab = y
	j = aL
	k = eJ
	goto aW
aX:
	eN = m.Env.PyObject_GetAttr(m, c, bU)
	a = m.M
	o = eN
	goto aY
aa:
	w = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	if w != 0 {
		goto a4
	}
	b8 = 0
	s = b8
	d = b8
w:
	cb = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[227])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[243])))
	eR = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eQ, aO, eR)
	a = m.M
	if P == 0 {
		goto a5
	}
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cc {
		f = P
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cc + 1
	f = P
ab:
	if d == f {
		ae = 1
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+84))
	if -1 < eW {
		goto y
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eX&64 == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eY)+84))
	if -1 < cf {
		goto ac
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if eZ&64 == 0 {
		goto ac
	}
	cg = 1
	if d == f {
		Q = cg
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aP == 0 {
		goto a6
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if 1 <= ch {
		goto a7
	}
	cl = 0
a8:
	ae = cl
x:
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ct {
		goto ad
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cu
	if cu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if w == 0 {
		goto ae
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if e8 == s {
		goto ae
	}
	e9 = m.Env.PyException_SetTraceback(m, w, s)
	a = m.M
ae:
	af = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = w
	if af == 0 {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cx {
		goto A
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cy
	if cy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if s == 0 {
		goto B
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto B
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	if ae == cB {
		goto a9
	}
	a0 = m.G1
	Fn3895(m, a0+30262, 738, a0+820)
	a = m.M
	Fn3896(m, i, b+120, b+116, b+124)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[239])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fa)+76))
	if cD == 0 {
		goto ba
	}
	fb = m.G11
	fc = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, c, cC, fb)
	a = m.M
	cE = fc
bb:
	if 0 <= cE {
		goto bc
	}
	p = 740
b:
	dN = *(*int32)(unsafe.Add(a, uint32(i)+92))
	at = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ab
	if at == 0 {
		goto C
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		goto C
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dP
	if dP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dQ {
		goto D
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	if dR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		q = p
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		q = p
		goto c
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dT
	if dT != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = p
	goto c
a0:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY
	goto a1
a4:
	C = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b9 + 1
bd:
	D = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		s = 0
		d = C
		goto w
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		s = D
		d = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ca + 1
	s = D
	d = C
	goto w
a5:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto af
	}
	eS = m.G15
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, cd, eT)
	a = m.M
	if eU != 0 {
		goto be
	}
	p = 739
	goto b
af:
	ce = Fn3919(m, aO)
	a = m.M
	if ce != 0 {
		f = ce
		goto ab
	}
	p = 739
	goto b
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
y:
	e7 = m.Env.PyErr_GivenExceptionMatches(m, d, f)
	a = m.M
	ae = e7
	goto x
ac:
	if cf&67108864 == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= aT {
		goto bf
	}
	aZ = 0
ag:
	ae = aZ
	goto x
f:
	cl = Q
	goto a8
a6:
	aS = d
bg:
	if aS == 0 {
		goto bh
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aS)+128))
	if ck != f {
		aS = ck
		goto bg
	}
	Q = cg
	goto f
a7:
	aQ = aP + 16
	aR = ch + -1
bi:
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cj = base.B2i32(ci == f)
	if ci == f {
		Q = cj
		goto f
	}
	if aR != 0 {
		aQ = aQ + 4
		aR = aR + -1
		goto bi
	}
	Q = cj
	goto f
bh:
	e0 = m.G18
	Q = base.B2i32(f == e0)
	goto f
bf:
	aU = f + 16
	cm = aT
bj:
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d == e1 {
		goto bk
	}
	cn = cm + -1
	if cn != 0 {
		aU = aU + 4
		cm = cn
		goto bj
	}
	aV = 0
bl:
	E = *(*int32)(unsafe.Add(a, uint32(f+16+aV<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+84))
	if -1 < e3 {
		goto g
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if e4&64 == 0 {
		goto g
	}
	ad = 1
	if d == E {
		R = ad
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aW == 0 {
		goto bm
	}
	co = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if co < 1 {
		goto g
	}
	aX = aW + 16
	cp = co
bn:
	e5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if e5 == E {
		R = ad
		goto h
	}
	cq = cp + -1
	if cq == 0 {
		goto g
	}
	aX = aX + 4
	cp = cq
	goto bn
bk:
	aZ = 1
	goto ag
h:
	aZ = R
	goto ag
bo:
	R = 0
	goto h
g:
	cs = aV + 1
	if cs != aT {
		aV = cs
		goto bl
	}
	goto bo
bm:
	aY = d
bp:
	if aY == 0 {
		goto bq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cr != E {
		aY = cr
		goto bp
	}
	R = ad
	goto h
bq:
	e6 = m.G18
	if E == e6 {
		R = ad
		goto h
	}
	goto g
a9:
	x = *(*int32)(unsafe.Add(a, uint32(i)+88))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x != 0 {
		goto br
	}
	cN = 0
	t = cN
	e = cN
E:
	cQ = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[227])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[244])))
	fi = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a2, fi)
	a = m.M
	if S == 0 {
		goto bs
	}
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		g = S
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cR + 1
	g = S
ah:
	if e == g {
		ak = 1
		goto F
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+84))
	if -1 < fn {
		goto G
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fo&64 == 0 {
		goto G
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fp)+84))
	if -1 < cU {
		goto ai
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fq&64 == 0 {
		goto ai
	}
	cV = 1
	if e == g {
		T = cV
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a3 == 0 {
		goto bt
	}
	cW = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cW {
		goto bu
	}
	c0 = 0
bv:
	ak = c0
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto aj
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aj:
	if x == 0 {
		goto ak
	}
	fz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if fz == t {
		goto ak
	}
	fA = m.Env.PyException_SetTraceback(m, x, t)
	a = m.M
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = x
	if al == 0 {
		goto H
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		goto H
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto I
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if t == 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < de {
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = df
	if df != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	if ak != 0 {
		goto bw
	}
	p = 738
	goto b
ba:
	fd = m.G11
	fe = m.Env.PyObject_SetAttr(m, c, cC, fd)
	a = m.M
	cE = fe
	goto bb
bc:
	cF = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto al
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if ff == F {
		goto al
	}
	fg = m.Env.PyException_SetTraceback(m, ah, F)
	a = m.M
al:
	ai = *(*int32)(unsafe.Add(a, uint32(cF)+88))
	*(*int32)(unsafe.Add(a, uint32(cF)+88)) = ah
	if ai == 0 {
		goto K
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto K
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if ag == 0 {
		goto L
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cI {
		goto L
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	if cJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	if F == 0 {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto M
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a1
	p = 741
	goto b
br:
	G = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cO + 1
bx:
	H = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H == 0 {
		t = 0
		e = G
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		t = H
		e = G
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cP + 1
	t = H
	e = G
	goto E
bs:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto am
	}
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cS, fk)
	a = m.M
	if fl != 0 {
		goto by
	}
	p = 742
	goto b
am:
	cT = Fn3919(m, a2)
	a = m.M
	if cT != 0 {
		g = cT
		goto ah
	}
	p = 742
	goto b
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
G:
	fy = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ak = fy
	goto F
ai:
	if cU&67108864 == 0 {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= a7 {
		goto bz
	}
	bd = 0
an:
	ak = bd
	goto F
i:
	c0 = T
	goto bv
bt:
	a6 = e
bA:
	if a6 == 0 {
		goto bB
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cZ != g {
		a6 = cZ
		goto bA
	}
	T = cV
	goto i
bu:
	a4 = a3 + 16
	a5 = cW + -1
bC:
	cX = *(*int32)(unsafe.Add(a, uint32(a4)))
	cY = base.B2i32(cX == g)
	if cX == g {
		T = cY
		goto i
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bC
	}
	T = cY
	goto i
bB:
	fr = m.G18
	T = base.B2i32(g == fr)
	goto i
bz:
	a8 = g + 16
	c1 = a7
bD:
	fs = *(*int32)(unsafe.Add(a, uint32(a8)))
	if e == fs {
		goto bE
	}
	c2 = c1 + -1
	if c2 != 0 {
		a8 = a8 + 4
		c1 = c2
		goto bD
	}
	a9 = 0
bF:
	I = *(*int32)(unsafe.Add(a, uint32(g+16+a9<<2)))
	ft = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if -1 < fu {
		goto j
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if fv&64 == 0 {
		goto j
	}
	aj = 1
	if e == I {
		U = aj
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if ba == 0 {
		goto bG
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if c3 < 1 {
		goto j
	}
	bb = ba + 16
	c4 = c3
bH:
	fw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fw == I {
		U = aj
		goto k
	}
	c5 = c4 + -1
	if c5 == 0 {
		goto j
	}
	bb = bb + 4
	c4 = c5
	goto bH
bE:
	bd = 1
	goto an
k:
	bd = U
	goto an
bI:
	U = 0
	goto k
j:
	c7 = a9 + 1
	if c7 != a7 {
		a9 = c7
		goto bF
	}
	goto bI
bG:
	bc = e
bJ:
	if bc == 0 {
		goto bK
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bc)+128))
	if c6 != I {
		bc = c6
		goto bJ
	}
	U = aj
	goto k
bK:
	fx = m.G18
	if I == fx {
		U = aj
		goto k
	}
	goto j
bw:
	dg = m.G1
	Fn3895(m, dg+30262, 738, dg+820)
	a = m.M
	Fn3896(m, i, b+120, b+116, b+124)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dh + 1
bL:
	fB = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[245])))
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if dj == 0 {
		goto bM
	}
	fD = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, h, di)
	a = m.M
	u = fD
bN:
	am = 743
	if u != 0 {
		goto bO
	}
	dJ = am
	dK = 0
bP:
	ap = dJ
	aq = dK
	ar = 0
N:
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	Fn3881(m, aq)
	a = m.M
	Fn3881(m, ar)
	a = m.M
	Fn4008(m, as, b+100, b+96, b+92)
	a = m.M
	Fn3896(m, as, b+112, b+108, b+104)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto ao
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3897(m, as, fT, fU, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3972(m, as, fW, fX, fY)
	a = m.M
	p = ap
	goto b
bM:
	fE = m.Env.PyObject_GetAttr(m, h, di)
	a = m.M
	u = fE
	goto bN
bO:
	dk = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[227])))
	bf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[246])))
	fG = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bf, fG)
	a = m.M
	if V == 0 {
		goto bQ
	}
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dl {
		z = V
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dl + 1
	z = V
ap:
	do = m.Env.PySequence_Contains(m, z, u)
	a = m.M
	if do < 0 {
		ap = am
		aq = z
		ar = u
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dp {
		goto aq
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dq
	if dq != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	if do != 1 {
		goto bR
	}
	fK = m.G5
	dt = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < dt {
		goto bS
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = dt + 1
bS:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	du = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
at:
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto O
	}
	bi = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		dA = bi
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz
bT:
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dC = *(*int32)(unsafe.Add(a, uint32(i)+92))
	an = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ab
	if an == 0 {
		goto P
	}
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	if j == 0 {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	fM = m.G5
	if k == 0 {
		l = fM
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	fN = m.G5
	if 1073741823 < dH {
		l = fN
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	fO = m.G5
	if dI != 0 {
		l = fO
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	fP = m.G5
	l = fP
	goto a
bQ:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto au
	}
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, dm, fI)
	a = m.M
	if fJ != 0 {
		goto bU
	}
	ap = am
	aq = 0
	ar = u
	goto N
au:
	dn = Fn3919(m, bf)
	a = m.M
	if dn != 0 {
		z = dn
		goto ap
	}
	ap = am
	aq = 0
	ar = u
	goto N
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bR:
	fQ = m.Env.PyThreadState_Get(m)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3972(m, fQ, fR, h, fS)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	dJ = 745
	dK = ao
	goto bP
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dJ, b, av, dK, aw, ax, a4, ay, a5, az, a6, aA, a7, dL, dM, a8 int32
	var dN, a9, dO, ba, aa, bb, dP, bc, dQ, bd, ab, dR, aB, dS, aC, ac int32
	var be, bf, ad, bg, aD, aE, aF, bh, aG, bi, dT, bj, dU, bk, aH, dV int32
	var bl, dW, bm, K, dX, bn, bo, dY, dZ, d0, v, G, bp, o, bq, d1 int32
	var d2, L, d3, aI, br, d4, d5, bs, d6, d7, bt, d8, bu, d9, d, bv int32
	var ea, eb, bw, bx, by, ae, ec, bz, aJ, e, aK, af, f, p, ed, ee int32
	var bA, ef, aL, bB, aM, bC, bD, aN, aO, bE, bF, eg, eh, ei, bG, bH int32
	var ej, bI, ek, bJ, el, em, bK, l, bL, en, eo, bM, bN, bO, bP, bQ int32
	var ag, ep, bR, aP, n, ah, q, w, eq, er, bS, es, aQ, bT, aR, bU int32
	var bV, aS, aT, bW, bX, et, eu, ev, bY, bZ, b0, b1, ew, b2, ex, b3 int32
	var ey, ez, b4, b5, aU, b6, b7, eA, eB, b8, eC, eD, u, b9, eE, ca int32
	var eF, cb, eG, eH, cc, cd, ce, cf, eI, cg, eJ, ch, eK, eL, ci, cj int32
	var ck, cl, cm, r, aV, cn, co, cp, cq, eM, eN, z, cr, cs, eO, aW int32
	var eP, eQ, ct, cu, N, O, aX, cv, cw, P, Q, R, aY, aZ, a0, c int32
	var A, cx, cy, eR, eS, cz, cA, cB, eT, eU, eV, eW, eX, cC, B, eY int32
	var eZ, H, cD, cE, e0, e1, cF, cG, cH, cI, e2, e3, I, S, cJ, cK int32
	var ai, e4, e5, cL, cM, cN, cO, e6, e7, s, cP, cQ, a1, T, e8, e9 int32
	var fa, fb, cR, cS, cT, cU, fc, cV, fd, fe, ff, a2, fg, U, a3, cW int32
	var cX, fh, cY, fi, fj, fk, fl, fm, cZ, fn, c0, fo, V, c1, fp, c2 int32
	var aj, fq, fr, c3, c4, fs, ft, t, c5, c6, C, fu, fv, fw, fx, c7 int32
	var c8, c9, da, fy, fz, J, W, db, dc, ak, fA, fB, dd, de, x, y int32
	var g, j, i, h, k, df, dg, dh, di, dj, dk, D, E, F, dl, al int32
	var X, Y, dm, dn, do, dp, am, dq, dr, an, ds, dt, ao, du, dv, ap int32
	var dw, dx, dy, aq, fC, fD, fE, ar, dz, dA, as, dB, dC, at, dD, dE int32
	var au, dF, dG, dH, Z int32
	var dI, fF, fG int64
	_, _, _, _ = dX, d0, eX, fE
	dJ = m.G0
	b = dJ - 128
	m.G0 = b
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dI
	av = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	fF = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fG
	if l3 == 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto m
	}
	if aw == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 18628
	dX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto al
	}
	bn = K + 4318
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 2 {
		goto an
	}
	bo = 4
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, K+88888, b)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if au == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	dH = m.G1
	Fn6182(m, dH+66857, 14, dH+698)
	a = m.M
	Z = 0
g:
	m.G0 = b + 128
	return Z
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dz {
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dA
	if dA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 18628
	fC = m.G13
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aq+88888, b+48)
	a = m.M
	goto m
e:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bq + 1
ap:
	d1 = m.G5
	if v != d1 {
		d = v
		goto h
	}
	d2 = m.G5
	L = m.Env.PyList_New(m, int32(1))
	a = m.M
	if L != 0 {
		goto aq
	}
	D = d2
	E = 0
	F = 21
c:
	dl = m.G1
	Fn6182(m, dl+66857, F, dl+698)
	a = m.M
	al = D
	X = 0
	Y = E
ar:
	if Y == 0 {
		goto q
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto q
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dp
	if dp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
H:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dq {
		goto r
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dr
	if dr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < du {
		goto t
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dv
	if dv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		Z = X
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dw {
		Z = X
		goto g
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dx
	if dx != 0 {
		Z = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Z = X
	goto g
B:
	aC = 0
	switch l2 + -2 {
	case 0:
		aD = aC
		aE = aC
		goto I
	case 1:
		bf = aC
		goto J
	case 2:
		goto as
	default:
		goto ak
	}
C:
	dL = m.G1
	dM = Fn6271(m, l3, l1+l2<<2, b+80, b+112, l2, aw, dL+68419)
	a = m.M
	if dM < 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a8 != 0 {
		aa = a8
		goto at
	}
	dN = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < a9 {
		goto au
	}
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(dO))) = a9 + 1
au:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	aa = ba
at:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bb != 0 {
		ab = bb
		goto av
	}
	dP = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bc {
		goto aw
	}
	dQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bc + 1
aw:
	bd = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	ab = bd
av:
	if 1 < uint32(l2) {
		v = aa
		G = ab
		goto e
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if dR == 0 {
		dy = l2
		goto G
	}
	aB = l2 + 1
	if aB == 2 {
		v = aa
		G = ab
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b+112+aB<<2)))
	if dS == 0 {
		dy = aB
		goto G
	}
	v = aa
	G = ab
	goto e
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a7 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	goto C
E:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	goto D
F:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	goto E
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	goto F
I:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bh + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	if aD != 0 {
		aH = aD
		goto aD
	}
	dT = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < bj {
		goto aE
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = bj + 1
aE:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	aH = bk
aD:
	if aE != 0 {
		v = aH
		G = aE
		goto e
	}
	dV = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < bl {
		goto aF
	}
	dW = m.G11
	*(*int32)(unsafe.Add(a, uint32(dW))) = bl + 1
aF:
	bm = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	v = aH
	G = bm
	goto e
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bg {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bg + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	aD = ad
	aE = bf
	goto I
as:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < be {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = be + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	bf = ac
	goto J
al:
	bn = K + 5029
	goto am
an:
	bo = 2
	goto ao
h:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = m.G20
	if bv == ea {
		goto aI
	}
	eb = m.G21
	if bv != eb {
		goto aJ
	}
aI:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		e = d
		aK = bw
		af = bw
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
	by = 0
	e = d
	aK = by
	af = by
K:
	f = 0
	p = aK
d:
	if af != 0 {
		goto aK
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ed != ee {
		goto aL
	}
	if bA <= p {
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ef+p<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bB < 1073741824 {
		bD = bB
		aN = aL
		goto L
	}
	aO = aL
M:
	c = aO
	A = p + 1
aM:
	if f == 0 {
		goto u
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cx {
		goto u
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cy
	if cy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[250])))
	if eS == 0 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+56))
	if cA == 0 {
		goto aN
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB != 0 {
		goto aO
	}
aN:
	eT = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eT
	eU = m.G1
	eV = m.G13
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, eU+52105, b+32)
	a = m.M
	cC = 0
	g = cC
	j = c
	i = e
	h = cC
	k = 24
a:
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		goto O
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if h == 0 {
		goto v
	}
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto v
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto w
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	if dk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	D = d
	E = j
	F = k
	goto c
aq:
	d3 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[251])))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		bs = aI
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[251])))
	bs = d5
aP:
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bs
	d7 = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bt {
		d = L
		goto h
	}
	d8 = m.G5
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = bu
	if bu != 0 {
		d = L
		goto h
	}
	d9 = m.G5
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	d = L
	goto h
aJ:
	ae = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ae == 0 {
		D = d
		E = 0
		F = 23
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ec)+112))
	if bz != 0 {
		e = ae
		aK = -1
		af = bz
		goto K
	}
	aJ = 0
	g = aJ
	j = aJ
	i = ae
	h = aJ
	k = 23
	goto a
b:
	g = 0
	j = c
	i = e
	h = x
	k = y
	goto a
aQ:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[252])))
	J = Fn6272(m, fz)
	a = m.M
	if J == 0 {
		x = T
		y = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	W = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if W == 0 {
		g = J
		j = c
		i = e
		h = T
		k = C
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < db {
		goto P
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dc
	if dc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	ak = 0
	fA = m.G50
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	Fn6214(m, fB, W, ak)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dd {
		x = ak
		y = C
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = de
	if de != 0 {
		x = ak
		y = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	g = 0
	j = c
	i = e
	h = ak
	k = C
	goto a
x:
	g = 0
	j = f
	i = aY
	h = aZ
	k = a0
	goto a
i:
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
	ej = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[253])))
	ek = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ek)+76))
	if bJ == 0 {
		goto aR
	}
	el = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, o, bI, bp)
	a = m.M
	bK = el
aS:
	if 0 <= bK {
		goto aT
	}
	D = d
	E = f
	F = 27
	goto c
aK:
	bE = m.T0[af].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bE != 0 {
		c = bE
		A = p
		goto aM
	}
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto i
	}
	eg = m.G37
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = Fn6215(m, bF, eh)
	a = m.M
	if ei != 0 {
		goto aU
	}
	aY = e
	aZ = 0
	a0 = 23
	goto x
L:
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
	aO = aN
	goto M
aL:
	if bA <= p {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+16+p<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bC {
		aO = aM
		goto M
	}
	bD = bC
	aN = aM
	goto L
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aR:
	em = m.Env.PyObject_SetAttr(m, o, bI, bp)
	a = m.M
	bK = em
	goto aS
aT:
	l = m.Env.PyList_New(m, int32(0))
	a = m.M
	if l == 0 {
		D = d
		E = f
		F = 28
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = m.G20
	if bL == en {
		goto aV
	}
	eo = m.G21
	if bL != eo {
		goto aW
	}
aV:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		aP = bM
		n = d
		ah = bM
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
	bO = 0
	aP = bO
	n = d
	ah = bO
R:
	q = 0
	w = aP
S:
	if ah != 0 {
		goto aX
	}
	eq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	er = m.G20
	bS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eq != er {
		goto aY
	}
	if bS <= w {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(es+w<<2)))
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bT < 1073741824 {
		bV = bT
		aS = aQ
		goto T
	}
	aT = aQ
U:
	r = aT
	aV = w + 1
aZ:
	if q == 0 {
		goto y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cp + 1
a0:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	z = m.Env.PyObject_VectorcallMethod(m, eN, b+80, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if z != 0 {
		goto a1
	}
	N = 0
	O = r
W:
	aX = 28
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		P = N
		Q = n
		R = aX
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		P = N
		Q = n
		R = aX
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = N
	Q = n
	R = aX
k:
	g = P
	j = f
	i = l
	h = Q
	k = R
	goto a
aW:
	bP = 28
	bQ = 0
	ag = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if ag == 0 {
		g = bQ
		j = f
		i = l
		h = 0
		k = bP
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ep)+112))
	if bR == 0 {
		P = bQ
		Q = ag
		R = bP
		goto k
	}
	aP = -1
	n = ag
	ah = bR
	goto R
a2:
	N = z
	O = r
	goto W
a3:
	P = aU
	Q = n
	R = 28
	goto k
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[251])))
	b8 = m.Env.PySequence_Contains(m, d, eB)
	a = m.M
	if 0 <= b8 {
		goto a5
	}
	D = d
	E = f
	F = 29
	goto c
a6:
	aU = 0
	if q == aU {
		goto a3
	}
	N = aU
	O = q
	goto W
j:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if q == 0 {
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto z
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	ew = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[255])))
	ex = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ex)+76))
	if b3 == 0 {
		goto a7
	}
	ey = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, o, b2, l)
	a = m.M
	b4 = ey
a8:
	b5 = 0
	if b5 <= b4 {
		goto a4
	}
	aY = l
	aZ = b5
	a0 = 28
	goto x
aX:
	bW = m.T0[ah].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bW != 0 {
		r = bW
		aV = w
		goto aZ
	}
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto j
	}
	et = m.G37
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = Fn6215(m, bX, eu)
	a = m.M
	if ev == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bV + 1
	aT = aS
	goto U
aY:
	if bS <= w {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n+16+w<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bU {
		aT = aR
		goto U
	}
	bV = bU
	aS = aR
	goto T
a7:
	ez = m.Env.PyObject_SetAttr(m, o, b2, l)
	a = m.M
	b4 = ez
	goto a8
a5:
	eC = m.G12
	eD = m.G11
	if b8 == 1 {
		goto a9
	}
	u = eC
ba:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b9 + 1
bb:
	eE = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[256])))
	eF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(eF)+76))
	if cb == 0 {
		goto bc
	}
	eG = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, o, ca, u)
	a = m.M
	cc = eG
bd:
	cd = 0
	if cd <= cc {
		goto be
	}
	aY = u
	aZ = cd
	a0 = 29
	goto x
a9:
	u = eD
	goto ba
bc:
	eH = m.Env.PyObject_SetAttr(m, o, ca, u)
	a = m.M
	cc = eH
	goto bd
be:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	eI = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[257])))
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eJ)+76))
	if ch == 0 {
		goto bf
	}
	eK = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, o, cg, G)
	a = m.M
	ci = eK
bg:
	if 0 <= ci {
		goto bh
	}
	D = d
	E = f
	F = 30
	goto c
bf:
	eL = m.Env.PyObject_SetAttr(m, o, cg, G)
	a = m.M
	ci = eL
	goto bg
bh:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		cm = cj
		goto bi
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	cm = cl
bi:
	al = d
	X = cm
	Y = f
	goto ar
a1:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if !(eO <= aW) {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = aW + 1
		eP = *(*int32)(unsafe.Add(a, uint32(l)+12))
		*(*int32)(unsafe.Add(a, uint32(eP+aW<<2))) = z
		q = r
		w = aV
		goto S
	}
	eQ = m.Env.PyList_Append(m, l, z)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	if eQ == 0 {
		q = r
		w = aV
		goto S
	}
	goto a2
N:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bj:
	cO = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, e7, b+80, int32(-2147483646), int32(0))
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto ab
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	a1 = 25
	T = 0
	if s == T {
		x = T
		y = a1
		goto b
	}
	e8 = m.G11
	if s == e8 {
		goto ac
	}
	e9 = m.G12
	if s == e9 {
		goto ac
	}
	fa = m.G5
	if s != fa {
		goto bk
	}
ac:
	fb = m.G11
	cS = base.B2i32(s == fb)
bl:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto ad
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	if cS == 0 {
		f = c
		p = A
		goto d
	}
	fc = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[251])))
	if c == cV {
		f = c
		p = A
		goto d
	}
	fd = m.G5
	if c != fd {
		goto bm
	}
	aj = 1
A:
	fq = m.G1
	if aj == 0 {
		f = c
		p = A
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[250])))
	if fr == 0 {
		f = c
		p = A
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bn:
	c4 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	t = m.Env.PyObject_VectorcallMethod(m, ft, b+80, int32(-2147483646), int32(0))
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	C = 26
	if t == 0 {
		x = T
		y = C
		goto b
	}
	fu = m.G11
	if t == fu {
		goto af
	}
	fv = m.G12
	if t == fv {
		goto af
	}
	fw = m.G5
	if t != fw {
		goto bo
	}
af:
	fx = m.G11
	c8 = base.B2i32(t == fx)
bp:
	c9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c9 {
		goto ag
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = da
	if da != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ag:
	if c8 != 0 {
		f = c
		p = A
		goto d
	}
	goto aQ
aO:
	B = 24
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[260])))
	H = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, eZ)
	a = m.M
	if H == 0 {
		cD = 0
		g = cD
		j = c
		i = e
		h = cD
		k = B
		goto a
	}
	cE = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[251])))
	cF = m.Env.PySequence_Contains(m, H, e1)
	a = m.M
	if cF < cE {
		g = cE
		j = c
		i = e
		h = H
		k = B
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ah:
	if cF == 0 {
		goto N
	}
	cI = 0
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[252])))
	I = Fn6272(m, e3)
	a = m.M
	if I == 0 {
		g = cI
		j = c
		i = e
		h = 0
		k = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	S = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if S == 0 {
		g = cI
		j = c
		i = e
		h = I
		k = B
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		goto ai
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	ai = 0
	e4 = m.G50
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	Fn6214(m, e5, S, ai)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		x = ai
		y = B
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		x = ai
		y = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = ai
	y = B
	goto b
bk:
	cR = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= cR {
		cS = cR
		goto bl
	}
	g = s
	j = c
	i = e
	h = 0
	k = a1
	goto a
bm:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = m.G10
	if fe != ff {
		goto bq
	}
	a2 = 1
	fg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fg != a2 {
		aj = a2
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = U & 32
	cW = int32(uint32(U)>>2) & 7
	if cW == 1 {
		goto br
	}
	if cW != 2 {
		goto bs
	}
	if a3 == 0 {
		goto bt
	}
	if U&64 != 0 {
		goto bu
	}
	cX = 28
bv:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+cX))))
	V = fh
l:
	if V == 42 {
		f = c
		p = A
		goto d
	}
	aj = a2
	goto A
bq:
	c1 = 0
	fp = m.Env.PyObject_RichCompare(m, c, cV, int32(3))
	a = m.M
	c2 = Fn6273(m, fp)
	a = m.M
	if c1 <= c2 {
		aj = c2
		goto A
	}
	g = c1
	j = c
	i = e
	h = 0
	k = a1
	goto a
bs:
	if a3 == 0 {
		goto bw
	}
	if U&64 != 0 {
		goto bx
	}
	cZ = 28
by:
	c0 = c + cZ
bz:
	fo = *(*int32)(unsafe.Add(a, uint32(c0)))
	V = fo
	goto l
bt:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	V = fm
	goto l
br:
	if a3 == 0 {
		goto bA
	}
	if U&64 != 0 {
		goto bB
	}
	cY = 28
bC:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c+cY))))
	V = fi
	goto l
bu:
	cX = 20
	goto bv
bA:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	V = fk
	goto l
bB:
	cY = 20
	goto bC
bw:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c0 = fn
	goto bz
bx:
	cZ = 20
	goto by
bo:
	c7 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= c7 {
		c8 = c7
		goto bp
	}
	g = t
	j = c
	i = e
	h = 0
	k = C
	goto a
}
func Fn7136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, dt, c, e, du, dv, aU, dw, dx, dy, dz, aV, at, dA, aW, dB int32
	var dC, g, aX, dD, au, dE, J, aY, aZ, dF, dG, dH, a0, h, dI, a1 int32
	var dJ, a2, dK, dL, v, a3, a4, a5, a6, a7, a8, a9, ba, bb, i, bc int32
	var bd, dM, dN, K, be, bf, bg, bh, bi, bj, dO, al, bk, bl, bm, x int32
	var bn, dP, dQ, bo, dR, dS, dT, j, dU, L, dV, dW, av, dX, dY, dZ int32
	var d0, d1, bp, d2, bq, d3, d4, f, br, d5, aw, d6, N, bs, bt, d7 int32
	var d8, d9, bu, bv, k, ea, bw, eb, bx, ec, ed, w, by, bz, bA, bB int32
	var bC, bD, bE, bF, y, bG, bH, ee, ef, O, bI, bJ, bK, bL, bM, bN int32
	var eg, am, bO, bP, z, bQ, eh, ei, bR, ej, ek, el, A, bS, em, d int32
	var en, P, eo, ep, ax, eq, er, es, et, Q, eu, ev, s, ew, ex, ay int32
	var az, bT, bU, bV, bW, R, bX, aA, bY, ey, ez, S, bZ, b0, b1, b2 int32
	var b3, l, eA, eB, eC, eD, eE, aB, b4, b5, b6, eF, T, eG, eH, aC int32
	var eI, eJ, eK, eL, n, eM, eN, eO, eP, eQ, aD, b7, b8, U, b9, ca int32
	var eR, cb, eS, an, eT, eU, eV, cc, B, eW, eX, V, cd, ce, eY, eZ int32
	var W, cf, cg, ao, ch, ci, cj, ck, cl, cm, e0, X, e1, C, e2, aE int32
	var e3, e4, e5, e6, cn, o, e7, e8, e9, fa, fb, aF, co, cp, cq, cr int32
	var fc, aG, fd, Y, cs, ct, fe, ff, fg, cu, p, fh, cv, fi, cw, fj int32
	var fk, t, cx, cy, fl, cz, aH, fm, cA, fn, fo, cB, cC, cD, cE, ap int32
	var aI, cF, fp, cG, cH, cI, cJ, q, fq, fr, fs, ft, fu, aJ, cK, cL int32
	var cM, fv, cN, fw, aq, fx, fy, fz, cO, D, fA, fB, Z, cP, cQ, cR int32
	var fC, fD, aa, cS, cT, ar, cU, cV, cW, cX, fE, aK, fF, ab, cY, cZ int32
	var fG, fH, fI, c0, r, fJ, c1, fK, c2, fL, fM, u, c3, c4, fN, c5 int32
	var aL, fO, c6, fP, fQ, c7, c8, c9, aM, da, fR, db, aN, aO, dc, dd int32
	var de, df, dg, dh, di, as, aP, aQ, aR, aS, dj, dk, ac, ad, ae, af int32
	var dl, dm, ag, ah, ai, E, F, G, dn, do, aj, ak, H, I, dp, dq int32
	var b, fS, dr, fT, ds int32
	aT = 0
	dt = m.G0
	c = dt - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	du = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch du {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
		ds = aT
	}
as:
	m.G0 = c + 16
	return ds
q:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = fT
	goto as
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6947(m, l0)
	a = m.M
	goto q
a:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fS == 0 {
		goto b
	}
	Fn7141(m, 0)
	a = m.M
	dr = m.G1
	Fn6933(m, dr+41553, b, dr+944)
	a = m.M
	goto b
c:
	dp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dp {
		b = H
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	if dq != 0 {
		b = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = H
	goto a
d:
	if ak == 0 {
		b = aj
		goto a
	}
	H = aj
	I = ak
	goto c
e:
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		aj = F
		ak = G
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		aj = F
		ak = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aj = F
	ak = G
	goto d
f:
	if ag == 0 {
		aj = ah
		ak = ai
		goto d
	}
	E = ag
	F = ah
	G = ai
	goto e
r:
	dl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dl {
		ag = ac
		ah = ad
		ai = af
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dm
	if dm != 0 {
		ag = ac
		ah = ad
		ai = af
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ag = ac
	ah = ad
	ai = af
	goto f
z:
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto A
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	if aR == 0 {
		ag = aP
		ah = aQ
		ai = aS
		goto f
	}
	ac = aP
	ad = aQ
	ae = aR
	af = aS
	goto r
B:
	as = df
	aP = dg
	aQ = dh
	aR = di
	aS = 0
	goto z
C:
	df = dc
	dg = 0
	dh = dd
	di = de
	goto B
s:
	dc = aN
	dd = aO
	de = 0
	goto C
D:
	aN = g
	aO = 45
	goto s
g:
	cX = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[262])))
	aK = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[263])))
	fF = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fE, aK, fF)
	a = m.M
	if ab == 0 {
		goto at
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cY {
		r = ab
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY + 1
	r = ab
E:
	fJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[265])))
	fK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if c2 == 0 {
		goto au
	}
	fL = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, r, c1)
	a = m.M
	u = fL
av:
	if u != 0 {
		goto aw
	}
	E = r
	F = 50
	G = 0
	goto e
F:
	if cM == 0 {
		goto g
	}
	fv = m.G1
	cN = 49
	fw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = m.Env.PyObject_Repr(m, fw)
	a = m.M
	if aq == 0 {
		b = cN
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[266])))
	fy = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fz = m.G10
	if fy == fz {
		D = aq
		goto ax
	}
	cO = Fn7140(m, aq, fx)
	a = m.M
	if cO == 0 {
		b = cN
		goto a
	}
	D = cO
ax:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[267])))
	Z = m.Env.PyUnicode_Concat(m, fB, D)
	a = m.M
	if Z != 0 {
		goto ay
	}
	cP = 0
	ac = cP
	ad = 49
	ae = D
	af = cP
	goto r
h:
	cJ = 48
	q = m.Env.PyObject_RichCompare(m, j, L, int32(3))
	a = m.M
	if q == 0 {
		b = cJ
		goto a
	}
	fq = m.G11
	if q == fq {
		goto G
	}
	fr = m.G12
	if q == fr {
		goto G
	}
	fs = m.G5
	if q != fs {
		goto az
	}
G:
	ft = m.G11
	aJ = base.B2i32(q == ft)
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto H
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if aJ < 0 {
		b = cJ
		goto a
	}
	cM = aJ
	goto F
i:
	e0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[268])))
	e1 = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != e1 {
		goto aB
	}
	e2 = m.G5
	if C != e2 {
		goto j
	}
t:
	cr = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[262])))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[263])))
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fc, aG, fd)
	a = m.M
	if Y == 0 {
		goto aC
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cs {
		p = Y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs + 1
	p = Y
I:
	fh = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[269])))
	fi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cw == 0 {
		goto aD
	}
	fj = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, p, cv)
	a = m.M
	t = fj
aE:
	if t != 0 {
		goto aF
	}
	aN = p
	aO = 60
	goto s
k:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto i
l:
	ck = 55
	if d == 0 {
		b = ck
		goto a
	}
	aN = d
	aO = ck
	goto s
J:
	if b6 == 0 {
		goto k
	}
	eF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[268])))
	eG = m.G5
	if T != eG {
		goto aG
	}
	eH = m.G5
	if d != eH {
		goto m
	}
	U = 0
n:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if U == 0 {
		goto i
	}
	eR = m.G1
	cb = 57
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = m.Env.PyObject_Repr(m, eS)
	a = m.M
	if an == 0 {
		b = cb
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[266])))
	eU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	eV = m.G10
	if eU == eV {
		B = an
		goto aH
	}
	cc = Fn7140(m, an, eT)
	a = m.M
	if cc == 0 {
		b = cb
		goto a
	}
	B = cc
aH:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[270])))
	V = m.Env.PyUnicode_Concat(m, eX, B)
	a = m.M
	if V != 0 {
		goto aI
	}
	E = B
	F = 57
	G = 0
	goto e
o:
	l = m.Env.PyObject_RichCompare(m, d, P, int32(3))
	a = m.M
	if l == 0 {
		goto l
	}
	eA = m.G11
	if l == eA {
		goto L
	}
	eB = m.G12
	if l == eB {
		goto L
	}
	eC = m.G5
	if l != eC {
		goto aJ
	}
L:
	eD = m.G11
	aB = base.B2i32(l == eD)
aK:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto M
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	if aB < 0 {
		goto l
	}
	b6 = aB
	goto J
aL:
	Q = 63
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[271])))
	s = Fn6925(m, ev)
	a = m.M
	if s == 0 {
		b = Q
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ex = m.G28
	if ew == ex {
		goto aM
	}
	R = s
	bX = c + 8
	aA = 0
	bY = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ez
	S = Fn6937(m, R, bX, bY)
	a = m.M
	Fn6901(m, aA)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto N
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	if S == 0 {
		b = Q
		goto a
	}
	b1 = 0
	Fn6970(m, S, b1, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		b = Q
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	b = Q
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	bQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = m.G9
	ei = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[273])))
	if bQ == eh {
		goto aO
	}
	ej = m.G22
	if bQ != ej {
		goto aP
	}
aO:
	ek = Fn7133(m, z, bR)
	a = m.M
	A = ek
aQ:
	if A != 0 {
		goto aR
	}
	b = 54
	goto a
v:
	ea = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[265])))
	eb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bx == 0 {
		goto aS
	}
	ec = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, k, bw)
	a = m.M
	w = ec
aT:
	if w != 0 {
		goto aU
	}
	E = k
	F = 52
	G = f
	goto e
ar:
	if l2 != 0 {
		goto aV
	}
	b = 53
	goto a
aW:
	d1 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[261])))
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d2)+72))
	if bq == 0 {
		goto aX
	}
	d3 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, i, bp)
	a = m.M
	f = d3
aY:
	if f != 0 {
		goto aZ
	}
	b = 52
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	bn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dP = m.G9
	dQ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[273])))
	if bn == dP {
		goto a0
	}
	dR = m.G22
	if bn != dR {
		goto a1
	}
a0:
	dS = Fn7133(m, x, bo)
	a = m.M
	j = dS
a2:
	if j != 0 {
		goto a3
	}
	b = 47
	goto a
aq:
	if l2 != 0 {
		goto a4
	}
	b = 46
	goto a
ap:
	dv = m.G5
	if l2 == dv {
		goto a5
	}
	aU = 41
	if l2 == 0 {
		b = aU
		goto a
	}
	dw = m.G1
	dx = m.G13
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+48817)
	a = m.M
	b = aU
	goto a
a5:
	dz = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[261])))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if aW == 0 {
		goto a6
	}
	dB = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, at, aV)
	a = m.M
	g = dB
a7:
	if g != 0 {
		goto a8
	}
	b = 45
	goto a
a6:
	dC = m.Env.PyObject_GetAttr(m, at, aV)
	a = m.M
	g = dC
	goto a7
a8:
	aX = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[262])))
	au = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[263])))
	dE = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dD, au, dE)
	a = m.M
	if J == 0 {
		goto a9
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		h = J
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aY + 1
	h = J
O:
	dI = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[264])))
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if a2 == 0 {
		goto ba
	}
	dK = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, h, a1)
	a = m.M
	v = dK
bb:
	a3 = 45
	if v == 0 {
		dc = g
		dd = a3
		de = h
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	a6 = 0
	a7 = Fn7138(m, g, v)
	a = m.M
	if a7 < a6 {
		df = g
		dg = v
		dh = a3
		di = a6
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto Q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto R
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a7 == 0 {
		goto aW
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
bc:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bd
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	K = m.Env.PyObject_VectorcallMethod(m, dN, c+4, int32(-2147483647), bd)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto S
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	bg = 46
	if K == 0 {
		b = bg
		goto a
	}
	bh = Fn7139(m, l0, K, c+12)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if bh == 1 {
		goto bd
	}
	if bh != 0 {
		b = bg
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	x = dO
	goto w
a9:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto be
	}
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aZ, dG)
	a = m.M
	if dH == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	a0 = Fn6936(m, au)
	a = m.M
	if a0 == 0 {
		goto D
	}
	h = a0
	goto O
ba:
	dL = m.Env.PyObject_GetAttr(m, h, a1)
	a = m.M
	v = dL
	goto bb
bd:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
a4:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bm {
		x = l2
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm + 1
	x = l2
	goto w
a1:
	dT = m.Env.PyObject_GetItem(m, x, bo)
	a = m.M
	j = dT
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	dU = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[275])))
	dV = m.G5
	if L != dV {
		goto bf
	}
	dW = m.G5
	if j != dW {
		goto h
	}
	goto g
bf:
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = m.G27
	if av == dX {
		goto h
	}
	dY = m.G26
	if av != dY {
		goto bg
	}
	if j == L {
		goto g
	}
	goto h
bg:
	dZ = m.G10
	if av != dZ {
		goto h
	}
	if j == L {
		goto g
	}
	d0 = m.Env.PyUnicode_Equal(m, j, L)
	a = m.M
	cM = base.B2i32(d0 == 0)
	goto F
aX:
	d4 = m.Env.PyObject_GetAttr(m, i, bp)
	a = m.M
	f = d4
	goto aY
aZ:
	br = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[262])))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[263])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aw, d6)
	a = m.M
	if N == 0 {
		goto bh
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		k = N
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bs + 1
	k = N
	goto v
bh:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto U
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bt, d8)
	a = m.M
	if d9 != 0 {
		goto bi
	}
	H = 52
	I = f
	goto c
U:
	bu = Fn6936(m, aw)
	a = m.M
	if bu != 0 {
		k = bu
		goto v
	}
	H = 52
	I = f
	goto c
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aV:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bv {
		z = l2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv + 1
	z = l2
	goto u
aS:
	ed = m.Env.PyObject_GetAttr(m, k, bw)
	a = m.M
	w = ed
	goto aT
aU:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto V
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	bA = 0
	bB = Fn7138(m, f, w)
	a = m.M
	if !(bA <= bB) {
		as = w
		aP = 0
		aQ = 52
		aR = bA
		aS = f
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto X
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if bB == 0 {
		goto aL
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bG + 1
bj:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	O = m.Env.PyObject_VectorcallMethod(m, ef, c+4, int32(-2147483647), bH)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto Y
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	bK = 53
	if O == 0 {
		b = bK
		goto a
	}
	bL = Fn7139(m, l0, O, c+12)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	if bL == 1 {
		goto bk
	}
	if bL != 0 {
		b = bK
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = eg
	goto u
bk:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto q
aP:
	el = m.Env.PyObject_GetItem(m, z, bR)
	a = m.M
	A = el
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		d = A
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bS + 1
	em = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = em
bl:
	en = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[276])))
	eo = m.G5
	if P != eo {
		goto bm
	}
	ep = m.G5
	if d != ep {
		goto o
	}
	goto k
bm:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = m.G27
	if ax == eq {
		goto o
	}
	er = m.G26
	if ax != er {
		goto bn
	}
	if d == P {
		goto k
	}
	goto o
bn:
	es = m.G10
	if ax != es {
		goto o
	}
	if d == P {
		goto k
	}
	et = m.Env.PyUnicode_Equal(m, d, P)
	a = m.M
	b6 = base.B2i32(et == 0)
	goto J
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
bo:
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bU {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + 1
bp:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto aa
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	R = ay
	bX = c + 4
	aA = az
	bY = 2
	goto aN
aJ:
	eE = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aB = eE
	goto aK
m:
	n = m.Env.PyObject_RichCompare(m, d, T, int32(3))
	a = m.M
	if n == 0 {
		goto l
	}
	eM = m.G11
	if n == eM {
		goto ab
	}
	eN = m.G12
	if n == eN {
		goto ab
	}
	eO = m.G5
	if n != eO {
		goto bq
	}
ab:
	eP = m.G11
	aD = base.B2i32(n == eP)
br:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	if aD < 0 {
		goto l
	}
	U = aD
	goto n
aG:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eI = m.G27
	if aC == eI {
		goto m
	}
	eJ = m.G26
	if aC != eJ {
		goto bs
	}
	if d != T {
		goto m
	}
	U = 0
	goto n
bs:
	eK = m.G10
	if aC != eK {
		goto m
	}
	if d == T {
		U = 0
		goto n
	}
	eL = m.Env.PyUnicode_Equal(m, d, T)
	a = m.M
	U = base.B2i32(eL == 0)
	goto n
bq:
	eQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aD = eQ
	goto br
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cd {
		goto ad
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ce
	if ce != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	eY = m.G6
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	W = Fn6937(m, eZ, c+8, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	ao = 56
	if W == 0 {
		b = ao
		goto a
	}
	ch = 0
	Fn6970(m, W, ch, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		b = ao
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		b = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	b = ao
	goto a
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cF {
		cG = aI
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cF + 1
	fp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cG = fp
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cG
	if ap == 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI
	if cI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto b
af:
	if cq == 0 {
		goto p
	}
	goto t
j:
	cn = 59
	o = m.Env.PyObject_RichCompare(m, C, X, int32(2))
	a = m.M
	if o == 0 {
		b = cn
		goto a
	}
	e7 = m.G11
	if o == e7 {
		goto ag
	}
	e8 = m.G12
	if o == e8 {
		goto ag
	}
	e9 = m.G5
	if o != e9 {
		goto bu
	}
ag:
	fa = m.G11
	aF = base.B2i32(o == fa)
bv:
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if aF < 0 {
		b = cn
		goto a
	}
	cq = aF
	goto af
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e3 = m.G27
	if aE == e3 {
		goto j
	}
	e4 = m.G26
	if aE != e4 {
		goto bw
	}
	if C == X {
		goto t
	}
	goto j
bw:
	e5 = m.G10
	if aE != e5 {
		goto j
	}
	if C == X {
		goto t
	}
	e6 = m.Env.PyUnicode_Equal(m, C, X)
	a = m.M
	cq = base.B2i32(e6 != 0)
	goto af
bu:
	fb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aF = fb
	goto bv
aC:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto ai
	}
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, ct, ff)
	a = m.M
	if fg != 0 {
		goto bx
	}
	b = 60
	goto a
ai:
	cu = Fn6936(m, aG)
	a = m.M
	if cu != 0 {
		p = cu
		goto I
	}
	b = 60
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
aD:
	fk = m.Env.PyObject_GetAttr(m, p, cv)
	a = m.M
	t = fk
	goto aE
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	fl = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[261])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fm)+76))
	if cA == 0 {
		goto by
	}
	fn = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, aH, cz, t)
	a = m.M
	cB = fn
bz:
	cC = 0
	if cC <= cB {
		goto bA
	}
	ac = 0
	ad = 60
	ae = t
	af = cC
	goto r
by:
	fo = m.Env.PyObject_SetAttr(m, aH, cz, t)
	a = m.M
	cB = fo
	goto bz
bA:
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto p
az:
	fu = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aJ = fu
	goto aA
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto ak
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	fC = m.G6
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	aa = Fn6937(m, fD, c+8, -2147483647)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cS {
		goto al
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT
	if cT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
al:
	ar = 49
	if aa == 0 {
		b = ar
		goto a
	}
	cU = 0
	Fn6970(m, aa, cU, cU)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cV {
		b = ar
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cW
	if cW != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	b = ar
	goto a
at:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto am
	}
	fG = m.G15
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cZ, fH)
	a = m.M
	if fI != 0 {
		goto bB
	}
	b = 50
	goto a
am:
	c0 = Fn6936(m, aK)
	a = m.M
	if c0 != 0 {
		r = c0
		goto E
	}
	b = 50
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
au:
	fM = m.Env.PyObject_GetAttr(m, r, c1)
	a = m.M
	u = fM
	goto av
aw:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	fN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[261])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fO)+76))
	if c6 == 0 {
		goto bC
	}
	fP = m.T0[c6].(func(*base.Module, int32, int32, int32) int32)(m, aL, c5, u)
	a = m.M
	c7 = fP
bD:
	if 0 <= c7 {
		goto bE
	}
	H = 50
	I = u
	goto c
bC:
	fQ = m.Env.PyObject_SetAttr(m, aL, c5, u)
	a = m.M
	c7 = fQ
	goto bD
bE:
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c8 {
		goto ao
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < da {
		db = aM
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = da + 1
	fR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	db = fR
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = db
	goto b
}
func Fn7317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fc, b, bn, fd, az, cg, bo, ch, bp, ci, bq, cj, br, ck, bs, fe int32
	var ff, bt, cl, bu, cm, bv, cn, bw, co, aA, fg, fh, fi, bx, fj, fk int32
	var cp, cq, by, cr, bz, fl, cs, ct, bA, F, G, fm, fn, fo, fp, cu int32
	var cv, cw, fq, fr, fs, H, ft, bB, fu, L, cx, cy, fv, fw, fx, cz int32
	var r, fy, cA, fz, cB, fA, fB, s, w, cC, cD, fC, fD, bC, bD, cE int32
	var cF, cG, cH, N, I, cI, cJ, e, cK, cL, cM, cN, cO, fE, fF, cP int32
	var cQ, aB, cR, fG, cS, bE, cT, cU, O, fH, fI, fJ, fK, bF, cV, cW int32
	var cX, fL, fM, fN, aC, cY, bG, cZ, c0, c1, bH, P, Q, c2, c3, n int32
	var c4, c5, fO, bI, x, R, c6, fP, fQ, S, c7, c8, c9, da, db, f int32
	var d, dc, fR, fS, aD, dd, de, df, fT, fU, dg, dh, di, aE, fV, dj int32
	var dk, bJ, aF, l, dl, q, i, j, c, fW, fX, dm, fY, bK, dn, bL int32
	var do, bM, dp, bN, dq, dr, fZ, f0, f1, ds, dt, aG, du, dv, g, J int32
	var dw, f2, f3, dx, dy, aH, dz, f4, dA, bO, dB, dC, T, f5, f6, f7 int32
	var f8, bP, dD, dE, dF, f9, ga, gb, aI, dG, bQ, dH, bR, dI, dJ, U int32
	var V, dK, dL, bS, o, dM, dN, gc, bT, y, W, gd, ge, dO, dP, dQ int32
	var dR, dS, h, k, dT, dU, dV, dW, gf, gg, gh, gi, dX, dY, dZ, gj int32
	var gk, gl, d0, gm, gn, X, d1, d2, d3, d4, d5, d6, gp, gq, gr, gs int32
	var K, d7, d8, d9, bU, bV, ea, eb, ec, gt, ed, ee, gu, gv, gw, ef int32
	var aJ, aK, eg, eh, ei, ej, ek, el, bW, em, en, eo, gx, ep, eq, gy int32
	var gz, gA, Y, bX, bY, bZ, er, es, et, eu, ev, ew, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ex, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var Z, aU, ey, ez, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, eA, eB int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, eC, eD, aj, ak, al, am, an, ao, t, u, eE, eF, eG, eH int32
	var ca, cb, cc, eI, cd, ce, eJ, cf, ap, aq, ar, as, at, au, av, eK int32
	var eL, z, A, B, C, D, E, eM, eN, eO, eP, eQ, eR, eS, eT, v int32
	var p, be, eU, eV, bf, eW, eX, bg, eY, eZ, bh, e0, e1, aw, bi, gB int32
	var gC, gD, bj, e2, e3, bk, e4, e5, bl, e6, e7, bm, e8, e9, fa, ax int32
	var ay int32
	var fb, gE, gF int64
	_, _, _, _, _, _, _, _ = fi, fK, fN, f8, gb, gw, gA, gD
	fc = m.G0
	b = fc - 208
	m.G0 = b
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fb
	bn = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fd
	gE = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gF
	if l3 == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto H
	}
	cg = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA + 56138
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA + 18628
	fg = m.G13
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aA+88888, b+96)
	a = m.M
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bk == 0 {
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e4 {
		goto n
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = e5
	if e5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bl == 0 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e6 {
		goto o
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = e7
	if e7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bm == 0 {
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e8 {
		goto p
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e9
	if e9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	fa = m.G1
	Fn7211(m, fa+56121, 307, fa+2436)
	a = m.M
	ax = 0
	ay = b
e:
	m.G0 = ay + 208
	return ax
c:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bj == 0 {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e2 {
		goto d
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e3
	if e3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 4
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bi + 56138
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bi + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bi + 18628
	gB = m.G13
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, bi+88888, b+128)
	a = m.M
	goto c
ax:
	aw = G + 2
	goto a
ay:
	aw = G + 3
	goto a
f:
	cw = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+196))
	H = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ft = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[280])))
	bB = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[281])))
	fu = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bB, fu)
	a = m.M
	if L == 0 {
		goto az
	}
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		r = L
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cx + 1
	r = L
L:
	fy = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[282])))
	fz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cB == 0 {
		goto aA
	}
	fA = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, r, cA)
	a = m.M
	s = fA
aB:
	if s != 0 {
		goto aC
	}
	w = 0
	a5 = w
	a6 = w
	a7 = w
	a8 = w
	a9 = r
	ba = 314
	bb = w
	bc = w
	bd = w
aD:
	eC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eC {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = ba
		ao = bb
		t = bc
		u = bd
		goto g
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eD
	if eD != 0 {
		aj = a5
		ak = a6
		al = a7
		am = a8
		an = ba
		ao = bb
		t = bc
		u = bd
		goto g
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	aj = a5
	ak = a6
	al = a7
	am = a8
	an = ba
	ao = bb
	t = bc
	u = bd
g:
	if t == 0 {
		goto q
	}
	eE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eE {
		goto q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eF
	if eF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eG {
		goto r
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eH
	if eH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ca = am
	cb = ak
	cc = al
	eI = an
	cd = aj
	ce = ao
aE:
	eJ = m.G1
	Fn7211(m, eJ+56121, eI, eJ+2436)
	a = m.M
	cf = 0
	if cd == cf {
		z = cf
		A = ca
		B = b
		C = cb
		D = cc
		E = ce
		goto s
	}
	ap = cf
	aq = ca
	ar = b
	as = cb
	at = cc
	au = cd
	av = ce
M:
	eK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eK {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = av
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eL
	if eL != 0 {
		z = ap
		A = aq
		B = ar
		C = as
		D = at
		E = av
		goto s
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	z = ap
	A = aq
	B = ar
	C = as
	D = at
	E = av
s:
	if E == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if A == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eQ {
		goto v
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eR
	if eR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if D == 0 {
		v = z
		p = B
		goto h
	}
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		v = z
		p = B
		goto h
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		v = z
		p = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = z
	p = B
h:
	be = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if be == 0 {
		goto w
	}
	eU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eU {
		goto w
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eV
	if eV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+196))
	if bf == 0 {
		goto x
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eW {
		goto x
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eX
	if eX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+200))
	if bg == 0 {
		goto y
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eY {
		goto y
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eZ
	if eZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	bh = *(*int32)(unsafe.Add(a, uint32(p)+204))
	if bh == 0 {
		ax = v
		ay = p
		goto e
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e0 {
		ax = v
		ay = p
		goto e
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e1
	if e1 != 0 {
		ax = v
		ay = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	ax = v
	ay = p
	goto e
N:
	cp = 0
	cq = (cp - l2) & 3
	if cq == cp {
		bA = l2
		goto aF
	}
	by = b + 192 + l2<<2
	cr = cq
	bz = l2
aG:
	fl = *(*int32)(unsafe.Add(a, uint32(by)))
	if fl == 0 {
		aw = bz
		goto a
	}
	cs = bz + 1
	ct = cr + -1
	if ct != 0 {
		by = by + 4
		cr = ct
		bz = cs
		goto aG
	}
	bA = cs
aF:
	if uint32(l2+-1) < 3 {
		goto f
	}
	F = b + 192 + bA<<2
	G = bA
aH:
	fm = *(*int32)(unsafe.Add(a, uint32(F)))
	if fm == 0 {
		aw = G
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if fn != 0 {
		goto aI
	}
	aw = G + 1
	goto a
au:
	bx = 0
	fj = m.G1
	fk = Fn7273(m, l3, cg, b+160, bx, b+192, l2, az, fj+56138, bx)
	a = m.M
	if fk < bx {
		goto c
	}
	goto N
H:
	if l2 != 4 {
		goto aw
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cn + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	co = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < co {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = co + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bw
	goto f
I:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ck {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ck + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = 0
	fe = m.G1
	ff = Fn7273(m, l3, cg, b+160, bs, b+192, l2, az, fe+56138, bs)
	a = m.M
	if ff < bs {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto N
J:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	goto I
K:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ci {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ci + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	goto J
av:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ch {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ch + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	goto K
aI:
	fo = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if fo == 0 {
		goto ax
	}
	fp = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if fp == 0 {
		goto ay
	}
	cu = 4
	cv = G + cu
	if cv != cu {
		F = F + 16
		G = cv
		goto aH
	}
	goto f
i:
	if ae == 0 {
		aj = aa
		ak = ab
		al = ac
		am = ad
		an = af
		ao = ag
		t = ah
		u = ai
		goto g
	}
	a5 = aa
	a6 = ab
	a7 = ac
	a8 = ad
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
	goto aD
O:
	eA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eA {
		aa = aV
		ab = aW
		ac = aX
		ad = aY
		ae = aZ
		af = a0
		ag = a1
		ah = a2
		ai = a3
		goto i
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eB
	if eB != 0 {
		aa = aV
		ab = aW
		ac = aX
		ad = aY
		ae = aZ
		af = a0
		ag = a1
		ah = a2
		ai = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aa = aV
	ab = aW
	ac = aX
	ad = aY
	ae = aZ
	af = a0
	ag = a1
	ah = a2
	ai = a3
	goto i
z:
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto P
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ez
	if ez != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
P:
	if aU == 0 {
		aa = aL
		ab = aM
		ac = aN
		ad = aO
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		goto i
	}
	aV = aL
	aW = aM
	aX = aN
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
	a2 = aS
	a3 = aT
	a4 = aU
	goto O
A:
	ex = 0
	aL = b1
	aM = b2
	aN = b3
	aO = b4
	aP = b5
	aQ = b6
	aR = b7
	aS = ex
	aT = ex
	Z = b8
	aU = b9
	goto z
Q:
	b0 = 0
	b1 = er
	b2 = es
	b3 = b0
	b4 = et
	b5 = b0
	b6 = eu
	b7 = ev
	b8 = ew
	b9 = b0
	goto A
B:
	bZ = 0
	er = bX
	es = bZ
	et = bZ
	eu = bY
	ev = bZ
	ew = e
	goto Q
R:
	en = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < en {
		goto S
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eo
	if eo != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	gx = Fn7309(m)
	a = m.M
	if gx != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = em
	ep = m.G1
	if x != 0 {
		goto aS
	}
	eq = 18628
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ep + eq
	gy = m.G38
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, ep+37992, b+80)
	a = m.M
aR:
	Y = 0
	aj = 0
	ak = Y
	al = Y
	am = Y
	an = 314
	ao = Y
	t = x
	u = Y
	goto g
T:
	el = m.G1
	Fn7211(m, el+56121, ek, el+2436)
	a = m.M
	bW = 0
	ap = bW
	aq = aD
	ar = b
	as = bW
	at = bW
	au = f
	av = d
	goto M
C:
	dl = 0
	q = bJ
	i = dl
	j = dl
	c = aD
b:
	if aF != 0 {
		goto aU
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fX = m.G20
	dm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if fW != fX {
		goto aV
	}
	if dm <= q {
		goto j
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(fY+q<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dn < 1073741824 {
		bM = bK
		dp = dn
		goto U
	}
	bN = bK
V:
	g = bN
	J = q + 1
aW:
	dw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G21
	if dw == f2 {
		goto aX
	}
	f3 = m.G20
	if dw != f3 {
		goto aY
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dx != 2 {
		T = dx
		goto W
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dz {
		dA = dy
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dz + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dA = f4
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if dB <= 1073741823 {
		bR = bO
		dI = aH
		dJ = dB
		goto X
	}
	U = bO
	V = aH
Y:
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		h = U
		k = V
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	if dL == 0 {
		dQ = g
		dR = U
		dS = V
		goto Z
	}
	h = U
	k = V
k:
	if i == 0 {
		goto D
	}
	dT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dT {
		goto D
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dU
	if dU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	gf = m.G11
	if k == gf {
		goto aa
	}
	gg = m.G12
	if k == gg {
		goto aa
	}
	gh = m.G5
	if k != gh {
		goto a0
	}
aa:
	gi = m.G11
	dZ = base.B2i32(k == gi)
a1:
	if dZ == 0 {
		goto a2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+87)))
	if gk&16 == 0 {
		goto ab
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if d0 == 0 {
		goto ab
	}
	gm = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	X = gm
a3:
	if X != 0 {
		goto a4
	}
	bU = 0
	bV = 320
ac:
	eg = k
	eh = h
	ei = bU
	ej = bV
a5:
	b1 = f
	b2 = eg
	b3 = eh
	b4 = c
	b5 = ei
	b6 = ej
	b7 = d
	b8 = l
	b9 = 0
	goto A
F:
	dk = m.G1
	Fn7211(m, dk+56121, 314, dk+2436)
	a = m.M
	v = 0
	p = b
	goto h
az:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto a6
	}
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cy, fw)
	a = m.M
	if fx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cz = Fn7214(m, bB)
	a = m.M
	if cz == 0 {
		goto F
	}
	r = cz
	goto L
aA:
	fB = m.Env.PyObject_GetAttr(m, r, cA)
	a = m.M
	s = fB
	goto aB
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cC {
		goto ad
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cD
	if cD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	fC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fD = m.G28
	if fC == fD {
		goto a7
	}
	N = s
	I = 0
	cI = b + 164
	cJ = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = I
	e = Fn7206(m, N, cI, cJ)
	a = m.M
	if I == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	if e == 0 {
		goto F
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fE = m.G21
	if cO == fE {
		goto a9
	}
	fF = m.G20
	if cO != fF {
		goto ba
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cP != 2 {
		O = cP
		goto af
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cR {
		cS = cQ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cR + 1
	fG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = fG
bb:
	bE = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cT <= 1073741823 {
		c0 = cT
		c1 = aB
		bH = bE
		goto ag
	}
	P = aB
	Q = bE
ah:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		f = P
		d = Q
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 == 0 {
		c9 = P
		da = e
		db = Q
		goto ai
	}
	f = P
	d = Q
l:
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = H
	aD = m.Env.PyObject_VectorcallMethod(m, fS, b+160, int32(-2147483644), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if aD != 0 {
		goto bd
	}
	ek = 315
	goto T
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cE + 1
be:
	cF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cF + 1
bf:
	cG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	N = bC
	I = bD
	cI = b + 160
	cJ = 2
	goto a8
ai:
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	f = c9
	d = db
	goto l
bg:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	fO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(fO)+112))
	x = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if x != 0 {
		goto bh
	}
	em = 0
	goto R
am:
	bX = 0
	bY = 314
	goto B
ba:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if n != 0 {
		goto bg
	}
	goto am
ag:
	*(*int32)(unsafe.Add(a, uint32(bH))) = c0 + 1
	P = c1
	Q = bH
	goto ah
bi:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cY + 1
bj:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741824 <= cZ {
		P = aC
		Q = bG
		goto ah
	}
	c0 = cZ
	c1 = aC
	bH = bG
	goto ag
af:
	if O < 3 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fH = m.G1
	fI = m.G38
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, fH+88972, b+48)
	a = m.M
	goto am
a9:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU == 2 {
		goto bi
	}
	O = cU
	goto af
bk:
	bF = 0
	cV = 314
	if O < bF {
		bX = bF
		bY = cV
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	cW = m.G1
	if O == 1 {
		goto bl
	}
	cX = 18628
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW + cX
	fL = m.G38
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, cW+37992, b+64)
	a = m.M
	bX = bF
	bY = cV
	goto B
bl:
	cX = 89434
	goto bm
bh:
	R = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if R == 0 {
		em = 1
		goto R
	}
	c6 = 0
	fP = m.T0[bI].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	fQ = Fn7308(m, fP, 2)
	a = m.M
	if !(c6 <= fQ) {
		S = 0
		aV = S
		aW = S
		aX = S
		aY = S
		aZ = n
		a0 = 314
		a1 = S
		a2 = x
		a3 = c6
		a4 = R
		goto O
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		f = x
		d = R
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		f = x
		d = R
		goto l
	}
	c9 = x
	da = n
	db = R
	goto ai
bd:
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fT = m.G20
	if df == fT {
		goto bn
	}
	fU = m.G21
	if df != fU {
		goto bo
	}
bn:
	dg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		bJ = dg
		aF = dg
		l = d
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dh + 1
	di = 0
	bJ = di
	aF = di
	l = d
	goto C
bo:
	aE = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aE == 0 {
		ek = 318
		goto T
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(fV)+112))
	if dj != 0 {
		bJ = -1
		aF = dj
		l = aE
		goto C
	}
	er = f
	es = 0
	et = aD
	eu = 318
	ev = d
	ew = aE
	goto Q
m:
	b1 = f
	b2 = i
	b3 = j
	b4 = c
	b5 = aJ
	b6 = aK
	b7 = d
	b8 = l
	b9 = g
	goto A
an:
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto ao
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ec
	if ec != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	gt = Fn7309(m)
	a = m.M
	if gt != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ea
	ed = m.G1
	if y != 0 {
		goto bq
	}
	ee = 18628
br:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed + ee
	gu = m.G38
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, ed+37992, b+32)
	a = m.M
bp:
	ef = 0
	aL = f
	aM = i
	aN = j
	aO = c
	aP = 0
	aQ = bS
	aR = d
	aS = y
	aT = ef
	Z = l
	aU = ef
	goto z
j:
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ap:
	aG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aG != 0 {
		goto bs
	}
	ca = c
	cb = i
	cc = j
	eI = 323
	cd = f
	ce = d
	goto aE
aU:
	dq = m.T0[aF].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if dq != 0 {
		g = dq
		J = q
		goto aW
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto j
	}
	fZ = m.G37
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn7303(m, dr, f0)
	a = m.M
	if f1 != 0 {
		goto bt
	}
	eg = i
	eh = j
	ei = 0
	ej = 318
	goto a5
U:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dp + 1
	bN = bM
	goto V
aV:
	if dm <= q {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l+16+q<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < do {
		bN = bL
		goto V
	}
	bM = bL
	dp = do
	goto U
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bs:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = c
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = f
	ap = aG
	aq = c
	ar = b
	as = i
	at = j
	au = f
	av = d
	goto M
Z:
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	h = dR
	k = dS
	goto k
aY:
	bS = 318
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bw
	}
	aJ = 0
	aK = bS
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dJ + 1
	U = bR
	V = dI
	goto Y
bx:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dG + 1
by:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= dH {
		U = bQ
		V = aI
		goto Y
	}
	bR = bQ
	dI = aI
	dJ = dH
	goto X
W:
	if T < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	f5 = m.G1
	f6 = m.G38
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, f5+88972, b)
	a = m.M
	aJ = 0
	aK = 318
	goto m
aX:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dC == 2 {
		goto bx
	}
	T = dC
	goto W
bz:
	bP = 0
	dD = 318
	if T < bP {
		aJ = bP
		aK = dD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	dE = m.G1
	if T == 1 {
		goto bA
	}
	dF = 18628
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dE + dF
	f9 = m.G38
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dE+37992, b+16)
	a = m.M
	aJ = bP
	aK = dD
	goto m
bA:
	dF = 89434
	goto bB
bw:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(gc)+112))
	y = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if y == 0 {
		ea = 0
		goto an
	}
	W = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if W == 0 {
		ea = 1
		goto an
	}
	gd = m.T0[bT].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ge = Fn7308(m, gd, 2)
	a = m.M
	if !(0 <= ge) {
		aL = f
		aM = i
		aN = j
		aO = c
		aP = W
		aQ = bS
		aR = d
		aS = y
		aT = o
		Z = l
		aU = 0
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dO {
		h = W
		k = y
		goto k
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dP
	if dP != 0 {
		h = W
		k = y
		goto k
	}
	dQ = o
	dR = W
	dS = y
	goto Z
a0:
	dX = 0
	dY = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dX <= dY {
		dZ = dY
		goto a1
	}
	bU = dX
	bV = 319
	goto ac
ar:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = J
	i = k
	j = h
	c = d9
	goto b
a2:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	if d5 == 0 {
		goto as
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if d6 == 0 {
		goto as
	}
	gp = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, h)
	a = m.M
	K = gp
at:
	if K != 0 {
		goto bC
	}
	bU = 0
	bV = 322
	goto ac
ab:
	gn = m.Env.PyObject_GetAttr(m, c, h)
	a = m.M
	X = gn
	goto a3
a4:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		q = J
		i = k
		j = h
		c = X
		goto b
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	if d2 != 0 {
		q = J
		i = k
		j = h
		c = X
		goto b
	}
	d9 = X
	goto ar
as:
	if d4 == 0 {
		goto bD
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if gq != 0 {
		gr = Fn7290(m, c, h)
		a = m.M
		K = gr
		goto at
	}
bD:
	gs = Fn7291(m, c, h)
	a = m.M
	K = gs
	goto at
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		q = J
		i = k
		j = h
		c = K
		goto b
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d8
	if d8 != 0 {
		q = J
		i = k
		j = h
		c = K
		goto b
	}
	d9 = K
	goto ar
bq:
	ee = 89434
	goto br
aS:
	eq = 89434
	goto aT
}
func Fn8153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cw, b, cx, H, ay, aa, az, ab, cy, cz, ac, cA, cB, cC, I int32
	var cD, cE, cF, ad, aA, ae, aB, cG, af, cH, A, aC, J, cI, cJ, cK int32
	var aD, cL, cM, cN, ag, B, cO, aE, aF, n, cP, aG, aH, aI, c, aJ int32
	var cQ, aK, aL, o, ah, aM, aN, ai, cR, i, aj, cS, K, ak, aO, aP int32
	var aQ, aR, aS, C, aT, aU, aV, cT, L, aW, aX, aY, aZ, N, a0, a1 int32
	var al, a2, a3, O, cU, am, p, cV, a4, an, a5, ao, a6, cW, q, d int32
	var e, a7, cX, ap, cY, D, a8, a9, cZ, c0, c1, aq, j, ba, c2, ar int32
	var c3, E, bb, bc, c4, c5, c6, as, k, c7, c8, t, F, bd, be, at int32
	var au, bf, bg, l, r, P, Q, bh, u, bi, bj, bk, bl, bm, c9, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, da, by, db, bz, dc, dd int32
	var de, bA, df, dg, dh, di, v, bB, bC, bD, bE, dj, dk, av, bF, bG int32
	var dl, dm, bH, bI, R, bJ, bK, S, bL, bM, bN, h, w, x, y, dn int32
	var bO, do, dp, dq, bP, dr, ds, dt, du, f, bQ, bR, bS, bT, dv, dw int32
	var dx, dy, dz, aw, bU, bV, dA, T, s, bW, U, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, V, ca, cb, cc, cd, ce, cf, cg int32
	var g, W, ch, ci, cj, ck, X, cl, cm, cn, co, cp, cq, z, Y, cr int32
	var cs, Z, ct, cu, cv, G int32
	var dB int64
	_, _ = cF, cK
	ax = 0
	cw = m.G0
	b = cw - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cx = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == ax {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto D
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 43531
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 89434
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, J+88888, b)
	a = m.M
b:
	cv = m.G1
	Fn7925(m, cv+43514, 1225, cv+2114)
	a = m.M
	G = 0
f:
	m.G0 = b + 80
	return G
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z == 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ct {
		goto b
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cu
	if cu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y == 0 {
		G = z
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		G = z
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		G = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	G = z
	goto f
c:
	co = m.G5
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < cp {
		z = co
		goto h
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp + 1
	z = cq
	goto h
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto i
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto i
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	cn = m.G1
	Fn7925(m, cn+43514, 1227, cn+2114)
	a = m.M
	z = 0
	goto h
F:
	cO = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[285])))
	n = m.Env.X_PyType_Lookup(m, aE, aF)
	a = m.M
	if n == 0 {
		goto ac
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cP)+136))
	if aG != 0 {
		goto ad
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		c = n
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aH + 1
	c = n
G:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	cQ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[286])))
	o = m.Env.X_PyType_Lookup(m, aK, aL)
	a = m.M
	if o == aJ {
		goto ae
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ah)+136))
	if aM != 0 {
		goto af
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aN {
		i = o
		aj = ah
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aN + 1
	i = o
	aj = ah
H:
	cS = m.G28
	if aj == cS {
		goto ag
	}
	aS = 0
	C = i
	aT = b + 60
	aU = -2147483648
ah:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	cT = Fn7937(m, C, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == aV {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(O)+92))
	am = cU
ai:
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	if p == 0 {
		goto aj
	}
	cV = m.G5
	if p != cV {
		goto ak
	}
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a4 != 0 {
		am = a4
		goto ai
	}
	an = 0
	q = an
	d = an
	e = an
al:
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[287])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[288])))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ap, cY)
	a = m.M
	if D == 0 {
		goto am
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	j = D
ao:
	ba = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[287])))
	ar = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[289])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c2, ar, c3)
	a = m.M
	if E == 0 {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	k = E
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = m.G28
	if c7 == c8 {
		goto as
	}
	l = 0
	r = k
	P = b + 60
	Q = -2147483648
l:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	u = Fn7937(m, r, P, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if l == bh {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	if u == bm {
		goto g
	}
	c9 = m.Env.PyObject_DelItem(m, j, u)
	a = m.M
	if c9 < 0 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	if e == br {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	da = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[290])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(db)+64))
	if bz != 0 {
		goto at
	}
	dc = m.Env.PyObject_Call(m, c, by, int32(0))
	a = m.M
	v = dc
O:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if v == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto c
	}
	cg = v
au:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto c
av:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aw
	}
	cL = m.G15
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, aD, cM)
	a = m.M
	if cN == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	ag = Fn7944(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag == 0 {
		goto d
	}
	B = ag
	goto F
r:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	aB = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[287])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[291])))
	cH = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cG, af, cH)
	a = m.M
	if A == ae {
		goto av
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	B = A
	goto F
D:
	if l2 != 1 {
		goto ab
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	goto r
Z:
	ac = 0
	cA = m.G1
	cB = Fn8017(m, l3, ay, b+56, ac, b+52, l2, H, cA+43531, ac)
	a = m.M
	if cB < ac {
		goto E
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cC != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 43531
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 89434
	cD = m.G13
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, I+88888, b+32)
	a = m.M
	goto b
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = 0
	cy = m.G1
	cz = Fn8017(m, l3, ay, b+56, ab, b+52, l2, H, cy+43531, ab)
	a = m.M
	if ab <= cz {
		goto r
	}
	goto E
a:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if g == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	bN = m.G1
	Fn7925(m, bN+43514, 1228, bN+2114)
	a = m.M
	Fn7926(m, O, b+72, b+76, b+68)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if y == 0 {
		s = h
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dn)+64))
	if bO != 0 {
		goto aA
	}
	do = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	f = do
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto R
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if f == 0 {
		s = h
		goto v
	}
	dv = m.G11
	if f == dv {
		goto T
	}
	dw = m.G12
	if f == dw {
		goto T
	}
	dx = m.G5
	if f != dx {
		goto aB
	}
T:
	dy = m.G11
	aw = base.B2i32(f == dy)
aC:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	if aw < 0 {
		s = h
		goto v
	}
	if aw != 0 {
		goto aD
	}
	dA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, dA, h, w, x)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	s = T
v:
	bW = *(*int32)(unsafe.Add(a, uint32(O)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = q
	if U == 0 {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if d == 0 {
		g = s
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		g = s
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		g = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = s
	goto a
g:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto e
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
q:
	g = 0
	goto a
ac:
	dl = m.G4
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	m.Env.PyErr_SetObject(m, dm, aF)
	a = m.M
	goto q
ad:
	aI = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, n, B, aE)
	a = m.M
	if aI == 0 {
		goto q
	}
	c = aI
	goto G
k:
	av = 0
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		g = av
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		g = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = av
	goto a
ae:
	dj = m.G4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetObject(m, dk, aL)
	a = m.M
	goto k
af:
	ai = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, o, B, aK)
	a = m.M
	if ai == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i = ai
	aj = cR
	goto H
ag:
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aO + 1
aE:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
aF:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto V
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	aS = K
	C = ak
	aT = b + 56
	aU = 1
	goto ah
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
aG:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a6 + 1
aH:
	cW = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	d = cW
	e = ao
	goto al
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aI
	}
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a9, c0)
	a = m.M
	if c1 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	aq = Fn7944(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	if aq == 0 {
		goto e
	}
	j = aq
	goto ao
ap:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto W
	}
	c4 = m.G15
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, bc, c5)
	a = m.M
	if c6 != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto g
W:
	as = Fn7944(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if as == 0 {
		goto g
	}
	k = as
	goto ar
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
as:
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
aK:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = be + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	at = 1
	au = b + 56
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		l = F
		r = t
		P = au
		Q = at
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		l = F
		r = t
		P = au
		Q = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = F
	r = t
	P = au
	Q = at
	goto l
at:
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+9520)
	a = m.M
	if de != 0 {
		goto X
	}
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, c, by, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bA != 0 {
		v = bA
		goto O
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		goto X
	}
	dg = m.G1
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+36487)
	a = m.M
X:
	v = 0
	goto O
aD:
	if h == 0 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if w == 0 {
		goto z
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		goto A
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = q
	if V == 0 {
		goto B
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto B
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto C
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if d == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto c
	}
	cg = d
	goto au
aA:
	dp = m.G1
	dq = m.Env.Py_EnterRecursiveCall(m, dp+9520)
	a = m.M
	if dq != 0 {
		goto Y
	}
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bP != 0 {
		f = bP
		goto Q
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr != 0 {
		goto Y
	}
	ds = m.G1
	dt = m.G16
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+36487)
	a = m.M
Y:
	f = 0
	goto Q
aB:
	dz = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	aw = dz
	goto aC
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bB, eh, ar, bC, aN, bD, aO, bE, ei, ej, aP, bF, aQ, bG int32
	var as, ek, el, em, en, eo, bH, aR, aS, bI, ep, bJ, bK, aT, G, H int32
	var eq, er, es, et, bL, bM, l, c, eu, aU, ev, S, bN, bO, ew, ex int32
	var ey, bP, B, at, bQ, bR, bS, ez, aV, eA, T, bT, bU, eB, eC, eD int32
	var bV, C, au, bW, bX, e, bY, eE, aW, eF, U, bZ, b0, eG, eH, eI int32
	var b1, D, b2, eJ, eK, eL, b3, b4, b5, eM, aX, eN, V, b6, b7, eO int32
	var eP, eQ, b8, n, eR, eS, eT, b9, eU, eV, f, ca, cb, cc, eW, aY int32
	var eX, W, cd, ce, eY, eZ, e0, cf, o, e1, e2, e3, cg, e4, e5, i int32
	var ch, ci, cj, e6, e7, e8, ck, aZ, cl, z, cm, cn, co, e9, fa, fb int32
	var cp, cq, cr, a0, cs, ct, fc, a1, fd, X, cu, cv, fe, ff, fg, cw int32
	var p, fh, fi, fj, cx, fk, fl, E, cy, cz, cA, fm, fn, fo, cB, cC int32
	var cD, cE, a2, cF, cG, fp, a3, fq, Y, cH, cI, fr, fs, ft, cJ, q int32
	var fu, fv, fw, cK, fx, fy, F, cL, cM, cN, cO, fz, fA, fB, cP, cQ int32
	var cR, cS, a4, cT, cU, cV, a5, cW, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, fC, d, g, h, cX, fD, bf, fE, Z, cY, cZ, fF, fG, fH, c0 int32
	var j, bg, fI, c1, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, av int32
	var c2, k, bh, fU, c3, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var aw, r, ax, f6, f7, f8, f9, c4, ay, ga, gb, gc, c5, bi, bj, bk int32
	var c6, aa, I, J, K, c7, c8, c9, da, az, db, dc, dd, de, gd, ge int32
	var bl, bm, df, dg, dh, di, L, ab, dj, dk, ac, dl, dm, dn, do, dp int32
	var dq, dr, ad, aA, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, bn, bo, dF, dG, dH, bp, bq, br, bs, dI, s, t, u, v, w int32
	var x, dJ, aB, dK, bt, bu, dL, dM, dN, dO, dP, aC, aD, ae, aE, aF int32
	var aG, dQ, dR, N, O, P, Q, R, dS, dT, aH, af, ag, ah, dU, y int32
	var ai, bv, bw, bx, by, bz, bA, dV, dW, aj, ak, al, am, an, ao, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, A, aI, d7, d8, aJ, d9, ea int32
	var ap, aK, gf, gg, gh, aL, eb, ec, aM, ed, ee, ef, aq int32
	var gi int64
	_, _ = em, gh
	eg = m.G0
	b = eg - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bB = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	gi = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gi
	if l3 == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto d
	}
	if ar == 0 {
		goto x
	}
	bC = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto y
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 33038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + 18628
	ek = m.G13
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, as+88888, b)
	a = m.M
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ee
	if ee != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	ef = m.G1
	Fn8457(m, ef+33005, 116, ef+975)
	a = m.M
	aq = 0
f:
	m.G0 = b + 112
	return aq
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eb {
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ec
	if ec != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 33038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 18628
	gf = m.G13
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aK+88888, b+32)
	a = m.M
	goto d
aC:
	ap = G + 2
	goto c
aD:
	ap = G + 3
	goto c
g:
	bM = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eu = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[294])))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[295])))
	ev = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aU, ev)
	a = m.M
	if S == 0 {
		goto aE
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		B = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bN + 1
	B = S
z:
	at = m.Env.PyObject_HasAttrWithError(m, B, c)
	a = m.M
	if at != -1 {
		goto aF
	}
	bt = 122
	bu = B
A:
	dL = bt
	dM = bu
	dN = 0
	dO = 0
aG:
	dP = 0
	aC = dL
	aD = dP
	ae = dM
	aE = dN
	aF = dO
	aG = dP
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dQ {
		goto C
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	if dR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if aE == 0 {
		aH = aC
		af = aD
		ag = aF
		ah = aG
		goto k
	}
	N = aC
	O = aD
	P = aE
	Q = aF
	R = aG
l:
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		aH = N
		af = O
		ag = Q
		ah = R
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		aH = N
		af = O
		ag = Q
		ah = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aH = N
	af = O
	ag = Q
	ah = R
k:
	dU = m.G1
	Fn8457(m, dU+33005, aH, dU+975)
	a = m.M
	y = 0
	if af == y {
		aj = y
		ak = y
		al = y
		am = ag
		an = ah
		ao = y
		goto aH
	}
	ai = af
	bv = y
	bw = ag
	bx = ah
	by = y
	bz = y
	bA = y
D:
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	aj = by
	ak = bv
	al = bz
	am = bw
	an = bx
	ao = bA
aH:
	if an == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	if am == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	if ak == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if al == 0 {
		A = ao
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		A = ao
		goto h
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		A = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	A = ao
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aI == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ == 0 {
		aq = A
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d9 {
		aq = A
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ea
	if ea != 0 {
		aq = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aq = A
	goto f
F:
	bH = (2 - l2) & 3
	if bH == 0 {
		aT = l2
		goto aI
	}
	aR = l2
	aS = b + 64 + l2<<2
	bI = bH
aJ:
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ep == 0 {
		ap = aR
		goto c
	}
	bJ = aR + 1
	bK = bI + -1
	if bK != 0 {
		aR = bJ
		aS = aS + 4
		bI = bK
		goto aJ
	}
	aT = bJ
aI:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aT
	H = b + 64 + aT<<2
aK:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if eq == 0 {
		ap = G
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if er != 0 {
		goto aL
	}
	ap = G + 1
	goto c
az:
	en = m.G1
	eo = Fn8500(m, l3, bC, b+80, b+64, l2, ar, en+33038)
	a = m.M
	if eo < 0 {
		goto d
	}
	goto F
x:
	if l2 != 2 {
		goto aB
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bG + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	goto g
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bE {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	ei = m.G1
	ej = Fn8500(m, l3, bC, b+80, b+64, l2, ar, ei+33038)
	a = m.M
	if ej < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto F
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto y
aL:
	es = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if es == 0 {
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if et == 0 {
		goto aD
	}
	bL = G + 4
	if bL != 2 {
		G = bL
		H = H + 16
		goto aK
	}
	goto g
i:
	dK = m.G1
	Fn8457(m, dK+33005, aB, dK+975)
	a = m.M
	A = 0
	goto h
aE:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aQ
	}
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bO, ex)
	a = m.M
	if ey == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bP = Fn8459(m, aU)
	a = m.M
	if bP != 0 {
		B = bP
		goto z
	}
aR:
	aB = 122
	goto i
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bS = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[294])))
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[296])))
	eA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aV, eA)
	a = m.M
	if T == 0 {
		goto aS
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		C = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bT + 1
	C = T
H:
	au = m.Env.PyObject_HasAttrWithError(m, C, c)
	a = m.M
	if au != -1 {
		goto aT
	}
	bt = 123
	bu = C
	goto A
aS:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto I
	}
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bU, eC)
	a = m.M
	if eD != 0 {
		goto aU
	}
	aB = 123
	goto i
I:
	bV = Fn8459(m, aV)
	a = m.M
	if bV != 0 {
		C = bV
		goto H
	}
	aB = 123
	goto i
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto J
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		aB = 125
		goto i
	}
	bY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[294])))
	aW = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[297])))
	eF = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aW, eF)
	a = m.M
	if U == 0 {
		goto aV
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		D = U
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bZ + 1
	D = U
K:
	b2 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[297])))
	eL = m.Env.PyDict_SetItem(m, e, eK, D)
	a = m.M
	if b2 <= eL {
		goto aW
	}
	dL = 125
	dM = e
	dN = D
	dO = b2
	goto aG
L:
	bt = 125
	bu = e
	goto A
aV:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, b0, eH)
	a = m.M
	if eI == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn8459(m, aW)
	a = m.M
	if b1 == 0 {
		goto L
	}
	D = b1
	goto K
aW:
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if at == 0 {
		goto N
	}
	if au == 0 {
		goto N
	}
	b5 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[294])))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[295])))
	eN = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aX, eN)
	a = m.M
	if V == 0 {
		goto aY
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		n = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b6 + 1
	n = V
O:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+87)))
	if eS&16 == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if b9 == 0 {
		goto P
	}
	eU = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, n, c)
	a = m.M
	f = eU
aZ:
	if f != 0 {
		goto a0
	}
	dz = 130
	dA = n
a1:
	dB = dz
	dC = dA
	dD = 0
a2:
	dE = 0
	aC = dB
	aD = e
	ae = dC
	aE = dD
	aF = dE
	aG = dE
	goto B
a:
	dJ = m.G1
	Fn8457(m, dJ+33005, v, dJ+975)
	a = m.M
	ai = e
	bv = s
	bw = t
	bx = u
	by = w
	bz = x
	bA = 0
	goto D
r:
	dI = 0
	s = bp
	t = bq
	u = br
	v = bs
	w = dI
	x = dI
	goto a
Q:
	bp = 0
	bq = dF
	br = dG
	bs = dH
	goto r
s:
	dF = 0
	dG = bn
	dH = bo
	goto Q
R:
	bn = 0
	bo = 130
	goto s
S:
	dF = 0
	dG = f
	dH = 131
	goto Q
T:
	bn = 0
	bo = 139
	goto s
U:
	bn = 0
	bo = 142
	goto s
b:
	cX = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[294])))
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[298])))
	fE = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bf, fE)
	a = m.M
	if Z == 0 {
		goto a3
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cY {
		j = Z
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cY + 1
	j = Z
V:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fI = m.G10
	if bg != fI {
		goto a4
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		k = l
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c1 + 1
	k = l
W:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = m.G10
	if bh != fU {
		goto a5
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		r = c
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
	r = c
X:
	ax = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	ay = 7
	ga = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bi = 25
	bj = 31
	bk = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = Fn8501(m, b+80, ay, ga+gb+gc+58, c5<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c5)>>(uint(bk)%32))&ay|(c4<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c4)>>(uint(bk)%32))&ay)|(c6<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c6)>>(uint(bk)%32))&ay))
	a = m.M
	if aa != 0 {
		goto a6
	}
	I = r
	J = 147
	K = k
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto Z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	if K == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	az = 0
	if I != 0 {
		goto a7
	}
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb + 1
	fC = *(*int32)(unsafe.Add(a, uint32(be)))
	d = fC
	g = bc
	h = bd
	goto b
N:
	if at == 0 {
		goto aa
	}
	if au != 0 {
		goto aa
	}
	ct = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[294])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[295])))
	fd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a1, fd)
	a = m.M
	if X == 0 {
		goto a8
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		p = X
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cu + 1
	p = X
ab:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+87)))
	if fi&16 == 0 {
		goto ac
	}
	fj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cx == 0 {
		goto ac
	}
	fk = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, p, c)
	a = m.M
	E = fk
a9:
	if E != 0 {
		goto ba
	}
	dz = 139
	dA = p
	goto a1
aY:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto bb
	}
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, b7, eP)
	a = m.M
	if eQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	b8 = Fn8459(m, aX)
	a = m.M
	if b8 == 0 {
		goto R
	}
	n = b8
	goto O
P:
	eV = m.Env.PyObject_GetAttr(m, n, c)
	a = m.M
	f = eV
	goto aZ
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cc = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[294])))
	aY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[296])))
	eX = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aY, eX)
	a = m.M
	if W == 0 {
		goto bc
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		o = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cd + 1
	o = W
ae:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+87)))
	if e2&16 == 0 {
		goto af
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cg == 0 {
		goto af
	}
	e4 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	i = e4
bd:
	if i != 0 {
		goto be
	}
	N = 131
	O = e
	P = o
	Q = 0
	R = f
	goto l
bc:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto bf
	}
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, ce, eZ)
	a = m.M
	if e0 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cf = Fn8459(m, aY)
	a = m.M
	if cf == 0 {
		goto S
	}
	o = cf
	goto ae
af:
	e5 = m.Env.PyObject_GetAttr(m, o, c)
	a = m.M
	i = e5
	goto bd
be:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto ag
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	if f != i {
		goto bg
	}
	cj = 0
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[303])))
	e8 = m.Env.PyDict_SetItem(m, e, e7, f)
	a = m.M
	if cj <= e8 {
		goto bh
	}
	bp = cj
	bq = i
	br = f
	bs = 133
	goto r
bg:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z != 0 {
		goto bi
	}
	bp = 0
	bq = i
	br = f
	bs = 136
	goto r
bh:
	ck = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[304])))
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= cl {
		d = aZ
		g = i
		h = f
		goto b
	}
	ba = aZ
	bb = cl
	bc = i
	bd = f
	be = ck + 826936
	goto u
bi:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cm + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cn + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = i
	co = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[305])))
	fb = m.Env.PyDict_SetItem(m, e, fa, z)
	a = m.M
	if !(co <= fb) {
		aC = 136
		aD = e
		ae = z
		aE = co
		aF = i
		aG = f
		goto B
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto ah
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	cr = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[306])))
	cs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= cs {
		d = a0
		g = i
		h = f
		goto b
	}
	ba = a0
	bb = cs
	bc = i
	bd = f
	be = cr + 826940
	goto u
v:
	ba = a6
	bb = a7
	bc = a8
	bd = 0
	be = a9
	goto u
aa:
	if au == 0 {
		goto ai
	}
	if at != 0 {
		goto ai
	}
	cG = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[294])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[296])))
	fq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a3, fq)
	a = m.M
	if Y == 0 {
		goto bl
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		q = Y
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH + 1
	q = Y
aj:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+87)))
	if fv&16 == 0 {
		goto ak
	}
	fw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if cK == 0 {
		goto ak
	}
	fx = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, q, c)
	a = m.M
	F = fx
bm:
	if F != 0 {
		goto bn
	}
	cL = 0
	N = 142
	O = e
	P = q
	Q = cL
	R = cL
	goto l
a8:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bo
	}
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cv, ff)
	a = m.M
	if fg == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cw = Fn8459(m, a1)
	a = m.M
	if cw == 0 {
		goto T
	}
	p = cw
	goto ab
ac:
	fl = m.Env.PyObject_GetAttr(m, p, c)
	a = m.M
	E = fl
	goto a9
ba:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	cA = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[303])))
	fo = m.Env.PyDict_SetItem(m, e, fn, E)
	a = m.M
	if !(cA <= fo) {
		N = 139
		O = e
		P = E
		Q = cA
		R = 0
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto am
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	cD = 0
	cE = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[304])))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if !(cF < 1073741824) {
		d = a2
		g = cD
		h = 0
		goto b
	}
	a6 = a2
	a7 = cF
	a8 = cD
	a9 = cE + 826936
	goto v
ai:
	cU = 0
	cV = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[307])))
	cW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cW <= 1073741823 {
		goto bp
	}
	d = a5
	g = cU
	h = 0
	goto b
bl:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bq
	}
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cI, fs)
	a = m.M
	if ft == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cJ = Fn8459(m, a3)
	a = m.M
	if cJ == 0 {
		goto U
	}
	q = cJ
	goto aj
ak:
	fy = m.Env.PyObject_GetAttr(m, q, c)
	a = m.M
	F = fy
	goto bm
bn:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	cO = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[303])))
	fB = m.Env.PyDict_SetItem(m, e, fA, F)
	a = m.M
	if !(cO <= fB) {
		dB = 142
		dC = F
		dD = cO
		goto a2
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto ao
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	cR = 0
	cS = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[304])))
	cT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if !(cT < 1073741824) {
		d = a4
		g = cR
		h = 0
		goto b
	}
	a6 = a4
	a7 = cT
	a8 = cR
	a9 = cS + 826936
	goto v
bp:
	a6 = a5
	a7 = cW
	a8 = cU
	a9 = cV + 827048
	goto v
ap:
	dy = 0
	s = d
	t = g
	u = h
	v = 147
	w = dy
	x = dy
	goto a
a3:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto br
	}
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cZ, fG)
	a = m.M
	if fH == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	c0 = Fn8459(m, bf)
	a = m.M
	if c0 == 0 {
		goto ap
	}
	j = c0
	goto V
aq:
	s = d
	t = g
	u = h
	v = dx
	w = ac
	x = ad
	goto a
bs:
	dx = 154
	goto aq
a7:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if dv <= 1073741823 {
		goto bt
	}
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
a6:
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto ar
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto as
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	gd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ge = m.G28
	if gd == ge {
		goto bu
	}
	L = 0
	ab = j
	dj = b + 76
	dk = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	ac = Fn8453(m, ab, dj, dk)
	a = m.M
	if L == 0 {
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	if dm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto au
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	dr = 0
	if ac != 0 {
		goto bw
	}
	s = d
	t = g
	u = h
	v = 147
	w = 0
	x = dr
	goto a
a4:
	fJ = m.G26
	if bg != fJ {
		goto bx
	}
	fK = m.G26
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+44))
	fM = m.T0[fL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	av = fM
av:
	if av != 0 {
		k = av
		goto W
	}
	c2 = 0
	I = c2
	J = 148
	K = c2
	goto Y
bx:
	fN = m.G27
	if bg == fN {
		fO = m.G27
		fP = *(*int32)(unsafe.Add(a, uint32(fO)+44))
		fQ = m.T0[fP].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		av = fQ
		goto av
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[308])))
	fT = m.Env.PyObject_Format(m, l, fS)
	a = m.M
	av = fT
	goto av
a5:
	fV = m.G26
	if bh != fV {
		goto by
	}
	fW = m.G26
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+44))
	fY = m.T0[fX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aw = fY
aw:
	if aw != 0 {
		r = aw
		goto X
	}
	I = 0
	J = 148
	K = k
	goto Y
by:
	fZ = m.G27
	if bh == fZ {
		f0 = m.G27
		f1 = *(*int32)(unsafe.Add(a, uint32(f0)+44))
		f2 = m.T0[f1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aw = f2
		goto aw
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[308])))
	f5 = m.Env.PyObject_Format(m, c, f4)
	a = m.M
	aw = f5
	goto aw
bu:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < df {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = df + 1
bz:
	dg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dg + 1
bA:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	L = bm
	ab = bl
	dj = b + 72
	dk = 2
	goto bv
bw:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		s = d
		t = g
		u = h
		v = 152
		w = ac
		x = dr
		goto a
	}
	aA = Fn8502(m, ac, e, ad)
	a = m.M
	if aA == 0 {
		dx = 153
		goto aq
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto ay
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	du = Fn8503(m, ad, l)
	a = m.M
	if du == 0 {
		goto bs
	}
	ai = e
	bv = d
	bw = g
	bx = h
	by = ac
	bz = ad
	bA = du
	goto D
bt:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		s = d
		t = g
		u = h
		v = J
		w = az
		x = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
}
