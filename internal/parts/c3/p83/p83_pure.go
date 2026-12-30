//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p82"
	"unsafe"
)

func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c9, b, S, da, aN, ao, ap, aO, db, dc, aP, dd, aQ, de, aR, aq int32
	var aS, df, T, aT, ar, aU, dg, aV, dh, aW, as, aX, di, aY, dj, aZ int32
	var at, a0, U, a1, au, dk, V, dl, dm, dn, W, a2, a3, av, a4, do int32
	var a5, dp, dq, dr, X, a6, ds, a7, dt, du, dv, a8, dw, dx, Y, a9 int32
	var ba, dy, d, aw, ax, Z, ay, t, bb, bc, bd, dz, az, dA, D, be int32
	var aa, dB, dC, dD, ab, bf, bg, ac, bh, bi, ad, bj, bk, ae, bl, bm int32
	var af, bn, bo, bp, bq, dE, dF, dG, br, h, dH, dI, aA, aB, bs, bt int32
	var bu, bv, x, bw, E, bx, e, by, bz, bA, bB, bC, bD, bE, bF, dJ int32
	var dK, F, bG, bH, dL, dM, bI, dN, bJ, dO, dP, c, dQ, G, dR, dS int32
	var aC, dT, dU, dV, dW, bK, i, dX, dY, dZ, d0, d1, aD, bL, bM, bN int32
	var d2, H, d3, d4, aE, d5, d6, d7, bO, j, d8, d9, ea, eb, ec, aF int32
	var bP, bQ, ed, I, bR, bS, ee, bT, ef, bU, eg, eh, f, ei, J, ej int32
	var ek, aG, el, em, en, bV, k, eo, ep, eq, er, es, aH, bW, bX, et int32
	var K, bY, bZ, eu, ev, o, ew, b0, ex, b1, ey, ez, L, b2, b3, b4 int32
	var b5, b6, b7, b8, eA, aI, eB, N, b9, ca, eC, eD, eE, cb, l, eF int32
	var cc, eG, cd, eH, eI, O, u, v, ce, cf, cg, ch, ci, cj, ck, g int32
	var cl, eJ, aJ, eK, P, cm, cn, eL, eM, eN, co, n, eO, eP, aK, aL int32
	var cp, cq, cr, cs, ct, p, q, cu, eQ, w, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, y, z, A, cG, cH, cI, cJ, cK, B, C, r int32
	var s, cL, cM, cN, cO, cP, cQ, cR, cS, Q, ag, ah, cT, cU, cV, cW int32
	var ai, cX, cY, aj, cZ, c0, ak, c1, c2, al, c3, c4, am, c5, c6, an int32
	var c7, c8, R int32
	var aM, eR, eS, eT int64
	_, _ = dn, dD
	c9 = m.G0
	b = c9 - 128
	m.G0 = b
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	S = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = da
	eR = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eT
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto m
	}
	if ao == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 60468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 104833
	dB = m.G12
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, aa+104287, b)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bo
	if bo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	bp = m.G1
	Fn775(m, bp+60450, 47, bp+2437)
	a = m.M
	R = 0
e:
	m.G0 = b + 128
	return R
G:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
H:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto I
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == 0 {
		goto s
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto s
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		goto t
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c0
	if c0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto v
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c3 {
		goto v
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c4
	if c4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c5 {
		goto w
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c6
	if c6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		R = Q
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		R = Q
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	if c8 != 0 {
		R = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	R = Q
	goto e
J:
	cS = m.G1
	Fn775(m, cS+60450, cR, cS+2437)
	a = m.M
	Q = 0
	ag = cQ
	ah = d
	goto G
x:
	cQ = t
	cR = 56
	goto J
y:
	dH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dI = m.G21
	if dH == dI {
		goto am
	}
	x = 0
	bw = b + 100
	E = h
	bx = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	e = Fn778(m, E, bw, bx)
	a = m.M
	if x == 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if e == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bE + 1
ao:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	F = m.Env.PyObject_VectorcallMethod(m, dK, b+96, int32(-2147483647), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if F != 0 {
		goto ap
	}
	cQ = e
	cR = 57
	goto J
aq:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto ar
	}
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, bq, dF)
	a = m.M
	if dG == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	br = Fn777(m, az)
	a = m.M
	if br == 0 {
		goto x
	}
	h = br
	goto y
A:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bb + 1
as:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
at:
	bd = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5])))
	az = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[6])))
	dA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dz, az, dA)
	a = m.M
	if D == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		h = D
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = be + 1
	h = D
	goto y
E:
	if l2 != 1 {
		goto al
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	do = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a5 {
		goto av
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a5 + 1
av:
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	dr = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[4])))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	ds = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < a7 {
		goto ax
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = a7 + 1
ax:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	dv = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < a8 {
		goto ay
	}
	dw = m.G10
	*(*int32)(unsafe.Add(a, uint32(dw))) = a8 + 1
ay:
	dx = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dx
	Y = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	ba = m.G5
	dy = m.G10
	d = ba
	aw = X
	ax = Y
	Z = ba
	ay = dy
	goto A
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto d
F:
	db = m.G1
	dc = Fn822(m, l3, l1+l2<<2, b+96, b+64, l2, ao, db+60468)
	a = m.M
	if dc < 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP != 0 {
		aq = aP
		goto aA
	}
	dd = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < aQ {
		goto aB
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = aQ + 1
aB:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aq = aR
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS != 0 {
		ar = aS
		goto aC
	}
	df = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	ar = T
aC:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aU != 0 {
		as = aU
		goto aE
	}
	dg = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < aV {
		goto aF
	}
	dh = m.G5
	*(*int32)(unsafe.Add(a, uint32(dh))) = aV + 1
aF:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	as = aW
aE:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		at = aX
		goto aG
	}
	di = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aY {
		goto aH
	}
	dj = m.G10
	*(*int32)(unsafe.Add(a, uint32(dj))) = aY + 1
aH:
	aZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	at = aZ
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 != 0 {
		au = a0
		goto aI
	}
	U = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a1 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	au = U
aI:
	if l2 != 0 {
		d = as
		aw = ar
		ax = au
		Z = aq
		ay = at
		goto A
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dk != 0 {
		d = as
		aw = ar
		ax = au
		Z = aq
		ay = at
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 60468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 104833
	dl = m.G12
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, V+104287, b+32)
	a = m.M
	goto m
ak:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aO {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	goto F
am:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bs {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bs + 1
aL:
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	x = aB
	bw = b + 96
	E = aA
	bx = 2
	goto an
ap:
	dL = m.G5
	if Z == dL {
		goto aN
	}
	g = d
b:
	cl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[5])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[8])))
	eK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aJ, eK)
	a = m.M
	if P == 0 {
		goto aO
	}
	cm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cm {
		n = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cm + 1
	n = P
O:
	eO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eP = m.G21
	if eO == eP {
		goto aP
	}
	ct = b + 96 | 4
	p = n
	q = 0
	cu = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	eQ = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[9])))
	if w == 0 {
		goto aR
	}
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cv + 1
aS:
	cw = m.Env.PyObject_Vectorcall(m, p, ct, cu, w)
	a = m.M
	if q == 0 {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	cz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cz {
		goto P
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cA
	if cA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if cw != 0 {
		cM = cw
		cN = g
		goto aT
	}
	r = g
	s = 64
a:
	cL = m.G1
	Fn775(m, cL+60450, s, cL+2437)
	a = m.M
	cM = 0
	cN = r
aT:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto R
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	Q = cM
	ag = e
	ah = cN
	goto G
c:
	r = B
	s = C
	goto a
S:
	B = d
	C = 60
	goto c
T:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	B = cI
	C = cK
	goto c
f:
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cG {
		r = z
		s = A
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cH
	if cH != 0 {
		r = z
		s = A
		goto a
	}
	cI = z
	cJ = y
	cK = A
	goto T
aN:
	dM = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[10])))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bJ == 0 {
		goto aU
	}
	dO = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, e, bI)
	a = m.M
	c = dO
aV:
	if c != 0 {
		goto aW
	}
	B = d
	C = 59
	goto c
aU:
	dP = m.Env.PyObject_GetAttr(m, e, bI)
	a = m.M
	c = dP
	goto aV
aW:
	dQ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[11])))
	dR = m.G5
	if G != dR {
		goto aX
	}
	dS = m.G5
	if c != dS {
		goto g
	}
C:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto D
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	b8 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[5])))
	aI = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[12])))
	eB = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eA, aI, eB)
	a = m.M
	if N == 0 {
		goto aY
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		l = N
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9 + 1
	l = N
U:
	eF = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[13])))
	eG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if cd == 0 {
		goto aZ
	}
	eH = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	O = eH
a0:
	if O != 0 {
		goto a1
	}
	u = l
	v = 60
h:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		B = d
		C = v
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf == 0 {
		cI = d
		cJ = u
		cK = v
		goto T
	}
	r = d
	s = v
	goto a
V:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = ck
	goto b
a1:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		g = O
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		g = O
		goto b
	}
	ck = O
	goto V
X:
	if bN != 0 {
		goto C
	}
	d2 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[14])))
	d3 = m.G5
	if H != d3 {
		goto a2
	}
	d4 = m.G5
	if c != d4 {
		goto i
	}
	I = 1
j:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto Y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if I != 0 {
		goto D
	}
	ee = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[10])))
	ef = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bU == 0 {
		goto a3
	}
	eg = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, e, bT)
	a = m.M
	f = eg
a4:
	if f != 0 {
		goto a5
	}
	B = d
	C = 61
	goto c
g:
	bK = 59
	i = m.Env.PyObject_RichCompare(m, c, G, int32(2))
	a = m.M
	if i == 0 {
		u = c
		v = bK
		goto h
	}
	dX = m.G9
	if i == dX {
		goto Z
	}
	dY = m.G10
	if i == dY {
		goto Z
	}
	dZ = m.G5
	if i != dZ {
		goto a6
	}
Z:
	d0 = m.G9
	aD = base.B2i32(i == d0)
a7:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto aa
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if aD < 0 {
		u = c
		v = bK
		goto h
	}
	bN = aD
	goto X
aX:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = m.G29
	if aC == dT {
		goto g
	}
	dU = m.G28
	if aC != dU {
		goto a8
	}
	if c == G {
		goto C
	}
	goto g
a8:
	dV = m.G27
	if aC != dV {
		goto g
	}
	if c == G {
		goto C
	}
	dW = m.Env.PyUnicode_Equal(m, c, G)
	a = m.M
	bN = base.B2i32(dW != 0)
	goto X
a6:
	d1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aD = d1
	goto a7
a9:
	ed = m.Env.PyUnicode_Equal(m, c, H)
	a = m.M
	I = base.B2i32(ed != 0)
	goto j
i:
	bO = 59
	j = m.Env.PyObject_RichCompare(m, c, H, int32(2))
	a = m.M
	if j == 0 {
		u = c
		v = bO
		goto h
	}
	d8 = m.G9
	if j == d8 {
		goto ab
	}
	d9 = m.G10
	if j == d9 {
		goto ab
	}
	ea = m.G5
	if j != ea {
		goto ba
	}
ab:
	eb = m.G9
	aF = base.B2i32(j == eb)
bb:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto ac
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	if 0 <= aF {
		I = aF
		goto j
	}
	u = c
	v = bO
	goto h
a2:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = m.G29
	if aE == d5 {
		goto i
	}
	d6 = m.G28
	if aE != d6 {
		goto bc
	}
	if c != H {
		goto i
	}
	I = 1
	goto j
bc:
	d7 = m.G27
	if aE != d7 {
		goto i
	}
	if c != H {
		goto a9
	}
	I = 1
	goto j
ba:
	ec = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aF = ec
	goto bb
a3:
	eh = m.Env.PyObject_GetAttr(m, e, bT)
	a = m.M
	f = eh
	goto a4
a5:
	ei = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[15])))
	ej = m.G5
	if J != ej {
		goto bd
	}
	ek = m.G5
	if f != ek {
		goto k
	}
	K = 1
l:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto ad
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if K != 0 {
		goto be
	}
	g = d
	goto b
bf:
	et = m.Env.PyUnicode_Equal(m, f, J)
	a = m.M
	K = base.B2i32(et != 0)
	goto l
k:
	bV = 61
	k = m.Env.PyObject_RichCompare(m, f, J, int32(2))
	a = m.M
	if k != 0 {
		goto bg
	}
	y = f
	z = d
	A = bV
	goto f
bd:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	el = m.G29
	if aG == el {
		goto k
	}
	em = m.G28
	if aG != em {
		goto bh
	}
	if f != J {
		goto k
	}
	K = 1
	goto l
bh:
	en = m.G27
	if aG != en {
		goto k
	}
	if f != J {
		goto bf
	}
	K = 1
	goto l
bg:
	eo = m.G9
	if k == eo {
		goto ae
	}
	ep = m.G10
	if k == ep {
		goto ae
	}
	eq = m.G5
	if k != eq {
		goto bi
	}
ae:
	er = m.G9
	aH = base.B2i32(k == er)
bj:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto af
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if 0 <= aH {
		K = aH
		goto l
	}
	y = f
	z = d
	A = bV
	goto f
bi:
	es = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aH = es
	goto bj
be:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[12])))
	o = Fn767(m, ev)
	a = m.M
	if o == 0 {
		B = d
		C = 62
		goto c
	}
	ew = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[16])))
	ex = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if b1 == 0 {
		goto bk
	}
	ey = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, o, b0)
	a = m.M
	L = ey
bl:
	if L != 0 {
		goto bm
	}
	y = o
	z = d
	A = 62
	goto f
bk:
	ez = m.Env.PyObject_GetAttr(m, o, b0)
	a = m.M
	L = ez
	goto bl
bm:
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b2 {
		goto ag
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if b3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		g = L
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		g = L
		goto b
	}
	ck = L
	goto V
aY:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto bn
	}
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, ca, eD)
	a = m.M
	if eE == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cb = Fn777(m, aI)
	a = m.M
	if cb == 0 {
		goto S
	}
	l = cb
	goto U
aZ:
	eI = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	O = eI
	goto a0
aO:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ah
	}
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cn, eM)
	a = m.M
	if eN != 0 {
		goto bo
	}
	r = g
	s = 64
	goto a
ah:
	co = Fn777(m, aJ)
	a = m.M
	if co != 0 {
		n = co
		goto O
	}
	r = g
	s = 64
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
aP:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cp + 1
bp:
	cq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cq + 1
bq:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto ai
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	ct = b + 96
	p = aK
	q = aL
	cu = 2
	goto aQ
aR:
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto aj
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	cF = 64
	if q == 0 {
		r = g
		s = cF
		goto a
	}
	y = q
	z = g
	A = cF
	goto f
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, c6, b, c7, aq, ar, aJ, c8, c9, v, ab, da, db, dc, ac, aK int32
	var h, as, dd, aL, de, aM, df, ad, dg, dh, di, aN, aO, dj, n, aP int32
	var dk, aQ, aR, w, dl, aS, aT, dm, dn, aU, d, do, aV, aW, x, aX int32
	var aY, aZ, ae, dp, y, a0, dq, af, at, a1, a2, a3, a4, Q, F, a5 int32
	var a6, a7, R, a8, a9, ba, bb, bc, bd, be, bf, bg, ag, dr, au, z int32
	var ds, bh, av, bi, aw, bj, dt, A, i, j, du, bk, dv, bl, dw, dx int32
	var g, bm, dy, dz, bn, ax, dA, bo, bp, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, ay, bq, br, S, bs, bt, dL, c, ah, bu, bv, dM, e int32
	var dN, bw, dO, az, dP, bx, o, dQ, dR, dS, dT, dU, ai, by, bz, dV int32
	var T, aA, bA, aB, bB, bC, bD, bE, U, bF, aC, aD, aE, dW, dX, aF int32
	var bG, dY, dZ, V, bH, d0, d1, W, bI, aj, bJ, d2, d3, t, bK, bL int32
	var d4, d5, d6, d7, G, bM, bN, bO, d8, bP, d9, bQ, ea, eb, k, bR int32
	var bS, bT, ec, ed, X, bU, aG, bV, bW, bX, bY, bZ, b0, ee, b1, ef int32
	var b2, eg, eh, b3, b4, b5, b6, b7, b8, b9, ei, ca, ej, cb, ek, f int32
	var p, cc, H, q, I, J, el, cd, em, en, eo, ce, ep, eq, er, es int32
	var l, cf, cg, ch, ci, et, eu, ev, ew, ex, aH, cj, ck, ey, ak, B int32
	var cl, al, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, am, cB, cC, cD, cE, cF, cG, cH, ez, eA, cI, eB, eC, eD, eE int32
	var K, cJ, cK, cL, cM, cN, cO, r, s, an, cP, cQ, u, Y, L, ao int32
	var cR, cS, cT, cU, cV, C, D, cW, cX, cY, N, O, E, cZ, c0, ap int32
	var c1, c2, c3, Z, aa int32
	var eF, eG, eH, c4, c5 int64
	var eI, P float64
	_, _ = dc, di
	aI = 0
	c6 = m.G0
	b = c6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	c7 = m.G1
	eF = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eF
	if l3 == aI {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto c
	}
	if aq == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 57372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 104833
	dg = m.G12
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ad+104287, b)
	a = m.M
c:
	c3 = m.G1
	Fn3370(m, c3+57360, 72, c3+2398)
	a = m.M
	Z = 0
	aa = b
i:
	m.G0 = aa + 80
	return Z
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	if n != 0 {
		goto ah
	}
	aP = 0
	u = aP
	Y = aP
	L = b
j:
	ao = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if ao == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	cV = m.G1
	Fn3370(m, cV+57360, 86, cV+2398)
	a = m.M
	N = 0
	O = Y
	E = L
K:
	if O == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto p
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if ap == 0 {
		Z = N
		aa = E
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		Z = N
		aa = E
		goto i
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		Z = N
		aa = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Z = N
	aa = E
	goto i
ai:
	dj = m.Env.PyObject_GetAttr(m, h, aL)
	a = m.M
	n = dj
	goto J
aj:
	if v == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	dd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[18])))
	de = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if aM == as {
		goto ai
	}
	df = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, h, aL)
	a = m.M
	n = df
	goto J
H:
	if l2 != 1 {
		goto ag
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	h = ac
	goto q
I:
	c8 = m.G1
	c9 = Fn3425(m, l3, l1+l2<<2, b+56, b+52, l2, aq, c8+57372)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c9 < 0 {
		goto aj
	}
	if l2 != 0 {
		h = v
		goto q
	}
	if v != 0 {
		h = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 57372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 104833
	da = m.G12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ab+104287, b+32)
	a = m.M
	goto c
af:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	goto I
d:
	cW = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		N = cW
		O = C
		E = D
		goto K
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX + 1
	N = cY
	O = C
	E = D
	goto K
ah:
	dk = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[19])))
	w = m.Env.X_PyType_Lookup(m, aQ, aR)
	a = m.M
	if w == 0 {
		goto am
	}
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(dl)+136))
	if aS != 0 {
		goto an
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		d = w
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
	d = w
L:
	do = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[20])))
	x = m.Env.X_PyType_Lookup(m, aV, aW)
	a = m.M
	if x == 0 {
		goto ao
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+136))
	if aY != 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	y = x
	a0 = aX
ar:
	dq = m.G21
	if a0 == dq {
		goto as
	}
	Q = y
	F = 0
	a5 = b + 60
	a6 = -2147483648
at:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	R = Fn3384(m, Q, a5, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	if F == a7 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		goto M
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bb
	if bb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	if R == bc {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bd {
		goto N
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = be
	if be != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto O
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	au = dr
au:
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	if z == 0 {
		goto av
	}
	ds = m.G5
	if z != ds {
		goto aw
	}
av:
	bh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bh != 0 {
		au = bh
		goto au
	}
	av = 0
	A = av
	i = av
	j = av
ax:
	du = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[21])))
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bl == 0 {
		goto ay
	}
	dw = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, h, bk)
	a = m.M
	g = dw
az:
	if g == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G28
	dz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[22])))
	if bm != dy {
		goto aA
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ax&1 == 0 {
		goto aB
	}
	dA = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = dA
f:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto aC
	}
	if 1073741823 < ah {
		goto P
	}
	bu = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bv
	dM = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[23])))
	dN = m.G5
	if e == dN {
		goto Q
	}
	if c == e {
		t = e
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dO = m.G29
	if bw != dO {
		goto aD
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(az) {
		goto aE
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_le(P, base.F64_convert_i32_s(dP*(1-az&3))) == 0 {
		goto e
	}
	t = e
b:
	bK = Fn3432(m, c, t)
	a = m.M
	if 0 <= bK {
		goto aF
	}
	f = c
	p = 89
a:
	cc = m.G1
	Fn3370(m, cc+57360, p, cc+2398)
	a = m.M
	Fn3371(m, ag, b+72, b+68, b+76)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if J == 0 {
		B = q
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(el)+64))
	if cd != 0 {
		goto aG
	}
	em = m.Env.PyObject_Call(m, d, J, int32(0))
	a = m.M
	l = em
R:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		goto T
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if l == 0 {
		B = q
		goto t
	}
	et = m.G9
	if l == et {
		goto U
	}
	eu = m.G10
	if l == eu {
		goto U
	}
	ev = m.G5
	if l != ev {
		goto aH
	}
U:
	ew = m.G9
	aH = base.B2i32(l == ew)
aI:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	if aH < 0 {
		B = q
		goto t
	}
	if aH != 0 {
		goto aJ
	}
	ey = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3423(m, ey, H, q, I)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	B = ak
t:
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = A
	if al == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto v
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if i == 0 {
		r = B
		s = f
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		r = B
		s = f
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		r = B
		s = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = B
	s = f
g:
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		u = r
		Y = s
		L = b
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		u = r
		Y = s
		L = b
		goto j
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cQ
	if cQ != 0 {
		u = r
		Y = s
		L = b
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	u = r
	Y = s
	L = b
	goto j
W:
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	C = cN
	D = b
	goto d
w:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if K != 0 {
		goto aK
	}
	r = 0
	s = c
	goto g
aL:
	ez = m.G1
	eA = m.Env.Py_EnterRecursiveCall(m, ez+11065)
	a = m.M
	if eA != 0 {
		goto Y
	}
	cI = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, d, ca, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cI != 0 {
		K = cI
		goto w
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto Y
	}
	eC = m.G1
	eD = m.G19
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+43629)
	a = m.M
Y:
	K = 0
	goto w
e:
	ee = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[21])))
	ef = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ef)+76))
	if b2 == 0 {
		goto aM
	}
	eg = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, h, b1, c)
	a = m.M
	b3 = eg
aN:
	if 0 <= b3 {
		goto aO
	}
	f = c
	p = 92
	goto a
Z:
	if bJ == 0 {
		goto e
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[23])))
	t = d3
	goto b
l:
	bJ = base.B2i32(aj < 1)
	goto Z
x:
	if W == 0 {
		t = e
		goto b
	}
	if T&2 != 0 {
		goto aP
	}
	bI = W
aQ:
	aj = bI
	goto l
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = d0 - d1
	goto x
k:
	f = 0
	p = 87
	goto a
aS:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bo != 0 {
		goto aT
	}
	bt = bs
aU:
	dL = m.Env.PyLong_FromLong(m, bt+-1)
	a = m.M
	c = dL
	goto f
h:
	r = S
	s = 0
	goto g
an:
	aU = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, w, n, aQ)
	a = m.M
	if aU != 0 {
		d = aU
		goto L
	}
	S = 0
	goto h
am:
	dm = m.G4
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetObject(m, dn, aR)
	a = m.M
	S = 0
	goto h
s:
	ay = 0
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		S = ay
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		S = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = ay
	goto h
ao:
	dJ = m.G4
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetObject(m, dK, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto s
ap:
	ae = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, x, n, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	if ae == 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	y = ae
	a0 = dp
	goto ar
as:
	af = *(*int32)(unsafe.Add(a, uint32(y)+8))
	at = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aV:
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto aa
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	Q = af
	F = at
	a5 = b + 56
	a6 = 1
	goto at
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bi + 1
aX:
	aw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bj {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bj + 1
aY:
	dt = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	i = dt
	j = aw
	goto ax
ay:
	dx = m.Env.PyObject_GetAttr(m, h, bk)
	a = m.M
	g = dx
	goto az
aA:
	dG = m.G29
	if bm != dG {
		goto aZ
	}
	eI = *(*float64)(unsafe.Add(a, uint32(g)+8))
	dH = m.Env.PyFloat_FromDouble(m, base.F64_add(eI, float64(-1)))
	a = m.M
	c = dH
	goto f
aB:
	bo = ax & 2
	bp = int32(uint32(ax) >> 3)
	if bp == 1 {
		goto aS
	}
	if bp != 2 {
		goto a0
	}
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	c4 = eG<<30 | eH
	if bo != 0 {
		goto a1
	}
	c5 = c4
a2:
	dB = m.Env.PyLong_FromLongLong(m, c5+-1)
	a = m.M
	c = dB
	goto f
a0:
	dC = m.G28
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+48))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dF = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, g, bn)
	a = m.M
	c = dF
	goto f
a1:
	c5 = 0 - c4
	goto a2
aZ:
	dI = m.Env.PyNumber_Subtract(m, g, bn)
	a = m.M
	c = dI
	goto f
aT:
	bt = 0 - bs
	goto aU
aC:
	if 1073741823 < ah {
		goto k
	}
	bH = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
m:
	if 0 <= V {
		bJ = V
		goto Z
	}
	f = c
	p = 88
	goto a
Q:
	dY = m.Env.PyObject_RichCompare(m, c, e, int32(1))
	a = m.M
	dZ = Fn3431(m, dY)
	a = m.M
	V = dZ
	goto m
aD:
	dV = m.G28
	if bw != dV {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if T != aA {
		goto a3
	}
	U = int32(uint32(T) >> 3)
a4:
	if U == 0 {
		t = e
		goto b
	}
	if U == 1 {
		goto aR
	}
	bF = U<<2 + 8
	aC = U
	aD = c + bF
	aE = e + bF
a5:
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = dW - dX
	if uint32(aC) < 2 {
		W = aF
		goto x
	}
	bG = -4
	if aF == 0 {
		aC = aC + -1
		aD = aD + bG
		aE = aE + bG
		goto a5
	}
	W = aF
	goto x
aE:
	if uint64(base.I64_reinterpret_f64(P)<<1) < 18437736874454810624 {
		goto a6
	}
	if base.F64_le(P, float64(0)) != 0 {
		t = e
		goto b
	}
	goto e
a6:
	bx = az & 3
	if base.F64_ge(P, float64(0)) == 0 {
		goto a7
	}
	if 1 < uint32(bx) {
		goto e
	}
	if base.F64_lt(P, float64(1.073741824e+09)) != 0 {
		t = e
		goto b
	}
a8:
	o = m.Env.PyObject_RichCompare(m, c, e, int32(1))
	a = m.M
	if o != 0 {
		goto a9
	}
	f = c
	p = 88
	goto a
a7:
	if bx == 0 {
		t = e
		goto b
	}
	if base.F64_gt(P, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto a8
a9:
	dQ = m.G9
	if o == dQ {
		goto ab
	}
	dR = m.G10
	if o == dR {
		goto ab
	}
	dS = m.G5
	if o != dS {
		goto ba
	}
ab:
	dT = m.G9
	ai = base.B2i32(o == dT)
bb:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		V = ai
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		V = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	V = ai
	goto m
ba:
	dU = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	ai = dU
	goto bb
a3:
	bA = 3
	aB = T & bA
	bB = aA & bA
	if !(uint32(aB) <= uint32(bB)) {
		aj = -1
		goto l
	}
	if !(uint32(bB) <= uint32(aB)) {
		aj = 1
		goto l
	}
	bC = 3
	bD = int32(uint32(T) >> (uint(bC) % 32))
	bE = (bD - int32(uint32(aA)>>(uint(bC)%32))) * (1 - aB)
	if bE != 0 {
		aj = bE
		goto l
	}
	U = bD
	goto a4
aP:
	bI = 0 - W
	goto aQ
aF:
	if bK == 0 {
		goto bc
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d5
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	G = Fn3384(m, d7, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bM = 90
	if G == bL {
		f = c
		p = bM
		goto a
	}
	Fn3433(m, G)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto ac
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bO
	if bO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f = c
	p = bM
	goto a
bc:
	d8 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[18])))
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bQ == 0 {
		goto bd
	}
	ea = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, h, bP)
	a = m.M
	k = ea
be:
	bR = 91
	if k == 0 {
		f = c
		p = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bS + 1
bf:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	X = m.Env.PyObject_VectorcallMethod(m, ed, b+56, int32(-2147483647), bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU < 1073741824 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
y:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	if X == bY {
		f = c
		p = bR
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bZ {
		goto ad
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b0
	if b0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto e
bd:
	eb = m.Env.PyObject_GetAttr(m, h, bP)
	a = m.M
	k = eb
	goto be
bg:
	aG = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bW = aG
bi:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto y
bh:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto y
	}
	bW = bV
	goto bi
aM:
	eh = m.Env.PyObject_SetAttr(m, h, b1, c)
	a = m.M
	b3 = eh
	goto aN
aO:
	if j == 0 {
		goto z
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if A == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	ei = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[26])))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ej)+64))
	if cb != 0 {
		goto aL
	}
	ek = m.Env.PyObject_Call(m, d, ca, int32(0))
	a = m.M
	K = ek
	goto w
aJ:
	if H == 0 {
		goto C
	}
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto C
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	if q == cu {
		goto D
	}
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	if I == cx {
		goto E
	}
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = A
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	if am == cB {
		goto F
	}
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cC {
		goto F
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cD
	if cD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	if j == 0 {
		goto G
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if i == 0 {
		C = f
		D = b
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		C = f
		D = b
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH == 0 {
		cN = f
		cO = i
		goto W
	}
	C = f
	D = b
	goto d
aG:
	en = m.G1
	eo = m.Env.Py_EnterRecursiveCall(m, en+11065)
	a = m.M
	if eo != 0 {
		goto ae
	}
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, d, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ce != 0 {
		l = ce
		goto R
	}
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep != 0 {
		goto ae
	}
	eq = m.G1
	er = m.G19
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	m.Env.PyErr_SetString(m, es, eq+43629)
	a = m.M
ae:
	l = 0
	goto R
aH:
	ex = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aH = ex
	goto aI
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cL {
		C = c
		D = b
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cM
	if cM != 0 {
		C = c
		D = b
		goto d
	}
	cN = c
	cO = K
	goto W
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, d6, b, bA, bB, aV, aW, bC, aX, bD, aY, bE, d7, bF, d8, bG int32
	var aq, bH, ar, d9, aZ, ea, as, bI, a0, a1, bJ, a2, bK, at, bL, S int32
	var eb, bM, bN, ec, ed, ee, j, ef, bO, au, a3, eg, bP, eh, ei, c int32
	var bQ, bR, bS, ej, ek, G, el, em, d, T, bT, bU, bV, en, eo, U int32
	var V, bW, bX, a4, a5, bY, bZ, B, q, av, aw, ep, eq, ax, b0, b1 int32
	var b2, b3, a6, b4, b5, b6, er, a7, es, W, b7, b8, et, eu, ev, b9 int32
	var i, ca, ew, ex, X, Y, cb, cc, a8, a9, cd, ce, ay, C, r, az int32
	var cf, H, cg, ch, ci, cj, ck, cl, Z, cm, cn, co, cp, cq, ey, ez int32
	var ba, bb, cr, cs, ct, cu, aa, I, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, bc, cE, e, J, cF, f, cG, cH, cI, eA, eB, ab, ac, cJ, cK int32
	var bd, be, cL, cM, aA, D, s, aB, cN, aC, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, g, cW, cX, eC, eD, ad, ae, cY, cZ, bf, bg, c0, c1, aD int32
	var E, t, aE, c2, aF, c3, c4, c5, c6, c7, c8, c9, da, db, eE, bh int32
	var eF, af, dc, dd, eG, eH, eI, de, h, bi, ag, eJ, eK, ah, ai, df int32
	var dg, bj, bk, dh, di, aG, u, F, aH, K, dj, dk, dl, dm, dn, do int32
	var aI, dp, aJ, aj, ak, al, am, an, ao, dq, dr, ds, dt, bl, du, dv int32
	var dw, dx, dy, dz, dA, bm, dB, dC, dD, aK, aL, aM, dE, bn, dF, L int32
	var bo, bp, bq, br, bs, bt, v, w, x, y, z, dG, bu, bv, bw, bx int32
	var by, bz, N, O, P, Q, R, dH, k, l, n, o, p, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, A, aN, dS, dT, aO, dU, dV, aP, dW int32
	var dX, dY, aQ, eL, eM, eN, aR, dZ, d0, aS, d1, d2, aT, d3, d4, d5 int32
	var ap int32
	var eO, eP int64
	_, _, _ = eb, ee, eN
	aU = 0
	d6 = m.G0
	b = d6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bA = m.G1
	eO = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aU {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto h
	}
	if aV == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 13995
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 21920
	eb = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aj
	}
	bM = S + 5130
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	if l2 < 2 {
		goto al
	}
	bN = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	ec = m.G12
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, S+104287, b)
	a = m.M
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS == 0 {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d1 {
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d2
	if d2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d3 {
		goto j
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d4
	if d4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	d5 = m.G1
	Fn3622(m, d5+13981, 254, d5+2194)
	a = m.M
	ap = 0
f:
	m.G0 = b + 96
	return ap
h:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dZ {
		goto e
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d0
	if d0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 13995
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 21920
	eL = m.G12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, aQ+104287, b+32)
	a = m.M
	goto h
b:
	ef = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[29])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eg = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bP == 0 {
		goto an
	}
	eh = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, a3, bO)
	a = m.M
	c = eh
ao:
	if c == 0 {
		goto ap
	}
	bQ = 0
	bR = Fn3742(m, au, j)
	a = m.M
	if bQ <= bR {
		goto aq
	}
	bu = 261
J:
	bv = 0
	bw = bv
	bx = bv
	by = bu
	bz = bv
K:
	N = 0
	O = bw
	P = bx
	Q = by
	R = bz
c:
	dH = m.G1
	Fn3622(m, dH+13981, Q, dH+2194)
	a = m.M
	k = N
	l = O
	n = P
	o = bQ
	p = R
d:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if k == 0 {
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dK {
		goto k
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	if dL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dO {
		goto m
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dP
	if dP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if l == 0 {
		A = o
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dQ {
		A = o
		goto g
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dR
	if dR != 0 {
		A = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = o
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aN == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aO == 0 {
		goto o
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dU {
		goto o
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dV
	if dV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP == 0 {
		ap = A
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dW {
		ap = A
		goto f
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dX
	if dX != 0 {
		ap = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ap = A
	goto f
E:
	switch l2 + -2 {
	case 0:
		a0 = aU
		goto M
	case 1:
		goto ar
	default:
		goto ai
	}
F:
	d7 = m.G1
	bF = 0
	d8 = Fn3708(m, l3, l1+l2<<2, b+64, b+80, l2, aV, d7+13995, bF)
	a = m.M
	if d8 < bF {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		ar = bG
		goto as
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = aq
as:
	if 1 < uint32(l2) {
		j = ar
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if d9 == 0 {
		dY = l2
		goto I
	}
	aZ = l2 + 1
	if aZ == 2 {
		j = ar
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b+80+aZ<<2)))
	if ea == 0 {
		dY = aZ
		goto I
	}
	j = ar
	goto b
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	goto F
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto G
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bC + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	goto H
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bJ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bK + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	if a0 != 0 {
		j = a0
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	j = at
	goto b
ar:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bI {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bI + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	a0 = as
	goto M
aj:
	bM = S + 5883
	goto ak
al:
	bN = 2
	goto am
an:
	ei = m.Env.PyObject_GetAttr(m, a3, bO)
	a = m.M
	c = ei
	goto ao
a:
	dG = m.G1
	Fn3622(m, dG+13981, w, dG+2194)
	a = m.M
	k = v
	l = x
	n = y
	o = 0
	p = z
	goto d
p:
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	v = bo
	w = bq
	x = br
	y = bs
	z = bt
	goto a
N:
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dE <= 1073741823 {
		goto aB
	}
	bn = 0
	v = bn
	w = aL
	x = bn
	y = bn
	z = aM
	goto a
O:
	dD = 0
	N = d
	O = dB
	P = dD
	Q = dC
	R = dD
	goto c
q:
	dB = bm
	dC = 266
	goto O
r:
	N = 0
	O = g
	P = f
	Q = 272
	R = e
	goto c
ap:
	dA = m.G1
	Fn3622(m, dA+13981, 260, dA+2194)
	a = m.M
	A = 0
	goto g
aq:
	if bR == 0 {
		goto aC
	}
	bS = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[31])))
	G = Fn3604(m, ek, b+64, 1)
	a = m.M
	if G != 0 {
		goto aD
	}
	bu = 262
	goto J
aE:
	dw = *(*int32)(unsafe.Add(a, uint32(h)))
	if dw <= 1073741823 {
		goto aF
	}
	v = 0
	w = 272
	x = g
	y = f
	z = e
	goto a
aG:
	bl = 0
	du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < du {
		k = bl
		l = g
		n = f
		o = aI
		p = e
		goto d
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dv
	if dv != 0 {
		k = bl
		l = g
		n = f
		o = aI
		p = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	k = bl
	l = g
	n = f
	o = aI
	p = e
	goto d
P:
	dq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dq {
		goto Q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dr
	if dr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Q:
	if ak == 0 {
		v = aj
		w = al
		x = am
		y = an
		z = ao
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ds {
		v = aj
		w = al
		x = am
		y = an
		z = ao
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dt
	if dt == 0 {
		bo = aj
		bp = ak
		bq = al
		br = am
		bs = an
		bt = ao
		goto p
	}
	v = aj
	w = al
	x = am
	y = an
	z = ao
	goto a
aC:
	e = m.Env.PyNumber_Remainder(m, j, au)
	a = m.M
	if e != 0 {
		goto aH
	}
	bu = 267
	goto J
aD:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[30])))
	d = Fn3605(m, G, em)
	a = m.M
	if d == 0 {
		aK = G
		aL = 262
		aM = 0
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
	if T == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
aI:
	en = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G21
	if en == eo {
		goto aJ
	}
	B = d
	q = 0
	av = b + 68
	aw = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eq
	ax = Fn3608(m, B, av, aw)
	a = m.M
	if q == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	a6 = 0
	if ax != 0 {
		goto aK
	}
	dB = a6
	dC = 263
	goto O
aJ:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bX + 1
aM:
	a4 = 2
	a5 = b + 64
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		B = U
		q = V
		av = a5
		aw = a4
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		B = U
		q = V
		av = a5
		aw = a4
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = U
	q = V
	av = a5
	aw = a4
	goto t
aK:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	b6 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[33])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[34])))
	es = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, er, a7, es)
	a = m.M
	if W == 0 {
		goto aN
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		i = W
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b7 + 1
	i = W
U:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
aO:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G21
	if ew == ex {
		goto aP
	}
	ay = b + 68
	C = c
	r = 0
	az = -2147483648
v:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	H = Fn3608(m, C, ay, az)
	a = m.M
	if r == cf {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if H != 0 {
		goto aQ
	}
	ck = 0
	cm = ck
	cn = ck
aR:
	co = 0
	aJ = i
	aj = d
	ak = cm
	al = 266
	am = cn
	an = co
	ao = co
	goto P
aN:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto aS
	}
	et = m.G16
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, b8, eu)
	a = m.M
	if ev == 0 {
		bm = a6
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	b9 = Fn3625(m, a7)
	a = m.M
	if b9 == 0 {
		bm = a6
		goto q
	}
	i = b9
	goto U
aP:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cc + 1
aU:
	a8 = 1
	a9 = b + 64
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		ay = a9
		C = X
		r = Y
		az = a8
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		ay = a9
		C = X
		r = Y
		az = a8
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = a9
	C = X
	r = Y
	az = a8
	goto v
aV:
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = m.G21
	if ey == ez {
		goto aW
	}
	aa = i
	I = 0
	cv = b + 68
	cw = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	cx = Fn3608(m, aa, cv, cw)
	a = m.M
	if I == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cA {
		goto X
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cB
	if cB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto Y
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	bc = 0
	if cx == bc {
		bm = bc
		goto q
	}
	cE = 0
	k = d
	l = bc
	n = cE
	o = cx
	p = cE
	goto d
aQ:
	cl = 0
	Z = Fn3749(m, H, au, cl)
	a = m.M
	if Z != 0 {
		goto aV
	}
	cm = H
	cn = cl
	goto aR
aW:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cr {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cr + 1
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cs + 1
aZ:
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto Z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	aa = ba
	I = bb
	cv = b + 64
	cw = 2
	goto aX
aH:
	J = Fn3750(m, j, e)
	a = m.M
	if J == 0 {
		cF = 0
		bw = cF
		bx = cF
		by = 268
		bz = e
		goto K
	}
	f = m.Env.PyNumber_TrueDivide(m, J, j)
	a = m.M
	if f == 0 {
		aK = J
		aL = 268
		aM = e
		goto N
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
a0:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G21
	if eA == eB {
		goto a1
	}
	aA = b + 68
	D = c
	s = 0
	aB = -2147483648
y:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aC = Fn3608(m, D, aA, aB)
	a = m.M
	if s == cN {
		goto z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	if aC != 0 {
		goto a2
	}
	bw = 0
	bx = f
	by = 269
	bz = e
	goto K
a1:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ + 1
a3:
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK + 1
a4:
	bd = 1
	be = b + 64
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		aA = be
		D = ab
		s = ac
		aB = bd
		goto y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		aA = be
		D = ab
		s = ac
		aB = bd
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aA = be
	D = ab
	s = ac
	aB = bd
	goto y
a2:
	cS = 0
	cT = 270
	cU = Fn3742(m, aC, f)
	a = m.M
	if !(cS <= cU) {
		N = cS
		O = aC
		P = f
		Q = cT
		R = e
		goto c
	}
	cV = b + 68
	g = aC
	cW = cU
a5:
	if cW == 0 {
		goto a6
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cX + 1
a7:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = m.G21
	if eC == eD {
		goto a8
	}
	aD = -2147483648
	E = c
	t = 0
	aE = cV
A:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aF = Fn3608(m, E, aE, aD)
	a = m.M
	if t == c2 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	if aF != 0 {
		goto a9
	}
	N = 0
	O = g
	P = f
	Q = 271
	R = e
	goto c
a6:
	db = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[33])))
	bh = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[34])))
	eF = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eE, bh, eF)
	a = m.M
	if af == 0 {
		goto ba
	}
	dc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dc {
		h = af
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dc + 1
	h = af
ad:
	bi = 0
	ag = Fn3749(m, g, j, bi)
	a = m.M
	if ag == bi {
		goto aE
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eK = m.G21
	if eJ == eK {
		goto bb
	}
	aG = -2147483647
	u = bi
	F = h
	aH = cV
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	K = Fn3608(m, F, aH, aG)
	a = m.M
	if u == 0 {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	dl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dl {
		goto ae
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dm
	if dm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto af
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
af:
	if K == 0 {
		goto r
	}
	aI = m.Env.PyNumber_Remainder(m, K, au)
	a = m.M
	if aI != 0 {
		goto aG
	}
	dp = 0
	aJ = K
	aj = dp
	ak = dp
	al = 272
	am = g
	an = f
	ao = e
	goto P
bc:
	N = c9
	O = aF
	P = f
	Q = cT
	R = e
	goto c
a8:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cY + 1
bd:
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cZ + 1
be:
	bf = 1
	bg = b + 64
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		aD = bf
		E = ad
		t = ae
		aE = bg
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		aD = bf
		E = ad
		t = ae
		aE = bg
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = bf
	E = ad
	t = ae
	aE = bg
	goto A
a9:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	c9 = 0
	da = Fn3742(m, aF, f)
	a = m.M
	if c9 <= da {
		g = aF
		cW = da
		goto a5
	}
	goto bc
ba:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bf
	}
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, dd, eH)
	a = m.M
	if eI == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	de = Fn3625(m, bh)
	a = m.M
	if de == 0 {
		goto r
	}
	h = de
	goto ad
bb:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	df = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < df {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = df + 1
bg:
	dg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dg {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dg + 1
bh:
	bj = 2
	bk = b + 64
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		aG = bj
		u = ai
		F = ah
		aH = bk
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		aG = bj
		u = ai
		F = ah
		aH = bk
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aG = bj
	u = ai
	F = ah
	aH = bk
	goto C
aF:
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dx
	dy = 0
	dz = 272
	if dx != 0 {
		v = dy
		w = dz
		x = g
		y = f
		z = e
		goto a
	}
	bo = dy
	bp = h
	bq = dz
	br = g
	bs = f
	bt = e
	goto p
aB:
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	L = 0
	if dF != 0 {
		v = L
		w = aL
		x = L
		y = L
		z = aM
		goto a
	}
	bo = L
	bp = aK
	bq = aL
	br = L
	bs = L
	bt = aM
	goto p
}
func Fn4136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c8, b, ao, c9, ap, aq, aM, ar, aN, as, aO, at, aP, da, db, aQ int32
	var dc, aR, dd, aS, I, de, au, df, av, dg, X, aT, aw, ax, aU, ay int32
	var aV, az, aW, dh, aX, di, aY, J, dj, aZ, a0, dk, dl, dm, s, a1 int32
	var Y, d, Z, dn, aA, z, do, a2, aB, a3, aC, a4, dp, F, n, o int32
	var dq, a5, dr, a6, ds, dt, e, a7, du, dv, f, a8, a9, ba, bb, bc int32
	var bd, be, dw, dx, dy, dz, c, bf, bg, bh, bi, aD, bj, bk, bl, bm int32
	var bn, bo, dA, bp, dB, bq, dC, br, bs, bt, bu, bv, A, bw, dD, aa int32
	var B, t, dE, bx, dF, dG, dH, dI, dJ, aE, by, aF, bz, dK, bA, aG int32
	var bB, dL, dM, aH, aI, G, bC, dN, dO, u, bD, bE, bF, bG, dP, dQ int32
	var bH, dR, dS, dT, dU, bI, dV, dW, K, bJ, bK, dX, bL, bM, p, q int32
	var bN, ab, bO, bP, bQ, bR, L, bS, bT, dY, v, bU, bV, bW, bX, bY int32
	var dZ, d0, bZ, N, b0, b1, b2, b3, b4, d1, d2, b5, O, b6, b7, b8 int32
	var b9, ca, d3, cb, d4, cc, d5, d6, w, cd, ce, cf, cg, ch, d7, x int32
	var ci, d8, d9, g, cj, ck, cl, cm, cn, co, ea, cp, eb, cq, ec, ed int32
	var C, ee, cr, ef, cs, eg, eh, D, ct, cu, ei, cv, cw, cx, cy, cz int32
	var cA, cB, cC, P, Q, H, cD, cE, i, j, k, cF, R, S, T, U int32
	var cG, cH, r, l, E, ac, cI, cJ, ad, cK, cL, cM, cN, cO, ej, aJ int32
	var aK, ae, cP, h, y, af, cQ, cR, ag, cS, cT, ah, cU, cV, ai, cW int32
	var cX, aL, aj, ek, el, em, ak, cY, cZ, al, c0, c1, am, c2, c3, an int32
	var c4, c5, c6, V, W int32
	var c7, en, eo int64
	_, _, _, _ = dj, dm, dU, em
	c8 = m.G0
	b = c8 - 144
	m.G0 = b
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c7
	ao = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c9
	en = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	if l3 == 0 {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto l
	}
	if ap == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 3169
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21920
	dj = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aj
	}
	aZ = J + 5130
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 3 {
		goto al
	}
	a0 = 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	dk = m.G12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, J+104287, b)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if al == 0 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c0 {
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c1
	if c1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	c6 = m.G1
	Fn4053(m, c6+3141, 258, c6+1180)
	a = m.M
	V = b
	W = 0
h:
	m.G0 = V + 144
	return W
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak == 0 {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		goto g
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 3169
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 21920
	ek = m.G12
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aj+104287, b+48)
	a = m.M
	goto l
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	aA = dn
an:
	z = *(*int32)(unsafe.Add(a, uint32(aA)))
	if z == 0 {
		goto ao
	}
	do = m.G5
	if z != do {
		goto ap
	}
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if a2 != 0 {
		aA = a2
		goto an
	}
	aB = 0
	F = aB
	n = aB
	o = aB
aq:
	dq = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[38])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if a6 == 0 {
		goto ar
	}
	ds = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	e = ds
as:
	if e != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
i:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	bw = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	dD = m.G34
	aa = 260
	if bw == A {
		p = A
		q = aa
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	t = *(*int32)(unsafe.Add(a, uint32(dD)))
	if B == t {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dE)+84))
	if bx&67108864 == 0 {
		goto au
	}
	dF = Fn4094(m, B, t)
	a = m.M
	aH = dF
H:
	if aH == 0 {
		p = A
		q = aa
		goto d
	}
q:
	aI = m.G1
	Fn4053(m, aI+3141, 260, aI+1180)
	a = m.M
	Fn4096(m, Z, b+132, b+136, b+140)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[39])))
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bC + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	u = m.Env.PyObject_VectorcallMethod(m, dO, b+80, int32(-2147483646), int32(0))
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	bF = 262
	if u == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dP = m.G27
	if bG == dP {
		goto J
	}
	dQ = m.G5
	if u == dQ {
		goto J
	}
	bH = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dR
	dS = m.G12
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, bH+21685, b+32)
	a = m.M
	p = u
	q = bF
d:
	bN = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = F
	if ab == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	L = 0
	if o == L {
		i = L
		j = p
		k = q
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		i = L
		j = p
		k = q
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		i = L
		j = p
		k = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = L
	j = p
	k = q
a:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cF == 0 {
		r = i
		l = j
		E = k
		goto c
	}
	R = i
	S = cF
	T = j
	U = k
K:
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		r = R
		l = T
		E = U
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		r = R
		l = T
		E = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	r = R
	l = T
	E = U
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ac == 0 {
		goto t
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto t
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ad == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if l == 0 {
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cN
	if cN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	cO = m.G1
	Fn4053(m, cO+3141, E, cO+1180)
	a = m.M
	if r != 0 {
		goto aw
	}
	h = b
	y = 0
j:
	af = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if af == 0 {
		goto w
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cQ {
		goto w
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cR
	if cR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if ag == 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto x
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if ah == 0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto y
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+124))
	if ai == 0 {
		V = h
		W = y
		goto h
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		V = h
		W = y
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		V = h
		W = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	V = h
	W = y
	goto h
C:
	switch l2 + -3 {
	case 0:
		aw = 0
		goto L
	case 1:
		goto ax
	default:
		goto ai
	}
D:
	da = m.G1
	db = Fn4093(m, l3, l1+l2<<2, b+80, b+112, l2, ap, da+3169)
	a = m.M
	if db < 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ != 0 {
		I = aQ
		goto ay
	}
	dc = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < aR {
		goto az
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = aR + 1
az:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	I = aS
ay:
	if 2 < uint32(l2) {
		s = I
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if de != 0 {
		goto aA
	}
	aL = l2
	goto p
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	goto D
F:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto E
G:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto F
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto G
aA:
	au = l2 + 1
	if au == 3 {
		s = I
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(b+112+au<<2)))
	if df == 0 {
		aL = au
		goto p
	}
	av = l2 + 2
	if av == 3 {
		s = I
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b+112+av<<2)))
	if dg == 0 {
		aL = av
		goto p
	}
	s = I
	goto b
L:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aV {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aV + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aW {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aW + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	if aw != 0 {
		s = aw
		goto b
	}
	dh = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aX {
		goto aI
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = aX + 1
aI:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	s = aY
	goto b
ax:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aT + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	aw = X
	goto L
aj:
	aZ = J + 5883
	goto ak
al:
	a0 = 3
	goto am
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3 + 1
aK:
	aC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a4 + 1
aL:
	dp = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	F = z
	n = aC
	o = dp
	goto aq
ar:
	dt = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	e = dt
	goto as
M:
	if 1073741823 < aK {
		h = b
		y = ae
		goto j
	}
	cP = aK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cP
	if cP != 0 {
		h = b
		y = ae
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	h = b
	y = ae
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	bU = 0
	if v != 0 {
		goto aM
	}
	r = c
	l = bU
	E = 263
	goto c
aN:
	dY = m.Env.PyObject_GetAttr(m, c, bp)
	a = m.M
	v = dY
	goto N
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	f = m.Env.PyObject_VectorcallMethod(m, dv, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto O
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	if f == ba {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	if bd == 0 {
		goto Q
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		goto Q
	}
	dw = m.T0[be].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	c = dw
R:
	if c == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto S
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto T
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	if n == aD {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto z
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if F == 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto A
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	if o == 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	dA = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[42])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bq == 0 {
		goto aN
	}
	dC = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, c, bp)
	a = m.M
	v = dC
	goto N
P:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto U
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	if f == bt {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto i
Q:
	if bc == 0 {
		goto aP
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if dx != 0 {
		dy = Fn4118(m, e, f)
		a = m.M
		c = dy
		goto R
	}
aP:
	dz = Fn4119(m, e, f)
	a = m.M
	c = dz
	goto R
au:
	dG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	if -1 < dH {
		goto k
	}
	if -1 < bx {
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if dI&1073741824 == 0 {
		goto k
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if dJ&64 == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aE == 0 {
		goto aQ
	}
	by = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if by < 1 {
		p = A
		q = aa
		goto d
	}
	aF = aE + 16
	bz = by
aR:
	dK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dK == t {
		goto q
	}
	bA = bz + -1
	if bA == 0 {
		p = A
		q = aa
		goto d
	}
	aF = aF + 4
	bz = bA
	goto aR
k:
	dM = m.Env.PyErr_GivenExceptionMatches(m, B, t)
	a = m.M
	aH = dM
	goto H
aQ:
	aG = B
aS:
	if aG == 0 {
		goto aT
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if bB != t {
		aG = bB
		goto aS
	}
	goto q
aT:
	dL = m.G18
	aH = base.B2i32(t == dL)
	goto H
e:
	p = 0
	q = bF
	goto d
J:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	dV = m.G34
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	K = Fn4046(m, dW, b+84, -2147483647, bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto V
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if K == 0 {
		goto e
	}
	dX = m.G5
	Fn4097(m, K, dX)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
aM:
	bV = Fn4137(m, a1, v)
	a = m.M
	if !(0 <= bV) {
		R = c
		S = v
		T = bU
		U = 263
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	if bV == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bZ = 0
	N = m.Env.PyObject_VectorcallMethod(m, d0, b+80, int32(-2147483646), bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto X
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if N != 0 {
		goto aW
	}
	i = c
	j = bZ
	k = 264
	goto a
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if cD <= 1073741823 {
		goto aX
	}
	h = b
	y = H
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	H = P
	goto Y
Z:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	P = cB
	Q = cC
	goto f
aU:
	d3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[44])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if cc == 0 {
		goto aY
	}
	d5 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	w = d5
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	cd = 0
	if w != 0 {
		goto a0
	}
	r = c
	l = cd
	E = 266
	goto c
aW:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto aa
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	b5 = 0
	O = m.Env.PyObject_VectorcallMethod(m, d2, b+80, int32(-2147483644), b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ab
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if O == 0 {
		i = c
		j = b5
		k = 265
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(b8 <= 1073741823) {
		P = O
		Q = b + 140
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	ca = b + 140
	if b9 == 0 {
		cA = c
		cB = O
		cC = ca
		goto Z
	}
	P = O
	Q = ca
	goto f
aY:
	d6 = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	w = d6
	goto aZ
a0:
	ce = Fn4137(m, s, w)
	a = m.M
	if !(0 <= ce) {
		R = c
		S = w
		T = cd
		U = 266
		goto K
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cf {
		goto ac
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cg
	if cg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if ce == 0 {
		H = c
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d7 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	if x == 0 {
		goto a3
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ci + 1
a4:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[47])))
	g = m.Env.PyObject_VectorcallMethod(m, d9, b+80, int32(-2147483647), x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto ad
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if g != 0 {
		goto a5
	}
a3:
	i = c
	j = 0
	k = 268
	goto a
a5:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto af
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	ea = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[38])))
	eb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if cq == 0 {
		goto a6
	}
	ec = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, d, cp)
	a = m.M
	C = ec
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	if C != 0 {
		goto a8
	}
	r = g
	l = 0
	E = 269
	goto c
a6:
	ed = m.Env.PyObject_GetAttr(m, d, cp)
	a = m.M
	C = ed
	goto a7
a8:
	ee = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[48])))
	ef = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cs == 0 {
		goto a9
	}
	eg = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, g, cr)
	a = m.M
	D = eg
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	ct = 269
	cu = 0
	if D != 0 {
		goto bb
	}
	i = g
	j = cu
	k = ct
	goto a
a9:
	eh = m.Env.PyObject_GetAttr(m, g, cr)
	a = m.M
	D = eh
	goto ba
bb:
	ei = m.Env.PyObject_SetItem(m, C, D, g)
	a = m.M
	if !(0 <= ei) {
		i = g
		j = cu
		k = ct
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto ag
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(cx <= 1073741823) {
		P = g
		Q = b + 132
		goto f
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	cz = b + 132
	if cy != 0 {
		P = g
		Q = cz
		goto f
	}
	cA = D
	cB = g
	cC = cz
	goto Z
aX:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = cE
	aJ = H
	aK = cE
	ae = H
	goto M
aw:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = r
	aK = ej
	ae = 0
	goto M
}
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, aG, c7, U, aH, ao, aI, ap, aJ, c8, aK, c9, aq, aL, ar int32
	var aM, V, da, db, dc, dd, aN, de, aO, as, at, aP, df, aQ, aR, au int32
	var A, B, dg, dh, di, dj, aS, dk, N, C, dl, dm, d, aT, dn, do int32
	var aU, n, aV, aW, aX, aY, dp, dq, dr, ds, av, aZ, a0, a1, a2, aw int32
	var a3, dt, du, q, ax, dv, ay, dw, a4, dx, dy, dz, dA, D, dB, dC int32
	var W, X, a5, a6, a7, a8, az, O, a9, ba, bb, E, bc, bd, be, bf int32
	var Y, Z, bg, bh, bi, dD, dE, t, r, bj, bk, bl, h, dF, bm, bn int32
	var u, dG, bo, bp, bq, e, dH, br, bs, v, bt, bu, bv, aa, dI, bw int32
	var w, dJ, ab, aA, bx, by, bz, bA, P, F, bB, bC, aB, c, bD, bE int32
	var bF, bG, bH, bI, bJ, ac, dK, aC, x, dL, bK, aD, bL, aE, bM, dM int32
	var y, f, g, dN, bN, dO, bO, dP, dQ, dR, dS, bP, bQ, dT, dU, ad int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, dV, b2, dW, b3, dX int32
	var dY, dZ, b4, d0, d1, d2, d3, G, b5, b6, b7, b8, d4, d5, b9, ca int32
	var d6, d7, o, p, cb, cc, s, H, I, J, d8, cd, d9, ea, eb, ce int32
	var ec, ed, ee, ef, i, cf, cg, ch, ci, eg, eh, ei, ej, ek, aF, cj int32
	var ck, el, ae, z, cl, af, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, ag, cB, cC, cD, cE, cF, cG, cH, cI, j, k int32
	var l, ah, cJ, cK, cL, cM, Q, R, ai, cN, cO, cP, cQ, cR, cS, K int32
	var L, cT, cU, cV, cW, aj, cX, cY, ak, cZ, c0, S, al, em, en, eo int32
	var am, c1, c2, an, c3, c4, c5, T int32
	var ep int64
	_, _ = dc, eo
	c6 = m.G0
	b = c6 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aG = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c7
	ep = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	if l3 == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto C
	}
	aH = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto D
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 59787
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 21920
	da = m.G12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, V+104287, b)
	a = m.M
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	c5 = m.G1
	Fn4346(m, c5+59780, 1323, c5+2225)
	a = m.M
	T = 0
g:
	m.G0 = b + 96
	return T
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c2
	if c2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 59787
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 21920
	em = m.G12
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, al+104287, b+32)
	a = m.M
	goto e
aj:
	S = A + 2
	goto d
ak:
	S = A + 3
	goto d
h:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[51])))
	d = Fn4343(m, dm, C, C)
	a = m.M
	if d != 0 {
		goto al
	}
	o = C
	p = 1326
a:
	j = 0
	k = o
	l = p
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	if k == 0 {
		Q = j
		R = l
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cL {
		Q = j
		R = l
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cM
	if cM != 0 {
		Q = j
		R = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Q = j
	R = l
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	cP = m.G1
	Fn4346(m, cP+59780, R, cP+2225)
	a = m.M
	K = Q
	L = 0
E:
	if d == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if K == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		T = L
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cZ {
		T = L
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c0
	if c0 != 0 {
		T = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	T = L
	goto g
F:
	aO = (2 - l2) & 3
	if aO == 0 {
		au = l2
		goto am
	}
	as = l2
	at = b + 64 + l2<<2
	aP = aO
an:
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if df == 0 {
		S = as
		goto d
	}
	aQ = as + 1
	aR = aP + -1
	if aR != 0 {
		as = aQ
		at = at + 4
		aP = aR
		goto an
	}
	au = aQ
am:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = au
	B = b + 64 + au<<2
ao:
	dg = *(*int32)(unsafe.Add(a, uint32(B)))
	if dg == 0 {
		S = A
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dh != 0 {
		goto ap
	}
	S = A + 1
	goto d
ag:
	dd = m.G1
	aN = 0
	de = Fn4490(m, l3, aH, b+72, b+64, l2, U, dd+59787, aN)
	a = m.M
	if de < aN {
		goto e
	}
	goto F
C:
	if l2 != 2 {
		goto ai
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto h
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	c8 = m.G1
	aK = 0
	c9 = Fn4490(m, l3, aH, b+72, b+64, l2, U, c8+59787, aK)
	a = m.M
	if c9 < aK {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aI + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	goto D
ap:
	di = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if di == 0 {
		goto aj
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dj == 0 {
		goto ak
	}
	aS = A + 4
	if aS != 2 {
		A = aS
		B = B + 16
		goto ao
	}
	goto h
c:
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		K = c
		L = cQ
		goto E
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	K = c
	L = cS
	goto E
G:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	goto c
H:
	cc = m.G1
	Fn4346(m, cc+59780, cb, cc+2225)
	a = m.M
	Fn4347(m, ac, b+88, b+92, b+84)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if J == 0 {
		z = s
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if cd != 0 {
		goto au
	}
	d9 = m.Env.PyObject_Call(m, e, J, int32(0))
	a = m.M
	i = d9
I:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto J
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ch {
		goto K
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ci
	if ci != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if i == 0 {
		z = s
		goto p
	}
	eg = m.G9
	if i == eg {
		goto L
	}
	eh = m.G10
	if i == eh {
		goto L
	}
	ei = m.G5
	if i != ei {
		goto av
	}
L:
	ej = m.G9
	aF = base.B2i32(i == ej)
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto M
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if aF < 0 {
		z = s
		goto p
	}
	if aF != 0 {
		goto ax
	}
	el = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4391(m, el, s, H, I)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	z = ae
p:
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	af = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = y
	if af == 0 {
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cn
	if cn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if f == 0 {
		j = c
		k = z
		l = h
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cq {
		j = c
		k = z
		l = h
		goto b
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		j = c
		k = z
		l = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = c
	k = z
	l = h
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aU = 0
	n = m.Env.PyObject_VectorcallMethod(m, do, b+72, int32(-2147483646), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto N
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = 1328
	if n == aX {
		o = aU
		p = aY
		goto a
	}
	dp = m.G9
	if n == dp {
		goto O
	}
	dq = m.G10
	if n == dq {
		goto O
	}
	dr = m.G5
	if n != dr {
		goto az
	}
O:
	ds = m.G9
	a0 = base.B2i32(n == ds)
aA:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto P
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	if a0 != 0 {
		goto aB
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[53])))
	q = Fn4350(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ax = 1329
	if q == a3 {
		o = aw
		p = ax
		goto a
	}
	dv = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[54])))
	dw = m.G5
	if ay == dw {
		goto aC
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(a4)+84))
	dy = m.G27
	if a4 == dy {
		goto Q
	}
	if dx&268435456 == 0 {
		goto Q
	}
aC:
	dz = m.Env.PyNumber_Remainder(m, ay, N)
	a = m.M
	D = dz
aD:
	if D == 0 {
		o = aw
		p = ax
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dC = m.G21
	if dB == dC {
		goto aE
	}
	az = 0
	O = q
	a9 = b + 76
	ba = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bb = 0
	E = Fn4371(m, O, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	Fn4328(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto R
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < be {
		goto S
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bf
	if bf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if E == Y {
		j = Y
		k = Y
		l = ax
		goto b
	}
	Z = 0
	Fn4400(m, E, Z, Z, Z)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto T
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Q = Z
	R = 1329
	goto i
az:
	av = 0
	aZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if aZ < av {
		j = av
		k = av
		l = aY
		goto b
	}
	a0 = aZ
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bi + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	t = 0
	r = m.Env.PyObject_VectorcallMethod(m, dE, b+72, int32(-2147483646), t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto U
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	h = 1331
	if r == bl {
		o = t
		p = h
		goto a
	}
	dF = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[56])))
	u = m.Env.X_PyType_Lookup(m, bm, bn)
	a = m.M
	if u == 0 {
		goto aH
	}
	dG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dG)+136))
	if bo != 0 {
		goto aI
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		e = u
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bp + 1
	e = u
V:
	dH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[57])))
	v = m.Env.X_PyType_Lookup(m, br, bs)
	a = m.M
	if v == 0 {
		goto aJ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+136))
	if bu != 0 {
		goto aK
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	bw = bt
	w = v
aM:
	dJ = m.G21
	if bw == dJ {
		goto aN
	}
	P = w
	F = 0
	bB = b + 76
	bC = -2147483648
aO:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	c = Fn4371(m, P, bB, bC, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	if F == aB {
		goto s
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto s
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		goto W
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	if c == bH {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto X
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	ac = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	aC = dK
aP:
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	if x == 0 {
		goto aQ
	}
	dL = m.G5
	if x != dL {
		goto aR
	}
aQ:
	bK = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bK != 0 {
		aC = bK
		goto aP
	}
	aD = 0
	y = aD
	f = aD
	g = aD
aS:
	dN = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[58])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+76))
	if bO == 0 {
		goto aT
	}
	dP = m.G9
	dQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, dP)
	a = m.M
	bP = dQ
aU:
	if 0 <= bP {
		goto aV
	}
	cb = 1332
	goto H
Q:
	dA = m.Env.PyUnicode_Format(m, ay, N)
	a = m.M
	D = dA
	goto aD
aE:
	W = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a5 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a5 + 1
aW:
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto Y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	az = W
	O = X
	a9 = b + 72
	ba = 2
	goto aF
aH:
	d6 = m.G4
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetObject(m, d7, bn)
	a = m.M
	o = t
	p = h
	goto a
aI:
	bq = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, u, r, bm)
	a = m.M
	if bq == 0 {
		o = t
		p = h
		goto a
	}
	e = bq
	goto V
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		o = t
		p = h
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		o = t
		p = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = t
	p = h
	goto a
aJ:
	d4 = m.G4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetObject(m, d5, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto t
aK:
	aa = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, v, r, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	if aa == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bw = dI
	w = aa
	goto aM
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bx + 1
aY:
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = by + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto Z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	P = ab
	F = aA
	bB = b + 72
	bC = 1
	goto aO
aR:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bL + 1
a0:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM + 1
a1:
	dM = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	f = dM
	g = aE
	goto aS
aT:
	dR = m.G9
	dS = m.Env.PyObject_SetAttr(m, c, bN, dR)
	a = m.M
	bP = dS
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dk
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, dU, b+72, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aa
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if ad == 0 {
		cb = 1333
		goto H
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bT {
		goto ab
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU
	if bU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if g == bV {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	dV = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[60])))
	dW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dW)+64))
	if b3 != 0 {
		goto a3
	}
	dX = m.Env.PyObject_Call(m, e, b2, int32(0))
	a = m.M
	G = dX
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto ad
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	if G != 0 {
		goto a4
	}
	j = c
	k = 0
	l = h
	goto b
a3:
	dY = m.G1
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+11065)
	a = m.M
	if dZ != 0 {
		goto ae
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, e, b2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		G = b4
		goto ac
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 != 0 {
		goto ae
	}
	d1 = m.G1
	d2 = m.G19
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+43629)
	a = m.M
ae:
	G = 0
	goto ac
a4:
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto c
	}
	cI = G
	goto G
ax:
	if s == 0 {
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto x
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	if H == cu {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	if I == cx {
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cy {
		goto z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cz
	if cz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = y
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	if ag == cB {
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cD
	if cD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
A:
	if g == 0 {
		goto B
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto B
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if f == 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto c
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto c
	}
	cI = f
	goto G
au:
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+11065)
	a = m.M
	if eb != 0 {
		goto af
	}
	ce = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, e, J, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ce != 0 {
		i = ce
		goto I
	}
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		goto af
	}
	ed = m.G1
	ee = m.G19
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+43629)
	a = m.M
af:
	i = 0
	goto I
av:
	ek = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aF = ek
	goto aw
}
func Fn4925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dv, b, aZ, dw, S, a0, at, a1, au, a2, dx, dy, av, a3, aw, a4 int32
	var T, dz, dA, dB, dC, dD, a5, ax, ay, a6, dE, a7, a8, az, w, x int32
	var dF, dG, dH, dI, a9, dJ, d, U, ba, bb, dK, dL, E, bc, bd, be int32
	var bf, bg, bh, dM, dN, F, bi, bj, bk, bl, l, dO, aA, r, dP, bm int32
	var aB, bn, aC, bo, dQ, V, g, h, dR, bp, dS, bq, dT, dU, j, br int32
	var dV, dW, G, bs, aD, bt, bu, bv, bw, W, bx, by, bz, bA, bB, bC int32
	var q, aE, bD, y, bE, z, bF, n, c, bG, dX, aF, dY, H, bH, bI int32
	var dZ, d0, d1, bJ, e, d2, d3, d4, d5, bK, d6, bL, aG, bM, aH, aI int32
	var bN, bO, aJ, bP, d7, I, bQ, aK, aL, bR, d8, bS, aM, A, d9, ea int32
	var eb, X, aN, bT, aO, bU, ec, bV, aP, bW, ed, bX, J, aQ, ee, Y int32
	var bY, bZ, ef, eg, Z, b0, b1, b2, b3, b4, b5, aR, b6, f, b7, eh int32
	var b8, ei, b9, ej, ek, o, aa, ca, el, aS, em, K, cb, cc, en, eo int32
	var ep, cd, s, ce, cf, cg, ch, ci, eq, cj, er, aT, ck, cl, aU, cm int32
	var cn, co, aV, cp, cq, cr, cs, ab, ct, cu, cv, cw, es, cx, et, cy int32
	var eu, ev, cz, ac, ew, B, ex, ad, cA, cB, cC, cD, cE, cF, ae, cG int32
	var cH, t, u, v, L, af, cI, cJ, cK, cL, cM, p, aW, ey, cN, cO int32
	var aX, cP, N, cQ, aY, cR, O, P, cS, cT, cU, cV, ag, cW, cX, cY int32
	var cZ, c0, c1, C, ah, ai, ez, eA, aj, c2, c3, c4, c5, c6, c7, k int32
	var c8, ak, c9, da, db, dc, dd, de, D, al, df, dg, am, dh, di, an int32
	var dj, dk, dl, i, ao, dm, dn, ap, do, dp, Q, aq, eB, eC, eD, ar int32
	var dq, dr, as, ds, dt, du, R int32
	var eE int64
	_, _, _, _, _ = dB, eg, ex, eA, eD
	dv = m.G0
	b = dv - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aZ = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dw
	eE = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eE
	if l3 == 0 {
		goto Q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto h
	}
	if S == 0 {
		goto Q
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto R
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 21920
	dz = m.G12
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, T+104287, b)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if as == 0 {
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ds {
		goto l
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dt
	if dt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	du = m.G1
	Fn4766(m, du+51407, 747, du+922)
	a = m.M
	R = 0
j:
	m.G0 = b + 112
	return R
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar == 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dq {
		goto i
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr
	if dr != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq + 21920
	eB = m.G12
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, aq+104287, b+32)
	a = m.M
	goto h
aq:
	Q = w + 2
	goto c
ar:
	Q = w + 3
	goto c
k:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
as:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	E = m.Env.PyObject_VectorcallMethod(m, dL, b+64, int32(-2147483647), bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto S
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if E != 0 {
		goto at
	}
	D = 753
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto m
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dg
	if dg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if am == 0 {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dh {
		goto n
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = di
	if di != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an == 0 {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dj {
		goto o
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dk
	if dk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	dl = m.G1
	Fn4766(m, dl+51407, D, dl+922)
	a = m.M
	i = 0
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ao == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		R = i
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		R = i
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		R = i
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	R = i
	goto j
T:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		az = l2
		goto au
	}
	ax = l2
	ay = b + 80 + l2<<2
	a6 = a5
av:
	dE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dE == 0 {
		Q = ax
		goto c
	}
	a7 = ax + 1
	a8 = a6 + -1
	if a8 != 0 {
		ax = a7
		ay = ay + 4
		a6 = a8
		goto av
	}
	az = a7
au:
	if uint32(l2+1) < 3 {
		goto k
	}
	w = az
	x = b + 80 + az<<2
aw:
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if dF == 0 {
		Q = w
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if dG != 0 {
		goto ax
	}
	Q = w + 1
	goto c
an:
	dC = m.G1
	dD = Fn4845(m, l3, a0, b+64, b+80, l2, S, dC+51423)
	a = m.M
	if dD < 0 {
		goto h
	}
	goto T
Q:
	if l2 != 2 {
		goto ap
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	goto k
R:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	dx = m.G1
	dy = Fn4845(m, l3, a0, b+64, b+80, l2, S, dx+51423)
	a = m.M
	if dy < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto T
ao:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a1 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	goto R
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dH == 0 {
		goto aq
	}
	dI = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dI == 0 {
		goto ar
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto aw
	}
	goto k
at:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto U
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
aC:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	F = m.Env.PyObject_VectorcallMethod(m, dN, b+64, int32(-2147483647), bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto V
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if F == 0 {
		D = 754
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto W
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(l)+92))
	aA = dO
aD:
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	if r == 0 {
		goto aE
	}
	dP = m.G5
	if r != dP {
		goto aF
	}
aE:
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bm != 0 {
		aA = bm
		goto aD
	}
	aB = 0
	V = aB
	g = aB
	h = aB
aG:
	dR = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[65])))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bq == 0 {
		goto aH
	}
	dT = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	j = dT
aI:
	if j == 0 {
		goto X
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = br + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	G = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483646), int32(0))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto q
	}
	aD = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bu = aD
aL:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if G == 0 {
		goto X
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = V
	if W == 0 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if h == 0 {
		i = G
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		i = G
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = G
	goto a
aF:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
aM:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
aN:
	dQ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	V = r
	g = aC
	h = dQ
	goto aG
aH:
	dU = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	j = dU
	goto aI
X:
	q = *(*int32)(unsafe.Add(a, uint32(l)+88))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	if q != 0 {
		goto aO
	}
	bD = 0
	n = bD
	c = bD
t:
	bG = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[67])))
	aF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[68])))
	dY = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aF, dY)
	a = m.M
	if H == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bH {
		e = H
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bH + 1
	e = H
Y:
	if c == e {
		Y = 1
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if -1 < d3 {
		goto v
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if d4&64 == 0 {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	if -1 < bK {
		goto Z
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if d6&64 == 0 {
		goto Z
	}
	bL = 1
	if c == e {
		I = bL
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aG == 0 {
		goto aQ
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if 1 <= bM {
		goto aR
	}
	bQ = 0
aS:
	Y = bQ
u:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if q == 0 {
		goto ab
	}
	ef = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if ef == n {
		goto ab
	}
	eg = m.Env.PyException_SetTraceback(m, q, n)
	a = m.M
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = q
	if Z == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if c == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if n == 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	if Y != 0 {
		goto aT
	}
	k = 756
b:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = V
	if ak == 0 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	if g == 0 {
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < db {
		goto A
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dc
	if dc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if h == 0 {
		D = k
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		D = k
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		D = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = k
	goto d
aK:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt
	goto aL
aO:
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bE + 1
aU:
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	if z == 0 {
		n = 0
		c = y
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bF {
		n = z
		c = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bF + 1
	n = z
	c = y
	goto t
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto ac
	}
	dZ = m.G16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bI, d0)
	a = m.M
	if d1 != 0 {
		goto aV
	}
	k = 757
	goto b
ac:
	bJ = Fn4790(m, aF)
	a = m.M
	if bJ != 0 {
		e = bJ
		goto Y
	}
	k = 757
	goto b
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
v:
	ee = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	Y = ee
	goto u
Z:
	if bK&67108864 == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aK {
		goto aW
	}
	aQ = 0
ad:
	Y = aQ
	goto u
e:
	bQ = I
	goto aS
aQ:
	aJ = c
aX:
	if aJ == 0 {
		goto aY
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	if bP != e {
		aJ = bP
		goto aX
	}
	I = bL
	goto e
aR:
	aH = aG + 16
	aI = bM + -1
aZ:
	bN = *(*int32)(unsafe.Add(a, uint32(aH)))
	bO = base.B2i32(bN == e)
	if bN == e {
		I = bO
		goto e
	}
	if aI != 0 {
		aH = aH + 4
		aI = aI + -1
		goto aZ
	}
	I = bO
	goto e
aY:
	d7 = m.G18
	I = base.B2i32(e == d7)
	goto e
aW:
	aL = e + 16
	bR = aK
a0:
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if c == d8 {
		goto a1
	}
	bS = bR + -1
	if bS != 0 {
		aL = aL + 4
		bR = bS
		goto a0
	}
	aM = 0
a2:
	A = *(*int32)(unsafe.Add(a, uint32(e+16+aM<<2)))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+84))
	if -1 < ea {
		goto f
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if eb&64 == 0 {
		goto f
	}
	X = 1
	if c == A {
		J = X
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aN == 0 {
		goto a3
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if bT < 1 {
		goto f
	}
	aO = aN + 16
	bU = bT
a4:
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ec == A {
		J = X
		goto g
	}
	bV = bU + -1
	if bV == 0 {
		goto f
	}
	aO = aO + 4
	bU = bV
	goto a4
a1:
	aQ = 1
	goto ad
g:
	aQ = J
	goto ad
a5:
	J = 0
	goto g
f:
	bX = aM + 1
	if bX != aK {
		aM = bX
		goto a2
	}
	goto a5
a3:
	aP = c
a6:
	if aP == 0 {
		goto a7
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if bW != A {
		aP = bW
		goto a6
	}
	J = X
	goto g
a7:
	ed = m.G18
	if A == ed {
		J = X
		goto g
	}
	goto f
aT:
	b6 = m.G1
	Fn4766(m, b6+51407, 756, b6+922)
	a = m.M
	Fn4767(m, l, b+104, b+100, b+108)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b7 + 1
a8:
	eh = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[69])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if b9 == 0 {
		goto a9
	}
	ej = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, f, b8)
	a = m.M
	o = ej
ba:
	aa = 759
	if o != 0 {
		goto bb
	}
	cG = aa
	cH = 0
bc:
	t = cG
	u = cH
	v = 0
B:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	if u == af {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if v == 0 {
		goto D
	}
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cK {
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cL
	if cL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	cM = *(*int32)(unsafe.Add(a, uint32(L)+92))
	p = *(*int32)(unsafe.Add(a, uint32(cM)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(cM))) = aW
	if p == aW {
		goto bd
	}
	ey = m.G5
	if p != ey {
		goto be
	}
bd:
	if p == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	cR = 0
	O = cR
	P = cR
	cS = aW
bf:
	Fn4767(m, L, b+96, b+92, b+88)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cV = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cS
	if ag == 0 {
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
F:
	if P == 0 {
		goto G
	}
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	if O == 0 {
		goto H
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		goto H
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	if c1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto af
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if ez == C {
		goto af
	}
	eA = m.Env.PyException_SetTraceback(m, ai, C)
	a = m.M
af:
	aj = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = ai
	if aj == 0 {
		goto I
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c2 {
		goto I
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c3
	if c3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
I:
	if ah == 0 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c4 {
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5
	if c5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
J:
	if C == 0 {
		k = t
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c6 {
		k = t
		goto b
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c7
	if c7 != 0 {
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = t
	goto b
a9:
	ek = m.Env.PyObject_GetAttr(m, f, b8)
	a = m.M
	o = ek
	goto ba
bb:
	ca = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[67])))
	aS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[70])))
	em = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, el, aS, em)
	a = m.M
	if K == 0 {
		goto bg
	}
	cb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cb {
		s = K
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cb + 1
	s = K
ag:
	ce = m.Env.PySequence_Contains(m, s, o)
	a = m.M
	if ce < 0 {
		t = aa
		u = s
		v = o
		goto B
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto ah
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	ch = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ch {
		goto ai
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ci
	if ci != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if ce != 1 {
		goto bh
	}
	eq = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < cj {
		goto bi
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = cj + 1
bi:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		goto aj
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cl
	if cl != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cm {
		goto ak
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cn
	if cn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		goto K
	}
	aV = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		cq = aV
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp
bj:
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	cs = *(*int32)(unsafe.Add(a, uint32(l)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = V
	if ab == 0 {
		goto L
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		goto L
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	if g == 0 {
		goto M
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto M
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	es = m.G5
	if h == 0 {
		i = es
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	et = m.G5
	if 1073741823 < cx {
		i = et
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	eu = m.G5
	if cy != 0 {
		i = eu
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ev = m.G5
	i = ev
	goto a
bg:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto al
	}
	en = m.G16
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, cc, eo)
	a = m.M
	if ep != 0 {
		goto bk
	}
	t = aa
	u = 0
	v = o
	goto B
al:
	cd = Fn4790(m, aS)
	a = m.M
	if cd != 0 {
		s = cd
		goto ag
	}
	t = aa
	u = 0
	v = o
	goto B
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bh:
	cz = m.Env.PyThreadState_Get(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ew == B {
		goto bl
	}
	ex = m.Env.PyException_SetTraceback(m, f, B)
	a = m.M
bl:
	ad = *(*int32)(unsafe.Add(a, uint32(cz)+88))
	*(*int32)(unsafe.Add(a, uint32(cz)+88)) = f
	if ad == 0 {
		goto N
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cA {
		goto N
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cB
	if cB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	if ac == 0 {
		goto O
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cC {
		goto O
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cD
	if cD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	if B == 0 {
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	cG = 761
	cH = ae
	goto bc
be:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cP {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cP + 1
bm:
	N = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if N != 0 {
		goto bn
	}
	aY = 0
am:
	O = aY
	P = aX
	cS = p
	goto bf
bn:
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cQ {
		aY = N
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ + 1
	aY = N
	goto am
}
func Fn5326(m *base.Module, l0 int32) {
	a := m.M
	var n, aB, e, Q, R, aC, b, aD, c, aE, aF, aG, aH, S, aI, T int32
	var r, U, s, t, V, W, u, X, aJ, i, Y, v, w, Z, aK, aa int32
	var x, f, aL, aM, aN, o, y, ab, z, ac, aO, ad, A, ae, aP, af int32
	var j, B, aQ, C, ag, aR, d, aS, aT, aU, aV, ah, aW, ai, D, aj int32
	var E, F, ak, al, G, am, aX, k, an, H, I, ao, aY, ap, J, g int32
	var aZ, a0, a1, p, K, aq, L, ar, a2, as, N, at, a3, au, l, O int32
	var a4, P, q, a5, a6, av, aw, ax, a7, a8, h, ay, a9, ba, az, aA int32
	n = 0
	aB = m.G0
	e = aB - 16
	m.G0 = e
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if R == n {
		b = n
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b = aC
q:
	aD = m.G23
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b == c {
		q = n
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < S {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if aI&64 == 0 {
		goto k
	}
	T = 1
	if b == c {
		i = T
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= U {
		goto s
	}
	Y = 0
t:
	C = Y
l:
	if C != 0 {
		q = n
		goto h
	}
	if l0 == 0 {
		goto b
	}
	ag = 1
	aR = m.G75
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b == d {
		q = ag
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if -1 < aT {
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aU&64 == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < ah {
		goto m
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aW&64 == 0 {
		goto m
	}
	ai = 1
	if b == d {
		k = ai
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if D == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 1 <= aj {
		goto v
	}
	an = 0
w:
	P = an
n:
	if P == 0 {
		goto b
	}
	q = ag
h:
	Fn5327(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn5151(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn5151(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 39615
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+21920, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn5151(m, ay)
	a = m.M
b:
	m.G0 = e + 16
	return
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	C = aQ
	goto l
k:
	if S&67108864 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= v {
		goto C
	}
	B = 0
o:
	C = B
	goto l
a:
	Y = i
	goto t
r:
	u = b
D:
	if u == 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if X != c {
		u = X
		goto D
	}
	i = T
	goto a
s:
	s = r + 16
	t = U + -1
F:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = base.B2i32(V == c)
	if V == c {
		i = W
		goto a
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto F
	}
	i = W
	goto a
E:
	aJ = m.G18
	i = base.B2i32(c == aJ)
	goto a
C:
	w = c + 16
	Z = v
G:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == aK {
		goto H
	}
	aa = Z + -1
	if aa != 0 {
		w = w + 4
		Z = aa
		goto G
	}
	x = 0
I:
	f = *(*int32)(unsafe.Add(a, uint32(c+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto d
	}
	o = 1
	if b == f {
		j = o
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ab < 1 {
		goto d
	}
	z = y + 16
	ac = ab
K:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		j = o
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	z = z + 4
	ac = ad
	goto K
H:
	B = 1
	goto o
e:
	B = j
	goto o
L:
	j = 0
	goto e
d:
	af = x + 1
	if af != v {
		x = af
		goto I
	}
	goto L
J:
	A = b
M:
	if A == 0 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if ae != f {
		A = ae
		goto M
	}
	j = o
	goto e
N:
	aP = m.G18
	if f == aP {
		j = o
		goto e
	}
	goto d
j:
	a4 = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	P = a4
	goto n
m:
	if ah&67108864 == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= H {
		goto O
	}
	O = 0
p:
	P = O
	goto n
c:
	an = k
	goto w
u:
	G = b
P:
	if G == 0 {
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if am != d {
		G = am
		goto P
	}
	k = ai
	goto c
v:
	E = D + 16
	F = aj + -1
R:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	al = base.B2i32(ak == d)
	if ak == d {
		k = al
		goto c
	}
	if F != 0 {
		E = E + 4
		F = F + -1
		goto R
	}
	k = al
	goto c
Q:
	aX = m.G18
	k = base.B2i32(d == aX)
	goto c
O:
	I = d + 16
	ao = H
S:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if b == aY {
		goto T
	}
	ap = ao + -1
	if ap != 0 {
		I = I + 4
		ao = ap
		goto S
	}
	J = 0
U:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+J<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if a1&64 == 0 {
		goto f
	}
	p = 1
	if b == g {
		l = p
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aq < 1 {
		goto f
	}
	L = K + 16
	ar = aq
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 == g {
		l = p
		goto g
	}
	as = ar + -1
	if as == 0 {
		goto f
	}
	L = L + 4
	ar = as
	goto W
T:
	O = 1
	goto p
g:
	O = l
	goto p
X:
	l = 0
	goto g
f:
	au = J + 1
	if au != H {
		J = au
		goto U
	}
	goto X
V:
	N = b
Y:
	if N == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)+128))
	if at != g {
		N = at
		goto Y
	}
	l = p
	goto g
Z:
	a3 = m.G18
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 39609
	goto y
z:
	ax = 39646
	goto A
B:
	m.Env.PyException_SetCause(m, h, ay)
	a = m.M
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetObject(m, ba, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn7043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, cM, b, d, cN, cO, aw, cP, cQ, cR, aa, ax, cS, cT, ay, cU int32
	var cV, cW, e, cX, D, cY, cZ, ab, c0, c1, c2, az, n, c3, c4, c5 int32
	var c6, c7, ac, aA, aB, c8, E, aC, aD, ad, aE, c9, q, da, db, ae int32
	var af, aF, aG, aH, aI, z, F, aJ, aK, dc, G, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, ag, aT, aU, Q, aV, aW, u, aX, H, aY, dd, de, R int32
	var aZ, a0, a1, a2, a3, a4, a5, df, ah, dg, I, a6, a7, dh, di, dj int32
	var a8, j, dk, dl, S, v, a9, ba, bb, bc, dm, dn, bd, ai, do, dp int32
	var be, w, bf, J, K, bg, bh, bi, bj, bk, bl, bm, bn, bo, A, bp int32
	var bq, dq, dr, aj, br, bs, ds, L, bt, dt, bu, ak, du, bv, dv, dw int32
	var B, dx, dy, T, bw, bx, by, bz, dz, dA, dB, bA, al, dC, bB, dD int32
	var dE, g, bC, dF, dG, dH, dI, bD, bE, bF, bG, bH, bI, dJ, bJ, am int32
	var dK, bK, dL, dM, h, dN, dO, dP, dQ, bL, bM, bN, bO, U, bP, dR int32
	var dS, dT, dU, V, bQ, bR, bS, dV, dW, dX, bT, an, dY, bU, dZ, d0 int32
	var i, N, d1, d2, d3, d4, bV, bW, bX, bY, x, bZ, d5, d6, y, b0 int32
	var d7, d8, k, b1, b2, d9, ea, eb, ec, b3, b4, b5, b6, b7, b8, W int32
	var b9, ed, ee, ef, eg, X, ca, cb, Y, cc, cd, eh, ei, f, ej, ek int32
	var el, ce, cf, cg, em, Z, ao, ch, l, ci, en, eo, ep, eq, er, C int32
	var cj, ck, es, et, eu, ev, cl, cm, ap, aq, cn, ew, r, ex, ey, ar int32
	var as, co, cp, cq, cr, at, O, cs, ct, ez, P, cu, cv, cw, cx, cy int32
	var cz, au, cA, cB, cC, cD, eA, s, t, cE, cF, o, p, cG, cH, c int32
	var eB, cI, cJ, cK, eC, eD, cL int32
	av = 0
	cM = m.G0
	b = cM - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cN {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		cL = av
	}
ad:
	m.G0 = b + 16
	return cL
k:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cL = eD
	goto ad
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6930(m, l0)
	a = m.M
	goto k
g:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < cK {
		goto d
	}
	eC = m.G5
	*(*int32)(unsafe.Add(a, uint32(eC))) = cK + 1
	goto d
a:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eB == 0 {
		goto d
	}
	cI = m.G1
	Fn7034(m)
	a = m.M
	Fn6920(m, cI+65224, c, cI+1271)
	a = m.M
	goto d
b:
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		c = p
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = p
	goto a
e:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		c = t
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = t
	goto a
ae:
	Fn6940(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
h:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < cD {
		goto d
	}
	eA = m.G5
	*(*int32)(unsafe.Add(a, uint32(eA))) = cD + 1
	goto d
l:
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dl = m.G21
	if dk != dl {
		goto af
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ba {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ba + 1
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	dm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	dn = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[72])))
	if bd == 0 {
		goto ai
	}
	w = bd
	bf = b
	J = S
	K = v
	bg = 1
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bh + 1
ak:
	bi = m.Env.PyObject_Vectorcall(m, J, bf, bg, w)
	a = m.M
	if K == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	if bi != 0 {
		goto al
	}
	c = 157
	goto a
ac:
	if l2 != 0 {
		goto h
	}
	c = 172
	goto a
am:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
an:
	H = m.Env.PyList_New(m, int32(0))
	a = m.M
	if H != 0 {
		goto ao
	}
	s = u
	t = 156
	goto e
ab:
	if l2 != 0 {
		goto g
	}
	c = 153
	goto a
aa:
	cO = m.G5
	if l2 == cO {
		goto ap
	}
	aw = 151
	if l2 == 0 {
		c = aw
		goto a
	}
	cP = m.G1
	cQ = m.G12
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+57674)
	a = m.M
	c = aw
	goto a
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cS = m.G11
	cT = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[71])))
	if ax == cS {
		goto aq
	}
	cU = m.G33
	if ax != cU {
		goto ar
	}
aq:
	cV = Fn7031(m, aa, ay)
	a = m.M
	e = cV
as:
	if e != 0 {
		goto at
	}
	c = 152
	goto a
ar:
	cW = m.Env.PyObject_GetItem(m, aa, ay)
	a = m.M
	e = cW
	goto as
at:
	cX = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[73])))
	cY = m.G5
	if D != cY {
		goto au
	}
	cZ = m.G5
	if e != cZ {
		goto i
	}
	E = 0
j:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if E == 0 {
		goto am
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		q = ad
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE + 1
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = c9
av:
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	db = m.G21
	if da == db {
		goto aw
	}
	z = 0
	F = q
	aJ = -2147483647
	aK = b + 4
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	G = Fn6918(m, F, aK, aJ)
	a = m.M
	if z == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	aP = 153
	if G == 0 {
		c = aP
		goto a
	}
	aQ = Fn7032(m, l0, G, b+12)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	if aQ == 1 {
		goto ay
	}
	if aQ != 0 {
		c = aP
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto g
az:
	c8 = m.Env.PyUnicode_Equal(m, e, D)
	a = m.M
	E = base.B2i32(c8 == 0)
	goto j
i:
	az = 152
	n = m.Env.PyObject_RichCompare(m, e, D, int32(3))
	a = m.M
	if n == 0 {
		o = e
		p = az
		goto b
	}
	c3 = m.G9
	if n == c3 {
		goto x
	}
	c4 = m.G10
	if n == c4 {
		goto x
	}
	c5 = m.G5
	if n != c5 {
		goto aA
	}
x:
	c6 = m.G9
	ac = base.B2i32(n == c6)
aB:
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	if 0 <= ac {
		E = ac
		goto j
	}
	o = e
	p = az
	goto b
au:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c0 = m.G29
	if ab == c0 {
		goto i
	}
	c1 = m.G28
	if ab != c1 {
		goto aC
	}
	if e != D {
		goto i
	}
	E = 0
	goto j
aC:
	c2 = m.G27
	if ab != c2 {
		goto i
	}
	if e != D {
		goto az
	}
	E = 0
	goto j
aA:
	c7 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ac = c7
	goto aB
aw:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+8))
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aF + 1
aD:
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
aE:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	z = af
	F = ae
	aJ = 2
	aK = b
	goto ax
ay:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	aY = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	R = m.Env.PyObject_VectorcallMethod(m, de, b, int32(-2147483645), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if R == 0 {
		c = 156
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	a5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[76])))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[77])))
	dg = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, df, ah, dg)
	a = m.M
	if I == 0 {
		goto aF
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		j = I
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a6 + 1
	j = I
	goto l
aF:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto D
	}
	dh = m.G16
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a7, di)
	a = m.M
	if dj != 0 {
		goto aG
	}
	c = 157
	goto a
D:
	a8 = Fn6962(m, ah)
	a = m.M
	if a8 != 0 {
		j = a8
		goto l
	}
	c = 157
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
c:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cn {
		r = aq
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cn + 1
	ew = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = ew
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ey = m.G21
	if ex == ey {
		goto aI
	}
	at = 0
	O = r
	cs = -2147483647
	ct = b + 4
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	ez = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ez
	P = Fn6918(m, O, ct, cs)
	a = m.M
	Fn6904(m, at)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	cw = 172
	if P == 0 {
		c = cw
		goto a
	}
	cx = Fn7032(m, l0, P, b+12)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	if cx == 1 {
		goto ae
	}
	if cx != 0 {
		c = cw
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cA {
		goto h
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cB
	if cB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto h
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto c
f:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	cd = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[79])))
	f = m.Env.PyObject_VectorcallMethod(m, ei, b, int32(-2147483646), int32(0))
	a = m.M
	Fn6904(m, Y)
	a = m.M
	if f != 0 {
		goto aL
	}
	c = 170
	goto a
G:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = m.G5
	if dV == dW {
		goto f
	}
	dX = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[80])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bU == 0 {
		goto aM
	}
	dZ = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, an, bT)
	a = m.M
	i = dZ
aN:
	N = 167
	if i == 0 {
		c = N
		goto a
	}
	d1 = m.G9
	if i == d1 {
		goto H
	}
	d2 = m.G10
	if i == d2 {
		goto H
	}
	d3 = m.G5
	if i != d3 {
		goto aO
	}
H:
	d4 = m.G9
	bW = base.B2i32(i == d4)
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if bW != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d5
	d6 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[81])))
	if y == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b0 + 1
aS:
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[82])))
	k = m.Env.PyObject_VectorcallMethod(m, d8, b, int32(-2147483647), y)
	a = m.M
	Fn6904(m, x)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if k == 0 {
		c = N
		goto a
	}
	d9 = m.G9
	if k == d9 {
		goto K
	}
	ea = m.G10
	if k == ea {
		goto K
	}
	eb = m.G5
	if k != eb {
		goto aT
	}
K:
	ec = m.G9
	b6 = base.B2i32(k == ec)
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if b6 == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b9 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b9 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ed
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[83])))
	X = m.Env.PyObject_VectorcallMethod(m, eg, b, int32(-2147483645), int32(0))
	a = m.M
	Fn6904(m, W)
	a = m.M
	if X != 0 {
		goto aW
	}
	c = 168
	goto a
M:
	o = bS
	p = 163
	goto b
N:
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if bG == 0 {
		goto G
	}
	dJ = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[84])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bK == 0 {
		goto aX
	}
	dL = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, am, bJ)
	a = m.M
	h = dL
aY:
	if h == 0 {
		c = bC
		goto a
	}
	dN = m.G9
	if h == dN {
		goto P
	}
	dO = m.G10
	if h == dO {
		goto P
	}
	dP = m.G5
	if h != dP {
		goto aZ
	}
P:
	dQ = m.G9
	bM = base.B2i32(h == dQ)
a0:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if bM == 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bP + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dR
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[83])))
	V = m.Env.PyObject_VectorcallMethod(m, dU, b, int32(-2147483645), int32(0))
	a = m.M
	Fn6904(m, U)
	a = m.M
	if V != 0 {
		goto a2
	}
	c = 164
	goto a
a3:
	s = j
	t = 157
	goto e
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto R
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	s = S
	t = 157
	goto e
af:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[72])))
	if be == ai {
		goto a3
	}
	w = be
	bf = b + 4
	J = j
	K = ai
	bg = -2147483648
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bp + 1
a4:
	bq = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	aj = m.Env.PyObject_VectorcallMethod(m, dr, b, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if aj == 0 {
		c = 158
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aj
	ds = m.G5
	if aj == ds {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bt + 1
a5:
	dt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[87])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	du = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bv == 0 {
		goto a6
	}
	dv = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, ak, bu)
	a = m.M
	B = dv
a7:
	if B != 0 {
		goto a8
	}
	s = L
	t = 160
	goto e
a6:
	dw = m.Env.PyObject_GetAttr(m, ak, bu)
	a = m.M
	B = dw
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	T = m.Env.PyObject_VectorcallMethod(m, dy, b, int32(-2147483646), int32(0))
	a = m.M
	Fn6904(m, L)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto T
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if T == 0 {
		c = 160
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		goto U
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	dz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dA = m.G5
	if dz == dA {
		goto f
	}
	dB = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[80])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bB == 0 {
		goto a9
	}
	dD = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, al, bA)
	a = m.M
	g = dD
ba:
	bC = 163
	if g == 0 {
		c = bC
		goto a
	}
	dF = m.G9
	if g == dF {
		goto V
	}
	dG = m.G10
	if g == dG {
		goto V
	}
	dH = m.G5
	if g != dH {
		goto bb
	}
V:
	dI = m.G9
	bG = base.B2i32(g == dI)
	goto N
a9:
	dE = m.Env.PyObject_GetAttr(m, al, bA)
	a = m.M
	g = dE
	goto ba
bb:
	bD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bD {
		bG = bD
		goto N
	}
	bS = g
	goto M
aX:
	dM = m.Env.PyObject_GetAttr(m, am, bJ)
	a = m.M
	h = dM
	goto aY
aZ:
	bL = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bL < 0 {
		bS = h
		goto M
	}
	bM = bL
	goto a0
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR == 0 {
		ap = V
		goto p
	}
	goto c
aM:
	d0 = m.Env.PyObject_GetAttr(m, an, bT)
	a = m.M
	i = d0
	goto aN
aO:
	bV = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aP
	}
	o = i
	p = 167
	goto b
aR:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		c = N
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = N
	goto a
aT:
	b3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= b3 {
		b6 = b3
		goto aU
	}
	o = k
	p = 167
	goto b
aW:
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb == 0 {
		ap = X
		goto p
	}
	goto c
aL:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G32
	if ej != ek {
		goto W
	}
	el = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if el == 0 {
		goto W
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if ce <= 1073741823 {
		goto bc
	}
	l = f
q:
	ci = 170
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[85])))
	ep = Fn7044(m, l, eo)
	a = m.M
	if ep < 0 {
		o = l
		p = ci
		goto b
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[89])))
	C = m.Env.PyUnicode_Join(m, er, l)
	a = m.M
	if C == 0 {
		o = l
		p = ci
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[78])))
	ev = m.Env.PyObject_SetItem(m, et, eu, C)
	a = m.M
	if 0 <= ev {
		goto bd
	}
	s = C
	t = 170
	goto e
Y:
	if 1073741823 < ao {
		l = Z
		goto q
	}
	ch = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		l = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = Z
	goto q
W:
	cg = m.Env.PySequence_List(m, f)
	a = m.M
	if cg != 0 {
		goto be
	}
	s = f
	t = 170
	goto e
bc:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	Z = f
	ao = cf
	goto Y
be:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = cg
	ao = em
	goto Y
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cl {
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cm
	if cm != 0 {
		goto c
	}
	ap = C
	goto p
aI:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+8))
	as = *(*int32)(unsafe.Add(a, uint32(r)+12))
	co = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < co {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = co + 1
bf:
	cp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cp {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cp + 1
bg:
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	at = as
	O = ar
	cs = 2
	ct = b
	goto aJ
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, di, b, d, dj, dk, aT, dl, dm, dn, aq, aU, do, f, J, h int32
	var ar, aV, dp, dq, dr, ds, aW, as, dt, aX, du, dv, G, dw, dx, dy int32
	var aY, aZ, dz, a0, at, dA, a1, dB, dC, H, dD, dE, dF, a2, a3, dG int32
	var dH, au, av, a4, a5, a6, a7, a8, R, K, a9, S, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, aw, bk, bl, ag, bm, bn, E, L, T, bo int32
	var U, dI, bp, dJ, dK, dL, dM, dN, bq, br, bs, dO, bt, ax, dP, bu int32
	var dQ, dR, g, ah, dS, ay, dT, bv, bw, bx, by, dU, dV, dW, dX, dY int32
	var bz, dZ, ai, az, bA, V, bB, c, bC, aA, d0, aB, d1, d2, d3, d4 int32
	var bD, bE, bF, bG, d5, d6, bH, W, bI, bJ, bK, d7, d8, d9, ea, eb int32
	var bL, X, bM, bN, bO, ec, aj, bP, bQ, ed, z, bR, ee, ef, bS, eg int32
	var bT, eh, Y, Z, bU, aa, ei, bV, ej, ek, el, em, en, eo, p, ak int32
	var ep, eq, er, es, bW, bX, bY, bZ, b0, q, al, b1, et, eu, b2, b3 int32
	var b4, b5, aC, ev, ew, b6, b7, b8, b9, aD, ca, cb, ex, cc, ey, cd int32
	var aE, ez, ce, eA, eB, N, cf, eC, eD, cg, ch, ci, cj, ck, aF, cl int32
	var cm, cn, aG, co, eE, n, O, r, cp, eF, eG, eH, eI, eJ, eK, eL int32
	var cq, eM, eN, eO, eP, eQ, eR, ab, ac, cr, cs, aH, aI, ct, cu, F int32
	var I, am, an, ad, cv, cw, cx, cy, cz, cA, aJ, cB, cC, cD, aK, cE int32
	var cF, ao, cG, cH, P, cI, cJ, aL, cK, eS, o, ap, s, cL, eT, eU int32
	var eV, cM, eW, eX, eY, cN, eZ, e0, e1, e2, e3, e4, aM, aN, cO, cP int32
	var cQ, cR, cS, cT, ae, aO, af, cU, cV, cW, cX, cY, cZ, c0, c1, aP int32
	var c2, c3, c4, c5, e5, c6, c7, c8, aQ, aR, t, u, v, i, j, k int32
	var l, A, B, C, D, c9, da, w, x, y, db, dc, dd, de, e, e6 int32
	var df, Q, e7, dg, dh int32
	_, _ = dY, eb
	aS = 0
	di = m.G0
	b = di - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dj {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	default:
		dg = b
		dh = aS
	}
ac:
	m.G0 = dg + 32
	return dh
f:
	e7 = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	dg = Q
	dh = e7
	goto ac
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8118(m, l0)
	a = m.M
	Q = b
	goto f
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e6 == 0 {
		goto i
	}
	Fn8346(m, 0)
	a = m.M
	df = m.G1
	Fn8105(m, df+55029, e, df+1715)
	a = m.M
	goto i
d:
	if w == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if y == 0 {
		e = x
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dd {
		e = x
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = de
	if de != 0 {
		e = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = x
	goto a
e:
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		w = A
		x = B
		y = D
		goto d
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		w = A
		x = B
		y = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = A
	x = B
	y = D
	goto d
b:
	if k == 0 {
		w = i
		x = j
		y = l
		goto d
	}
	A = i
	B = j
	C = k
	D = l
	goto e
c:
	i = 0
	j = t
	k = u
	l = v
	goto b
n:
	t = aQ
	u = aR
	v = 0
	goto c
u:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		e = ah
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		e = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = ah
	goto a
j:
	c6 = 0
	A = c6
	B = 255
	C = c
	D = c6
	goto e
ad:
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	Q = b
	goto f
k:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		goto i
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = c5 + 1
	goto i
l:
	m.Env.PyErr_Clear(m)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cI {
		goto v
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cJ
	if cJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cK {
		o = aL
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cK + 1
	eS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = eS
ae:
	ap = 262
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto af
	}
	w = o
	x = ap
	y = 0
	goto d
w:
	bC = l2
	aA = bB
x:
	switch aA {
	case 0:
		goto ag
	default:
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC
	Fn8067(m, ed)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ee = m.G77
	if bR != ee {
		goto ah
	}
	ef = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[90])))
	eg = m.G77
	bT = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bT == 0 {
		goto ai
	}
	eh = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, z, bS)
	a = m.M
	p = eh
aj:
	ak = 257
	if p == 0 {
		aQ = ak
		aR = c
		goto n
	}
	ep = m.G9
	if p == ep {
		goto y
	}
	eq = m.G10
	if p == eq {
		goto y
	}
	er = m.G5
	if p != er {
		goto ak
	}
y:
	es = m.G9
	bY = base.B2i32(p == es)
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if bY == 0 {
		goto am
	}
	if 1073741823 < al {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
an:
	b1 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	b2 = 0
	b3 = m.Env.PyObject_VectorcallMethod(m, eu, b+20, int32(-2147483646), b2)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if b3 == 0 {
		t = ak
		u = c
		v = b2
		goto c
	}
	b9 = b3
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ca {
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cb
	if cb == 0 {
		cn = aD
		goto B
	}
g:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	co = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < co {
		n = aG
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = co + 1
	eE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = eE
ap:
	O = 260
	r = m.Env.PyDict_New(m)
	a = m.M
	if r != 0 {
		goto aq
	}
	i = n
	j = O
	k = c
	l = 0
	goto b
h:
	bB = 0
	c = V
	goto w
C:
	dO = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[93])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bu == 0 {
		goto ar
	}
	dQ = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ax, bt)
	a = m.M
	g = dQ
as:
	ah = 255
	if g == 0 {
		e = ah
		goto a
	}
	dS = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[94])))
	if ay != dT {
		goto at
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if bv <= 1073741823 {
		goto au
	}
	V = g
	goto h
ab:
	if l2 != 0 {
		goto k
	}
	e = 262
	goto a
aa:
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bs
	if l2 != 0 {
		V = br
		goto h
	}
	t = 260
	u = br
	v = bs
	goto c
Z:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = L
	if l2 != 0 {
		goto av
	}
	T = 255
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bo == 0 {
		t = T
		u = E
		v = L
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if U == 0 {
		t = T
		u = E
		v = L
		goto c
	}
	dI = m.G75
	bp = *(*int32)(unsafe.Add(a, uint32(dI)))
	if U == bp {
		P = E
		goto l
	}
	dJ = m.G23
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.G24
	if U == dK {
		t = T
		u = E
		v = L
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if U == dM {
		t = T
		u = E
		v = L
		goto c
	}
	dN = Fn8142(m, U, bp)
	a = m.M
	if dN == 0 {
		t = T
		u = E
		v = L
		goto c
	}
	P = E
	goto l
Y:
	if l2 != 0 {
		goto C
	}
	e = 254
	goto a
X:
	dk = m.G5
	if l2 == dk {
		goto aw
	}
	aT = 253
	if l2 == 0 {
		e = aT
		goto a
	}
	dl = m.G1
	dm = m.G12
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetString(m, dn, dl+57674)
	a = m.M
	e = aT
	goto a
aw:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		f = aq
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = do
ax:
	J = 254
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		aQ = J
		aR = f
		goto n
	}
	ar = 0
	aV = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[95])))
	dq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[96])))
	dr = m.Env.PyDict_SetItem(m, h, dp, dq)
	a = m.M
	if dr < ar {
		i = h
		j = J
		k = f
		l = ar
		goto b
	}
	ds = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[97])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aX == 0 {
		goto ay
	}
	du = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, as, aW)
	a = m.M
	G = du
az:
	if G == 0 {
		i = h
		j = J
		k = f
		l = ar
		goto b
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[98])))
	dy = m.Env.PyDict_SetItem(m, h, dx, G)
	a = m.M
	if 0 <= dy {
		goto aA
	}
	i = h
	j = J
	k = f
	l = G
	goto b
ay:
	dv = m.Env.PyObject_GetAttr(m, as, aW)
	a = m.M
	G = dv
	goto az
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dz = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[99])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if a1 == 0 {
		goto aB
	}
	dB = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, at, a0)
	a = m.M
	H = dB
aC:
	if H != 0 {
		goto aD
	}
	i = h
	j = J
	k = f
	l = 0
	goto b
aB:
	dC = m.Env.PyObject_GetAttr(m, at, a0)
	a = m.M
	H = dC
	goto aC
aD:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[100])))
	dF = m.Env.PyDict_SetItem(m, h, dE, H)
	a = m.M
	if dF < 0 {
		i = h
		j = J
		k = f
		l = H
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dH = m.G21
	if dG == dH {
		goto aE
	}
	a8 = b + 24
	R = f
	K = 0
	a9 = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	S = Fn8096(m, R, a8, a9)
	a = m.M
	if K == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	bg = 254
	if S == 0 {
		e = bg
		goto a
	}
	bh = Fn8345(m, l0, S, b+28)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
H:
	if bh == 1 {
		goto aG
	}
	if bh != 0 {
		e = bg
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto C
aE:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
aI:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	a8 = b + 20
	R = au
	K = av
	a9 = 2
	goto aF
aG:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Q = b
	goto f
av:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bq {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq + 1
aJ:
	bB = 1
	c = E
	goto w
ar:
	dR = m.Env.PyObject_GetAttr(m, ax, bt)
	a = m.M
	g = dR
	goto as
K:
	if 1073741823 < az {
		V = ai
		goto h
	}
	bA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		V = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	V = ai
	goto h
at:
	bx = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	if bx == 0 {
		goto aK
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by != 0 {
		goto aL
	}
aK:
	dU = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dU
	dV = m.G1
	dW = m.G12
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+21777, b+16)
	a = m.M
	goto u
au:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	ai = g
	az = bw
	goto K
aL:
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bz == 0 {
		goto u
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	ai = bz
	az = dZ
	goto K
aM:
	bC = ec
	aA = 1
	goto x
B:
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto g
ah:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+87)))
	if ex&8 != 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
aN:
	ey = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[101])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if ce == 0 {
		goto aO
	}
	eA = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, aE, cd)
	a = m.M
	N = eA
aP:
	cf = 259
	if N != 0 {
		goto aQ
	}
	i = z
	j = cf
	k = c
	l = 0
	goto b
ai:
	eo = m.Env.PyObject_GetAttr(m, z, bS)
	a = m.M
	p = eo
	goto aj
aR:
	Y = 255
	Z = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bU != 0 {
		goto aS
	}
	A = Z
	B = Y
	C = c
	D = 0
	goto e
ag:
	d0 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[94])))
	if aB != d1 {
		goto aT
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if d2 != 0 {
		goto aU
	}
	d3 = Fn8170(m, c)
	a = m.M
	if d3 != 0 {
		goto j
	}
aU:
	d4 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[102])))
	if bD == 0 {
		goto aV
	}
	bE = m.G1
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[102]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(bE+941972+bF<<2+3296)))
	m.Env.X_Py_NewReference(m, bG)
	a = m.M
	W = bG
aW:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aX:
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = c
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	X = W
aY:
	bM = Fn8345(m, l0, X, b+28)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	if bM == 1 {
		goto aZ
	}
	if bM != 0 {
		goto aR
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aM
aT:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	if bJ == 0 {
		goto a0
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if bK != 0 {
		goto a1
	}
a0:
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	d8 = m.G1
	d9 = m.G12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, d8+21712, b)
	a = m.M
	goto j
aV:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[103])))
	bH = m.Env.X_PyObject_GC_New(m, d6)
	a = m.M
	if bH == 0 {
		goto j
	}
	W = bH
	goto aW
a1:
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bL == 0 {
		goto j
	}
	X = bL
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Q = b
	goto f
aS:
	aa = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if aa == 0 {
		A = Z
		B = Y
		C = c
		D = 0
		goto e
	}
	ei = m.G75
	bV = *(*int32)(unsafe.Add(a, uint32(ei)))
	if aa == bV {
		P = c
		goto l
	}
	ej = m.G23
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.G24
	if aa == ek {
		A = Z
		B = Y
		C = c
		D = 0
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if aa == em {
		A = Z
		B = Y
		C = c
		D = 0
		goto e
	}
	en = Fn8142(m, aa, bV)
	a = m.M
	if en != 0 {
		P = c
		goto l
	}
	A = Z
	B = Y
	C = c
	D = 0
	goto e
ak:
	bW = 0
	bX = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bX < bW {
		i = p
		j = ak
		k = c
		l = bW
		goto b
	}
	bY = bX
	goto al
am:
	if 1073741823 < al {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
a2:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	b6 = m.Env.PyObject_VectorcallMethod(m, ew, b+20, int32(-2147483647), aC)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto M
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if b6 == 0 {
		t = ak
		u = c
		v = aC
		goto c
	}
	b9 = b6
	goto ao
aO:
	eB = m.Env.PyObject_GetAttr(m, aE, cd)
	a = m.M
	N = eB
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	cg = m.Env.PyObject_VectorcallMethod(m, eD, b+20, int32(-2147483646), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto N
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	if cg == 0 {
		aQ = cf
		aR = c
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cg
	cl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cm
	if cm != 0 {
		goto g
	}
	cn = aF
	goto B
aq:
	cp = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[95])))
	eG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[106])))
	eH = m.Env.PyDict_SetItem(m, r, eF, eG)
	a = m.M
	if eH < 0 {
		i = n
		j = O
		k = c
		l = r
		goto b
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[107])))
	eK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eL = m.Env.PyDict_SetItem(m, r, eJ, eK)
	a = m.M
	if eL < 0 {
		i = n
		j = O
		k = c
		l = r
		goto b
	}
	cq = 0
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[108])))
	eO = m.G9
	eP = m.Env.PyDict_SetItem(m, r, eN, eO)
	a = m.M
	if eP < cq {
		i = n
		j = O
		k = c
		l = r
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eR = m.G21
	if eQ == eR {
		goto a3
	}
	F = cq
	I = n
	am = -2147483647
	an = b + 24
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	ad = Fn8096(m, I, an, am)
	a = m.M
	if F == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cv {
		goto s
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cw
	if cw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	cx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cx {
		goto P
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	if cy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	cz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cz {
		goto Q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cA
	if cA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	aJ = 0
	if ad == aJ {
		t = O
		u = c
		v = aJ
		goto c
	}
	cB = Fn8345(m, l0, ad, b+28)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	if cB == 1 {
		goto a4
	}
	if cB != 0 {
		t = O
		u = c
		v = aJ
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cE {
		goto S
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cF
	if cF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aA = 0
	goto x
a3:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr + 1
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs + 1
a6:
	aH = 2
	aI = b + 20
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		F = ac
		I = ab
		am = aH
		an = aI
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		F = ac
		I = ab
		am = aH
		an = aI
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = ac
	I = ab
	am = aH
	an = aI
	goto r
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Q = b
	goto f
af:
	cL = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[95])))
	eU = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[106])))
	eV = m.Env.PyDict_SetItem(m, s, eT, eU)
	a = m.M
	if eV < 0 {
		w = o
		x = ap
		y = s
		goto d
	}
	cM = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[107])))
	eX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[109])))
	eY = m.Env.PyDict_SetItem(m, s, eW, eX)
	a = m.M
	if eY < 0 {
		w = o
		x = ap
		y = s
		goto d
	}
	cN = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[108])))
	e1 = m.G10
	e2 = m.Env.PyDict_SetItem(m, s, e0, e1)
	a = m.M
	if e2 < cN {
		w = o
		x = ap
		y = s
		goto d
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e4 = m.G21
	if e3 == e4 {
		goto a7
	}
	cS = -2147483647
	cT = b + 24
	ae = o
	aO = cN
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	af = Fn8096(m, ae, cT, cS)
	a = m.M
	Fn8067(m, aO)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cW {
		goto U
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cX
	if cX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	cY = 262
	if af == 0 {
		e = cY
		goto a
	}
	cZ = Fn8345(m, l0, af, b+28)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	if cZ == 1 {
		goto ad
	}
	if cZ != 0 {
		e = cY
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < c2 {
		goto k
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = c3
	if c3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto k
a7:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cO {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cO + 1
a9:
	cP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cP + 1
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	cS = 2
	cT = b + 20
	ae = aM
	aO = aN
	goto a8
}
func Fn9026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, dk, b, dl, ae, at, aT, dm, dn, au, aU, av, aw, ax, ay, aV int32
	var az, aW, aA, do, aX, aY, aZ, aB, a0, aC, a1, a2, dp, H, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, af, bb, ag, dq, dr, ds, c, g, bc, dt int32
	var du, dv, bd, dw, dx, dy, be, dz, dA, dB, bf, dC, dD, dE, bg, dF int32
	var aD, dG, I, bh, bi, dH, dI, dJ, bj, k, dK, bk, dL, bl, dM, dN int32
	var l, bm, bn, bo, dO, dP, aE, aF, bp, bq, br, bs, z, bt, J, bu int32
	var d, bv, bw, bx, by, dQ, dR, dS, dT, bz, bA, bB, bC, bD, bE, bF int32
	var dU, aG, dV, K, bG, bH, dW, dX, dY, bI, aH, dZ, bJ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, ah, n, bK, eb, ec, ed, bL, L int32
	var aI, bM, bN, ee, ef, i, bO, bP, ai, bQ, bR, eg, bS, N, A, bT int32
	var bU, bV, eh, ei, ej, ek, el, em, en, eo, bW, bX, bY, bZ, o, ep int32
	var b0, eq, b1, er, es, e, b2, b3, b4, aJ, et, b5, eu, ev, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, aj, b6, b7, b8, b9, ca, h, eF, eG int32
	var eH, O, eI, eJ, cb, cc, eK, eL, aK, f, aL, eM, cd, ce, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, ak, eY, al, aM, cf, j, aN int32
	var eZ, e0, e1, cg, e2, e3, ch, ci, cj, ck, cl, s, cm, cn, co, cp int32
	var cq, e4, aO, e5, P, cr, cs, e6, e7, e8, ct, t, e9, fa, aP, aQ int32
	var cu, cv, cw, cx, u, B, cy, cz, cA, fb, v, cB, am, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, an, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, C, D, E, F, G, aR, cX, cY, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, cZ, c0, w, ao, ap, x, y, c1, c2, c3 int32
	var c4, c5, c6, c7, p, q, c8, c9, ab, ac, da, db, dc, dd, r, aq int32
	var de, df, ar, fc, fd, fe, dg, ff, fg, fh, as, dh, di, dj, ad int32
	var fi int64
	_, _, _, _ = ds, el, fe, fh
	aS = 0
	dk = m.G0
	b = dk - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	dl = m.G1
	fi = *(*int64)(unsafe.Add(a, uint32(dl)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fi
	if l3 == aS {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 85042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 104833
	dq = m.G12
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ag+104287, b+32)
	a = m.M
e:
	dj = m.G1
	Fn8987(m, dj+84861, 190, dj+1001)
	a = m.M
	ad = 0
f:
	m.G0 = b + 160
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as == 0 {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dh {
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = di
	if di != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dg + 85042
	ff = m.G12
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, dg+104789, b+96)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar + 85042
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar + 104833
	fc = m.G12
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, ar+104287, b+64)
	a = m.M
	goto c
g:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto ah
	}
	bc = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[111])))
	du = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[112])))
	dv = m.Env.PyDict_SetItem(m, g, dt, du)
	a = m.M
	if dv < 0 {
		goto h
	}
	bd = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[113])))
	dx = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[114])))
	dy = m.Env.PyDict_SetItem(m, g, dw, dx)
	a = m.M
	if dy < 0 {
		goto h
	}
	be = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[115])))
	dA = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[116])))
	dB = m.Env.PyDict_SetItem(m, g, dz, dA)
	a = m.M
	if dB < 0 {
		goto h
	}
	bf = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[117])))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	dE = m.Env.PyDict_SetItem(m, g, dC, dD)
	a = m.M
	if dE < 0 {
		goto h
	}
	bg = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[119])))
	aD = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[120])))
	dG = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aD, dG)
	a = m.M
	if I == 0 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		k = I
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bh + 1
	k = I
x:
	dK = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[121])))
	dL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dL)+72))
	if bl == 0 {
		goto aj
	}
	dM = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, k, bk)
	a = m.M
	l = dM
ak:
	if l != 0 {
		goto al
	}
	bm = 0
	b6 = k
	b7 = bm
	b8 = 198
	b9 = bm
am:
	ca = 0
	V = ca
	W = b6
	X = b7
	Y = b8
	Z = b9
	aa = ca
y:
	cZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cZ {
		w = V
		ao = X
		ap = Y
		x = Z
		y = aa
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c0
	if c0 != 0 {
		w = V
		ao = X
		ap = Y
		x = Z
		y = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	w = V
	ao = X
	ap = Y
	x = Z
	y = aa
l:
	if w == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if y == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	c7 = m.G1
	Fn8987(m, c7+84861, ap, c7+1001)
	a = m.M
	c9 = ao
an:
	ab = 0
	ac = c9
ao:
	da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if ac == 0 {
		r = ab
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dc {
		r = ab
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dd
	if dd != 0 {
		r = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	r = ab
i:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		ad = r
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		ad = r
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		ad = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = r
	goto f
u:
	if l2 != 1 {
		goto af
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bb {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bb + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	c = af
	goto g
v:
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+87)))
	if dn&4 == 0 {
		goto aq
	}
	au = l2 << 2
	aU = l1 + au
	av = b + 128 + au
	aw = 0
ar:
	ax = aw << 2
	ay = *(*int32)(unsafe.Add(a, uint32(l3+16+ax)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if aV == 0 {
		goto as
	}
	az = av + 4
	aW = aV
	aA = b + 108 + au
at:
	do = *(*int32)(unsafe.Add(a, uint32(aW)))
	if do == ay {
		goto au
	}
	aX = 4
	aY = *(*int32)(unsafe.Add(a, uint32(az)))
	if aY != 0 {
		az = az + aX
		aW = aY
		aA = aA + aX
		goto at
	}
as:
	aZ = Fn9027(m, ay, b+128, av, b+112)
	a = m.M
	if aZ != 1 {
		goto av
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aU+ax)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
ax:
	a2 = aw + 1
	if a2 != ae {
		aw = a2
		goto ar
	}
ay:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < l2 {
		c = H
		goto g
	}
	a3 = (1 - l2) & 7
	if a3 == 0 {
		a8 = l2
		goto az
	}
	a4 = l2
	a5 = a3
aA:
	if H == 0 {
		goto w
	}
	a6 = a4 + 1
	a7 = a5 + -1
	if a7 != 0 {
		a4 = a6
		a5 = a7
		goto aA
	}
	a8 = a6
az:
	if uint32(l2+6) < 7 {
		c = H
		goto g
	}
	a9 = a8 + -1
aB:
	if H == 0 {
		goto w
	}
	ba = a9 + 8
	if ba != 0 {
		a9 = ba
		goto aB
	}
	c = H
	goto g
ae:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto v
av:
	if aZ != -1 {
		goto ag
	}
	goto c
aq:
	dp = Fn9028(m, l3, b+128, b+108, l2, ae)
	a = m.M
	if dp < 0 {
		goto c
	}
	goto ay
au:
	aC = *(*int32)(unsafe.Add(a, uint32(aU+ax)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
	goto ax
a:
	c8 = m.G1
	Fn8987(m, c8+84861, p, c8+1001)
	a = m.M
	c9 = q
	goto an
p:
	p = 198
	q = 0
	goto a
j:
	if R == 0 {
		w = Q
		ao = d
		ap = S
		x = T
		y = U
		goto l
	}
	V = Q
	W = R
	X = d
	Y = S
	Z = T
	aa = U
	goto y
k:
	aR = 0
	cX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cX {
		Q = aR
		R = C
		S = D
		T = E
		U = G
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cY
	if cY != 0 {
		Q = aR
		R = C
		S = D
		T = E
		U = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	Q = aR
	R = C
	S = D
	T = E
	U = G
	goto j
A:
	C = cU
	D = cV
	E = b2
	F = cW
	G = 0
	goto k
q:
	eF = m.Env.PyDict_GetItemRef(m, g, c, b+128)
	a = m.M
	if eF != 0 {
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+87)))
	if eH&4 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	O = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if O == 0 {
		goto d
	}
	eI = m.G34
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	m.Env.PyErr_SetObject(m, eJ, O)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	if cc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
d:
	aK = 201
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if f == 0 {
		cU = e
		cV = aK
		cW = h
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eM = m.G27
	if aL != eM {
		goto aF
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if cd <= 1073741823 {
		goto aG
	}
	j = f
r:
	aN = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	cg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ci = 25
	cj = 31
	ck = 2
	cl = 7
	s = Fn9030(m, b+128, 5, e2+e3+33, ch<<(uint(ci)%32)>>(uint(cj)%32)+int32(uint32(ch)>>(uint(ck)%32))&cl|(cg<<(uint(ci)%32)>>(uint(cj)%32)+int32(uint32(cg)>>(uint(ck)%32))&cl))
	a = m.M
	if s != 0 {
		goto aH
	}
	C = e
	D = aK
	E = j
	F = h
	G = 0
	goto k
B:
	if bE == 0 {
		goto aI
	}
	bF = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[119])))
	aG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[125])))
	dV = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aG, dV)
	a = m.M
	if K == 0 {
		goto aJ
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		o = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bG + 1
	o = K
C:
	ep = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[126])))
	eq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b1 == 0 {
		goto aK
	}
	er = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, o, b0)
	a = m.M
	e = er
aL:
	b2 = 0
	if e != 0 {
		goto aM
	}
	cU = 0
	cV = 200
	cW = o
	goto A
D:
	r = 0
	goto i
ah:
	bD = m.G1
	Fn8987(m, bD+84861, 192, bD+1001)
	a = m.M
	goto D
h:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bC = m.G1
	Fn8987(m, bC+84861, 192, bC+1001)
	a = m.M
	goto D
ai:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aN
	}
	dH = m.G16
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, bi, dI)
	a = m.M
	if dJ == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bj = Fn9029(m, aD)
	a = m.M
	if bj == 0 {
		goto p
	}
	k = bj
	goto x
aj:
	dN = m.Env.PyObject_GetAttr(m, k, bk)
	a = m.M
	l = dN
	goto ak
al:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	dO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dP = m.G21
	if dO == dP {
		goto aO
	}
	z = 0
	bt = b + 132
	J = l
	bu = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	d = Fn9007(m, J, bt, bu)
	a = m.M
	if z == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if d == 0 {
		goto p
	}
	dQ = m.G9
	if d == dQ {
		goto H
	}
	dR = m.G10
	if d == dR {
		goto H
	}
	dS = m.G5
	if d != dS {
		goto aQ
	}
H:
	dT = m.G9
	bE = base.B2i32(d == dT)
	goto B
aO:
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
aR:
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bq {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq + 1
aS:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	z = aF
	bt = b + 128
	J = aE
	bu = 2
	goto aP
aQ:
	bz = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bz {
		bE = bz
		goto B
	}
	p = 199
	q = d
	goto a
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = m.G27
	if aH != dZ {
		goto aT
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		n = c
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
	n = c
J:
	bK = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n
	ed = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	L = Fn9030(m, b+128, 3, ed+45, bL<<25>>31+int32(uint32(bL)>>2)&7)
	a = m.M
	if L != 0 {
		goto aU
	}
	aI = 0
	C = aI
	D = 207
	E = aI
	F = n
	G = aI
	goto k
aJ:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto K
	}
	dW = m.G16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bH, dX)
	a = m.M
	if dY != 0 {
		goto aV
	}
	p = 200
	q = d
	goto a
K:
	bI = Fn9029(m, aG)
	a = m.M
	if bI != 0 {
		o = bI
		goto C
	}
	p = 200
	q = d
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aT:
	d0 = m.G28
	if aH != d0 {
		goto aW
	}
	d1 = m.G28
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
	d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = d3
L:
	if ah != 0 {
		n = ah
		goto J
	}
	p = 207
	q = d
	goto a
aW:
	d4 = m.G29
	if aH == d4 {
		d5 = m.G29
		d6 = *(*int32)(unsafe.Add(a, uint32(d5)+44))
		d7 = m.T0[d6].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ah = d7
		goto L
	}
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[128])))
	ea = m.Env.PyObject_Format(m, c, d9)
	a = m.M
	ah = ea
	goto L
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	ee = m.G4
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	i = Fn9007(m, ef, b+116, -2147483647)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	ai = 207
	if i == 0 {
		p = ai
		q = d
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+84))
	if bR&1073741824 == 0 {
		goto aX
	}
	m.Env.PyErr_SetObject(m, bQ, i)
	a = m.M
b:
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		p = ai
		q = d
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		p = ai
		q = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = ai
	q = d
	goto a
aX:
	if -1 < bR {
		goto O
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if eg&64 == 0 {
		goto O
	}
	bS = 0
	N = m.Env.PyTuple_New(m, bS)
	a = m.M
	if N == bS {
		goto b
	}
	A = m.Env.PyObject_Call(m, i, N, int32(0))
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
P:
	if A == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if eh&64 != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	ei = m.G1
	ej = m.G12
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+96148, b)
	a = m.M
aZ:
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bX
	if bX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
aY:
	m.Env.PyErr_SetObject(m, i, A)
	a = m.M
	goto aZ
O:
	em = m.G1
	en = m.G12
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	m.Env.PyErr_SetString(m, eo, em+37950)
	a = m.M
	goto b
aK:
	es = m.Env.PyObject_GetAttr(m, o, b0)
	a = m.M
	e = es
	goto aL
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G27
	if aJ != et {
		goto a0
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		h = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
	h = c
	goto q
a0:
	eu = m.G28
	if aJ != eu {
		goto a1
	}
	ev = m.G28
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+44))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = ex
R:
	if aj != 0 {
		h = aj
		goto q
	}
	b6 = e
	b7 = d
	b8 = 201
	b9 = 0
	goto am
a1:
	ey = m.G29
	if aJ == ey {
		ez = m.G29
		eA = *(*int32)(unsafe.Add(a, uint32(ez)+44))
		eB = m.T0[eA].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aj = eB
		goto R
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[128])))
	eE = m.Env.PyObject_Format(m, c, eD)
	a = m.M
	aj = eE
	goto R
aE:
	eK = m.G34
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetObject(m, eL, c)
	a = m.M
	goto d
S:
	if 1073741823 < aM {
		j = al
		goto r
	}
	cf = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		j = al
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = al
	goto r
aF:
	eN = m.G28
	if aL != eN {
		goto a2
	}
	eO = m.G28
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+44))
	eQ = m.T0[eP].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ak = eQ
T:
	if ak == 0 {
		C = e
		D = aK
		E = b2
		F = h
		G = f
		goto k
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	al = ak
	aM = eY
	goto S
aG:
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	al = f
	aM = ce
	goto S
a2:
	eR = m.G29
	if aL == eR {
		eS = m.G29
		eT = *(*int32)(unsafe.Add(a, uint32(eS)+44))
		eU = m.T0[eT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ak = eU
		goto T
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[128])))
	eX = m.Env.PyObject_Format(m, f, eW)
	a = m.M
	ak = eX
	goto T
aH:
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	cq = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[119])))
	aO = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[129])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aO, e5)
	a = m.M
	if P == 0 {
		goto a3
	}
	cr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cr {
		t = P
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cr + 1
	t = P
W:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fa = m.G21
	if e9 == fa {
		goto a4
	}
	u = 0
	B = e
	cy = -2147483647
	cz = b + 112 | 4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	cA = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fb
	v = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[131])))
	if v == 0 {
		cM = u
		cN = B
		cO = t
		cP = s
		goto a6
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cB + 1
a7:
	am = m.Env.PyObject_Vectorcall(m, B, cz, cy, v)
	a = m.M
	if u == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cE {
		goto X
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cF
	if cF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto Z
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cJ
	if cJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	if am != 0 {
		goto a8
	}
	an = 0
	cM = an
	cN = an
	cO = an
	cP = an
a6:
	Q = cM
	R = cN
	S = 200
	T = cO
	U = cP
	goto j
ab:
	cT = 0
	V = cT
	W = e
	X = d
	Y = 202
	Z = cT
	aa = s
	goto y
a3:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto a9
	}
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cs, e7)
	a = m.M
	if e8 == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ct = Fn9029(m, aO)
	a = m.M
	if ct == 0 {
		goto ab
	}
	t = ct
	goto W
a4:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cu {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cu + 1
ba:
	cv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cv {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cv + 1
bb:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	u = aQ
	B = aP
	cy = 2
	cz = b + 112
	goto a5
a8:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto ad
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cS + 1
bc:
	ab = d
	ac = d
	goto ao
}
func Fn9785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, dd, b, aU, Z, aV, as, aW, at, aX, au, aY, de, df, av, aZ int32
	var aw, a0, ax, a1, aa, dg, dh, di, dj, dk, a2, a3, ay, az, dl, aA int32
	var aB, u, v, dm, dn, do, dp, a4, w, r, a5, e, a6, a7, a8, dq int32
	var aC, dr, J, a9, ba, ds, dt, du, bb, n, dv, dw, aD, aE, bc, bd int32
	var be, bf, K, bg, x, bh, c, bi, bj, bk, bl, dx, bm, dy, dz, L int32
	var N, bn, bo, aF, aG, bp, bq, q, s, ab, ac, br, bs, bt, bu, bv int32
	var bw, dA, dB, bx, dC, by, dD, g, dE, dF, dG, bz, dH, aH, dI, O int32
	var bA, bB, dJ, dK, dL, dM, dN, bC, dO, aI, dP, P, bD, bE, dQ, dR int32
	var dS, dT, dU, bF, h, dV, bG, dW, bH, dX, dY, f, ad, bI, bJ, dZ int32
	var aJ, d0, Q, bK, bL, d1, d2, d3, bM, y, d4, d5, aK, aL, bN, bO int32
	var bP, bQ, bR, R, z, bS, ae, bT, bU, bV, bW, bX, bY, d6, d7, bZ int32
	var d8, b0, d9, b1, b2, ea, b3, eb, b4, b5, ec, b6, ed, aM, b7, S int32
	var ee, b8, ef, b9, ca, eg, d, eh, ei, ej, cb, ek, aN, el, T, cc int32
	var cd, em, en, eo, ce, ep, aO, eq, U, cf, cg, er, es, et, eu, ev int32
	var ch, o, ew, ex, aP, aQ, ci, cj, ck, cl, A, V, cm, cn, co, af int32
	var cp, cq, cr, cs, ey, ez, ct, eA, cu, p, eB, eC, aR, aS, cv, cw int32
	var cx, cy, W, cz, B, cA, cB, ag, cC, cD, cE, cF, eD, cG, eE, cH int32
	var cI, eF, i, C, cJ, cK, cL, cM, j, k, l, cN, D, E, F, cO int32
	var cP, cQ, cR, ah, ai, aj, ak, cS, cT, G, H, I, t, cU, cV, cW int32
	var cX, cY, cZ, al, c0, c1, am, c2, c3, an, c4, c5, X, ao, eG, eH int32
	var eI, ap, c6, c7, aq, c8, c9, ar, da, db, dc, Y int32
	var eJ, eK int64
	_, _ = di, eI
	aT = 0
	dd = m.G0
	b = dd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	eJ = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eK
	if l3 == aT {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto f
	}
	if Z == 0 {
		goto x
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 16758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21920
	dg = m.G12
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, aa+104287, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	dc = m.G1
	Fn9652(m, dc+16749, 116, dc+2501)
	a = m.M
	Y = 0
h:
	m.G0 = b + 96
	return Y
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 16758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 21920
	eG = m.G12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, ao+104287, b+32)
	a = m.M
	goto f
ag:
	X = v + 2
	goto c
ah:
	X = v + 3
	goto c
ai:
	X = l2 + az
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
aj:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 + 1
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
al:
	a8 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[134])))
	aC = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[135])))
	dr = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aC, dr)
	a = m.M
	if J == 0 {
		goto am
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		n = J
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	n = J
A:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dw = m.G21
	if dv == dw {
		goto an
	}
	K = n
	bg = b + 80 | 4
	x = 0
	bh = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	c = Fn9646(m, K, bg, bh)
	a = m.M
	if x == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	dx = m.G5
	if w != dx {
		g = w
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
ap:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = m.G21
	if dy == dz {
		goto aq
	}
	q = 0
	s = c
	ab = b + 84
	ac = -2147483648
n:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bs = Fn9646(m, s, ab, ac)
	a = m.M
	if q == br {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bv {
		goto D
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bw
	if bw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	dA = m.G5
	if bs != 0 {
		goto ar
	}
	D = dA
	E = r
	F = 120
d:
	cO = m.G1
	Fn9652(m, cO+16749, F, cO+2501)
	a = m.M
	cP = D
	cQ = E
	cR = e
as:
	ah = cP
	ai = cQ
	aj = cR
	ak = 0
at:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		G = ah
		H = ai
		I = aj
		t = ak
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT != 0 {
		G = ah
		H = ai
		I = aj
		t = ak
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = ah
	H = ai
	I = aj
	t = ak
p:
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto E
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	cY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto r
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == 0 {
		Y = t
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		Y = t
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		Y = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	Y = t
	goto h
H:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		aB = l2
		goto au
	}
	ay = b + 64 + l2<<2
	az = 0
av:
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dl == 0 {
		goto ai
	}
	aA = az + 1
	if a3^aA != 3 {
		ay = ay + 4
		az = aA
		goto av
	}
	aB = l2 + aA
au:
	if uint32(l2) < 3 {
		goto i
	}
	u = b + 64 + aB<<2
	v = aB
aw:
	dm = *(*int32)(unsafe.Add(a, uint32(u)))
	if dm == 0 {
		X = v
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if dn != 0 {
		goto ax
	}
	X = v + 1
	goto c
ad:
	dj = m.G1
	dk = Fn9778(m, l3, aV, b+80, b+64, l2, Z, dj+16758)
	a = m.M
	if dk < 0 {
		goto f
	}
	goto H
x:
	if l2 != 3 {
		goto af
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto i
y:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	de = m.G1
	df = Fn9778(m, l3, aV, b+80, b+64, l2, Z, de+16758)
	a = m.M
	if df < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto H
z:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	goto y
ae:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	goto z
ax:
	do = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if do == 0 {
		goto ag
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if dp == 0 {
		goto ah
	}
	a4 = v + 4
	if a4 != 3 {
		u = u + 16
		v = a4
		goto aw
	}
	goto i
a:
	cN = m.G1
	Fn9652(m, cN+16749, l, cN+2501)
	a = m.M
	cP = g
	cQ = j
	cR = k
	goto as
b:
	eh = m.G5
	if e == eh {
		goto aE
	}
	i = e
e:
	C = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if C != 0 {
		goto aF
	}
	j = d
	k = i
	l = 131
	goto a
I:
	eg = m.G5
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	d = ca
	goto b
s:
	ee = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < b8 {
		d = S
		goto b
	}
	ef = m.G5
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = b9
	if b9 != 0 {
		d = S
		goto b
	}
	ca = S
	goto I
m:
	b7 = m.G1
	Fn9652(m, b7+16749, 118, b7+2501)
	a = m.M
	G = w
	H = r
	I = e
	t = 0
	goto p
am:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aG
	}
	ds = m.G16
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, ba, dt)
	a = m.M
	if du == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bb = Fn9665(m, aC)
	a = m.M
	if bb == 0 {
		goto m
	}
	n = bb
	goto A
an:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bc {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bc + 1
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bd {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bd + 1
aI:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	K = aD
	bg = b + 80
	x = aE
	bh = 4
	goto ao
C:
	dE = m.G5
	if r != dE {
		d = r
		goto b
	}
	dF = m.G27
	dG = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[134])))
	if c != dF {
		goto aJ
	}
	dH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[136])))
	dI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, bz, aH, dI)
	a = m.M
	if O == 0 {
		goto aK
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		S = O
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bA + 1
	S = O
	goto s
aq:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bn + 1
aL:
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bo + 1
aM:
	aF = 1
	aG = b + 80
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		q = N
		s = L
		ab = aG
		ac = aF
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		q = N
		s = L
		ab = aG
		ac = aF
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = N
	s = L
	ab = aG
	ac = aF
	goto n
ar:
	dB = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < bx {
		goto K
	}
	dC = m.G5
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = by
	if by != 0 {
		goto K
	}
	dD = m.G5
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
K:
	g = bs
	goto C
aJ:
	dO = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[137])))
	dP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, bz, aI, dP)
	a = m.M
	if P == 0 {
		goto aN
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		h = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bD + 1
	h = P
L:
	dV = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[138])))
	dW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bH == 0 {
		goto aO
	}
	dX = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, h, bG)
	a = m.M
	f = dX
aP:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto aQ
	}
	if 1073741823 < ad {
		goto M
	}
	bI = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bJ = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[134])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[136])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aJ, d0)
	a = m.M
	if Q == 0 {
		goto aR
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		y = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK + 1
	y = Q
N:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d5 = m.G21
	if d4 == d5 {
		goto aS
	}
	bR = b + 84
	R = f
	z = 0
	bS = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	ae = Fn9646(m, R, bR, bS)
	a = m.M
	if z == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	d6 = m.G5
	if ae != 0 {
		goto aU
	}
	j = d6
	k = e
	l = 125
	goto a
aK:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto Q
	}
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.G5
	dM = m.Env.PyErr_GivenExceptionMatches(m, bB, dK)
	a = m.M
	if dM != 0 {
		goto aV
	}
	D = g
	E = dL
	F = 123
	goto d
Q:
	dN = m.G5
	bC = Fn9665(m, aH)
	a = m.M
	if bC != 0 {
		S = bC
		goto s
	}
	D = g
	E = dN
	F = 123
	goto d
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
u:
	j = aM
	k = e
	l = 125
	goto a
aN:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aW
	}
	dQ = m.G16
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.G5
	dT = m.Env.PyErr_GivenExceptionMatches(m, bE, dR)
	a = m.M
	if dT == 0 {
		aM = dS
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	dU = m.G5
	bF = Fn9665(m, aI)
	a = m.M
	if bF == 0 {
		aM = dU
		goto u
	}
	h = bF
	goto L
aO:
	dY = m.Env.PyObject_GetAttr(m, h, bG)
	a = m.M
	f = dY
	goto aP
R:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	ed = m.G5
	aM = ed
	goto u
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	eb = m.G5
	b4 = 125
	if 1073741823 < b3 {
		j = eb
		k = e
		l = b4
		goto a
	}
	b5 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	ec = m.G5
	if b5 != 0 {
		j = ec
		k = e
		l = b4
		goto a
	}
	b6 = f
	goto R
aQ:
	d9 = m.G5
	b1 = 125
	if 1073741823 < ad {
		j = d9
		k = e
		l = b1
		goto a
	}
	b2 = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	ea = m.G5
	if b2 == 0 {
		b6 = h
		goto R
	}
	j = ea
	k = e
	l = b1
	goto a
aR:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aX
	}
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bL, d2)
	a = m.M
	if d3 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bM = Fn9665(m, aJ)
	a = m.M
	if bM == 0 {
		goto S
	}
	y = bM
	goto N
aS:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bN {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bN + 1
aY:
	bO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bO {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bO + 1
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	bR = b + 80
	R = aK
	z = aL
	bS = 2
	goto aT
aU:
	d7 = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bZ {
		d = ae
		goto b
	}
	d8 = m.G5
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = b0
	if b0 != 0 {
		d = ae
		goto b
	}
	ca = ae
	goto I
aE:
	ei = m.G27
	ej = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[134])))
	if c != ei {
		goto a0
	}
	ek = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[139])))
	el = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, cb, aN, el)
	a = m.M
	if T == 0 {
		goto a1
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		p = T
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cc + 1
	p = T
U:
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eC = m.G21
	if eB == eC {
		goto a2
	}
	W = p
	cz = b + 84
	B = 0
	cA = -2147483648
a3:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	ag = Fn9646(m, W, cz, cA)
	a = m.M
	if B == cB {
		goto v
	}
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto v
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto V
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
V:
	if ag != 0 {
		goto a4
	}
	D = g
	E = d
	F = 128
	goto d
W:
	eF = m.G5
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	i = cI
	goto e
a0:
	ep = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[140])))
	eq = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, cb, aO, eq)
	a = m.M
	if U == 0 {
		goto a5
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		o = U
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cf + 1
	o = U
X:
	ew = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = m.G21
	if ew == ex {
		goto a6
	}
	A = 0
	V = o
	cm = b + 84
	cn = -2147483648
a7:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	af = Fn9646(m, V, cm, cn)
	a = m.M
	if A == co {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	ey = m.G5
	if af != 0 {
		goto a8
	}
	j = d
	k = ey
	l = 130
	goto a
a1:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto Z
	}
	em = m.G16
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_GivenExceptionMatches(m, cd, en)
	a = m.M
	if eo != 0 {
		goto a9
	}
	D = g
	E = d
	F = 128
	goto d
Z:
	ce = Fn9665(m, aN)
	a = m.M
	if ce != 0 {
		p = ce
		goto U
	}
	D = g
	E = d
	F = 128
	goto d
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
a5:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aa
	}
	er = m.G16
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.G5
	eu = m.Env.PyErr_GivenExceptionMatches(m, cg, es)
	a = m.M
	if eu != 0 {
		goto ba
	}
	j = d
	k = et
	l = 130
	goto a
aa:
	ev = m.G5
	ch = Fn9665(m, aO)
	a = m.M
	if ch != 0 {
		o = ch
		goto X
	}
	j = d
	k = ev
	l = 130
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
a6:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ci {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ci + 1
bb:
	cj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cj {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cj + 1
bc:
	ck = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	A = aQ
	V = aP
	cm = b + 80
	cn = 1
	goto a7
a8:
	ez = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ct {
		i = af
		goto e
	}
	eA = m.G5
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = cu
	if cu != 0 {
		i = af
		goto e
	}
	cI = af
	goto W
a2:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cv + 1
bd:
	cw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cw {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cw + 1
be:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto ac
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	W = aR
	cz = b + 80
	B = aS
	cA = 1
	goto a3
a4:
	eD = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < cG {
		i = ag
		goto e
	}
	eE = m.G5
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = cH
	if cH != 0 {
		i = ag
		goto e
	}
	cI = ag
	goto W
aF:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cK + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = g
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cL + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = i
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = c
	ah = g
	ai = d
	aj = i
	ak = C
	goto at
}
func Fn9844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dw, b, az, aW, dx, aX, ac, aY, d, dy, aA, dz, H, aZ, a0, dA int32
	var dB, dC, a1, n, dD, a2, dE, dF, dG, dH, a3, dI, dJ, dK, dL, a4 int32
	var dM, dN, dO, dP, a5, dQ, dR, dS, dT, a6, dU, dV, dW, dX, dY, ad int32
	var aB, a7, a8, a9, ba, bb, I, bc, bd, dZ, d0, d1, d2, ae, be, bf int32
	var bg, bh, bi, c, bj, bk, d3, d4, bl, bm, aC, bn, d5, bo, af, bp int32
	var bq, J, d6, d7, d8, d9, aD, br, bs, bt, bu, ea, eb, ec, bv, ag int32
	var bw, K, bx, L, N, by, i, bz, aE, bA, bB, aF, ed, aG, B, O int32
	var bC, bD, bE, aH, ee, bF, bG, ef, eg, eh, bH, ei, ej, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, P, l, Q, bR, ah, bS, bT, bU, ai, ek int32
	var aI, z, el, bV, aJ, bW, aK, bX, em, C, q, r, bY, bZ, en, aL int32
	var eo, R, b0, b1, ep, eq, er, b2, s, es, b3, et, b4, eu, ev, o int32
	var b5, b6, ew, ex, aj, ak, b7, b8, b9, ca, D, S, cb, cc, T, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, aM, cr, ey int32
	var U, al, cs, ct, p, cu, am, cv, cw, cx, cy, cz, an, cA, cB, v int32
	var cC, ez, ao, A, w, eA, cD, eB, eC, eD, eE, eF, aN, cE, aO, cF int32
	var eG, cG, aP, cH, eH, eI, aQ, ap, eJ, aR, eK, V, cI, cJ, eL, eM int32
	var eN, cK, t, eO, cL, eP, cM, eQ, eR, u, cN, cO, cP, eS, eT, aS int32
	var aT, cQ, cR, cS, cT, E, W, cU, cV, eU, aq, cW, cX, cY, cZ, c0 int32
	var c1, c2, F, ar, as, eV, eW, at, c3, c4, c5, c6, c7, c8, au, j int32
	var k, c9, av, da, db, dc, dd, X, de, df, aU, dg, aV, e, f, g int32
	var h, aw, dh, di, x, Y, Z, y, ax, dj, dk, dl, dm, ay, dn, do int32
	var dp, dq, dr, aa, G, ds, dt, du, dv, ab int32
	var eX int64
	_, _, _, _, _, _, _, _, _ = dG, dK, dO, dS, dW, d9, ec, eh, eW
	dw = m.G0
	b = dw - 176
	m.G0 = b
	if l2 == 0 {
		goto F
	}
	az = 0
	aW = m.Env.PyDict_Size(m, l2)
	a = m.M
	if aW < az {
		ab = az
		goto d
	}
	if aW == 0 {
		goto F
	}
	dx = m.G1
	Fn9784(m, dx+32740, l2)
	a = m.M
	ab = az
d:
	m.G0 = b + 176
	return ab
F:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aX + 1
ad:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	aY = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dy = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[134])))
	aA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[141])))
	dz = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aA, dz)
	a = m.M
	if H == ac {
		goto ae
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		n = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ + 1
	n = H
G:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dD != 0 {
		goto af
	}
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 31015
	dE = m.G13
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, a2+57119, b)
	a = m.M
e:
	dg = 0
	e = n
	f = dg
	g = 745
	h = dg
a:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aw == 0 {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		x = e
		Y = f
		Z = g
		y = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	x = e
	Y = f
	Z = g
	y = h
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ax == 0 {
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dj {
		goto i
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dk
	if dk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	if x == 0 {
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dm
	if dm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ay == 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dn {
		goto k
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = do
	if do != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dp {
		goto l
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dq
	if dq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	dr = m.G1
	Fn9652(m, dr+32717, Z, dr+2501)
	a = m.M
	aa = 0
	G = Y
H:
	if G == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < du {
		ab = aa
		goto d
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dv
	if dv != 0 {
		ab = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	ab = aa
	goto d
n:
	aV = 0
	e = aV
	f = aV
	g = 745
	h = aV
	goto a
ae:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ag
	}
	dA = m.G16
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, a0, dB)
	a = m.M
	if dC == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	a1 = Fn9665(m, aA)
	a = m.M
	if a1 == 0 {
		goto n
	}
	n = a1
	goto G
af:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dH == 0 {
		a3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3 + 3636
		dI = m.G13
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
		dK = m.Env.PyErr_Format(m, dJ, a3+57119, b+16)
		a = m.M
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if dL == 0 {
		a4 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 3613
		dM = m.G13
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, a4+57119, b+32)
		a = m.M
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dP == 0 {
		a5 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5 + 17878
		dQ = m.G13
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
		dS = m.Env.PyErr_Format(m, dR, a5+57119, b+48)
		a = m.M
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if dT == 0 {
		a6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6 + 56299
		dU = m.G13
		dV = *(*int32)(unsafe.Add(a, uint32(dU)))
		dW = m.Env.PyErr_Format(m, dV, a6+57119, b+64)
		a = m.M
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dY = m.G21
	if dX == dY {
		goto ah
	}
	bb = 0
	I = n
	bc = b + 128 | 4
	bd = -2147483643
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d0
	eX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dZ
	d2 = Fn9646(m, I, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	ae = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ae == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto aj
	}
	bj = 0
	x = bj
	Y = bg
	Z = 745
	y = bj
	goto f
ah:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7 + 1
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a8 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 + 1
al:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto J
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bb = ad
	I = aB
	bc = b + 128
	bd = 6
	goto ai
aj:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = m.G31
	if bk == d3 {
		goto am
	}
	d4 = m.G32
	if bk != d4 {
		goto an
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl != 2 {
		J = bl
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bn {
		bo = bm
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bn + 1
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = d5
ao:
	af = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bp {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bp + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = af
	L = aC
	N = af
L:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= 1073741823 {
		goto aq
	}
	P = L
	l = N
	Q = b + 172
g:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = bR
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	if ah == bR {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	bU = b + 132
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	aI = ek
ar:
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if z == 0 {
		goto as
	}
	el = m.G5
	if z != el {
		goto at
	}
as:
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bV != 0 {
		aI = bV
		goto ar
	}
	aJ = 0
	C = aJ
	q = aJ
	r = aJ
au:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[134])))
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[137])))
	eo = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, en, aL, eo)
	a = m.M
	if R == bY {
		goto av
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		s = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b0 + 1
	s = R
M:
	es = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[142])))
	et = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if b4 == 0 {
		goto aw
	}
	eu = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, s, b3)
	a = m.M
	o = eu
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	if o == 0 {
		p = s
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	ew = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ex = m.G21
	if ew == ex {
		goto ay
	}
	D = 0
	S = o
	cb = bU
	cc = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	T = Fn9646(m, S, cb, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	if D == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto O
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	if T == ch {
		goto aA
	}
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ck
	if q == ck {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cl {
		goto r
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cm
	if cm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if C == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cr {
		aa = aM
		G = l
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cr + 1
	ey = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = ey
	G = l
	goto H
u:
	e = B
	f = 0
	g = bz
	h = aU
	goto a
Q:
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	P = bO
	l = bP
	Q = bQ
	goto g
aq:
	bL = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	bM = b + 172
	if bL != 0 {
		P = L
		l = N
		Q = bM
		goto g
	}
	bN = c
	bO = L
	bP = N
	bQ = bM
	goto Q
an:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	bz = 745
	if i != 0 {
		goto aB
	}
	aE = 0
	e = aE
	f = aE
	g = bz
	h = aE
	goto a
aC:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bw + 1
aD:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		L = ag
		N = K
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
	L = ag
	N = K
	goto L
K:
	if J < 3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	d6 = m.G1
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, d6+104371, b+80)
	a = m.M
	goto n
am:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bq == 2 {
		goto aC
	}
	J = bq
	goto K
aE:
	aD = 0
	br = 745
	if !(aD <= J) {
		bs = 0
		e = bs
		f = bs
		g = br
		h = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	bt = m.G1
	if J == 1 {
		goto aF
	}
	bu = 21920
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt + bu
	ea = m.G22
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, bt+45284, b+96)
	a = m.M
	bv = 0
	e = bv
	f = bv
	g = br
	h = aD
	goto a
aF:
	bu = 104833
	goto aG
aB:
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
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	ed = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ed)+112))
	B = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if B == aF {
		bC = aF
		goto aH
	}
	O = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	if O != 0 {
		goto aI
	}
	bC = 1
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto S
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	ee = Fn9820(m)
	a = m.M
	if ee != 0 {
		aU = aH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	bF = m.G1
	if B != 0 {
		goto aJ
	}
	bG = 21920
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF + bG
	ef = m.G22
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, bF+45284, b+112)
	a = m.M
	aU = aH
	goto u
aI:
	bH = 0
	ei = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ej = Fn9819(m, ei, 2)
	a = m.M
	if ej < bH {
		aU = bH
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if bI <= 1073741823 {
		goto aL
	}
	P = B
	l = O
	Q = b + 164
	goto g
aJ:
	bG = 104833
	goto aK
aL:
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	bK = b + 164
	if bJ == 0 {
		bN = i
		bO = B
		bP = O
		bQ = bK
		goto Q
	}
	P = B
	l = O
	Q = bK
	goto g
at:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
aM:
	aK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bX {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
aN:
	em = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	C = z
	q = aK
	r = em
	goto au
c:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	am = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if am == cu {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cw
	if cw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cx
	if p == cx {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto w
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if an == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	cC = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	ez = m.G66
	ao = 747
	if cC == v {
		j = ao
		k = v
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ez)))
	if A == w {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(eA)+84))
	if cD&67108864 == 0 {
		goto aO
	}
	eB = Fn9670(m, A, w)
	a = m.M
	aQ = eB
T:
	if aQ == 0 {
		j = ao
		k = v
		goto b
	}
y:
	ap = m.G1
	Fn9652(m, ap+32717, 747, ap+2501)
	a = m.M
	Fn9653(m, ai, b+172, b+164, b+168)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[137])))
	eK = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eJ, aR, eK)
	a = m.M
	if V == 0 {
		goto aP
	}
	cI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cI {
		t = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cI + 1
	t = V
U:
	eO = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[143])))
	eP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if cM == 0 {
		goto aQ
	}
	eQ = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, t, cL)
	a = m.M
	u = eQ
aR:
	cN = 749
	if u != 0 {
		goto aS
	}
	j = cN
	k = t
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	av = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = C
	if av == 0 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dc {
		goto A
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dd
	if dd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	X = 0
	if r == X {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < de {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = df
	if df != 0 {
		e = X
		f = l
		g = j
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = X
	f = l
	g = j
	h = k
	goto a
av:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto V
	}
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b1, eq)
	a = m.M
	if er != 0 {
		goto aT
	}
	p = 0
	goto c
V:
	b2 = Fn9665(m, aL)
	a = m.M
	if b2 != 0 {
		s = b2
		goto M
	}
	p = 0
	goto c
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aw:
	ev = m.Env.PyObject_GetAttr(m, s, b3)
	a = m.M
	o = ev
	goto ax
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b7 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b7 + 1
aU:
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b8 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b8 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	b9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	D = aj
	S = ak
	cb = b + 128
	cc = 2
	goto az
aA:
	U = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if al == U {
		p = U
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cs {
		p = U
		goto c
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ct
	if ct != 0 {
		p = U
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	p = U
	goto c
aO:
	eC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+84))
	if -1 < eD {
		goto h
	}
	if -1 < cD {
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if eE&1073741824 == 0 {
		goto h
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if eF&64 == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if aN == 0 {
		goto aW
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if cE < 1 {
		j = ao
		k = v
		goto b
	}
	aO = aN + 16
	cF = cE
aX:
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if eG == w {
		goto y
	}
	cG = cF + -1
	if cG == 0 {
		j = ao
		k = v
		goto b
	}
	aO = aO + 4
	cF = cG
	goto aX
h:
	eI = m.Env.PyErr_GivenExceptionMatches(m, A, w)
	a = m.M
	aQ = eI
	goto T
aW:
	aP = A
aY:
	if aP == 0 {
		goto aZ
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cH != w {
		aP = cH
		goto aY
	}
	goto y
aZ:
	eH = m.G18
	aQ = base.B2i32(w == eH)
	goto T
aP:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto X
	}
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_GivenExceptionMatches(m, cJ, eM)
	a = m.M
	if eN != 0 {
		goto a0
	}
	j = 749
	k = v
	goto b
X:
	cK = Fn9665(m, aR)
	a = m.M
	if cK != 0 {
		t = cK
		goto U
	}
	j = 749
	k = v
	goto b
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aQ:
	eR = m.Env.PyObject_GetAttr(m, t, cL)
	a = m.M
	u = eR
	goto aR
aS:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	eS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eT = m.G21
	if eS == eT {
		goto a1
	}
	E = 0
	W = u
	cU = -2147483647
	cV = bU
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eU
	aq = Fn9646(m, W, cV, cU)
	a = m.M
	if E == 0 {
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto B
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	if cX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	cY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if aq != 0 {
		goto a3
	}
	j = cN
	k = 0
	goto b
a1:
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cQ + 1
a4:
	cR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cR + 1
a5:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	E = aT
	W = aS
	cU = 2
	cV = b + 128
	goto a2
a3:
	c0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	c2 = m.Env.PyThreadState_Get(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	as = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if as == 0 {
		goto ac
	}
	eV = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if eV == F {
		goto ac
	}
	eW = m.Env.PyException_SetTraceback(m, as, F)
	a = m.M
ac:
	at = *(*int32)(unsafe.Add(a, uint32(c2)+88))
	*(*int32)(unsafe.Add(a, uint32(c2)+88)) = as
	if at == 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto C
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
C:
	if ar == 0 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c6
	if c6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
D:
	if F == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = au
	j = 750
	k = au
	goto b
}
func Fn11226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, dN, c, bg, dO, dP, e, aP, aA, dQ, dR, b, bh, dS, dT, dU int32
	var aQ, aR, bi, aS, A, dV, aT, B, dW, bj, aU, bk, aV, bl, dX, C int32
	var n, o, aB, bm, dY, dZ, V, bn, bo, d0, d1, d, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, d2, aW, d3, W, bA, bB, bC, X, d4 int32
	var D, w, d5, bD, d6, d7, d8, d9, ea, aX, bE, bF, aY, eb, bG, aZ int32
	var bH, ec, ed, a0, ee, aC, bI, aD, bJ, bK, ef, bL, eg, bM, aE, bN int32
	var bO, bP, bQ, a1, eh, bR, ei, bS, ej, ek, Y, bT, bU, aF, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, aG, b4, el, em, en, b5, p, b6, eo int32
	var ep, a2, a3, b7, b8, a4, b9, E, eq, ca, Z, er, es, et, eu, aa int32
	var ev, ew, a5, a6, cb, cc, cd, ce, I, cf, cg, ab, ch, ex, ey, f int32
	var ci, cj, ck, cl, cm, cn, co, cp, ez, eA, eB, eC, cq, cr, cs, ct int32
	var eD, a7, eE, ac, cu, cv, eF, eG, eH, cw, q, cx, eI, eJ, cy, a8 int32
	var cz, cA, cB, F, eK, cC, ad, eL, eM, eN, eO, ae, eP, eQ, a9, ba int32
	var cD, cE, cF, cG, cH, bb, af, cI, cJ, eR, eS, j, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, eT, eU, eV, eW, cS, cT, cU, eX, eY, r, cV, eZ int32
	var bc, e0, cW, e1, e2, e3, e4, J, K, L, N, O, P, cX, cY, e5 int32
	var e6, bd, cZ, c0, c1, c2, G, e7, c3, ag, e8, e9, fa, fb, ah, fc int32
	var fd, ai, aj, c4, c5, be, c6, c7, H, aH, ak, aI, c8, fe, ff, l int32
	var c9, da, db, dc, dd, de, df, dg, fg, fh, fi, fj, dh, di, dj, bf int32
	var dk, al, Q, am, an, dl, dm, aJ, aK, aL, aM, aN, dn, do, dp, dq int32
	var dr, ds, dt, R, S, T, U, ao, ap, aq, ar, du, dv, as, at, au int32
	var av, aw, aO, ax, dw, dx, dy, dz, dA, dB, dC, dD, k, g, h, i int32
	var dE, s, t, u, v, dF, dG, ay, x, y, z, dH, dI, dJ, dK, dL int32
	var dM int32
	az = 0
	dN = m.G0
	c = dN - 32
	m.G0 = c
	bg = 595
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[144])))
	e = Fn11003(m, dP, az, az)
	a = m.M
	if e != 0 {
		goto aj
	}
	aP = 0
	k = bg
	g = aP
	h = aP
	i = aP
a:
	dE = m.G1
	Fn11017(m, dE+62638, k, dE+2551)
	a = m.M
	if e == 0 {
		ay = az
		x = g
		y = h
		z = i
		goto d
	}
	s = az
	t = g
	u = h
	v = i
b:
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		ay = s
		x = t
		y = u
		z = v
		goto d
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		ay = s
		x = t
		y = u
		z = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ay = s
	x = t
	y = u
	z = v
d:
	if x == 0 {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto i
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	if y == 0 {
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto j
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	if z == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto k
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	m.G0 = c + 32
	return ay
aj:
	aA = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[145])))
	b = Fn11003(m, dR, aA, aA)
	a = m.M
	if b == 0 {
		bh = 0
		k = bg
		g = bh
		h = aA
		i = bh
		goto a
	}
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[146])))
	dU = m.Env.PyObject_HasAttrWithError(m, b, dT)
	a = m.M
	switch dU + 1 {
	case 0:
		k = 596
		g = b
		h = aA
		i = 0
		goto a
	case 1:
		goto ak
	default:
	}
	aS = c | 4
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aT = dV
al:
	B = *(*int32)(unsafe.Add(a, uint32(aT)))
	if B == 0 {
		goto am
	}
	dW = m.G5
	if B != dW {
		goto an
	}
am:
	bj = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bj != 0 {
		aT = bj
		goto al
	}
	aU = 0
	C = aU
	n = aU
	o = aU
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 1
	if aB == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 2
z:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bm
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	V = m.Env.PyObject_VectorcallMethod(m, dZ, c, int32(-2147483647), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	if bo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
A:
	if V == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	d = m.Env.PyObject_VectorcallMethod(m, d1, c, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if d == 0 {
		goto e
	}
	if o == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	bz = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[148])))
	aW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[149])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aW, d3)
	a = m.M
	if W == 0 {
		goto aq
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bA {
		p = W
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bA + 1
	p = W
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	a2 = 0
	a3 = m.Env.PyObject_VectorcallMethod(m, ep, c, int32(-2147483646), a2)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	a4 = 604
	if a3 != 0 {
		goto as
	}
	b9 = 0
	K = a4
	L = b9
	N = a2
	O = b9
	P = p
o:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		R = K
		S = L
		T = N
		U = O
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY == 0 {
		dp = K
		dq = L
		dr = N
		ds = O
		dt = P
		goto F
	}
	R = K
	S = L
	T = N
	U = O
f:
	if U == 0 {
		as = R
		at = S
		au = T
		goto p
	}
	ao = R
	ap = S
	aq = T
	ar = U
G:
	du = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < du {
		as = ao
		at = ap
		au = aq
		goto p
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dv
	if dv != 0 {
		as = ao
		at = ap
		au = aq
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	as = ao
	at = ap
	au = aq
p:
	if au == 0 {
		k = as
		g = b
		h = d
		i = at
		goto a
	}
	av = as
	aw = at
	aO = au
	ax = 0
at:
	dw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	if ax == 0 {
		k = av
		g = b
		h = d
		i = aw
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dy {
		k = av
		g = b
		h = d
		i = aw
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dz
	if dz != 0 {
		k = av
		g = b
		h = d
		i = aw
		goto a
	}
	dA = av
	dB = d
	dC = aw
	dD = ax
au:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	k = dA
	g = b
	h = dB
	i = dC
	goto a
q:
	k = 604
	g = b
	h = d
	i = 0
	goto a
F:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	R = dp
	S = dq
	T = dr
	U = ds
	goto f
I:
	dn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dn {
		R = aJ
		S = aK
		T = aL
		U = aM
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = do
	if do != 0 {
		R = aJ
		S = aK
		T = aL
		U = aM
		goto f
	}
	dp = aJ
	dq = aK
	dr = aL
	ds = aM
	dt = aN
	goto F
J:
	k = 614
	g = b
	h = d
	i = j
	goto a
K:
	av = dl
	aw = j
	aO = r
	ax = dm
	goto at
c:
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
	s = Q
	t = b
	u = am
	v = an
	goto b
ak:
	aQ = 0
	aR = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bi < 1073741824 {
		al = bi
		Q = aR
		am = aQ
		an = aQ
		goto c
	}
	s = aR
	t = b
	u = aQ
	v = 0
	goto b
an:
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bk + 1
av:
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bl {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bl + 1
aw:
	dX = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	n = dX
	o = aV
	goto ao
aq:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto ax
	}
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, b4, em)
	a = m.M
	if en == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	b5 = Fn11023(m, aW)
	a = m.M
	if b5 == 0 {
		goto q
	}
	p = b5
	goto D
e:
	X = *(*int32)(unsafe.Add(a, uint32(A)+88))
	d4 = m.G55
	if X == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(X)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d4)))
	if D != w {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	aD = X
az:
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
r:
	ef = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < bL {
		goto aA
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = bL + 1
aA:
	bM = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = C
	if aE == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
s:
	if o == 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto t
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	a1 = 0
	eh = m.G5
	if n == a1 {
		Y = eh
		goto u
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	ei = m.G5
	if 1073741823 < bR {
		Y = ei
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	ej = m.G5
	if bS != 0 {
		Y = ej
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ek = m.G5
	Y = ek
u:
	bT = 0
	if e != 0 {
		s = Y
		t = b
		u = bT
		v = a1
		goto b
	}
	ay = Y
	x = b
	y = bT
	z = a1
	goto d
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto e
g:
	bU = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = C
	if aF == 0 {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bW
	if bW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bZ = 599
	b0 = 0
	if n != 0 {
		goto aB
	}
	k = bZ
	g = b
	h = b0
	i = 0
	goto a
ay:
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d5)+84))
	if bD&67108864 == 0 {
		goto aC
	}
	d6 = Fn11028(m, D, w)
	a = m.M
	a0 = d6
L:
	if a0 == 0 {
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(A)+88))
	aC = ee
M:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = bI
	if aC == bI {
		goto r
	}
	aD = aC
	goto az
aC:
	d7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	if -1 < d8 {
		goto h
	}
	if -1 < bD {
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+84))
	if d9&1073741824 == 0 {
		goto h
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if ea&64 == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)+172))
	if aX == 0 {
		goto aD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if bE < 1 {
		goto g
	}
	bF = bE
	aY = aX + 16
aE:
	eb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eb == w {
		aC = X
		goto M
	}
	bG = bF + -1
	if bG == 0 {
		goto g
	}
	bF = bG
	aY = aY + 4
	goto aE
h:
	ed = m.Env.PyErr_GivenExceptionMatches(m, D, w)
	a = m.M
	a0 = ed
	goto L
aD:
	aZ = D
aF:
	if aZ == 0 {
		goto aG
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if bH != w {
		aZ = bH
		goto aF
	}
	aC = X
	goto M
aG:
	ec = m.G18
	a0 = base.B2i32(w == ec)
	goto L
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(b1 <= 1073741823) {
		k = bZ
		g = b
		h = b0
		i = 0
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	b3 = 599
	aG = 0
	if b2 == aG {
		dA = b3
		dB = aG
		dC = aG
		dD = n
		goto au
	}
	k = b3
	g = b
	h = aG
	i = 0
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	bd = m.Env.PyObject_VectorcallMethod(m, e6, c, int32(-2147483646), int32(0))
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cZ {
		goto N
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c0
	if c0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		goto O
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if bd != 0 {
		goto aI
	}
	dl = 614
	dm = 0
	goto K
as:
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E == 0 {
		K = a4
		L = 0
		N = a2
		O = a3
		P = p
		goto o
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(eq))) = a3
	ca = 0
	Z = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[151])))
	es = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[152])))
	et = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[148])))
	eu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[153])))
	aa = Fn11011(m, Z+850096, ca, er, es, et, eu)
	a = m.M
	if aa == 0 {
		K = a4
		L = 0
		N = E
		O = ca
		P = p
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ew = m.G21
	if ev == ew {
		goto aJ
	}
	I = 0
	cf = -2147483644
	cg = aS
	ab = p
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	ch = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ey
	f = Fn11007(m, ab, cg, cf)
	a = m.M
	if I == 0 {
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	if f == 0 {
		goto q
	}
	ez = m.G9
	if f == ez {
		goto S
	}
	eA = m.G10
	if f == eA {
		goto S
	}
	eB = m.G5
	if f != eB {
		goto aL
	}
S:
	eC = m.G9
	cr = base.B2i32(f == eC)
aM:
	if cr == 0 {
		goto aN
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if cs < 1073741824 {
		al = cs
		Q = f
		am = d
		an = f
		goto c
	}
	s = f
	t = b
	u = d
	v = f
	goto b
aJ:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cb + 1
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cc + 1
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	I = a6
	cf = 5
	cg = c
	ab = a5
	goto aK
aL:
	cq = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto aM
	}
	k = 605
	g = b
	h = d
	i = f
	goto a
aN:
	ct = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[148])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[149])))
	eE = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eD, a7, eE)
	a = m.M
	if ac == 0 {
		goto aQ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		q = ac
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu + 1
	q = ac
U:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cx + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	cy = 0
	a8 = m.Env.PyObject_VectorcallMethod(m, eJ, c, int32(-2147483646), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	cB = 609
	if a8 == 0 {
		ao = cB
		ap = f
		aq = cy
		ar = q
		goto G
	}
	F = m.Env.PyList_New(m, int32(1))
	a = m.M
	if F != 0 {
		goto aS
	}
	ao = cB
	ap = f
	aq = a8
	ar = q
	goto G
aQ:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto W
	}
	eF = m.G16
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cv, eG)
	a = m.M
	if eH != 0 {
		goto aT
	}
	k = 609
	g = b
	h = d
	i = f
	goto a
W:
	cw = Fn11023(m, a7)
	a = m.M
	if cw != 0 {
		q = cw
		goto U
	}
	k = 609
	g = b
	h = d
	i = f
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aS:
	eK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(eK))) = a8
	cC = 0
	ad = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[151])))
	eM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[152])))
	eN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[148])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[156])))
	ae = Fn11011(m, ad+850112, cC, eL, eM, eN, eO)
	a = m.M
	if ae == 0 {
		aJ = 609
		aK = f
		aL = cC
		aM = q
		aN = F
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eQ = m.G21
	if eP == eQ {
		goto aU
	}
	cH = aS
	bb = 0
	af = q
	cI = -2147483644
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	cJ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	j = Fn11007(m, af, cH, cI)
	a = m.M
	Fn10992(m, bb)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cK {
		goto X
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cL
	if cL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cO {
		goto Z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cP
	if cP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	if j != 0 {
		goto aW
	}
	k = 609
	g = b
	h = d
	i = f
	goto a
aU:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cD {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cD + 1
aX:
	cE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cE {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cE + 1
aY:
	cF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	cH = c
	bb = ba
	af = a9
	cI = 5
	goto aV
aW:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ab:
	eT = m.G9
	if j == eT {
		goto ac
	}
	eU = m.G10
	if j == eU {
		goto ac
	}
	eV = m.G5
	if j != eV {
		goto aZ
	}
ac:
	eW = m.G9
	cT = base.B2i32(j == eW)
a0:
	if cT == 0 {
		goto a1
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if cU < 1073741824 {
		al = cU
		Q = j
		am = d
		an = j
		goto c
	}
	s = j
	t = b
	u = d
	v = j
	goto b
aZ:
	cS = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cS {
		cT = cS
		goto a0
	}
	k = 610
	g = b
	h = d
	i = j
	goto a
a1:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[149])))
	r = Fn11005(m, eY)
	a = m.M
	if r == 0 {
		goto J
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cV {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cV + 1
a2:
	eZ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[157])))
	e0 = m.G5
	if bc == e0 {
		goto a3
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(cW)+84))
	e2 = m.G27
	if cW == e2 {
		goto ad
	}
	if e1&268435456 == 0 {
		goto ad
	}
a3:
	e3 = m.Env.PyNumber_Remainder(m, bc, d)
	a = m.M
	J = e3
a4:
	if J != 0 {
		goto aH
	}
	K = 614
	L = j
	N = r
	O = 0
	P = e
	goto o
ad:
	e4 = m.Env.PyUnicode_Format(m, bc, d)
	a = m.M
	J = e4
	goto a4
aI:
	G = m.Env.PyList_New(m, int32(1))
	a = m.M
	if G == 0 {
		aJ = 614
		aK = j
		aL = r
		aM = 0
		aN = bd
		goto I
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(e7))) = bd
	c3 = 0
	ag = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[151])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[152])))
	fa = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[148])))
	fb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	ah = Fn11011(m, ag+850128, c3, e8, e9, fa, fb)
	a = m.M
	if ah == 0 {
		dl = 615
		dm = G
		goto K
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fd = m.G21
	if fc == fd {
		goto a5
	}
	H = r
	aH = -2147483644
	ak = c3
	aI = aS
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	c8 = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	l = Fn11007(m, H, aI, aH)
	a = m.M
	Fn10992(m, ak)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c9 {
		goto ae
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = da
	if da != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	db = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < db {
		goto af
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc
	if dc != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	if l == 0 {
		goto J
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ah:
	fg = m.G9
	if l == fg {
		goto ai
	}
	fh = m.G10
	if l == fh {
		goto ai
	}
	fi = m.G5
	if l != fi {
		goto a6
	}
ai:
	fj = m.G9
	di = base.B2i32(l == fj)
a7:
	if di == 0 {
		goto a8
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if dj < 1073741824 {
		al = dj
		Q = l
		am = d
		an = l
		goto c
	}
	s = l
	t = b
	u = d
	v = l
	goto b
a5:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c4 + 1
a9:
	c5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c5 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c5 + 1
ba:
	be = 5
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c6 {
		H = ai
		aH = be
		ak = aj
		aI = c
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	if c7 != 0 {
		H = ai
		aH = be
		ak = aj
		aI = c
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	H = ai
	aH = be
	ak = aj
	aI = c
	goto y
a6:
	dh = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dh {
		di = dh
		goto a7
	}
	k = 617
	g = b
	h = d
	i = l
	goto a
a8:
	bf = m.G5
	dk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= dk {
		s = bf
		t = b
		u = d
		v = l
		goto b
	}
	al = dk
	Q = bf
	am = d
	an = l
	goto c
}
func Fn11855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, dg, b, dh, az, aA, aP, di, dj, v, ak, dk, dl, dm, al, aQ int32
	var e, am, aR, N, an, dn, do, dp, aS, aT, dq, dr, j, aU, aV, aW int32
	var aX, aY, aZ, ds, dt, a0, a1, aB, du, aC, a2, O, dv, P, a3, a4 int32
	var dw, ao, a5, a6, a7, a8, d, a9, dx, aD, dy, Q, ba, bb, dz, dA int32
	var dB, bc, l, dC, bd, dD, be, dE, dF, f, bf, bg, bh, dG, bi, dH int32
	var dI, dJ, dK, R, aE, bj, bk, dL, bl, dM, dN, dO, dP, dQ, bm, dR int32
	var bn, dS, S, dT, bo, dU, dV, dW, dX, dY, ap, bp, bq, br, dZ, aF int32
	var d0, T, bs, bt, d1, d2, d3, bu, n, d4, bv, d5, bw, d6, d7, w int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, d8, aG, d9, U, bH, bI int32
	var ea, eb, ec, bJ, o, ed, bK, ee, bL, ef, eg, H, bM, bN, bO, eh int32
	var ei, aq, bP, bQ, bR, bS, bT, bU, c, bV, ej, aH, ek, V, bW, bX int32
	var el, em, en, bY, p, eo, bZ, ep, b0, eq, er, k, aI, b1, b2, es int32
	var et, eu, ev, b3, b4, b5, b6, b7, ew, aJ, ex, W, b8, b9, ey, ez int32
	var eA, ca, q, eB, cb, eC, cc, eD, eE, g, cd, ce, cf, eF, cg, eG int32
	var eH, eI, eJ, X, aK, ch, ci, eK, cj, eL, eM, eN, eO, eP, ck, eQ int32
	var cl, eR, Y, cm, eS, cn, Z, co, cp, cq, eT, aL, eU, aa, cr, cs int32
	var eV, eW, eX, ct, r, eY, cu, eZ, cv, e0, e1, x, cw, cx, cy, cz int32
	var cA, cB, cC, e2, aM, e3, ab, cD, cE, e4, e5, e6, cF, s, e7, cG int32
	var e8, cH, e9, fa, I, cI, cJ, cK, fb, fc, ar, cL, cM, cN, cO, cP int32
	var cQ, t, cR, ac, cS, cT, cU, cV, y, z, A, B, cW, cX, h, i int32
	var cY, cZ, as, at, au, av, aw, c0, c1, c2, c3, c4, c5, c6, C, D int32
	var E, F, ad, ae, af, ag, c7, c8, ah, ai, ax, c9, aN, J, K, L int32
	var da, db, G, u, dc, dd, ay, de, df, aj int32
	var fd int64
	_, _, _ = dm, dp, dY
	aO = 0
	dg = m.G0
	b = dg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	dh = m.G1
	fd = *(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	if l3 == aO {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto b
	}
	if az == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an + 58358
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an + 104833
	dn = m.G12
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, an+104287, b+16)
	a = m.M
b:
	cZ = m.G1
	Fn11626(m, cZ+58350, 404, cZ+2932)
	a = m.M
	aj = 0
g:
	m.G0 = b + 96
	return aj
d:
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		aj = u
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < de {
		aj = u
		goto g
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = df
	if df != 0 {
		aj = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aj = u
	goto g
h:
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < da {
		G = J
		u = L
		goto d
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = db
	if db != 0 {
		G = J
		u = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	G = J
	u = L
	goto d
i:
	c9 = m.G1
	Fn11626(m, c9+58350, ax, c9+2932)
	a = m.M
	aN = 0
	if ai == aN {
		G = ah
		u = aN
		goto d
	}
	J = ah
	K = ai
	L = aN
	goto h
p:
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		ah = ae
		ai = af
		ax = ag
		goto i
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		ah = ae
		ai = af
		ax = ag
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ah = ae
	ai = af
	ax = ag
	goto i
c:
	if C == 0 {
		ah = D
		ai = E
		ax = F
		goto i
	}
	ad = C
	ae = D
	af = E
	ag = F
	goto p
w:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	C = c2
	D = c4
	E = c5
	F = c6
	goto c
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c0 {
		C = as
		D = au
		E = av
		F = aw
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c1
	if c1 != 0 {
		C = as
		D = au
		E = av
		F = aw
		goto c
	}
	c2 = as
	c3 = at
	c4 = au
	c5 = av
	c6 = aw
	goto w
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	j = m.Env.PyObject_VectorcallMethod(m, dr, b+80, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if j != 0 {
		goto an
	}
	aY = m.G1
	Fn11626(m, aY+58350, 410, aY+2932)
	a = m.M
	G = e
	u = 0
	goto d
ao:
	if v == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
q:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
	if am == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 2
A:
	aR = 0
	N = m.Env.PyUnicode_FromOrdinal(m, aR)
	a = m.M
	if N != 0 {
		goto am
	}
	as = aR
	at = e
	au = e
	av = 0
	aw = 410
	goto x
t:
	if l2 != 1 {
		goto al
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	e = al
	goto q
u:
	di = m.G1
	dj = Fn11780(m, l3, l1+l2<<2, b+80, b+76, l2, az, di+58358)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dj < 0 {
		goto ao
	}
	if l2 != 0 {
		e = v
		goto q
	}
	if v != 0 {
		e = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 58358
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 104833
	dk = m.G12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, ak+104287, b+48)
	a = m.M
	goto b
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto u
an:
	aZ = 0
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[161])))
	a0 = Fn11854(m, j, dt)
	a = m.M
	if aZ <= a0 {
		goto ar
	}
	h = e
	i = 411
a:
	cY = m.G1
	Fn11626(m, cY+58350, i, cY+2932)
	a = m.M
	J = h
	K = j
	L = aZ
	goto h
ar:
	if a0 != 0 {
		goto as
	}
	d = e
r:
	a9 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	aD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[163])))
	dy = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aD, dy)
	a = m.M
	if Q == 0 {
		goto at
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		l = Q
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba + 1
	l = Q
B:
	dC = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[164])))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if be == 0 {
		goto au
	}
	dE = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l, bd)
	a = m.M
	f = dE
av:
	if f != 0 {
		goto aw
	}
	bB = 0
	bC = l
ax:
	y = bB
	z = bC
	A = d
	B = 416
j:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		C = y
		D = A
		E = j
		F = B
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		C = y
		D = A
		E = j
		F = B
		goto c
	}
	c2 = y
	c3 = z
	c4 = A
	c5 = j
	c6 = B
	goto w
k:
	h = d
	i = 416
	goto a
C:
	ad = d
	ae = d
	af = j
	ag = 417
	goto p
e:
	bV = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[162])))
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[163])))
	ek = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aH, ek)
	a = m.M
	if V == 0 {
		goto ay
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		p = V
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
	p = V
D:
	eo = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[165])))
	ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b0 == 0 {
		goto az
	}
	eq = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	k = eq
aA:
	aI = 418
	if k != 0 {
		goto aB
	}
	y = 0
	z = p
	A = c
	B = aI
	goto j
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto E
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if bA == 1 {
		goto aD
	}
	c = d
	goto e
l:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if ap != 0 {
		goto aE
	}
	c = d
	goto e
G:
	dU = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	dV = m.G1
	dW = m.G12
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, dV+61493, b)
	a = m.M
	h = e
	i = 412
	goto a
as:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if aB == 0 {
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if du == 0 {
		goto G
	}
	aC = 412
	a2 = 0
	O = m.Env.PyLong_FromSsize_t(m, a2)
	a = m.M
	if O == a2 {
		h = e
		i = aC
		goto a
	}
	dv = m.G5
	P = m.Env.PySlice_New(m, O, j, dv)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	if P == 0 {
		h = e
		i = aC
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ao = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a5 {
		goto I
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a6
	if a6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if ao == 0 {
		h = e
		i = aC
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		d = ao
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		d = ao
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = ao
	goto r
at:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto aF
	}
	dz = m.G16
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bb, dA)
	a = m.M
	if dB == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bc = Fn11645(m, aD)
	a = m.M
	if bc == 0 {
		goto k
	}
	l = bc
	goto B
au:
	dF = m.Env.PyObject_GetAttr(m, l, bd)
	a = m.M
	f = dF
	goto av
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bh = 0
	dG = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[166])))
	if f == bi {
		ap = bh
		goto l
	}
	dH = m.G5
	if f == dH {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dJ = m.G27
	if dI != dJ {
		goto aG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dK != 1 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = R & 32
	bj = int32(uint32(R)>>2) & 7
	if bj == 1 {
		goto aH
	}
	if bj != 2 {
		goto aI
	}
	if aE == 0 {
		goto aJ
	}
	if R&64 != 0 {
		goto aK
	}
	bk = 28
aL:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(f+bk))))
	S = dL
m:
	if S == 47 {
		ap = bh
		goto l
	}
K:
	ap = 1
	goto l
aG:
	dT = m.Env.PyObject_RichCompare(m, f, bi, int32(3))
	a = m.M
	bo = Fn11800(m, dT)
	a = m.M
	if 0 <= bo {
		ap = bo
		goto l
	}
	C = f
	D = d
	E = j
	F = 416
	goto c
aI:
	if aE == 0 {
		goto aM
	}
	if R&64 != 0 {
		goto aN
	}
	bm = 28
aO:
	bn = f + bm
aP:
	dS = *(*int32)(unsafe.Add(a, uint32(bn)))
	S = dS
	goto m
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP))))
	S = dQ
	goto m
aH:
	if aE == 0 {
		goto aQ
	}
	if R&64 != 0 {
		goto aR
	}
	bl = 28
aS:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(f+bl))))
	S = dM
	goto m
aK:
	bk = 20
	goto aL
aQ:
	dN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	S = dO
	goto m
aR:
	bl = 20
	goto aS
aM:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bn = dR
	goto aP
aN:
	bm = 20
	goto aO
aE:
	br = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[162])))
	aF = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[163])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aF, d0)
	a = m.M
	if T == 0 {
		goto aT
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		n = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bs + 1
	n = T
L:
	d4 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[164])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bw == 0 {
		goto aU
	}
	d6 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, n, bv)
	a = m.M
	w = d6
aV:
	if w != 0 {
		goto aW
	}
	ad = n
	ae = d
	af = j
	ag = 416
	goto p
aT:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aX
	}
	d1 = m.G16
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bt, d2)
	a = m.M
	if d3 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bu = Fn11645(m, aF)
	a = m.M
	if bu == 0 {
		goto k
	}
	n = bu
	goto L
aU:
	d7 = m.Env.PyObject_GetAttr(m, n, bv)
	a = m.M
	w = d7
	goto aV
aW:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	bz = 0
	bA = m.Env.PySequence_Contains(m, d, w)
	a = m.M
	if bz <= bA {
		goto aC
	}
	bB = bz
	bC = w
	goto ax
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
aY:
	bG = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[162])))
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[163])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aG, d9)
	a = m.M
	if U == 0 {
		goto aZ
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		o = U
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bH + 1
	o = U
N:
	ed = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[164])))
	ee = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bL == 0 {
		goto a0
	}
	ef = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, o, bK)
	a = m.M
	H = ef
a1:
	if H != 0 {
		goto a2
	}
	as = d
	at = o
	au = d
	av = j
	aw = 417
	goto x
aZ:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto a3
	}
	ea = m.G16
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, bI, eb)
	a = m.M
	if ec == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bJ = Fn11645(m, aG)
	a = m.M
	if bJ == 0 {
		goto C
	}
	o = bJ
	goto N
a0:
	eg = m.Env.PyObject_GetAttr(m, o, bK)
	a = m.M
	H = eg
	goto a1
a2:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	bO = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aq = m.Env.PyObject_VectorcallMethod(m, ei, b+80, int32(-2147483645), int32(0))
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if aq == 0 {
		h = d
		i = 417
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		c = aq
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		c = aq
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = aq
	goto e
ay:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto R
	}
	el = m.G16
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bX, em)
	a = m.M
	if en != 0 {
		goto a4
	}
	h = c
	i = 418
	goto a
R:
	bY = Fn11645(m, aH)
	a = m.M
	if bY != 0 {
		p = bY
		goto D
	}
	h = c
	i = 418
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
az:
	er = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	k = er
	goto aA
aB:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	es = m.G9
	if k == es {
		goto T
	}
	et = m.G10
	if k == et {
		goto T
	}
	eu = m.G5
	if k != eu {
		goto a5
	}
T:
	ev = m.G9
	b4 = base.B2i32(k == ev)
a6:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	if b4 != 0 {
		goto a7
	}
	t = c
f:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cR + 1
a8:
	J = t
	K = j
	L = t
	goto h
V:
	y = cV
	z = c
	A = c
	B = 419
	goto j
W:
	cV = 0
	goto V
s:
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	cU = m.G1
	Fn11626(m, cU+58350, 418, cU+2932)
	a = m.M
	J = c
	K = j
	L = 0
	goto h
a5:
	b3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b3 < 0 {
		ac = k
		goto s
	}
	b4 = b3
	goto a6
a7:
	b7 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[162])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[163])))
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aJ, ex)
	a = m.M
	if W == 0 {
		goto a9
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		q = W
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b8 + 1
	q = W
Y:
	eB = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[165])))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cc == 0 {
		goto ba
	}
	eD = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, q, cb)
	a = m.M
	g = eD
bb:
	if g == 0 {
		ac = q
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto Z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	cf = 0
	eF = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[166])))
	if g == cg {
		Z = cf
		goto n
	}
	eG = m.G5
	if g != eG {
		goto bc
	}
	Z = 1
n:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto aa
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	if Z != 0 {
		goto bd
	}
	t = c
	goto f
a9:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto ab
	}
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, b9, ez)
	a = m.M
	if eA != 0 {
		goto be
	}
	h = c
	i = 418
	goto a
ab:
	ca = Fn11645(m, aJ)
	a = m.M
	if ca != 0 {
		q = ca
		goto Y
	}
	h = c
	i = 418
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
ba:
	eE = m.Env.PyObject_GetAttr(m, q, cb)
	a = m.M
	g = eE
	goto bb
bc:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eI = m.G27
	if eH != eI {
		goto bf
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eJ != 1 {
		goto bg
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aK = X & 32
	ch = int32(uint32(X)>>2) & 7
	if ch == 1 {
		goto bh
	}
	if ch != 2 {
		goto bi
	}
	if aK == 0 {
		goto bj
	}
	if X&64 != 0 {
		goto bk
	}
	ci = 28
bl:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(g+ci))))
	Y = eK
o:
	if Y == 47 {
		Z = cf
		goto n
	}
bg:
	Z = 1
	goto n
bf:
	cm = 0
	eS = m.Env.PyObject_RichCompare(m, g, cg, int32(3))
	a = m.M
	cn = Fn11800(m, eS)
	a = m.M
	if cn < cm {
		y = cm
		z = g
		A = c
		B = aI
		goto j
	}
	Z = cn
	goto n
bi:
	if aK == 0 {
		goto bm
	}
	if X&64 != 0 {
		goto bn
	}
	ck = 28
bo:
	cl = g + ck
bp:
	eR = *(*int32)(unsafe.Add(a, uint32(cl)))
	Y = eR
	goto o
bj:
	eO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(eO))))
	Y = eP
	goto o
bh:
	if aK == 0 {
		goto bq
	}
	if X&64 != 0 {
		goto br
	}
	cj = 28
bs:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(g+cj))))
	Y = eL
	goto o
bk:
	ci = 20
	goto bl
bq:
	eM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	Y = eN
	goto o
br:
	cj = 20
	goto bs
bm:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cl = eQ
	goto bp
bn:
	ck = 20
	goto bo
bd:
	cq = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[162])))
	aL = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[163])))
	eU = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eT, aL, eU)
	a = m.M
	if aa == 0 {
		goto bt
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		r = aa
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cr + 1
	r = aa
ac:
	eY = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[165])))
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if cv == 0 {
		goto bu
	}
	e0 = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, r, cu)
	a = m.M
	x = e0
bv:
	if x != 0 {
		goto bw
	}
	y = 0
	z = r
	A = c
	B = aI
	goto j
bt:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ad
	}
	eV = m.G16
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cs, eW)
	a = m.M
	if eX != 0 {
		goto bx
	}
	h = c
	i = 418
	goto a
ad:
	ct = Fn11645(m, aL)
	a = m.M
	if ct != 0 {
		r = ct
		goto ac
	}
	h = c
	i = 418
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bu:
	e1 = m.Env.PyObject_GetAttr(m, r, cu)
	a = m.M
	x = e1
	goto bv
bw:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	cy = m.Env.PySequence_Contains(m, c, x)
	a = m.M
	if cy < 0 {
		ac = x
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	if cy != 1 {
		t = c
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
by:
	cC = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[162])))
	aM = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[163])))
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e2, aM, e3)
	a = m.M
	if ab == 0 {
		goto bz
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		s = ab
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD + 1
	s = ab
ag:
	e7 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[165])))
	e8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if cH == 0 {
		goto bA
	}
	e9 = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, s, cG)
	a = m.M
	I = e9
bB:
	if I == 0 {
		cV = s
		goto V
	}
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	cK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, fc, b+80, int32(-2147483645), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	if ar != 0 {
		goto bC
	}
	h = c
	i = 419
	goto a
bz:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bD
	}
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cE, e5)
	a = m.M
	if e6 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cF = Fn11645(m, aM)
	a = m.M
	if cF == 0 {
		goto W
	}
	s = cF
	goto ag
bA:
	fa = m.Env.PyObject_GetAttr(m, s, cG)
	a = m.M
	I = fa
	goto bB
bC:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		t = ar
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		t = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = ar
	goto f
}
