//go:build !arm64 && !amd64

package p88

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p87"
	"unsafe"
)

func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dG, b, aF, dH, bd, aG, aH, be, aI, bf, aJ, bg, aK, bh, dI, dJ int32
	var bi, dK, bj, dL, bk, ag, bl, ah, bm, ai, dM, aL, dN, aM, aj, bn int32
	var bo, ak, bp, aN, aO, aP, bq, aQ, br, dO, bs, dP, bt, aR, al, bu int32
	var R, dQ, bv, bw, dR, dS, dT, f, S, bx, dU, e, dV, aS, dW, T int32
	var by, bz, dX, dY, dZ, bA, h, d0, d1, aT, aU, bB, bC, bD, bE, bF int32
	var y, p, bG, d2, q, bH, c, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var U, d3, d4, d5, d6, bR, bS, bT, bU, bV, bW, bX, bY, bZ, d7, aV int32
	var d8, V, b0, b1, d9, ea, eb, b2, d, b3, ec, aW, ed, W, b4, b5 int32
	var ee, ef, eg, b6, i, eh, ei, aX, aY, b7, b8, b9, ca, X, cb, z int32
	var cc, j, cd, ce, cf, cg, ej, ch, ek, ci, el, em, k, aZ, a0, en int32
	var cj, eo, ck, ep, eq, n, cl, er, cm, es, cn, et, eu, r, ev, ew int32
	var a1, a2, co, cp, cq, cr, s, A, cs, ct, ex, t, cu, B, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, C, cJ, cK, cL int32
	var cM, cN, cO, a3, a4, a5, a6, a7, a8, a9, ba, D, E, F, G, H int32
	var I, J, K, cP, cQ, Y, Z, u, aa, ab, ac, ad, cR, cS, ey, ez int32
	var g, cT, cU, eA, eB, cV, eC, cW, eD, cX, eE, eF, L, eG, eH, am int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, an, ao, c7, c8, bb, ap, aq int32
	var ar, as, at, au, c9, da, av, ae, v, w, x, db, dc, dd, de, df int32
	var dg, dh, bc, N, O, di, o, l, P, dj, dk, dl, dm, Q, aw, dn int32
	var do, ax, dp, dq, ay, dr, ds, az, dt, du, dv, aA, eI, eJ, eK, aB int32
	var dw, dx, aC, dy, dz, aD, dA, dB, aE, dC, dD, dE, af int32
	var dF, eL, eM int64
	_, _, _ = dQ, dT, eK
	dG = m.G0
	b = dG - 112
	m.G0 = b
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	aF = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dH
	eL = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto g
	}
	if aG == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 12659
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27538
	dQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bv = R + 6718
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	if l2 < 2 {
		goto aj
	}
	bw = 4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	dR = m.G15
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, R+124398, b)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto h
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto h
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dA {
		goto i
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dB
	if dB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dC {
		goto j
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dD
	if dD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	dE = m.G1
	Fn992(m, dE+12573, 186, dE+4056)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto e
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 12659
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 27538
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, aA+124398, b+32)
	a = m.M
	goto g
c:
	bx = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	aS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[4])))
	dW = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aS, dW)
	a = m.M
	if T == 0 {
		goto al
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		h = T
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = by + 1
	h = T
F:
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d1 = m.G12
	if d0 == d1 {
		goto am
	}
	bF = b + 84
	y = h
	p = 0
	bG = -2147483648
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d2 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[5])))
	if q == 0 {
		bP = y
		bQ = p
		goto ao
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
ap:
	c = m.Env.PyObject_Vectorcall(m, y, bF, bG, q)
	a = m.M
	if p == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto H
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if c != 0 {
		goto aq
	}
	bO = 0
	bP = bO
	bQ = bO
ao:
	U = 0
	a3 = 197
	a4 = U
	a5 = bP
	a6 = U
	a7 = bQ
	a8 = U
	a9 = U
	ba = U
ar:
	if a7 == 0 {
		Y = a3
		Z = a4
		u = a5
		aa = a6
		ab = a8
		ac = a9
		ad = ba
		goto l
	}
	D = a3
	E = a4
	F = a5
	G = a6
	H = a7
	I = a8
	J = a9
	K = ba
m:
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		Y = D
		Z = E
		u = F
		aa = G
		ab = I
		ac = J
		ad = K
		goto l
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		Y = D
		Z = E
		u = F
		aa = G
		ab = I
		ac = J
		ad = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Y = D
	Z = E
	u = F
	aa = G
	ab = I
	ac = J
	ad = K
l:
	if u == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if aa == 0 {
		av = Y
		ae = Z
		v = ab
		w = ac
		x = ad
		goto o
	}
	ap = Y
	aq = Z
	ar = aa
	as = ab
	at = ac
	au = ad
as:
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		av = ap
		ae = aq
		v = as
		w = at
		x = au
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		av = ap
		ae = aq
		v = as
		w = at
		x = au
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	av = ap
	ae = aq
	v = as
	w = at
	x = au
o:
	if w == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto r
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dg
	if dg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	dh = m.G1
	Fn992(m, dh+12573, av, dh+4056)
	a = m.M
	bc = 0
	if ae != 0 {
		o = ae
		l = bc
		P = bc
		goto a
	}
	Q = bc
I:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aw == 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dn {
		goto s
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = do
	if do != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax == 0 {
		goto t
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dp {
		goto t
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dq
	if dq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto u
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto u
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds
	if ds != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		af = Q
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dt {
		af = Q
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = du
	if du != 0 {
		af = Q
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	af = Q
	goto f
z:
	aM = 0
	switch l2 + -2 {
	case 0:
		aN = aM
		aO = aM
		goto J
	case 1:
		bo = aM
		goto K
	case 2:
		goto at
	default:
		goto ag
	}
A:
	dI = m.G1
	dJ = Fn1090(m, l3, l1+l2<<2, b+80, b+64, l2, aG, dI+12659)
	a = m.M
	if dJ < 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bi != 0 {
		ag = bi
		goto au
	}
	dK = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bj {
		goto av
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bj + 1
av:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	ag = bk
au:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bl != 0 {
		ai = bl
		goto aw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bm + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	ai = ah
aw:
	if 1 < uint32(l2) {
		f = ai
		S = ag
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if dM == 0 {
		dv = l2
		goto E
	}
	aL = l2 + 1
	if aL == 2 {
		f = ai
		S = ag
		goto c
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b+64+aL<<2)))
	if dN == 0 {
		dv = aL
		goto E
	}
	f = ai
	S = ag
	goto c
B:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bh {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bh + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	goto A
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bg {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bg + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	goto B
D:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bf {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bf + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	goto C
af:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto D
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bq + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < br {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = br + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		aR = aO
		goto aE
	}
	dO = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bs {
		goto aF
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bs + 1
aF:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	aR = bt
aE:
	if aN != 0 {
		f = aN
		S = aR
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bu {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bu + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = al
	S = aR
	goto c
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bp + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aN = bo
	aO = ak
	goto J
at:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bn + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	bo = aj
	goto K
ah:
	bv = R + 7192
	goto ai
aj:
	bw = 2
	goto ak
a:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto L
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if l == 0 {
		goto v
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dl {
		goto v
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dm
	if dm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	Q = P
	goto I
b:
	di = m.G1
	Fn992(m, di+12573, O, di+4056)
	a = m.M
	o = c
	l = N
	P = 0
	goto a
M:
	N = 0
	O = 202
	goto b
w:
	bb = 0
	ap = 203
	aq = c
	ar = d
	as = bb
	at = bb
	au = bb
	goto as
aJ:
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[7])))
	g = m.Env.PyUnicode_Join(m, ez, B)
	a = m.M
	if g != 0 {
		goto aK
	}
	an = 201
	ao = B
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c7 {
		N = g
		O = an
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c8
	if c8 != 0 {
		N = g
		O = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	N = g
	O = an
	goto b
N:
	if bU != 0 {
		goto aM
	}
	bV = 0
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		o = c
		l = bV
		P = bW
		goto a
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	o = c
	l = bV
	P = bY
	goto a
O:
	bT = m.G1
	Fn992(m, bT+12573, 197, bT+4056)
	a = m.M
	Q = 0
	goto I
al:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aN
	}
	dX = m.G22
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bz, dY)
	a = m.M
	if dZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bA = Fn995(m, aS)
	a = m.M
	if bA == 0 {
		goto O
	}
	h = bA
	goto F
am:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aO:
	bC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bC + 1
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bF = b + 80
	y = aT
	p = aU
	bG = 1
	goto an
aq:
	d3 = m.G18
	if c == d3 {
		goto Q
	}
	d4 = m.G17
	if c == d4 {
		goto Q
	}
	d5 = m.G5
	if c != d5 {
		goto aQ
	}
Q:
	d6 = m.G18
	bU = base.B2i32(c == d6)
	goto N
aQ:
	bR = 0
	bS = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bR <= bS {
		bU = bS
		goto N
	}
	N = bR
	O = 198
	goto b
aM:
	bZ = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[3])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[6])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aV, d8)
	a = m.M
	if V == 0 {
		goto aR
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		d = V
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b0 + 1
	d = V
R:
	b3 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[3])))
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[8])))
	ed = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aW, ed)
	a = m.M
	if W == 0 {
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		i = W
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b4 + 1
	i = W
S:
	eh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ei = m.G12
	if eh == ei {
		goto aT
	}
	X = i
	cb = b + 84
	z = 0
	cc = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	j = Fn982(m, X, cb, cc)
	a = m.M
	if z == 0 {
		goto x
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto x
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	if ce != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto T
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	if j == 0 {
		goto w
	}
	ej = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[9])))
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if ci == 0 {
		goto aV
	}
	el = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, e, ch)
	a = m.M
	k = el
aW:
	aZ = 0
	if k != 0 {
		goto aX
	}
	a0 = 0
	D = 204
	E = c
	F = aZ
	G = d
	H = j
	I = a0
	J = a0
	K = a0
	goto m
aR:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aY
	}
	d9 = m.G22
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, b1, ea)
	a = m.M
	if eb == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b2 = Fn995(m, aV)
	a = m.M
	if b2 == 0 {
		goto M
	}
	d = b2
	goto R
aS:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto aZ
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, b5, ef)
	a = m.M
	if eg == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	b6 = Fn995(m, aW)
	a = m.M
	if b6 == 0 {
		goto w
	}
	i = b6
	goto S
aT:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = b7 + 1
a0:
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = b8 + 1
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	X = aX
	cb = b + 80
	z = aY
	cc = 2
	goto aU
aV:
	em = m.Env.PyObject_GetAttr(m, e, ch)
	a = m.M
	k = em
	goto aW
aX:
	en = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[10])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if ck == 0 {
		goto a2
	}
	ep = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, e, cj)
	a = m.M
	n = ep
a3:
	if n != 0 {
		goto a4
	}
	cl = 0
	D = 205
	E = c
	F = aZ
	G = d
	H = j
	I = k
	J = cl
	K = cl
	goto m
a2:
	eq = m.Env.PyObject_GetAttr(m, e, cj)
	a = m.M
	n = eq
	goto a3
a4:
	er = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[11])))
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if cn == 0 {
		goto a5
	}
	et = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, e, cm)
	a = m.M
	r = et
a6:
	if r != 0 {
		goto a7
	}
	D = 206
	E = c
	F = aZ
	G = d
	H = j
	I = k
	J = n
	K = 0
	goto m
a5:
	eu = m.Env.PyObject_GetAttr(m, e, cm)
	a = m.M
	r = eu
	goto a6
a7:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G12
	if ev == ew {
		goto a8
	}
	s = 0
	A = d
	cs = b + 80 | 4
	ct = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ex = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[12])))
	if t == 0 {
		cJ = s
		cK = A
		cL = j
		cM = k
		cN = n
		cO = r
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cu {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cu + 1
bb:
	B = m.Env.PyObject_Vectorcall(m, A, cs, ct, t)
	a = m.M
	if s == 0 {
		goto y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto W
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto Y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto Z
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	if B != 0 {
		goto aJ
	}
	C = 0
	cJ = C
	cK = C
	cL = C
	cM = C
	cN = C
	cO = C
ba:
	a3 = 202
	a4 = c
	a5 = cJ
	a6 = cK
	a7 = cL
	a8 = cM
	a9 = cN
	ba = cO
	goto ar
a8:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = co + 1
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	s = a2
	A = a1
	cs = b + 80
	ct = 2
	goto a9
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	eA = m.G5
	if g == eA {
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eB == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cV {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cV + 1
be:
	eC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[13])))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cX == 0 {
		goto bf
	}
	eE = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, cW)
	a = m.M
	L = eE
bg:
	if L != 0 {
		goto bh
	}
	an = 211
	ao = f
	goto aL
d:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		o = c
		l = g
		P = c4
		goto a
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	o = c
	l = g
	P = c6
	goto a
bf:
	eF = m.Env.PyObject_GetAttr(m, e, cW)
	a = m.M
	L = eF
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	am = m.Env.PyObject_VectorcallMethod(m, eH, b+80, int32(-2147483644), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto ad
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	if am == 0 {
		N = g
		O = 211
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, dM, b, d, ay, dN, dO, bk, az, dP, dQ, dR, bl, h, dS, bm int32
	var dT, dU, dV, bn, dW, dX, bo, dY, bp, bq, br, bs, y, bt, bu, dZ int32
	var d0, aA, aB, bv, bw, d1, Z, aa, aC, J, aD, bx, by, bz, aE, d2 int32
	var d3, d4, bA, bB, bC, bD, aF, bE, bF, c, aG, aH, bG, d5, d6, d7 int32
	var d8, bH, d9, aI, bI, ea, bJ, aJ, bK, eb, bL, bM, ec, aK, ed, aL int32
	var bN, ee, aM, ef, eg, aN, bO, aO, bP, bQ, e, eh, ei, bR, aP, bS int32
	var aQ, bT, bU, bV, ej, ab, aR, aS, bW, ek, ac, el, bX, bY, ad, em int32
	var bZ, b0, aT, b1, en, aU, eo, K, b2, b3, ep, eq, er, b4, i, es int32
	var et, G, L, b5, b6, aV, aW, b7, b8, ae, z, af, ag, eu, ev, ah int32
	var b9, ca, cb, cc, cd, ce, A, ew, ex, ey, ez, cf, cg, eA, ai, ch int32
	var ci, cj, ck, cl, eB, aX, eC, N, cm, cn, eD, eE, eF, co, aY, B int32
	var eG, cp, eH, cq, eI, eJ, j, cr, cs, ct, cu, eK, eL, O, P, cv int32
	var cw, aZ, a0, cx, cy, l, C, aj, ak, eM, eN, eO, eP, cz, cA, cB int32
	var cC, al, cD, cE, H, eQ, eR, cF, a1, cG, cH, cI, cJ, cK, f, eS int32
	var k, am, cL, an, cM, cN, a2, eT, eU, eV, eW, eX, eY, eZ, a3, e0 int32
	var e1, cO, cP, cQ, cR, e2, a4, e3, e4, a5, cS, e5, e6, a6, g, a7 int32
	var cT, cU, cV, cW, e7, a8, e8, Q, cX, cY, e9, fa, fb, cZ, a9, n int32
	var I, fc, fd, c0, c1, D, fe, ff, ao, ba, c2, c3, c4, c5, R, c6 int32
	var E, c7, c8, fg, F, c9, fh, da, db, dc, dd, de, df, dg, dh, bb int32
	var di, dj, dk, dl, dm, dn, bc, do, dp, fi, dq, fj, ap, dr, ds, dt int32
	var du, dv, bd, o, p, q, dw, S, T, U, V, W, be, bf, dx, aq int32
	var ar, as, at, au, dy, dz, bg, bh, dA, r, s, t, u, av, dB, dC int32
	var X, v, w, x, aw, dD, dE, dF, dG, dH, dI, dJ, dK, bi, fk, dL int32
	var ax, bj int32
	_ = dV
	Y = 0
	dM = m.G0
	b = dM - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	ay = b + 8
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dN {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
		bj = Y
	}
C:
	m.G0 = b + 32
	return bj
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1003(m, l0)
	a = m.M
	bj = ax
	goto C
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw == 0 {
		goto i
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dF {
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dG
	if dG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if x == 0 {
		goto k
	}
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dI
	if dI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	bi = 0
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fk == bi {
		ax = bi
		goto e
	}
	dL = m.G1
	Fn1103(m)
	a = m.M
	Fn992(m, dL+18051, X, dL+4056)
	a = m.M
	ax = bi
	goto e
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av == 0 {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dB {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dC
	if dC != 0 {
		X = r
		v = s
		w = t
		x = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	X = r
	v = s
	w = t
	x = u
	goto c
m:
	dA = 0
	r = bg
	s = bh
	t = dA
	u = dA
	goto d
D:
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		r = aq
		s = ar
		t = at
		u = au
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		r = aq
		s = ar
		t = at
		u = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	r = aq
	s = ar
	t = at
	u = au
	goto d
n:
	dx = 0
	aq = be
	ar = bf
	as = c
	at = dx
	au = dx
	goto D
f:
	if U == 0 {
		r = S
		s = T
		t = V
		u = W
		goto d
	}
	aq = S
	ar = T
	as = U
	at = V
	au = W
	goto D
a:
	dw = 0
	S = o
	T = dw
	U = p
	V = q
	W = dw
	goto f
E:
	o = 237
	p = c
	q = 0
	goto a
o:
	o = bd
	p = c
	q = 0
	goto a
F:
	o = 240
	p = du
	q = dv
	goto a
G:
	aH = bE
	bG = bF
H:
	switch aH {
	case 0:
		goto al
	default:
	}
	if aF == 0 {
		goto am
	}
	d5 = m.Env.PyDict_Size(m, c)
	a = m.M
	if aG == d5 {
		goto an
	}
	d6 = m.G1
	d7 = m.G6
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+48484)
	a = m.M
	ab = -1
p:
	aR = 0
	switch ab + 1 {
	case 0:
		S = 236
		T = aR
		U = c
		V = aR
		W = aR
		goto f
	case 1:
		goto q
	default:
	}
I:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = el
	if ac == 0 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bX {
		goto r
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bY
	if bY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	em = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = em
	if ad == 0 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		goto s
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	b1 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[3])))
	aU = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[15])))
	eo = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, en, aU, eo)
	a = m.M
	if K == aT {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		i = K
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b2 + 1
	i = K
J:
	es = *(*int32)(unsafe.Add(a, uint32(i)+4))
	et = m.G12
	if es == et {
		goto ap
	}
	ae = -2147483647
	z = i
	af = 0
	ag = ay
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	eu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = Fn982(m, z, ag, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto K
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cd
	if cd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	ce = 237
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A == 0 {
		o = ce
		p = c
		q = cb
		goto a
	}
	ew = m.G18
	if A == ew {
		goto L
	}
	ex = m.G17
	if A == ex {
		goto L
	}
	ey = m.G5
	if A != ey {
		goto aq
	}
L:
	ez = m.G18
	ai = A
	ch = base.B2i32(A != ez)
ar:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
M:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ck
	if ch == ck {
		goto as
	}
	cl = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[3])))
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[16])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if N == 0 {
		goto at
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cm + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	B = N
av:
	eG = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[17])))
	eH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cq == 0 {
		goto aw
	}
	eI = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, B, cp)
	a = m.M
	j = eI
ax:
	cr = 238
	if j == 0 {
		bd = cr
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cs {
		goto N
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ct
	if ct != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eL = m.G12
	if eK == eL {
		goto ay
	}
	l = cu
	C = j
	aj = -2147483646
	ak = ay
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	eM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eM
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	eP = Fn982(m, C, ak, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eP
	if l == 0 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto w
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al == 0 {
		bd = cr
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		goto P
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	aH = 0
	bG = b + 16
	goto H
Q:
	aF = bA
	bE = 0
	bF = bB
	c = bC
	aG = bD
	goto G
R:
	bA = 0
	bB = b + 20
	bC = y
	bD = bs
	goto Q
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d2
	if l2 == aE {
		du = bz
		dv = aE
		goto F
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aF = d3
	bE = 1
	bF = Y
	c = bz
	aG = d4
	goto G
aj:
	dO = m.G5
	if l2 == dO {
		goto az
	}
	bk = 232
	az = 0
	if l2 == az {
		bg = bk
		bh = az
		goto m
	}
	dP = m.G1
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+36494)
	a = m.M
	bg = bk
	bh = az
	goto m
az:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dS = m.G5
	if h == dS {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 20011
		dT = m.G4
		dU = *(*int32)(unsafe.Add(a, uint32(dT)))
		dV = m.Env.PyErr_Format(m, dU, bm+124562, b)
		a = m.M
		bg = 236
		bh = bl
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = m.G16
	dX = m.G1
	if bn == dW {
		goto aA
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[19])))
	dY = m.G35
	if bn != dY {
		goto aB
	}
aA:
	bp = m.Env.PyDict_Size(m, h)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		aC = 1
		J = h
		aD = bp
		goto S
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq + br
	aC = br
	J = h
	aD = bp
S:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if J != 0 {
		bA = aC
		bB = b + 20
		bC = J
		bD = aD
		goto Q
	}
	bx = 0
aC:
	by = 0
	X = 236
	v = by
	w = bx
	x = by
	goto c
aB:
	if bo == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	bs = 0
	y = m.Env.PyObject_VectorcallMethod(m, bo, b+4, int32(-2147483647), bs)
	a = m.M
	if y != 0 {
		goto aE
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	bx = bt
	goto aC
g:
	aC = 0
	J = Z
	aD = aa
	goto S
aD:
	d1 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = d1
	aa = 0
	goto g
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dZ = m.G13
	if bu == dZ {
		goto R
	}
	d0 = m.G14
	if bu == d0 {
		goto R
	}
	aA = m.Env.PyObject_GetIter(m, y)
	a = m.M
	aB = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		Z = aA
		aa = aB
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		Z = aA
		aa = aB
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	Z = aA
	aa = aB
	goto g
x:
	du = c
	dv = 0
	goto F
aF:
	eS = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[20])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if am != 0 {
		goto aG
	}
	cL = *(*int32)(unsafe.Add(a, uint32(k)))
	if cL < 1073741824 {
		cN = cL
		a2 = k
		goto T
	}
	g = k
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
U:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[3])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[21])))
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e7, a8, e8)
	a = m.M
	if Q == cV {
		goto aH
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	n = Q
aJ:
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fd = m.G27
	if fc != fd {
		goto aK
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		D = I
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c0 + 1
	D = I
V:
	fe = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ff = m.G12
	if fe == ff {
		goto aL
	}
	R = n
	c6 = ay
	E = 0
	c7 = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	c8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	F = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[23])))
	if F == 0 {
		dj = E
		dk = D
		goto aN
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c9 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c9 + 1
aO:
	fh = m.Env.PyObject_Vectorcall(m, R, c6, c7, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	if E == 0 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < da {
		goto y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = db
	if db != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	dc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	de = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	dg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	di = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if di != 0 {
		goto aP
	}
	dj = bb
	dk = bb
aN:
	S = 240
	T = dj
	U = c
	V = dk
	W = g
	goto f
al:
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	aH = 1
	goto H
Z:
	goto aF
q:
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		ax = cI
		goto e
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = cJ + 1
	ax = cK
	goto e
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto aQ
	}
	ep = m.G22
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, b3, eq)
	a = m.M
	if er == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	b4 = Fn995(m, aU)
	a = m.M
	if b4 == 0 {
		goto E
	}
	i = b4
	goto J
aR:
	be = 236
	bf = 0
	goto n
aS:
	ek = Fn1133(m, e, b+20, b+16)
	a = m.M
	if ek != 0 {
		goto aR
	}
	goto I
aT:
	aS = 0
	bW = 236
	if bR < aS {
		be = bW
		bf = aS
		goto n
	}
	Fn1132(m, e)
	a = m.M
	be = bW
	bf = aS
	goto n
am:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G13
	if bM != ec {
		goto aU
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ed <= aK {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK + 1
	aL = *(*int32)(unsafe.Add(a, uint32(c+aK<<2+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bN < 1073741824 {
		aO = aL
		bP = bN
		goto ab
	}
	e = aL
z:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+87)))
	if ei&4 == 0 {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bR != 2 {
		goto aT
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bS {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bS + 1
aV:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bT + 1
aW:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto ac
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	goto I
an:
	bH = 0
	d9 = m.Env.PyDict_Next(m, c, b+24, b+4, b+28)
	a = m.M
	if d9 == bH {
		ab = bH
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bI {
		bJ = aI
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bI + 1
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = ea
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bK {
		bL = aJ
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bK + 1
	eb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bL = eb
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	ab = 1
	goto p
aZ:
	ej = Fn1120(m)
	a = m.M
	ab = ej
	goto p
a0:
	bQ = m.Env.PyIter_Next(m, c)
	a = m.M
	if bQ == 0 {
		goto aZ
	}
	e = bQ
	goto z
ab:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bP + 1
	e = aO
	goto z
aU:
	ee = m.G14
	if bM != ee {
		goto a0
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ef <= aM {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM + 1
	eg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(eg+aM<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741824 <= bO {
		e = aN
		goto z
	}
	aO = aN
	bP = bO
	goto ab
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b5 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b5 + 1
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b6 + 1
a2:
	aV = 2
	aW = b + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		ae = aV
		z = L
		af = G
		ag = aW
		goto t
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		ae = aV
		z = L
		af = G
		ag = aW
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ae = aV
	z = L
	af = G
	ag = aW
	goto t
aq:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if cg < cf {
		o = ce
		p = c
		q = cf
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = eA
	ch = base.B2i32(cg == 0)
	goto ar
as:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eR = m.G27
	if eQ != eR {
		goto a3
	}
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cF + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	f = H
	goto Z
aw:
	eJ = m.Env.PyObject_GetAttr(m, B, cp)
	a = m.M
	j = eJ
	goto ax
a5:
	o = 238
	p = c
	q = 0
	goto a
at:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto ad
	}
	eD = m.G22
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cn, eE)
	a = m.M
	if eF != 0 {
		goto a6
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	o = 238
	p = c
	q = co
	goto a
ad:
	aY = Fn995(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	if aY == 0 {
		goto a5
	}
	B = aY
	goto av
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
ay:
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cv {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cv + 1
a7:
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
a8:
	aZ = 3
	a0 = b + 4
	cx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cx {
		l = P
		C = O
		aj = aZ
		ak = a0
		goto v
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
	if cy != 0 {
		l = P
		C = O
		aj = aZ
		ak = a0
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = P
	C = O
	aj = aZ
	ak = a0
	goto v
a3:
	a1 = m.Env.PyObject_Str(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1
	if a1 != 0 {
		f = a1
		goto Z
	}
	goto x
a9:
	if am <= an^2147483647 {
		goto ba
	}
	eT = m.G1
	eU = m.G34
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	m.Env.PyErr_SetString(m, eV, eT+13808)
	a = m.M
	goto x
T:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cN + 1
	g = a2
	goto h
aG:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if an != 0 {
		goto a9
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cM {
		g = f
		goto h
	}
	cN = cM
	a2 = f
	goto T
ba:
	if f == k {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if eW != 1 {
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eX != -1 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eZ = m.G27
	if eY != eZ {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a3&3 != 0 {
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = m.G27
	if e0 != e1 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cP = 2
	cQ = 7
	if uint32(int32(uint32(a3)>>(uint(cP)%32))&cQ) < uint32(int32(uint32(cO)>>(uint(cP)%32))&cQ) {
		goto b
	}
	if a3&64 == 0 {
		goto bb
	}
	if cO&64 == 0 {
		goto b
	}
bb:
	cR = 240
	e2 = m.Env.PyUnicode_Resize(m, b+16, an+am)
	a = m.M
	if e2 != 0 {
		bd = cR
		goto o
	}
	a4 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e4 = m.Env.PyUnicode_CopyCharacters(m, e3, am, k, a4, an)
	a = m.M
	if e4 < a4 {
		o = cR
		p = c
		q = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cS {
		g = a5
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cS + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = e5
bc:
	if a6 == 0 {
		goto x
	}
	g = a6
	goto h
b:
	e6 = m.Env.PyUnicode_Concat(m, f, k)
	a = m.M
	a6 = e6
	goto bc
ae:
	S = 240
	T = 0
	U = c
	V = dt
	W = g
	goto f
A:
	dt = 0
	goto ae
aH:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto af
	}
	e9 = m.G22
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, cY, fa)
	a = m.M
	if fb != 0 {
		goto bd
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cZ
	dt = cZ
	goto ae
af:
	a9 = Fn995(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	if a9 == 0 {
		goto A
	}
	n = a9
	goto aJ
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
aK:
	c1 = m.Env.PyObject_Str(m, I)
	a = m.M
	if c1 == 0 {
		goto A
	}
	D = c1
	goto V
aL:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c2 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c2 + 1
be:
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ag
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	R = ao
	c6 = b + 4
	E = ba
	c7 = 2
	goto aM
aP:
	dl = m.Env.PyNumber_Add(m, g, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl
	if dl == 0 {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	do = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG
	fi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fi
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dq
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == dq {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dr {
		goto B
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	if ds != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bj = fj
	goto C
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 40453
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6718
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+124398, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn1486(m, dh+40358, 763, dh+4243)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 40453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27538
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+124398, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn1486(m, cU+40358, al, cU+4243)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 775
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[27])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[28])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G12
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn1478(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 778
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn1488(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[27])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[29])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn1533(m, a7, b+96, aD, b+92, dn+40453)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[30])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[30])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn1534(m, l3, b+96, b+64, l2, U, dq+40453, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[30])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[30])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7192
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 778
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn1488(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn1486(m, b5+40358, 773, b5+4243)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[32])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 780
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G18
	if d == d1 {
		goto R
	}
	d2 = m.G17
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G18
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[33])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 783
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 783
	N = c
	goto u
ba:
	cM = 789
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn1486(m, cL+40358, k, cL+4243)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G12
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[35])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 789
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[27])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[29])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn1488(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 781
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 789
	goto a
aa:
	cu = Fn1488(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 789
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
func Fn1575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 66100
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6718
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+124398, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn1486(m, dh+66007, 791, dh+4243)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 66100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27538
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+124398, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn1486(m, cU+66007, al, cU+4243)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 803
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[27])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[28])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G12
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn1478(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 806
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn1488(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[27])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[37])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn1533(m, a7, b+96, aD, b+92, dn+66100)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[30])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[30])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn1534(m, l3, b+96, b+64, l2, U, dq+66100, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[30])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[30])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7192
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 806
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn1488(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn1486(m, b5+66007, 801, b5+4243)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[32])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 808
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G18
	if d == d1 {
		goto R
	}
	d2 = m.G17
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G18
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[38])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 811
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 811
	N = c
	goto u
ba:
	cM = 816
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn1486(m, cL+66007, k, cL+4243)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G12
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[35])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 816
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[27])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[37])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn1488(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 809
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 816
	goto a
aa:
	cu = Fn1488(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 816
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
func Fn1576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 40050
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 6718
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+124398, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn1486(m, dh+39947, 818, dh+4243)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 40050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 27538
	eo = m.G15
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+124398, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn1486(m, cU+39947, al, cU+4243)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 830
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[27])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[28])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G12
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn1478(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 833
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn1488(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[27])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[39])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn1533(m, a7, b+96, aD, b+92, dn+40050)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[30])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[30])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn1534(m, l3, b+96, b+64, l2, U, dq+40050, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[30])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[30])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7192
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 833
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G22
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn1488(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn1486(m, b5+39947, 828, b5+4243)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[32])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 835
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G18
	if d == d1 {
		goto R
	}
	d2 = m.G17
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G18
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[27])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[40])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 838
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 838
	N = c
	goto u
ba:
	cM = 843
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn1486(m, cL+39947, k, cL+4243)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G12
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[35])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 843
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[27])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[39])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G22
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn1488(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 836
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 843
	goto a
aa:
	cu = Fn1488(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 843
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var de, b, P, df, Q, at, au, bb, av, bc, aw, bd, ax, be, ay, bf int32
	var az, bg, dg, dh, bh, R, bi, s, bj, S, bk, t, di, aA, dj, aB int32
	var dk, aC, dl, aD, T, bl, bm, U, bn, aE, aF, aG, bo, aH, bp, aI int32
	var bq, aJ, br, V, bs, aK, W, bt, v, dm, bu, bv, dn, do, dp, f int32
	var j, aL, w, x, dq, bw, bx, dr, by, ds, aM, dt, y, bz, bA, du int32
	var dv, dw, dx, dy, bB, bC, z, dz, bD, dA, bE, dB, k, dC, bF, dD int32
	var aN, dE, A, bG, bH, dF, dG, dH, dI, dJ, bI, aO, dK, bJ, dL, bK int32
	var dM, u, bL, dN, aP, dO, B, bM, bN, dP, dQ, dR, bO, l, aQ, d int32
	var dS, dT, dU, dV, dW, bP, bQ, bR, dX, aR, dY, C, bS, bT, dZ, d0 int32
	var d1, bU, o, X, bV, bW, c, bX, bY, d2, d3, d4, d5, bZ, b0, b1 int32
	var p, b2, b3, d6, aS, d7, D, b4, b5, d8, d9, ea, b6, n, b7, b8 int32
	var e, eb, ec, ed, ee, ef, b9, ca, cb, eg, aT, eh, E, cc, cd, ei int32
	var ej, ek, ce, q, Y, cf, cg, g, ch, ci, F, aU, h, el, cj, em int32
	var en, i, ck, cl, cm, cn, co, cp, cq, eo, ep, cr, cs, ct, eq, cu int32
	var er, cv, cw, cx, cy, aV, aW, aX, cz, aY, aZ, G, a0, a1, cA, cB int32
	var a2, a3, a4, a5, H, I, J, K, cC, cD, Z, r, L, cE, cF, cG int32
	var a6, aa, ab, cH, cI, ac, cJ, a7, a8, a9, cK, ad, N, ae, cL, cM int32
	var cN, cO, af, cP, cQ, ag, cR, cS, ah, cT, cU, ai, cV, cW, aj, cX int32
	var cY, ak, cZ, c0, al, am, es, et, eu, an, c1, c2, ao, c3, c4, ap int32
	var c5, c6, aq, c7, c8, ar, c9, da, as, db, dc, dd, O int32
	var ba, ev, ew, ex int64
	_, _, _ = dm, dp, eu
	de = m.G0
	b = de - 128
	m.G0 = b
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	P = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	ev = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ex
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto i
	}
	if at == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27538
	dm = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto am
	}
	bu = v + 6718
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	if l2 < 4 {
		goto ao
	}
	bv = 6
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, v+124398, b)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao == 0 {
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c3 {
		goto j
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c4
	if c4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c5 {
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	if c6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c7 {
		goto l
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c8
	if c8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		goto m
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dd = m.G1
	Fn2443(m, dd+86582, 453, dd+3187)
	a = m.M
	O = 0
d:
	m.G0 = b + 128
	return O
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an == 0 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c1 {
		goto c
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c2
	if c2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 86903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 27538
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, am+124398, b+32)
	a = m.M
	goto i
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bw + 1
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bx + 1
ar:
	dr = m.G5
	if j != dr {
		k = j
		goto o
	}
	by = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[45])))
	aM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[49])))
	dt = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aM, dt)
	a = m.M
	if y == 0 {
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		z = y
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bz + 1
	z = y
F:
	dz = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < bD {
		k = z
		goto o
	}
	dA = m.G5
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = bE
	if bE != 0 {
		k = z
		goto o
	}
	dB = m.G5
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	k = z
o:
	dC = m.G5
	if f != dC {
		u = f
		goto at
	}
	bF = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[45])))
	aN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[50])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if A == 0 {
		goto au
	}
	bG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bG {
		aO = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bG + 1
	aO = A
G:
	dK = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bJ {
		goto H
	}
	dL = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = bK
	if bK != 0 {
		goto H
	}
	dM = m.G5
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
H:
	u = aO
at:
	bL = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[45])))
	aP = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[46])))
	dO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aP, dO)
	a = m.M
	if B == 0 {
		goto av
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		l = B
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bM + 1
	l = B
I:
	aQ = 467
	d = Fn2583(m, l, x)
	a = m.M
	if d != 0 {
		goto aw
	}
	aV = 0
	aW = l
	aX = aQ
J:
	cz = 0
	aY = aV
	aZ = cz
	G = aW
	a0 = aX
	a1 = cz
K:
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto L
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	a2 = aY
	a3 = a0
	a4 = a1
	a5 = aZ
ax:
	if a2 == 0 {
		Z = a3
		r = a4
		L = a5
		goto p
	}
	H = a2
	I = a3
	J = a4
	K = a5
M:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		Z = I
		r = J
		L = K
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		Z = I
		r = J
		L = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	Z = I
	r = J
	L = K
p:
	if r == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cG = m.G1
	Fn2443(m, cG+86582, Z, cG+3187)
	a = m.M
	a6 = 0
	if L == a6 {
		ac = a6
		goto r
	}
	aa = a6
	ab = L
ay:
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		ac = aa
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		ac = aa
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = aa
r:
	ad = k
	N = ac
	ae = u
az:
	cL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cL {
		goto N
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cM
	if cM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto O
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if af == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto s
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ah == 0 {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai == 0 {
		goto v
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto v
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aj == 0 {
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto w
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ak == 0 {
		O = N
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cZ {
		O = N
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c0
	if c0 != 0 {
		O = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = N
	goto d
y:
	aD = 0
	switch l2 + -4 {
	case 0:
		aE = aD
		aF = aD
		goto P
	case 1:
		bm = aD
		goto Q
	case 2:
		goto aA
	default:
		goto al
	}
z:
	dg = m.G1
	dh = Fn2528(m, l3, l1+l2<<2, b+64, b+96, l2, at, dg+86903)
	a = m.M
	if dh < 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bh != 0 {
		s = bh
		goto aB
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	s = R
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bj != 0 {
		t = bj
		goto aD
	}
	S = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	t = S
aD:
	if 3 < uint32(l2) {
		f = t
		j = s
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if di != 0 {
		goto aF
	}
	al = l2
	goto e
A:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bg {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	goto z
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bf {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bf + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	goto A
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = be + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto B
D:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bd + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto C
E:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	goto D
ak:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bb {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bb + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	goto E
aF:
	aA = l2 + 1
	if aA == 4 {
		f = t
		j = s
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+96+aA<<2)))
	if dj == 0 {
		al = aA
		goto e
	}
	aB = l2 + 2
	if aB == 4 {
		f = t
		j = s
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b+96+aB<<2)))
	if dk == 0 {
		al = aB
		goto e
	}
	aC = l2 + 3
	if aC == 4 {
		f = t
		j = s
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b+96+aC<<2)))
	if dl == 0 {
		al = aC
		goto e
	}
	f = t
	j = s
	goto a
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bp + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bq + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	if aF != 0 {
		aK = aF
		goto aQ
	}
	V = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bs {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bs + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	aK = V
aQ:
	if aE != 0 {
		f = aE
		j = aK
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bt + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	f = W
	j = aK
	goto a
Q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	aE = bm
	aF = U
	goto P
aA:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bl {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bl + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	bm = T
	goto Q
am:
	bu = v + 7192
	goto an
ao:
	bv = 4
	goto ap
x:
	cK = m.G1
	Fn2443(m, cK+86582, a8, cK+3187)
	a = m.M
	ad = a7
	N = 0
	ae = a9
	goto az
as:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aV
	}
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.G5
	dx = m.Env.PyErr_GivenExceptionMatches(m, bA, dv)
	a = m.M
	if dx == 0 {
		bC = dw
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	dy = m.G5
	bB = Fn2446(m, aM)
	a = m.M
	if bB != 0 {
		z = bB
		goto F
	}
	bC = dy
aW:
	a7 = bC
	a8 = 462
	a9 = f
	goto x
R:
	a7 = k
	a8 = 464
	a9 = cJ
	goto x
au:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aX
	}
	dF = m.G22
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.G5
	dI = m.Env.PyErr_GivenExceptionMatches(m, bH, dG)
	a = m.M
	if dI == 0 {
		cJ = dH
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	dJ = m.G5
	bI = Fn2446(m, aN)
	a = m.M
	if bI == 0 {
		cJ = dJ
		goto R
	}
	aO = bI
	goto G
f:
	a7 = k
	a8 = 467
	a9 = u
	goto x
av:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aY
	}
	dP = m.G22
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bN, dQ)
	a = m.M
	if dR == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bO = Fn2446(m, aP)
	a = m.M
	if bO == 0 {
		goto f
	}
	l = bO
	goto I
aw:
	dS = m.G18
	if d == dS {
		goto S
	}
	dT = m.G17
	if d == dT {
		goto S
	}
	dU = m.G5
	if d != dU {
		goto aZ
	}
S:
	dV = m.G18
	if d == dV {
		goto T
	}
	c = d
g:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	d2 = m.G18
	if c == d2 {
		goto V
	}
	d3 = m.G17
	if c == d3 {
		goto V
	}
	d4 = m.G5
	if c != d4 {
		goto a0
	}
V:
	d5 = m.G18
	b1 = base.B2i32(c == d5)
a1:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1 == 0 {
		goto a2
	}
	if 1073741823 < p {
		goto W
	}
	b2 = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	b3 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[45])))
	aS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[51])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aS, d7)
	a = m.M
	if D == 0 {
		goto a3
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		n = D
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b4 + 1
	n = D
X:
	b7 = 467
	b8 = 0
	e = Fn2583(m, n, w)
	a = m.M
	if e != 0 {
		goto a4
	}
	H = n
	I = b7
	J = 0
	K = b8
	goto M
Y:
	aV = d
	aW = l
	aX = aQ
	goto J
T:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto Z
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	bR = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[45])))
	aR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[47])))
	dY = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aR, dY)
	a = m.M
	if C == 0 {
		goto a5
	}
	bS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bS {
		o = C
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bS + 1
	o = C
aa:
	X = Fn2584(m, x, o)
	a = m.M
	if X != 0 {
		goto a6
	}
	aY = 0
	aZ = 0
	G = l
	a0 = aQ
	a1 = o
	goto K
aZ:
	dW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dW == 0 {
		c = d
		goto g
	}
	goto T
a5:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a7
	}
	dZ = m.G22
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bT, d0)
	a = m.M
	if d1 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	bU = Fn2446(m, aR)
	a = m.M
	if bU == 0 {
		goto Y
	}
	o = bU
	goto aa
a6:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		c = X
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		c = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = X
	goto g
a0:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a1
	}
	a2 = c
	a3 = 467
	a4 = 0
	a5 = bZ
	goto ax
ab:
	aV = n
	aW = e
	aX = 467
	goto J
b:
	el = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cj {
		goto a8
	}
	em = m.G13
	*(*int32)(unsafe.Add(a, uint32(em))) = cj + 1
a8:
	en = m.G13
	i = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if i != 0 {
		goto a9
	}
	ck = 0
	aY = ck
	aZ = h
	G = en
	a0 = 472
	a1 = ck
	goto K
ac:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	h = aU
	goto b
a2:
	if 1073741823 < p {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
	if p == 1073741823 {
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		aU = c
		goto ac
	}
	h = c
	goto b
a3:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ba
	}
	d8 = m.G22
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, b5, d9)
	a = m.M
	if ea == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	b6 = Fn2446(m, aS)
	a = m.M
	if b6 == 0 {
		goto f
	}
	n = b6
	goto X
a4:
	eb = m.G18
	if e == eb {
		goto ad
	}
	ec = m.G17
	if e == ec {
		goto ad
	}
	ed = m.G5
	if e != ed {
		goto bb
	}
ad:
	ee = m.G18
	if e == ee {
		goto ae
	}
	g = e
h:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto af
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ci
	if ci != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	if F == 1073741823 {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		h = g
		goto b
	}
	aU = g
	goto ac
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ag:
	cb = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[45])))
	aT = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[52])))
	eh = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aT, eh)
	a = m.M
	if E == 0 {
		goto bc
	}
	cc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cc {
		q = E
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cc + 1
	q = E
ah:
	Y = Fn2584(m, w, q)
	a = m.M
	if Y != 0 {
		goto bd
	}
	H = n
	I = b7
	J = q
	K = b8
	goto M
bb:
	ef = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ef != 0 {
		goto ae
	}
	g = e
	goto h
bc:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto be
	}
	ei = m.G22
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, cd, ej)
	a = m.M
	if ek == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	ce = Fn2446(m, aT)
	a = m.M
	if ce == 0 {
		goto ab
	}
	q = ce
	goto ah
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cf {
		g = Y
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cg
	if cg != 0 {
		g = Y
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = Y
	goto h
a9:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cl + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	cm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cm {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cm + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	cn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cn {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cn + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aL
	co = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < co {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = co + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = k
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cp {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cp + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cq + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[48])))
	cr = m.G13
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483645), int32(0))
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ct {
		goto ai
	}
	eq = m.G13
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = cu
	if cu != 0 {
		goto ai
	}
	er = m.G13
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
ai:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto aj
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if cs != 0 {
		cy = cs
		goto bl
	}
	cx = m.G1
	Fn2443(m, cx+86582, 470, cx+3187)
	a = m.M
	cy = 0
bl:
	aa = cy
	ab = h
	goto ay
}
func Fn3897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aI, cD, O, aJ, ad, aK, ae, aL, cE, cF, af, aM, ag, aN int32
	var P, cG, cH, cI, cJ, cK, aO, ah, ai, aP, cL, aQ, aR, aj, u, v int32
	var cM, cN, cO, cP, aS, c, d, A, cQ, aT, cR, cS, cT, ak, cU, cV int32
	var cW, aU, aV, aW, h, cX, cY, cZ, c0, c1, Q, aX, aY, c2, aZ, c3 int32
	var R, al, c4, a0, a1, c5, a2, a3, B, a4, am, an, ao, c6, c7, a5 int32
	var a6, c8, ap, c9, da, db, a7, a8, a9, i, dc, dd, de, df, dg, S int32
	var ba, bb, dh, di, dj, dk, dl, bc, dm, dn, aq, do, dp, dq, dr, ds int32
	var bd, dt, du, dv, dw, be, dx, dy, dz, dA, j, dB, dC, dD, dE, dF int32
	var T, bf, bg, ar, as, n, dG, dH, p, dI, bh, dJ, at, dK, C, bi int32
	var bj, dL, dM, dN, bk, w, bl, dO, bm, dP, dQ, U, au, dR, dS, bn int32
	var bo, dT, dU, av, bp, bq, e, dV, br, bs, dW, dX, q, bt, bu, bv int32
	var bw, bx, dY, aw, dZ, D, by, bz, d0, d1, d2, bA, bB, bC, bD, x int32
	var bE, d3, bF, d4, d5, V, ax, d6, d7, bG, bH, d8, d9, ay, bI, bJ int32
	var f, bK, ea, az, eb, E, bL, bM, ec, ed, ee, bN, k, ef, eg, aA int32
	var aB, bO, bP, bQ, bR, bS, F, y, bT, r, bU, bV, bW, bX, eh, bY int32
	var ei, bZ, ej, ek, b0, b1, b2, b3, el, aC, em, G, b4, b5, en, eo int32
	var ep, b6, l, eq, er, aD, aE, b7, b8, b9, ca, H, cb, z, cc, s int32
	var cd, ce, cf, cg, es, ch, et, ci, eu, ev, cj, ck, cl, aF, t, cm int32
	var W, I, aG, cn, co, cp, X, aH, cq, cr, o, cs, g, Y, ct, cu int32
	var Z, cv, cw, J, aa, ew, ex, ey, ab, cx, cy, ac, cz, cA, cB, K int32
	var ez int64
	var eA, eB, L, N float64
	_, _ = cI, ey
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aI = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	ez = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ez
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto j
	}
	if O == 0 {
		goto u
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 21429
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 27538
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, P+124398, b)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	cB = m.G1
	Fn3777(m, cB+21417, 264, cB+1905)
	a = m.M
	K = 0
l:
	m.G0 = b + 80
	return K
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 21429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27538
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, aa+124398, b+32)
	a = m.M
	goto j
Z:
	J = u + 2
	goto i
aa:
	J = u + 3
	goto i
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = m.G10
	if A != cQ {
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G10
	if aT != cR {
		goto ac
	}
	eA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cS = m.G10
	if base.F64_ne(eB, eA) != 0 {
		e = cS
		goto a
	}
b:
	bh = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	at = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[56])))
	dK = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, at, dK)
	a = m.M
	if C == 0 {
		goto ad
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		w = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bi + 1
	w = C
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bl = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	bm = b + 68
	dP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[58])))
	dQ = m.G42
	U = *(*int32)(unsafe.Add(a, uint32(dQ)))
	au = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dP != au {
		goto ae
	}
	bn = 24
af:
	bo = *(*int32)(unsafe.Add(a, uint32(U+bn)))
	if bo == 0 {
		goto x
	}
	dT = m.T0[bo].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, bm, -2147483646, 0)
	a = m.M
	av = dT
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto y
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if av != 0 {
		f = av
		goto z
	}
	o = 274
c:
	cs = m.G1
	Fn3777(m, cs+21417, o, cs+1905)
	a = m.M
	g = 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		K = g
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		K = g
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		K = g
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = g
	goto l
A:
	aO = (2 - l2) & 3
	if aO == 0 {
		aj = l2
		goto ah
	}
	ah = l2
	ai = b + 56 + l2<<2
	aP = aO
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cL == 0 {
		J = ah
		goto i
	}
	aQ = ah + 1
	aR = aP + -1
	if aR != 0 {
		ah = aQ
		ai = ai + 4
		aP = aR
		goto ai
	}
	aj = aQ
ah:
	if uint32(l2+1) < 3 {
		goto m
	}
	u = aj
	v = b + 56 + aj<<2
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if cM == 0 {
		J = u
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cN != 0 {
		goto ak
	}
	J = u + 1
	goto i
W:
	cJ = m.G1
	cK = Fn3858(m, l3, aJ, b+64, b+56, l2, O, cJ+21429)
	a = m.M
	if cK < 0 {
		goto j
	}
	goto A
u:
	if l2 != 2 {
		goto Y
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	goto m
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	cE = m.G1
	cF = Fn3858(m, l3, aJ, b+64, b+56, l2, O, cE+21429)
	a = m.M
	if cF < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto A
X:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto v
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cO == 0 {
		goto Z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cP == 0 {
		goto aa
	}
	aS = u + 4
	if aS != 2 {
		u = aS
		v = v + 16
		goto aj
	}
	goto m
n:
	o = 273
	goto c
B:
	aH = 0
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		g = aH
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		g = aH
		goto f
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	g = aH
	goto f
q:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	cp = m.G1
	Fn3777(m, cp+21417, aG, cp+1905)
	a = m.M
	if W != 0 {
		X = W
		goto B
	}
	g = 0
	goto f
z:
	bK = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[55])))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[59])))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, ea, az, eb)
	a = m.M
	if E == 0 {
		goto ap
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		k = E
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
	k = E
D:
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eg = m.G12
	if ef == eg {
		goto aq
	}
	bS = b + 68
	F = k
	y = 0
	bT = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	r = Fn3807(m, F, bS, bT)
	a = m.M
	if y == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	if r != 0 {
		goto as
	}
	t = 279
g:
	cm = m.G1
	Fn3777(m, cm+21417, t, cm+1905)
	a = m.M
	X = f
	goto B
a:
	dV = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[60])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if bs == 0 {
		goto at
	}
	dW = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	q = dW
au:
	if q != 0 {
		goto av
	}
	o = 275
	goto c
d:
	if p != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = dI
	goto a
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.B2i32(dG-dH == 0)
	goto d
e:
	if n < 0 {
		goto n
	}
	p = n
	goto d
s:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	n = ar
	goto e
h:
	j = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if j == 0 {
		goto n
	}
	dB = m.G18
	if j == dB {
		goto F
	}
	dC = m.G17
	if j == dC {
		goto F
	}
	dD = m.G5
	if j != dD {
		goto ax
	}
F:
	dE = m.G18
	T = base.B2i32(j == dE)
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		n = T
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		n = T
		goto e
	}
	ar = T
	as = j
	goto s
ab:
	c2 = m.G26
	if A != c2 {
		goto az
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G26
	if aZ != c3 {
		goto aA
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != al {
		goto aB
	}
	B = int32(uint32(R) >> 3)
aC:
	if B == 0 {
		goto b
	}
	if B == 1 {
		goto aw
	}
	a4 = B<<2 + 8
	am = d + a4
	an = B
	ao = c + a4
aD:
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a5 = c6 - c7
	if uint32(an) < 2 {
		goto aE
	}
	a6 = -4
	if a5 == 0 {
		am = am + a6
		an = an + -1
		ao = ao + a6
		goto aD
	}
aE:
	p = base.B2i32(a5 == 0)
	goto d
ac:
	cT = m.G26
	if aT != cT {
		goto h
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ak) {
		goto aF
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = m.G26
	if base.F64_ne(L, base.F64_convert_i32_s(cU*(1-ak&3))) != 0 {
		e = cV
		goto a
	}
	goto b
aF:
	cW = m.G26
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(L)<<1) {
		e = cW
		goto a
	}
	aU = ak & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto aG
	}
	aV = m.G26
	if 1 < uint32(aU) {
		e = aV
		goto a
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		e = aV
		goto a
	}
aH:
	h = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if h == 0 {
		goto n
	}
	cX = m.G18
	if h == cX {
		goto G
	}
	cY = m.G17
	if h == cY {
		goto G
	}
	cZ = m.G5
	if h != cZ {
		goto aI
	}
G:
	c0 = m.G18
	Q = base.B2i32(h == c0)
aJ:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		n = Q
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY == 0 {
		ar = Q
		as = h
		goto s
	}
	n = Q
	goto e
aG:
	aW = m.G26
	if aU == 0 {
		e = aW
		goto a
	}
	if base.F64_gt(L, float64(-1.073741824e+09)) != 0 {
		e = aW
		goto a
	}
	goto aH
aI:
	c1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Q = c1
	goto aJ
az:
	dh = m.G27
	if A != dh {
		goto aK
	}
	if d == c {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G27
	if di != dj {
		goto h
	}
	dk = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	p = base.B2i32(dk != 0)
	goto d
aA:
	c8 = m.G10
	if aZ != c8 {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ap) {
		goto aL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	da = m.G10
	if base.F64_eq(N, base.F64_convert_i32_s(c9*(1-ap&3))) != 0 {
		goto b
	}
	e = da
	goto a
aB:
	c4 = m.G26
	a0 = 3
	a1 = R & a0
	if a1 != al&a0 {
		e = c4
		goto a
	}
	c5 = m.G26
	a2 = 3
	a3 = int32(uint32(R) >> (uint(a2) % 32))
	if base.B2i32(a3-int32(uint32(al)>>(uint(a2)%32)) != 0)&base.B2i32(a1 != 1) != 0 {
		e = c5
		goto a
	}
	B = a3
	goto aC
aL:
	db = m.G10
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(N)<<1) {
		e = db
		goto a
	}
	a7 = ap & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto aM
	}
	a8 = m.G10
	if 1 < uint32(a7) {
		e = a8
		goto a
	}
	if base.F64_lt(N, float64(1.073741824e+09)) != 0 {
		e = a8
		goto a
	}
aN:
	i = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if i == 0 {
		goto n
	}
	dc = m.G18
	if i == dc {
		goto H
	}
	dd = m.G17
	if i == dd {
		goto H
	}
	de = m.G5
	if i != de {
		goto aO
	}
H:
	df = m.G18
	S = base.B2i32(i == df)
aP:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		n = S
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb == 0 {
		ar = S
		as = i
		goto s
	}
	n = S
	goto e
aM:
	a9 = m.G10
	if a7 == 0 {
		e = a9
		goto a
	}
	if base.F64_gt(N, float64(-1.073741824e+09)) != 0 {
		e = a9
		goto a
	}
	goto aN
aO:
	dg = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	S = dg
	goto aP
aK:
	dl = m.G31
	if A != dl {
		goto aQ
	}
	if d == c {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = m.G31
	if bc != dm {
		goto aR
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	do = m.G31
	if aq != dn {
		e = do
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dr = m.G31
	if dq != dp {
		e = dr
		goto a
	}
	if aq == 1 {
		goto b
	}
	ds = m.G31
	bd = 16
	dt = m.Env.Memcmp(m, d+bd, c+bd, aq)
	a = m.M
	if dt != 0 {
		e = ds
		goto a
	}
	goto b
aQ:
	dw = m.G32
	if A != dw {
		goto h
	}
	if d == c {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = m.G32
	if be != dx {
		goto aS
	}
	dy = Fn3899(m, d, c)
	a = m.M
	p = dy
	goto d
aR:
	du = m.G32
	if bc != du {
		goto h
	}
	dv = Fn3898(m, d, c)
	a = m.M
	p = dv
	goto d
aS:
	dz = m.G31
	if be != dz {
		goto h
	}
	dA = Fn3900(m, d, c)
	a = m.M
	p = dA
	goto d
ax:
	dF = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	T = dF
	goto ay
ad:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bj, dM)
	a = m.M
	if dN != 0 {
		goto aT
	}
	o = 274
	goto c
I:
	bk = Fn3789(m, at)
	a = m.M
	if bk != 0 {
		w = bk
		goto w
	}
	o = 274
	goto c
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
x:
	dU = m.Env.PyObject_VectorcallDict(m, U, bm, int32(-2147483646), int32(0))
	a = m.M
	av = dU
	goto ag
ae:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(au)+85)))
	if dR&8 == 0 {
		goto x
	}
	dS = *(*int32)(unsafe.Add(a, uint32(au)+28))
	bn = dS
	goto af
at:
	dX = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	q = dX
	goto au
av:
	bt = 0
	bu = m.Env.PySequence_Contains(m, q, d)
	a = m.M
	if !(bt <= bu) {
		W = bt
		I = q
		aG = 275
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bu != 1 {
		goto aU
	}
	bx = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[55])))
	aw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[56])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aw, dZ)
	a = m.M
	if D == 0 {
		goto aV
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		x = D
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
	x = D
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bE = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	bF = b + 68
	d4 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[58])))
	d5 = m.G42
	V = *(*int32)(unsafe.Add(a, uint32(d5)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if d4 != ax {
		goto aW
	}
	bG = 24
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(V+bG)))
	if bH == 0 {
		goto L
	}
	d8 = m.T0[bH].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, bF, -2147483646, 0)
	a = m.M
	ay = d8
aY:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if ay != 0 {
		f = ay
		goto z
	}
	o = 276
	goto c
aU:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		g = bB
		goto f
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	g = bD
	goto f
aV:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto N
	}
	d0 = m.G22
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bz, d1)
	a = m.M
	if d2 != 0 {
		goto aZ
	}
	o = 276
	goto c
N:
	bA = Fn3789(m, aw)
	a = m.M
	if bA != 0 {
		x = bA
		goto K
	}
	o = 276
	goto c
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
L:
	d9 = m.Env.PyObject_VectorcallDict(m, V, bF, int32(-2147483646), int32(0))
	a = m.M
	ay = d9
	goto aY
aW:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if d6&8 == 0 {
		goto L
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	bG = d7
	goto aX
ap:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto O
	}
	ec = m.G22
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bM, ed)
	a = m.M
	if ee != 0 {
		goto a0
	}
	t = 279
	goto g
O:
	bN = Fn3789(m, az)
	a = m.M
	if bN != 0 {
		k = bN
		goto D
	}
	t = 279
	goto g
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bO + 1
a1:
	bP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bP {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP + 1
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bS = b + 64
	F = aA
	y = aB
	bT = 2
	goto ar
as:
	eh = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[62])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+76))
	if bZ == 0 {
		goto a3
	}
	ej = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, f, bY, r)
	a = m.M
	b0 = ej
a4:
	if 0 <= b0 {
		goto a5
	}
	W = f
	I = r
	aG = 279
	goto q
a3:
	ek = m.Env.PyObject_SetAttr(m, f, bY, r)
	a = m.M
	b0 = ek
	goto a4
a5:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	b3 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[55])))
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[59])))
	em = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, el, aC, em)
	a = m.M
	if G == 0 {
		goto a6
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		l = G
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b4 + 1
	l = G
R:
	eq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	er = m.G12
	if eq == er {
		goto a7
	}
	H = l
	cb = b + 68
	z = 0
	cc = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	s = Fn3807(m, H, cb, cc)
	a = m.M
	if z == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cf {
		goto S
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cg
	if cg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	if s != 0 {
		goto a9
	}
	t = 280
	goto g
a6:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto T
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, b5, eo)
	a = m.M
	if ep != 0 {
		goto ba
	}
	t = 280
	goto g
T:
	b6 = Fn3789(m, aC)
	a = m.M
	if b6 != 0 {
		l = b6
		goto R
	}
	t = 280
	goto g
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a7:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	H = aD
	cb = b + 64
	z = aE
	cc = 2
	goto a8
a9:
	es = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[63])))
	et = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if ci == 0 {
		goto bd
	}
	eu = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, f, ch, s)
	a = m.M
	cj = eu
be:
	if 0 <= cj {
		goto bf
	}
	W = f
	I = s
	aG = 280
	goto q
bd:
	ev = m.Env.PyObject_SetAttr(m, f, ch, s)
	a = m.M
	cj = ev
	goto be
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	aF = 0
	Fn3815(m, f, aF, aF, aF)
	a = m.M
	t = 281
	goto g
}
func Fn8049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ds, b, aU, dt, aB, aC, aV, du, dv, aW, dw, aX, dx, aY, aD, dy int32
	var ao, dz, dA, dB, ap, aZ, a0, aE, a1, dC, a2, dD, a3, t, a4, c int32
	var dE, aF, dF, T, a5, aq, dG, dH, dI, ar, a6, a7, a8, a9, dJ, dK int32
	var dL, ba, h, dM, bb, dN, bc, dO, dP, k, E, dQ, bd, dR, be, dS int32
	var dT, j, bf, bg, dU, bh, dV, bi, dW, dX, l, dY, bj, dZ, bk, d0 int32
	var d1, p, bl, bm, d2, bn, d3, bo, d4, d5, n, d6, bp, d7, bq, d8 int32
	var d9, F, br, bs, ea, eb, aG, aH, bt, bu, bv, bw, bx, U, G, by int32
	var f, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ec, ed, bK, bL int32
	var as, bM, ee, aI, at, bN, ef, bO, aJ, bP, bQ, V, eg, eh, ei, ej int32
	var aK, bR, bS, bT, ek, el, em, au, bU, av, bV, aL, bW, bX, bY, bZ int32
	var aM, W, X, Y, b0, b1, i, b2, b3, en, eo, aw, u, b4, ep, H int32
	var eq, Z, b5, er, es, b6, b7, b8, b9, ca, cb, d, g, e, et, eu int32
	var cc, ev, cd, ew, ex, o, ey, ce, ez, cf, eA, eB, I, cg, ch, ci int32
	var cj, eC, aa, ck, cl, cm, cn, co, eD, eE, aN, cp, cq, ab, cr, cs int32
	var ct, eF, eG, eH, cu, cv, cw, cx, cy, eI, eJ, aO, cz, cA, ac, cB int32
	var cC, cD, ad, cE, cF, cG, v, J, cH, ax, aP, aQ, cI, cJ, eK, eL int32
	var eM, eN, eO, cK, aR, aS, cL, ae, af, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, K, w, q, L, r, cW, cX, cY, cZ, c0 int32
	var c1, c2, x, c3, c4, c5, c6, ay, c7, c8, c9, N, O, P, Q, R int32
	var da, db, dc, dd, de, df, dg, y, S, z, A, dh, aT, aj, ak, al int32
	var am, di, dj, B, C, D, dk, dl, dm, dn, s, az, do, dp, aA, dq int32
	var dr, an int32
	var eP int64
	_, _, _, _, _ = dB, dI, ej, em, eO
	ds = m.G0
	b = ds - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aU = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	eP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	if l3 == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto j
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 64754
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 124857
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aq+124398, b+48)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	a8 = m.G1
	Fn7895(m, a8+64696, 202, a8+2740)
	a = m.M
	an = 0
g:
	m.G0 = b + 128
	return an
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		an = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		an = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		an = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = s
	goto g
h:
	if C == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if D == 0 {
		s = B
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		s = B
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = B
	goto d
n:
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		B = ak
		C = al
		D = am
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		B = ak
		C = al
		D = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	B = ak
	C = al
	D = am
	goto h
a:
	dh = m.G1
	Fn7895(m, dh+64696, S, dh+2740)
	a = m.M
	aT = 0
	if y == aT {
		B = aT
		C = z
		D = A
		goto h
	}
	aj = y
	ak = aT
	al = z
	am = A
	goto n
A:
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	y = dd
	S = de
	z = df
	A = dg
	goto a
o:
	if N == 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	dc = N
	dd = O
	de = P
	df = Q
	dg = R
	goto A
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	N = c3
	O = c4
	P = c6
	Q = c5
	R = c7
	goto o
e:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	c2 = 219
	x = 0
	if L == x {
		N = K
		O = x
		P = c2
		Q = x
		R = x
		goto o
	}
	c3 = K
	c4 = x
	c5 = x
	c6 = c2
	ay = L
	c7 = x
	goto B
E:
	cV = 0
	K = cS
	w = cT
	q = cV
	L = cV
	r = cU
	goto e
F:
	cS = cQ
	cT = cR
	cU = 0
	goto E
G:
	K = E
	w = h
	q = cO
	L = 0
	r = cP
	goto e
r:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	dc = ae
	dd = af
	de = ag
	df = ah
	dg = ai
	goto A
s:
	cL = 0
	ae = f
	af = aR
	ag = aS
	ah = cL
	ai = cL
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	eK = Fn7905(m)
	a = m.M
	if eK != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	eL = m.G1
	eM = m.G9
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+52812, b+32)
	a = m.M
ad:
	if u != 0 {
		cQ = ax
		cR = u
		goto F
	}
	cK = 0
	N = ax
	O = cK
	P = 219
	Q = 0
	R = cK
	goto o
b:
	cH = m.G1
	Fn7895(m, cH+64696, J, cH+2740)
	a = m.M
	aj = d
	ak = 0
	al = g
	am = e
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	aj = d
	ak = v
	al = g
	am = e
	goto n
I:
	if cw == 0 {
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
af:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, eJ, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aO != 0 {
		goto ag
	}
	J = 226
	goto b
u:
	cv = m.G1
	Fn7895(m, cv+64696, 219, cv+2740)
	a = m.M
	s = 0
	goto d
v:
	dM = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[68])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bc == 0 {
		goto ah
	}
	dO = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = dO
ai:
	E = 0
	if k == E {
		cQ = E
		cR = h
		goto F
	}
	dQ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[69])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if be == 0 {
		goto aj
	}
	dS = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	j = dS
ak:
	if j != 0 {
		goto al
	}
	cO = k
	cP = 0
	goto G
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto an
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, a9, dK)
	a = m.M
	if dL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ba = Fn7900(m, aF)
	a = m.M
	if ba == 0 {
		goto u
	}
	h = ba
	goto v
w:
	a4 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[66])))
	aF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[67])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if T == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		h = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
	h = T
	goto v
y:
	if l2 != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dC = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a2 {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a2 + 1
ap:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	t = a3
	goto w
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
z:
	du = m.G1
	dv = Fn8023(m, l3, l1+l2<<2, b+112, b+104, l2, aB, du+64754)
	a = m.M
	if dv < 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		aD = aW
		goto aq
	}
	dw = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aX {
		goto ar
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aX + 1
ar:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aD = aY
aq:
	if l2 != 0 {
		t = aD
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy != 0 {
		t = aD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 64754
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 124857
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ao+124398, b+80)
	a = m.M
	goto j
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto z
ah:
	dP = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = dP
	goto ai
aj:
	dT = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	j = dT
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[68])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bi == 0 {
		goto at
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	l = dW
au:
	if l == 0 {
		cS = E
		cT = h
		cU = j
		goto E
	}
	dY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[71])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bk == 0 {
		goto av
	}
	d0 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	p = d0
aw:
	if p == 0 {
		cO = l
		cP = j
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	d2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[68])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bo == 0 {
		goto ax
	}
	d4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	n = d4
ay:
	if n != 0 {
		goto az
	}
	K = E
	w = h
	q = 0
	L = p
	r = j
	goto e
at:
	dX = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	l = dX
	goto au
av:
	d1 = m.Env.PyObject_GetAttr(m, l, bj)
	a = m.M
	p = d1
	goto aw
ax:
	d5 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	n = d5
	goto ay
az:
	d6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[72])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bq == 0 {
		goto aA
	}
	d8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	F = d8
aB:
	if F == 0 {
		K = E
		w = h
		q = n
		L = p
		r = j
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G12
	if ea == eb {
		goto aC
	}
	bx = b + 112 | 4
	U = h
	G = 0
	by = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = Fn7888(m, U, bx, by)
	a = m.M
	if G == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if f == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G13
	if bJ == ec {
		goto aE
	}
	ed = m.G14
	if bJ != ed {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bK != 3 {
		V = bK
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		aI = bL
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = ee
aG:
	at = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		bO = aI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = ef
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP <= 1073741823 {
		bX = as
		bY = bP
		bZ = at
		aM = aJ
		goto S
	}
	W = as
	X = at
	Y = aJ
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		d = W
		g = X
		e = Y
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b8 = f
		b9 = W
		ca = X
		cb = Y
		goto U
	}
	d = W
	g = X
	e = Y
i:
	et = m.G5
	if t != et {
		goto aI
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[68])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto aJ
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	o = ew
aK:
	if o != 0 {
		goto aL
	}
	J = 221
	goto b
aA:
	d9 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	F = d9
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bx = b + 112
	U = aG
	G = aH
	by = 4
	goto aD
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	d = b9
	g = ca
	e = cb
	goto i
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	u = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aP
	}
	b4 = 0
	ax = b4
	aP = en + 27538
	aQ = b4
	goto t
X:
	aR = 0
	aS = 219
	goto s
aF:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto aO
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
	W = bX
	X = bZ
	Y = aM
	goto T
aQ:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bV + 1
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bW {
		W = au
		X = av
		Y = aL
		goto T
	}
	bX = au
	bY = bW
	bZ = av
	aM = aL
	goto S
R:
	if V < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eg = m.G1
	eh = m.G9
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+124482, b)
	a = m.M
	goto X
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bQ == 3 {
		goto aQ
	}
	V = bQ
	goto R
aT:
	aK = 0
	bR = 219
	if V < aK {
		aR = aK
		aS = bR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bS = m.G1
	if V == 1 {
		goto aU
	}
	bT = 27538
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G9
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+52812, b+16)
	a = m.M
	aR = aK
	aS = bR
	goto s
aU:
	bT = 124857
	goto aV
aP:
	ep = m.G1
	H = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if H == 0 {
		ax = 0
		aP = ep + 124857
		aQ = 1
		goto t
	}
	eq = m.G1
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z == 0 {
		ax = H
		aP = eq + 27538
		aQ = 2
		goto t
	}
	b5 = 0
	er = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	es = Fn8047(m, er, 3)
	a = m.M
	if !(b5 <= es) {
		K = H
		w = u
		q = b5
		L = Z
		r = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		d = u
		g = H
		e = Z
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		d = u
		g = H
		e = Z
		goto i
	}
	b8 = i
	b9 = u
	ca = H
	cb = Z
	goto U
aI:
	eF = m.G18
	if t == eF {
		goto aW
	}
	eG = m.G17
	if t != eG {
		goto aX
	}
aW:
	eH = m.G18
	cw = base.B2i32(t == eH)
	goto I
aJ:
	ex = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	o = ex
	goto aK
aL:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[73])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto aY
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	I = eA
aZ:
	if I != 0 {
		goto a0
	}
	ae = o
	af = d
	ag = 221
	ah = g
	ai = e
	goto r
aY:
	eB = m.Env.PyObject_GetAttr(m, o, ce)
	a = m.M
	I = eB
	goto aZ
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	eC = m.G5
	if I != eC {
		goto a1
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto a2
	}
	J = 222
	goto b
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a3:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aN != 0 {
		goto a4
	}
	J = 224
	goto b
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		v = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	v = aa
	goto c
a4:
	ab = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ab == 0 {
		c3 = 0
		c4 = d
		c5 = g
		c6 = 224
		ay = aN
		c7 = e
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aN
	v = ab
	goto c
aX:
	cu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cu {
		cw = cu
		goto I
	}
	J = 225
	goto b
ae:
	ad = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ad != 0 {
		goto ba
	}
	J = 229
	goto b
ag:
	ac = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ac == 0 {
		ae = aO
		af = d
		ag = 226
		ah = g
		ai = e
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = aO
	v = ac
	goto c
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		v = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
	v = ad
	goto c
}
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dP, b, bv, dQ, ab, bw, aV, bx, aW, by, dR, dS, aX, bz, aY, bA int32
	var ac, dT, dU, dV, dW, dX, bB, aZ, a0, bC, dY, bD, bE, a1, D, E int32
	var dZ, d0, d1, d2, bF, f, bG, s, bH, d3, d4, bI, bJ, bK, bL, a2 int32
	var d5, d6, c, bM, bN, bO, bP, bQ, bR, d7, a3, d8, K, bS, bT, d9 int32
	var ea, eb, bU, k, bV, ec, ed, bW, ee, ef, eg, F, bX, eh, ei, a4 int32
	var a5, bY, bZ, b0, b1, L, G, b2, b3, N, b4, b5, b6, b7, b8, b9 int32
	var ej, ek, h, ca, cb, cc, cd, ce, el, ad, em, en, a6, eo, ep, i int32
	var cf, cg, ae, af, ag, ah, eq, er, es, ch, ci, cj, ai, et, a7, l int32
	var ck, O, g, eu, cl, aj, t, u, a8, cm, ev, d, cn, co, ew, ex int32
	var cp, cq, ak, cr, ey, cs, a9, ct, cu, P, ez, eA, eB, eC, ba, cv int32
	var cw, cx, eD, eE, eF, al, cy, bb, cz, cA, bc, cB, Q, R, cC, cD int32
	var am, j, cE, cF, eG, bd, q, S, cG, eH, eI, cH, cI, cJ, cK, cL int32
	var e, n, cM, cN, cO, cP, eJ, T, eK, eL, be, eM, eN, eO, eP, cQ int32
	var o, eQ, eR, eS, eT, eU, bf, cR, cS, cT, cU, bg, bh, cV, cW, cX int32
	var cY, cZ, eV, eW, eX, eY, r, c0, c1, c2, c3, c4, c5, eZ, U, V int32
	var c6, e0, an, ao, c7, c8, v, ap, aq, ar, c9, da, db, dc, dd, e1 int32
	var de, df, e2, e3, e4, H, I, J, bi, bj, bk, bl, bm, bn, dg, as int32
	var at, au, av, aw, ax, W, ay, dh, di, dj, bo, bp, X, az, aA, aB int32
	var aC, aD, aE, aF, aG, dk, dl, w, x, aH, aI, aJ, aK, y, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, bq, br, bs, bt, bu, aL int32
	var aM, aN, aO, aP, dy, dz, z, A, p, B, C, dA, dB, dC, dD, dE int32
	var dF, aQ, dG, dH, aR, dI, dJ, Y, aS, e5, e6, e7, aT, dK, dL, aU int32
	var dM, dN, dO, Z, aa int32
	var e8 int64
	_, _, _, _, _ = dV, eC, eF, e4, e7
	dP = m.G0
	b = dP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	bv = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	e8 = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e8
	if l3 == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto D
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto E
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 25533
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 27538
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_Format(m, dU, ac+124398, b+48)
	a = m.M
f:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aU == 0 {
		goto n
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dM {
		goto n
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dN
	if dN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	dO = m.G1
	Fn8736(m, dO+25493, 2502, dO+3760)
	a = m.M
	Z = b
	aa = 0
g:
	m.G0 = Z + 128
	return aa
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aT == 0 {
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dK {
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL
	if dL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS + 25533
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS + 27538
	e5 = m.G15
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, aS+124398, b+80)
	a = m.M
	goto e
am:
	Y = D + 2
	goto c
an:
	Y = D + 3
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
ao:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bH = 0
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[76])))
	bI = m.Env.PySequence_Contains(m, f, d4)
	a = m.M
	if bH <= bI {
		goto ap
	}
	bJ = 0
	ae = f
	af = bJ
	ag = bJ
	ah = 2511
o:
	ds = ae
	dt = af
	du = 0
	dv = ag
	dw = ah
aq:
	dx = m.G1
	Fn8736(m, dx+25493, dw, dx+3760)
	a = m.M
	bq = ds
	br = dt
	bs = du
	bt = dv
	bu = bH
ar:
	if bt == 0 {
		z = bq
		A = br
		p = b
		B = bs
		C = bu
		goto p
	}
	aL = bq
	aM = br
	aN = bs
	aO = bt
	aP = bu
as:
	dy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dy {
		z = aL
		A = aM
		p = b
		B = aN
		C = aP
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dz
	if dz != 0 {
		z = aL
		A = aM
		p = b
		B = aN
		C = aP
		goto p
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	z = aL
	A = aM
	p = b
	B = aN
	C = aP
p:
	if A == 0 {
		goto q
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto q
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if B == 0 {
		goto r
	}
	dC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dC {
		goto r
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dD
	if dD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if z == 0 {
		goto s
	}
	dE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dE {
		goto s
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dF
	if dF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if aQ == 0 {
		goto t
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto t
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if aR == 0 {
		Z = p
		aa = C
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dI {
		Z = p
		aa = C
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dJ
	if dJ != 0 {
		Z = p
		aa = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	Z = p
	aa = C
	goto g
F:
	bB = (2 - l2) & 3
	if bB == 0 {
		a1 = l2
		goto at
	}
	aZ = l2
	a0 = b + 120 + l2<<2
	bC = bB
au:
	dY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if dY == 0 {
		Y = aZ
		goto c
	}
	bD = aZ + 1
	bE = bC + -1
	if bE != 0 {
		aZ = bD
		a0 = a0 + 4
		bC = bE
		goto au
	}
	a1 = bD
at:
	if uint32(l2+1) < 3 {
		goto h
	}
	D = a1
	E = b + 120 + a1<<2
av:
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if dZ == 0 {
		Y = D
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d0 != 0 {
		goto aw
	}
	Y = D + 1
	goto c
aj:
	dW = m.G1
	dX = Fn8873(m, l3, bw, b+104, b+120, l2, ab, dW+25533)
	a = m.M
	if dX < 0 {
		goto e
	}
	goto F
D:
	if l2 != 2 {
		goto al
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bz {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bz + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	goto h
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	dR = m.G1
	dS = Fn8873(m, l3, bw, b+104, b+120, l2, ab, dR+25533)
	a = m.M
	if dS < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ak:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	goto E
aw:
	d1 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if d1 == 0 {
		goto am
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if d2 == 0 {
		goto an
	}
	bF = D + 4
	if bF != 2 {
		D = bF
		E = E + 16
		goto av
	}
	goto h
i:
	if w == 0 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if x == 0 {
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < do {
		goto v
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dp
	if dp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	ds = c
	dt = aK
	du = aI
	dv = aH
	dw = aJ
	goto aq
G:
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		w = az
		x = aB
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		y = aG
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		w = az
		x = aB
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		y = aG
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = az
	x = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
	y = aG
	goto i
x:
	X = 0
	az = X
	aA = s
	aB = bo
	aC = X
	aD = X
	aE = bp
	aF = X
	aG = X
	goto G
H:
	bo = 0
	bp = 2515
	goto x
I:
	aL = c
	aM = 0
	aN = 0
	aO = dj
	aP = c
	goto as
y:
	dh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	if at == 0 {
		w = as
		x = au
		aH = h
		aI = av
		aJ = aw
		aK = ax
		y = ay
		goto i
	}
	az = as
	aA = at
	aB = au
	aC = h
	aD = av
	aE = aw
	aF = ax
	aG = ay
	goto G
z:
	dg = 0
	as = bi
	at = bj
	au = dg
	av = bk
	aw = bl
	ax = bm
	W = bn
	ay = dg
	goto y
a:
	bi = H
	bj = I
	bk = u
	bl = J
	bm = t
	bn = g
	goto z
K:
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto L
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	dd = 0
	e1 = Fn8896(m)
	a = m.M
	if e1 != 0 {
		H = dd
		I = q
		J = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	de = m.G1
	if q != 0 {
		goto aB
	}
	df = 27538
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de + df
	e2 = m.G9
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, de+52812, b+32)
	a = m.M
	H = dd
	I = q
	J = am
	goto a
j:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = c9 + 1
aD:
	bq = v
	br = ap
	bs = aq
	bt = ar
	bu = v
	goto ar
aE:
	eq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	er = m.G14
	if eq != er {
		goto M
	}
	es = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if es == 0 {
		goto M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if ch <= 1073741823 {
		goto aF
	}
	g = i
k:
	eu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= eu {
		goto aG
	}
	cl = 0
	an = cl
	ao = cl
aH:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		v = c
		ap = an
		aq = ao
		ar = h
		goto j
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		v = c
		ap = an
		aq = ao
		ar = h
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = c
	ap = an
	aq = ao
	ar = h
	goto j
ap:
	if bI != 1 {
		bK = 0
		v = f
		ap = bK
		aq = 0
		ar = bK
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bL + 1
aI:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	c = m.Env.PyObject_VectorcallMethod(m, d6, b+104, int32(-2147483647), a2)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto N
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if c == 0 {
		ae = f
		af = 0
		ag = a2
		ah = 2513
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ + 1
aJ:
	bR = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[78])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[79])))
	d8 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d7, a3, d8)
	a = m.M
	if K == 0 {
		goto aK
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		k = K
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bS + 1
	k = K
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G16
	ed = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[76])))
	if bV == ec {
		goto aL
	}
	ee = m.G35
	if bV != ee {
		goto aM
	}
aL:
	ef = Fn8894(m, c, bW)
	a = m.M
	F = ef
aN:
	bX = 2515
	if F == 0 {
		bo = k
		bp = bX
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ei = m.G12
	if eh == ei {
		goto aO
	}
	L = k
	G = 0
	b2 = b + 108
	b3 = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	N = Fn8729(m, L, b2, b3)
	a = m.M
	if G == 0 {
		goto A
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto A
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	if N != 0 {
		goto aQ
	}
	bo = 0
	bp = bX
	goto x
aK:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aR
	}
	d9 = m.G22
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, bT, ea)
	a = m.M
	if eb == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bU = Fn8739(m, a3)
	a = m.M
	if bU == 0 {
		goto H
	}
	k = bU
	goto P
aM:
	eg = m.Env.PyObject_GetItem(m, c, bW)
	a = m.M
	F = eg
	goto aN
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bY {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bY + 1
aS:
	bZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bZ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bZ + 1
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	L = a4
	G = a5
	b2 = b + 104
	b3 = 2
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	h = m.Env.PyObject_VectorcallMethod(m, ek, b+104, int32(-2147483646), int32(0))
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	if h == 0 {
		ce = 0
		ae = c
		af = ce
		ag = ce
		ah = 2515
		goto o
	}
	el = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != el {
		goto aU
	}
	em = m.G5
	if 1073741823 < ad {
		dj = em
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	en = m.G5
	dj = en
	goto I
aU:
	if 1073741823 < ad {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
aV:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	i = m.Env.PyObject_VectorcallMethod(m, ep, b+104, int32(-2147483647), a6)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	if i != 0 {
		goto aE
	}
	ae = c
	af = a6
	ag = h
	ah = 2521
	goto o
W:
	if 1073741823 < a7 {
		goto X
	}
	ck = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	if O == 1073741823 {
		g = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		g = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = l
	goto k
M:
	cj = m.Env.PySequence_List(m, i)
	a = m.M
	if cj != 0 {
		goto aW
	}
	ai = 0
	bi = ai
	bj = ai
	bk = ai
	bl = 2521
	bm = ai
	bn = i
	goto z
aF:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	a7 = ci
	l = i
	goto W
aW:
	et = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = et
	l = cj
	goto W
aG:
	aj = 0
	t = aj
	u = aj
	a8 = aj
	cm = aj
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ev+a8)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aY:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = m.G13
	if co == ew {
		goto aZ
	}
	ex = m.G14
	if co != ex {
		goto a0
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cp != 2 {
		P = cp
		goto Y
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		cs = cq
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr + 1
	ey = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cs = ey
a1:
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ct <= 1073741823 {
		cA = ak
		bc = a9
		cB = ct
		goto Z
	}
	Q = ak
	R = a9
aa:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		e = Q
		n = R
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD == 0 {
		cJ = d
		cK = Q
		cL = R
		goto ab
	}
	e = Q
	n = R
l:
	if t == 0 {
		goto B
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto B
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if u == 0 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cO {
		goto C
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cP
	if cP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	eJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[76])))
	eK = m.G5
	if T != eK {
		goto a2
	}
	eL = m.G5
	if e != eL {
		goto m
	}
b:
	c6 = cm + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c6 < e0 {
		t = e
		u = n
		a8 = a8 + 4
		cm = c6
		goto aX
	}
	an = e
	ao = n
	goto aH
ab:
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	e = cK
	n = cL
	goto l
a0:
	am = 2521
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto a3
	}
	H = d
	I = 0
	J = am
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(bc))) = cB + 1
	Q = cA
	R = bc
	goto aa
a4:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cy + 1
a5:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= cz {
		Q = al
		R = bb
		goto aa
	}
	cA = al
	bc = bb
	cB = cz
	goto Z
Y:
	if P < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ez = m.G1
	eA = m.G9
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ez+124482, b)
	a = m.M
	H = d
	I = 0
	J = 2521
	goto a
aZ:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cu == 2 {
		goto a4
	}
	P = cu
	goto Y
a6:
	ba = 0
	cv = 2521
	if P < ba {
		H = d
		I = ba
		J = cv
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	cw = m.G1
	if P == 1 {
		goto a7
	}
	cx = 27538
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cw + cx
	eD = m.G9
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, cw+52812, b+16)
	a = m.M
	H = d
	I = ba
	J = cv
	goto a
a7:
	cx = 124857
	goto a8
a3:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto ac
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	q = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		da = 0
		goto K
	}
	S = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if S == 0 {
		da = 1
		goto K
	}
	cG = 0
	eH = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eI = Fn8900(m, eH, 2)
	a = m.M
	if !(cG <= eI) {
		as = cG
		at = q
		au = S
		av = u
		aw = am
		ax = t
		W = g
		ay = j
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		e = q
		n = S
		goto l
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		e = q
		n = S
		goto l
	}
	cJ = j
	cK = q
	cL = S
	goto ab
d:
	bi = U
	bj = 0
	bk = n
	bl = V
	bm = e
	bn = g
	goto z
ad:
	if cU != 0 {
		goto b
	}
	bg = 0
	bh = 2524
	cV = m.Env.PySequence_Contains(m, h, e)
	a = m.M
	if cV < bg {
		U = bg
		V = bh
		goto d
	}
	if cV != 1 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+52))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if cY == 0 {
		goto ae
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if cZ == 0 {
		goto ae
	}
	eV = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, e)
	a = m.M
	r = eV
af:
	if r == 0 {
		U = bg
		V = bh
		goto d
	}
	c0 = 0
	c1 = Fn8874(m, r, n)
	a = m.M
	if c0 <= c1 {
		goto a9
	}
	c2 = 0
	as = r
	at = c2
	au = c2
	av = n
	aw = bh
	ax = e
	W = g
	ay = c0
	goto y
m:
	cQ = 2522
	o = m.Env.PyObject_RichCompare(m, e, T, int32(2))
	a = m.M
	if o != 0 {
		goto ba
	}
	U = 0
	V = cQ
	goto d
a2:
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eM = m.G10
	if be == eM {
		goto m
	}
	eN = m.G26
	if be != eN {
		goto bb
	}
	if e == T {
		goto b
	}
	goto m
bb:
	eO = m.G27
	if be != eO {
		goto m
	}
	if e == T {
		goto b
	}
	eP = m.Env.PyUnicode_Equal(m, e, T)
	a = m.M
	cU = base.B2i32(eP != 0)
	goto ad
ba:
	eQ = m.G18
	if o == eQ {
		goto ag
	}
	eR = m.G17
	if o == eR {
		goto ag
	}
	eS = m.G5
	if o != eS {
		goto bc
	}
ag:
	eT = m.G18
	bf = base.B2i32(o == eT)
bd:
	cR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cR {
		goto ah
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cS
	if cS != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	cT = 0
	if bf < cT {
		U = cT
		V = cQ
		goto d
	}
	cU = bf
	goto ad
bc:
	eU = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bf = eU
	goto bd
ae:
	if cX == 0 {
		goto be
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if eW != 0 {
		eX = Fn8740(m, h, e)
		a = m.M
		r = eX
		goto af
	}
be:
	eY = Fn8741(m, h, e)
	a = m.M
	r = eY
	goto af
a9:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto ai
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if c1 == 0 {
		goto b
	}
	c5 = 0
	eZ = m.Env.PyObject_DelItem(m, c, e)
	a = m.M
	if c5 <= eZ {
		goto b
	}
	U = c5
	V = 2525
	goto d
aB:
	df = 124857
	goto aC
}
func Fn9267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, de, b, aU, ah, aV, ax, aW, ay, aX, az, aY, df, dg, aA, aZ int32
	var aB, a0, aC, a1, ai, dh, di, dj, dk, dl, a2, a3, aD, aE, dm, aF int32
	var aG, D, E, dn, do, dp, dq, a4, a5, aj, aH, F, a6, dr, a7, a8 int32
	var J, ds, dt, a9, ba, bb, bc, bd, w, be, K, du, dv, dw, dx, L int32
	var aI, aJ, bf, bg, dy, aK, dz, N, bh, bi, dA, dB, dC, bj, k, dD int32
	var bk, dE, bl, dF, dG, c, bm, bn, bo, bp, bq, dH, aL, dI, O, br int32
	var bs, dJ, dK, dL, bt, l, dM, bu, dN, bv, dO, dP, f, bw, bx, dQ int32
	var by, dR, bz, dS, dT, n, ak, bA, dU, bB, dV, bC, dW, dX, d, bD int32
	var bE, dY, dZ, d0, d1, d2, d3, d4, d5, al, bF, bG, bH, d6, am, an int32
	var ao, bI, bJ, bK, g, d7, bL, d8, bM, d9, ea, bN, eb, ec, ed, ee int32
	var bO, e, bP, bQ, bR, bS, bT, ef, aM, eg, P, bU, bV, eh, ei, ej int32
	var bW, o, ek, bX, el, bY, em, en, h, aN, bZ, b0, b1, eo, b2, ep int32
	var b3, eq, er, x, b4, es, et, aO, aP, b5, b6, b7, b8, G, b9, y int32
	var ca, eu, cb, ev, z, cc, p, cd, ce, cf, cg, ch, ci, cj, ck, aQ int32
	var ew, ex, aR, aS, cl, cm, cn, co, i, q, cp, cq, ey, A, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, Q, cD, cE, R, S, T int32
	var U, H, V, W, X, Y, cF, cG, Z, cH, cI, cJ, cK, cL, r, s int32
	var t, j, u, v, cM, cN, aa, ab, ac, ad, ae, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, B, cW, ap, cX, cY, I, C, cZ, c0, aq, c1, c2, ar int32
	var c3, c4, as, c5, c6, af, at, ez, eA, eB, au, c7, c8, av, c9, da int32
	var aw, db, dc, dd, ag int32
	var eC, eD int64
	_, _, _ = dj, ds, eB
	aT = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	eC = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eD
	if l3 == aT {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto e
	}
	if ah == 0 {
		goto w
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 27538
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, ai+124398, b)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c9 {
		goto j
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = da
	if da != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < db {
		goto k
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	if dc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
k:
	dd = m.G1
	Fn9125(m, dd+108612, 572, dd+2093)
	a = m.M
	ag = 0
g:
	m.G0 = b + 96
	return ag
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27538
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, at+124398, b+32)
	a = m.M
	goto e
ag:
	af = E + 2
	goto d
ah:
	af = E + 3
	goto d
ai:
	af = l2 + aE
	goto d
h:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[84])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	if a6 < 1 {
		goto z
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dr != 12 {
		goto z
	}
	a7 = m.G1
	a8 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[85]))) = a8
	J = *(*int32)(unsafe.Add(a, uint32(a7+1034468+a8<<2)+2680))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	ds = m.Env.PyObject_Init(m, J, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	w = J
aj:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aH
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
ak:
	K = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86])))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[88])))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
	L = Fn9117(m, K+902912, 0, du, w, dv, dw, dx)
	a = m.M
	if L != 0 {
		goto al
	}
	aI = 576
	aJ = w
A:
	bf = m.G1
	Fn9125(m, bf+108612, aI, bf+2093)
	a = m.M
	I = aJ
	C = 0
l:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto B
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		ag = C
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		ag = C
		goto g
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		ag = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ag = C
	goto g
C:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		aG = l2
		goto am
	}
	aD = b + 64 + l2<<2
	aE = 0
an:
	dm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dm == 0 {
		goto ai
	}
	aF = aE + 1
	if a3^aF != 3 {
		aD = aD + 4
		aE = aF
		goto an
	}
	aG = l2 + aF
am:
	if uint32(l2) < 3 {
		goto h
	}
	D = b + 64 + aG<<2
	E = aG
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if dn == 0 {
		af = E
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if do != 0 {
		goto ap
	}
	af = E + 1
	goto d
ad:
	dk = m.G1
	dl = Fn9182(m, l3, aV, b+80, b+64, l2, ah, dk+109564)
	a = m.M
	if dl < 0 {
		goto e
	}
	goto C
w:
	if l2 != 3 {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto h
x:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	df = m.G1
	dg = Fn9182(m, l3, aV, b+80, b+64, l2, ah, df+109564)
	a = m.M
	if dg < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto x
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto y
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dp == 0 {
		goto ag
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if dq == 0 {
		goto ah
	}
	a4 = E + 4
	if a4 != 3 {
		D = D + 16
		E = a4
		goto ao
	}
	goto h
al:
	bg = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[88])))
	aK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[90])))
	dz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aK, dz)
	a = m.M
	if N == 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		k = N
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
	k = N
D:
	dD = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[91])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bl == 0 {
		goto ax
	}
	dF = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, k, bk)
	a = m.M
	c = dF
ay:
	bm = 0
	if c != 0 {
		goto az
	}
	bn = 0
	R = k
	S = bn
	T = bn
	U = bm
i:
	H = R
	V = S
	W = T
	X = 586
	Y = U
o:
	cF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	Z = 0
	if W == Z {
		aa = Z
		ab = V
		ac = Z
		ad = X
		ae = Y
		goto aA
	}
	r = V
	s = Z
	t = Z
	j = W
	u = X
	v = Y
a:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	aa = s
	ab = r
	ac = t
	ad = u
	ae = v
aA:
	if ae == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if aa == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cS {
		goto r
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cT
	if cT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	if ac == 0 {
		B = ad
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		B = ad
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		B = ad
		goto b
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ad
b:
	cW = m.G1
	Fn9125(m, cW+108612, B, cW+2093)
	a = m.M
	ap = 0
aB:
	cX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cX {
		I = w
		C = ap
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cY
	if cY != 0 {
		I = w
		C = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	I = w
	C = ap
	goto l
z:
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	a9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if a9 != 0 {
		w = a9
		goto aj
	}
	ba = 572
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		aI = ba
		aJ = bb
		goto A
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	aI = ba
	aJ = bd
	goto A
aw:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto G
	}
	dA = m.G22
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bi, dB)
	a = m.M
	if dC != 0 {
		goto aC
	}
	B = 586
	goto b
G:
	bj = Fn9128(m, aK)
	a = m.M
	if bj != 0 {
		k = bj
		goto D
	}
	B = 586
	goto b
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ax:
	dG = m.Env.PyObject_GetAttr(m, k, bk)
	a = m.M
	c = dG
	goto ay
H:
	cL = 0
	r = cI
	s = cL
	t = cJ
	j = c
	u = cK
	v = cL
	goto a
I:
	cH = 0
	cI = cH
	cJ = cH
	cK = 588
	goto H
s:
	H = g
	V = 0
	W = c
	X = 588
	Y = f
	goto o
J:
	cI = e
	cJ = 0
	cK = 589
	goto H
az:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bq = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[90])))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aL, dI)
	a = m.M
	if O == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		l = O
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	l = O
L:
	dM = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[92])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bv == 0 {
		goto aE
	}
	dO = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	f = dO
aF:
	if f != 0 {
		goto aG
	}
	H = l
	V = 0
	W = c
	X = 588
	Y = bm
	goto o
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aH
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bs, dK)
	a = m.M
	if dL == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn9128(m, aL)
	a = m.M
	if bt == 0 {
		goto I
	}
	l = bt
	goto L
aE:
	dP = m.Env.PyObject_GetAttr(m, l, bu)
	a = m.M
	f = dP
	goto aF
aG:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[93])))
	dR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bz == 0 {
		goto aI
	}
	dS = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, F, by)
	a = m.M
	n = dS
aJ:
	ak = 0
	bA = 588
	if n != 0 {
		goto aK
	}
	an = 0
	ao = ak
t:
	r = an
	s = 0
	t = ao
	j = c
	u = bA
	v = f
	goto a
aI:
	dT = m.Env.PyObject_GetAttr(m, F, by)
	a = m.M
	n = dT
	goto aJ
c:
	d7 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[94])))
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if bM == 0 {
		goto aL
	}
	d9 = m.G1
	ea = m.Env.Py_EnterRecursiveCall(m, d9+12755)
	a = m.M
	if ea != 0 {
		goto s
	}
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, f, bL, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bN != 0 {
		e = bN
		goto N
	}
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb != 0 {
		goto s
	}
	ec = m.G1
	ed = m.G20
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	m.Env.PyErr_SetString(m, ee, ec+51292)
	a = m.M
	goto s
O:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bK
	goto c
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		g = am
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		g = am
		goto c
	}
	bK = am
	goto O
aK:
	dU = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[95])))
	dV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bC == 0 {
		goto aN
	}
	dW = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, n, bB)
	a = m.M
	d = dW
aO:
	if d != 0 {
		goto aP
	}
	r = 0
	s = n
	t = ak
	j = c
	u = bA
	v = f
	goto a
aN:
	dX = m.Env.PyObject_GetAttr(m, n, bB)
	a = m.M
	d = dX
	goto aO
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	dY = m.G5
	if d == dY {
		dZ = m.G1
		d0 = m.G15
		d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
		m.Env.PyErr_SetString(m, d1, dZ+62359)
		a = m.M
		d2 = m.G5
		an = d2
		ao = ak
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d4 = m.G16
	if d3 != d4 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d5 != 1 {
		goto aR
	}
	g = d
	goto c
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bH
	d6 = m.G16
	am = Fn9118(m, d6, b+84, -2147483647)
	a = m.M
	if am != 0 {
		goto aM
	}
	an = d
	ao = bH
	goto t
aR:
	al = m.Env.PyDict_Copy(m, d)
	a = m.M
	if al == 0 {
		an = d
		ao = ak
		goto t
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		g = al
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG == 0 {
		bK = al
		goto O
	}
	g = al
	goto c
N:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bT = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[88])))
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[90])))
	eg = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aM, eg)
	a = m.M
	if P == 0 {
		goto aS
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		o = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bU + 1
	o = P
S:
	ek = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[96])))
	el = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bY == 0 {
		goto aT
	}
	em = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, o, bX)
	a = m.M
	h = em
aU:
	aN = 589
	if h != 0 {
		goto aV
	}
	bZ = 0
	r = e
	s = o
	t = bZ
	j = c
	u = aN
	v = bZ
	goto a
aL:
	bO = m.Env.PyObject_Call(m, f, bL, g)
	a = m.M
	if bO != 0 {
		e = bO
		goto N
	}
	H = g
	V = 0
	W = c
	X = 588
	Y = f
	goto o
aS:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aW
	}
	eh = m.G22
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bV, ei)
	a = m.M
	if ej == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bW = Fn9128(m, aM)
	a = m.M
	if bW == 0 {
		goto J
	}
	o = bW
	goto S
aT:
	en = m.Env.PyObject_GetAttr(m, o, bX)
	a = m.M
	h = en
	goto aU
aV:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	eo = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[97])))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b3 == 0 {
		goto aX
	}
	eq = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, F, b2)
	a = m.M
	x = eq
aY:
	if x != 0 {
		goto aZ
	}
	b4 = 0
	r = e
	s = b4
	t = h
	j = c
	u = 590
	v = b4
	goto a
aX:
	er = m.Env.PyObject_GetAttr(m, F, b2)
	a = m.M
	x = er
	goto aY
aZ:
	es = *(*int32)(unsafe.Add(a, uint32(h)+4))
	et = m.G12
	if es == et {
		goto a0
	}
	G = h
	b9 = b + 80 | 4
	y = 0
	ca = -2147483647
a1:
	eu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cb = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ev
	z = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[99])))
	if z == 0 {
		r = e
		s = x
		t = G
		j = c
		u = aN
		v = y
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cc {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc + 1
a2:
	p = m.Env.PyObject_Vectorcall(m, G, b9, ca, z)
	a = m.M
	if y == 0 {
		goto u
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	cj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if p != 0 {
		goto a3
	}
	aQ = 0
	r = e
	s = aQ
	t = aQ
	j = c
	u = aN
	v = aQ
	goto a
a0:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b5 + 1
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b6 + 1
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	G = aO
	b9 = b + 80
	y = aP
	ca = 2
	goto a1
a3:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G12
	if ew == ex {
		goto a6
	}
	i = 0
	q = c
	cp = b + 80 | 4
	cq = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ey = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[100])))
	if A == 0 {
		goto a8
	}
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cr + 1
a9:
	cs = m.Env.PyObject_Vectorcall(m, q, cp, cq, A)
	a = m.M
	if i == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if cs != 0 {
		ap = cs
		goto aB
	}
	B = 586
	goto b
a6:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cl + 1
ba:
	cm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cm {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto ac
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	i = aS
	q = aR
	cp = b + 80
	cq = 2
	goto a7
a8:
	Q = 0
	if i == Q {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		R = p
		S = e
		T = q
		U = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	R = p
	S = e
	T = q
	U = Q
	goto i
}
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dn, b, a4, ab, a5, aB, a6, aC, a7, aD, a8, do, dp, aE, a9 int32
	var aF, ba, aG, bb, ac, dq, dr, ds, dt, du, bc, bd, aH, aI, dv, aJ int32
	var aK, B, C, dw, dx, dy, dz, be, h, bf, dA, i, dB, dC, aL, aM int32
	var bg, bh, bi, bj, N, D, bk, bl, n, bm, bn, bo, bp, bq, dD, aN int32
	var dE, O, br, bs, dF, dG, dH, bt, bu, e, bv, dI, dJ, bw, dK, dL int32
	var dM, o, bx, by, dN, bz, dO, bA, dP, dQ, j, bB, bC, dR, bD, dS int32
	var bE, dT, dU, E, bF, bG, dV, dW, aO, aP, bH, bI, bJ, bK, F, P int32
	var bL, bM, dX, dY, ad, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var dZ, aQ, d0, Q, bY, bZ, d1, d2, d3, b0, k, d4, b1, d5, b2, d6 int32
	var d7, c, b3, b4, b5, d8, b6, d9, b7, ea, eb, d, aR, b8, ec, aS int32
	var ed, R, b9, ca, ee, ef, eg, cb, l, eh, cc, ei, cd, ej, ek, f int32
	var ae, ce, cf, el, cg, em, ch, en, eo, r, ep, eq, aT, aU, ci, cj int32
	var ck, cl, s, cm, G, cn, er, t, co, u, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aV, es, et, aW, aX, cx, cy, cz, cA, cB, v, p, cC, eu int32
	var w, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aY, cP, af int32
	var ag, S, ah, ai, aj, cQ, cR, ak, al, am, an, ao, cS, cT, T, U int32
	var V, W, X, cU, cV, cW, H, q, I, J, K, L, cX, cY, Y, aZ int32
	var a0, a1, a2, cZ, c0, ap, aq, ar, as, c1, c2, x, y, z, c3, c4 int32
	var c5, c6, g, c7, at, c8, c9, A, au, da, db, av, dc, dd, aw, de int32
	var df, Z, ax, ev, ew, ex, ay, dg, dh, az, di, dj, aA, dk, dl, dm int32
	var aa int32
	var ey, ez int64
	_, _ = ds, ex
	a3 = 0
	dn = m.G0
	b = dn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == a3 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27538
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ac+124398, b)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dm = m.G1
	Fn9626(m, dm+107665, 2594, dm+2429)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 27538
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ax+124398, b+32)
	a = m.M
	goto d
ae:
	Z = C + 2
	goto b
af:
	Z = C + 3
	goto b
ag:
	Z = l2 + aI
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G12
	if dB == dC {
		goto ai
	}
	N = h
	D = 0
	bk = b + 84
	bl = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	n = Fn9612(m, N, bk, bl)
	a = m.M
	if D == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if n == 0 {
		goto ak
	}
	bq = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[103])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if O == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	e = O
y:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dI = m.G16
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[105])))
	if bv == dI {
		goto am
	}
	dK = m.G35
	if bv != dK {
		goto an
	}
am:
	dL = Fn9758(m, n, bw)
	a = m.M
	o = dL
ao:
	bx = 2596
	by = 0
	if o != 0 {
		goto ap
	}
	bB = 0
aq:
	bC = 0
	af = bC
	ag = bB
	S = e
	ah = bC
	ai = by
	aj = bx
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ai == 0 {
		T = af
		U = ag
		V = ah
		W = aj
		goto k
	}
	ak = af
	al = ag
	am = ah
	an = ai
	ao = aj
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = ak
	U = al
	V = am
	W = ao
k:
	X = 0
	if U == X {
		Y = T
		aZ = V
		a0 = X
		a1 = X
		a2 = W
		goto as
	}
	H = T
	q = U
	I = X
	J = V
	K = X
	L = W
c:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	Y = H
	aZ = J
	a0 = I
	a1 = K
	a2 = L
as:
	if Y == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aZ == 0 {
		x = a0
		y = a1
		z = a2
		goto m
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		x = aq
		y = ar
		z = as
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		x = aq
		y = ar
		z = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	y = ar
	z = as
m:
	if x == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		g = z
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		g = z
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
a:
	c7 = m.G1
	Fn9626(m, c7+107665, g, c7+2429)
	a = m.M
	at = 0
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		A = at
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		A = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		aa = A
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		aa = A
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		aa = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = A
	goto f
C:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aK = l2
		goto av
	}
	aH = b + 64 + l2<<2
	aI = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dv == 0 {
		goto ag
	}
	aJ = aI + 1
	if bd^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto aw
	}
	aK = l2 + aJ
av:
	if uint32(l2) < 3 {
		goto g
	}
	B = b + 64 + aK<<2
	C = aK
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	if dw == 0 {
		Z = C
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dx != 0 {
		goto ay
	}
	Z = C + 1
	goto b
ab:
	dt = m.G1
	du = Fn9730(m, l3, a5, b+80, b+64, l2, ab, dt+109564)
	a = m.M
	if du < 0 {
		goto d
	}
	goto C
u:
	if l2 != 3 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	do = m.G1
	dp = Fn9730(m, l3, a5, b+80, b+64, l2, ab, do+109564)
	a = m.M
	if dp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto C
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	goto v
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto w
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dy == 0 {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dz == 0 {
		goto af
	}
	be = C + 4
	if be != 3 {
		B = B + 16
		C = be
		goto ax
	}
	goto g
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aF:
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	N = aL
	D = aM
	bk = b + 80
	bl = 2
	goto aj
ak:
	bu = m.G1
	Fn9626(m, bu+107665, 2595, bu+2429)
	a = m.M
	A = 0
	goto o
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto E
	}
	dF = m.G22
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bs, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	g = 2596
	goto a
E:
	bt = Fn9629(m, aN)
	a = m.M
	if bt != 0 {
		e = bt
		goto y
	}
	g = 2596
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	dM = m.Env.PyObject_GetItem(m, n, bw)
	a = m.M
	o = dM
	goto ao
F:
	cW = 0
	H = aR
	q = c
	I = cW
	J = cU
	K = cW
	L = cV
	goto c
G:
	cU = d
	cV = 2600
	goto F
aI:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[106])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto aJ
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	E = dT
aK:
	if E != 0 {
		goto aL
	}
	af = j
	ag = o
	S = e
	ah = 0
	ai = by
	aj = bx
	goto z
ap:
	dN = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[107])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bA == 0 {
		goto aM
	}
	dP = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	j = dP
aN:
	if j != 0 {
		goto aI
	}
	bB = o
	goto aq
aM:
	dQ = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	j = dQ
	goto aN
aJ:
	dU = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	E = dU
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G12
	if dV == dW {
		goto aO
	}
	F = 0
	P = e
	bL = b + 80 | 4
	bM = -2147483645
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	ad = Fn9612(m, P, bL, bM)
	a = m.M
	if F == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if ad != 0 {
		goto aQ
	}
	g = 2596
	goto a
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	F = aP
	P = aO
	bL = b + 80
	bM = 4
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	bX = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[103])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[109])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if Q == 0 {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		k = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	k = Q
N:
	d4 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[110])))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b2 == 0 {
		goto aU
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	c = d6
aV:
	if c != 0 {
		goto aW
	}
	b3 = 0
	ap = k
	aq = b3
	ar = b3
	as = 2597
	goto at
aT:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	d1 = m.G22
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d2)
	a = m.M
	if d3 != 0 {
		goto aX
	}
	g = 2597
	goto a
O:
	b0 = Fn9629(m, aQ)
	a = m.M
	if b0 != 0 {
		k = b0
		goto N
	}
	g = 2597
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	d7 = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	c = d7
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[111])))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b7 == 0 {
		goto aY
	}
	ea = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i, b6)
	a = m.M
	d = ea
aZ:
	aR = 0
	if d != 0 {
		goto a0
	}
	cU = 0
	cV = 2598
	goto F
aY:
	eb = m.Env.PyObject_GetAttr(m, i, b6)
	a = m.M
	d = eb
	goto aZ
a0:
	b8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[103])))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[109])))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aS, ed)
	a = m.M
	if R == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		l = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b9 + 1
	l = R
Q:
	eh = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[112])))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if cd == 0 {
		goto a2
	}
	ej = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	f = ej
a3:
	ae = 2600
	if f != 0 {
		goto a4
	}
	H = aR
	q = c
	I = l
	J = d
	K = 0
	L = ae
	goto c
a1:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, ca, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn9629(m, aS)
	a = m.M
	if cb == 0 {
		goto G
	}
	l = cb
	goto Q
a2:
	ek = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	f = ek
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	el = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[113])))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if ch == 0 {
		goto a6
	}
	en = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, i, cg)
	a = m.M
	r = en
a7:
	if r != 0 {
		goto a8
	}
	H = aR
	q = c
	I = 0
	J = d
	K = f
	L = ae
	goto c
a6:
	eo = m.Env.PyObject_GetAttr(m, i, cg)
	a = m.M
	r = eo
	goto a7
a8:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G12
	if ep == eq {
		goto a9
	}
	s = 0
	cm = b + 84
	G = f
	cn = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	er = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[114])))
	if t == 0 {
		H = s
		q = c
		I = r
		J = d
		K = G
		L = ae
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
bb:
	u = m.Env.PyObject_Vectorcall(m, G, cm, cn, t)
	a = m.M
	if s == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if u != 0 {
		goto bc
	}
	aV = 0
	H = aV
	q = c
	I = aV
	J = d
	K = aV
	L = ae
	goto c
a9:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
bd:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	s = aU
	cm = b + 80
	G = aT
	cn = 1
	goto ba
bc:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G12
	if es == et {
		goto bf
	}
	cB = b + 80 | 4
	v = c
	p = 0
	cC = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[115])))
	if w == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cD + 1
bi:
	cE = m.Env.PyObject_Vectorcall(m, v, cB, cC, w)
	a = m.M
	if p == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if cE != 0 {
		at = cE
		goto au
	}
	g = 2597
	goto a
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy + 1
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = b + 80
	v = aW
	p = aX
	cC = 1
	goto bg
bh:
	aY = 0
	cP = 2597
	if p == aY {
		ak = aY
		al = v
		am = d
		an = u
		ao = cP
		goto ar
	}
	af = aY
	ag = v
	S = p
	ah = d
	ai = u
	aj = cP
	goto z
}
func Fn9871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dn, b, a4, ab, a5, aB, a6, aC, a7, aD, a8, do, dp, aE, a9 int32
	var aF, ba, aG, bb, ac, dq, dr, ds, dt, du, bc, bd, aH, aI, dv, aJ int32
	var aK, B, C, dw, dx, dy, dz, be, h, bf, dA, i, dB, dC, aL, aM int32
	var bg, bh, bi, bj, N, D, bk, bl, n, bm, bn, bo, bp, bq, dD, aN int32
	var dE, O, br, bs, dF, dG, dH, bt, bu, e, bv, dI, dJ, bw, dK, dL int32
	var dM, o, bx, by, dN, bz, dO, bA, dP, dQ, j, bB, bC, dR, bD, dS int32
	var bE, dT, dU, E, bF, bG, dV, dW, aO, aP, bH, bI, bJ, bK, F, P int32
	var bL, bM, dX, dY, ad, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var dZ, aQ, d0, Q, bY, bZ, d1, d2, d3, b0, k, d4, b1, d5, b2, d6 int32
	var d7, c, b3, b4, b5, d8, b6, d9, b7, ea, eb, d, aR, b8, ec, aS int32
	var ed, R, b9, ca, ee, ef, eg, cb, l, eh, cc, ei, cd, ej, ek, f int32
	var ae, ce, cf, el, cg, em, ch, en, eo, r, ep, eq, aT, aU, ci, cj int32
	var ck, cl, s, cm, G, cn, er, t, co, u, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aV, es, et, aW, aX, cx, cy, cz, cA, cB, v, p, cC, eu int32
	var w, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aY, cP, af int32
	var ag, S, ah, ai, aj, cQ, cR, ak, al, am, an, ao, cS, cT, T, U int32
	var V, W, X, cU, cV, cW, H, q, I, J, K, L, cX, cY, Y, aZ int32
	var a0, a1, a2, cZ, c0, ap, aq, ar, as, c1, c2, x, y, z, c3, c4 int32
	var c5, c6, g, c7, at, c8, c9, A, au, da, db, av, dc, dd, aw, de int32
	var df, Z, ax, ev, ew, ex, ay, dg, dh, az, di, dj, aA, dk, dl, dm int32
	var aa int32
	var ey, ez int64
	_, _ = ds, ex
	a3 = 0
	dn = m.G0
	b = dn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	ey = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == a3 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 27538
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ac+124398, b)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		goto i
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
i:
	dm = m.G1
	Fn9626(m, dm+107849, 2693, dm+2429)
	a = m.M
	aa = 0
f:
	m.G0 = b + 96
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dh
	if dh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 27538
	ev = m.G15
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, ax+124398, b+32)
	a = m.M
	goto d
ae:
	Z = C + 2
	goto b
af:
	Z = C + 3
	goto b
ag:
	Z = l2 + aI
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bf + 1
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dC = m.G12
	if dB == dC {
		goto ai
	}
	N = h
	D = 0
	bk = b + 84
	bl = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	n = Fn9612(m, N, bk, bl)
	a = m.M
	if D == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if n == 0 {
		goto ak
	}
	bq = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[103])))
	aN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	dE = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aN, dE)
	a = m.M
	if O == 0 {
		goto al
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		e = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	e = O
y:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dI = m.G16
	dJ = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[105])))
	if bv == dI {
		goto am
	}
	dK = m.G35
	if bv != dK {
		goto an
	}
am:
	dL = Fn9758(m, n, bw)
	a = m.M
	o = dL
ao:
	bx = 2695
	by = 0
	if o != 0 {
		goto ap
	}
	bB = 0
aq:
	bC = 0
	af = bC
	ag = bB
	S = e
	ah = bC
	ai = by
	aj = bx
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if ai == 0 {
		T = af
		U = ag
		V = ah
		W = aj
		goto k
	}
	ak = af
	al = ag
	am = ah
	an = ai
	ao = aj
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		T = ak
		U = al
		V = am
		W = ao
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = ak
	U = al
	V = am
	W = ao
k:
	X = 0
	if U == X {
		Y = T
		aZ = V
		a0 = X
		a1 = X
		a2 = W
		goto as
	}
	H = T
	q = U
	I = X
	J = V
	K = X
	L = W
c:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto B
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	Y = H
	aZ = J
	a0 = I
	a1 = K
	a2 = L
as:
	if Y == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
l:
	if aZ == 0 {
		x = a0
		y = a1
		z = a2
		goto m
	}
	ap = aZ
	aq = a0
	ar = a1
	as = a2
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		x = aq
		y = ar
		z = as
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c2
	if c2 != 0 {
		x = aq
		y = ar
		z = as
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	x = aq
	y = ar
	z = as
m:
	if x == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if y == 0 {
		g = z
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		g = z
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
a:
	c7 = m.G1
	Fn9626(m, c7+107849, g, c7+2429)
	a = m.M
	at = 0
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		A = at
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		A = at
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = at
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dc {
		goto q
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dd
	if dd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		aa = A
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		aa = A
		goto f
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		aa = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = A
	goto f
C:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aK = l2
		goto av
	}
	aH = b + 64 + l2<<2
	aI = 0
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dv == 0 {
		goto ag
	}
	aJ = aI + 1
	if bd^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto aw
	}
	aK = l2 + aJ
av:
	if uint32(l2) < 3 {
		goto g
	}
	B = b + 64 + aK<<2
	C = aK
ax:
	dw = *(*int32)(unsafe.Add(a, uint32(B)))
	if dw == 0 {
		Z = C
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if dx != 0 {
		goto ay
	}
	Z = C + 1
	goto b
ab:
	dt = m.G1
	du = Fn9730(m, l3, a5, b+80, b+64, l2, ab, dt+109564)
	a = m.M
	if du < 0 {
		goto d
	}
	goto C
u:
	if l2 != 3 {
		goto ad
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	do = m.G1
	dp = Fn9730(m, l3, a5, b+80, b+64, l2, ab, do+109564)
	a = m.M
	if dp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto C
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	goto v
ac:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto w
ay:
	dy = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if dy == 0 {
		goto ae
	}
	dz = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if dz == 0 {
		goto af
	}
	be = C + 4
	if be != 3 {
		B = B + 16
		C = be
		goto ax
	}
	goto g
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aF:
	bh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bh {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bh + 1
aG:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	N = aL
	D = aM
	bk = b + 80
	bl = 2
	goto aj
ak:
	bu = m.G1
	Fn9626(m, bu+107849, 2694, bu+2429)
	a = m.M
	A = 0
	goto o
al:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto E
	}
	dF = m.G22
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, bs, dG)
	a = m.M
	if dH != 0 {
		goto aH
	}
	g = 2695
	goto a
E:
	bt = Fn9629(m, aN)
	a = m.M
	if bt != 0 {
		e = bt
		goto y
	}
	g = 2695
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
an:
	dM = m.Env.PyObject_GetItem(m, n, bw)
	a = m.M
	o = dM
	goto ao
F:
	cW = 0
	H = aR
	q = c
	I = cW
	J = cU
	K = cW
	L = cV
	goto c
G:
	cU = d
	cV = 2699
	goto F
aI:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[106])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto aJ
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, j, bD)
	a = m.M
	E = dT
aK:
	if E != 0 {
		goto aL
	}
	af = j
	ag = o
	S = e
	ah = 0
	ai = by
	aj = bx
	goto z
ap:
	dN = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[107])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bA == 0 {
		goto aM
	}
	dP = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, i, bz)
	a = m.M
	j = dP
aN:
	if j != 0 {
		goto aI
	}
	bB = o
	goto aq
aM:
	dQ = m.Env.PyObject_GetAttr(m, i, bz)
	a = m.M
	j = dQ
	goto aN
aJ:
	dU = m.Env.PyObject_GetAttr(m, j, bD)
	a = m.M
	E = dU
	goto aK
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G12
	if dV == dW {
		goto aO
	}
	F = 0
	P = e
	bL = b + 80 | 4
	bM = -2147483645
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	ad = Fn9612(m, P, bL, bM)
	a = m.M
	if F == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if ad != 0 {
		goto aQ
	}
	g = 2695
	goto a
aO:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bH {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bH + 1
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	F = aP
	P = aO
	bL = b + 80
	bM = 4
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	bX = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[103])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[109])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if Q == 0 {
		goto aT
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		k = Q
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY + 1
	k = Q
N:
	d4 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[110])))
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if b2 == 0 {
		goto aU
	}
	d6 = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	c = d6
aV:
	if c != 0 {
		goto aW
	}
	b3 = 0
	ap = k
	aq = b3
	ar = b3
	as = 2696
	goto at
aT:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	d1 = m.G22
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bZ, d2)
	a = m.M
	if d3 != 0 {
		goto aX
	}
	g = 2696
	goto a
O:
	b0 = Fn9629(m, aQ)
	a = m.M
	if b0 != 0 {
		k = b0
		goto N
	}
	g = 2696
	goto a
aX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aU:
	d7 = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	c = d7
	goto aV
aW:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	d8 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[117])))
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if b7 == 0 {
		goto aY
	}
	ea = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, i, b6)
	a = m.M
	d = ea
aZ:
	aR = 0
	if d != 0 {
		goto a0
	}
	cU = 0
	cV = 2697
	goto F
aY:
	eb = m.Env.PyObject_GetAttr(m, i, b6)
	a = m.M
	d = eb
	goto aZ
a0:
	b8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[103])))
	aS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[109])))
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aS, ed)
	a = m.M
	if R == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		l = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = b9 + 1
	l = R
Q:
	eh = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[112])))
	ei = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if cd == 0 {
		goto a2
	}
	ej = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	f = ej
a3:
	ae = 2699
	if f != 0 {
		goto a4
	}
	H = aR
	q = c
	I = l
	J = d
	K = 0
	L = ae
	goto c
a1:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, ca, ef)
	a = m.M
	if eg == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn9629(m, aS)
	a = m.M
	if cb == 0 {
		goto G
	}
	l = cb
	goto Q
a2:
	ek = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	f = ek
	goto a3
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	el = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[118])))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if ch == 0 {
		goto a6
	}
	en = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, i, cg)
	a = m.M
	r = en
a7:
	if r != 0 {
		goto a8
	}
	H = aR
	q = c
	I = 0
	J = d
	K = f
	L = ae
	goto c
a6:
	eo = m.Env.PyObject_GetAttr(m, i, cg)
	a = m.M
	r = eo
	goto a7
a8:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G12
	if ep == eq {
		goto a9
	}
	s = 0
	cm = b + 84
	G = f
	cn = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	er = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[114])))
	if t == 0 {
		H = s
		q = c
		I = r
		J = d
		K = G
		L = ae
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < co {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = co + 1
bb:
	u = m.Env.PyObject_Vectorcall(m, G, cm, cn, t)
	a = m.M
	if s == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	if u != 0 {
		goto bc
	}
	aV = 0
	H = aV
	q = c
	I = aV
	J = d
	K = aV
	L = ae
	goto c
a9:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ci {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ci + 1
bd:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cj + 1
be:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	s = aU
	cm = b + 80
	G = aT
	cn = 1
	goto ba
bc:
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = m.G12
	if es == et {
		goto bf
	}
	cB = b + 80 | 4
	v = c
	p = 0
	cC = -2147483648
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	eu = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[115])))
	if w == 0 {
		goto bh
	}
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cD + 1
bi:
	cE = m.Env.PyObject_Vectorcall(m, v, cB, cC, w)
	a = m.M
	if p == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto X
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if cE != 0 {
		at = cE
		goto au
	}
	g = 2696
	goto a
bf:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cx {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cx + 1
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cy + 1
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cB = b + 80
	v = aW
	p = aX
	cC = 1
	goto bg
bh:
	aY = 0
	cP = 2696
	if p == aY {
		ak = aY
		al = v
		am = d
		an = u
		ao = cP
		goto ar
	}
	af = aY
	ag = v
	S = p
	ah = d
	ai = u
	aj = cP
	goto z
}
func Fn10211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cr, b, cs, al, am, aI, ct, cu, u, U, cv, cw, cx, V, aJ int32
	var J, aK, aL, cy, an, cz, K, aM, W, cA, cB, cC, aN, aO, aP, cD int32
	var cE, cF, aQ, ao, aR, aS, v, L, q, c, aT, cG, aU, cH, aV, cI int32
	var cJ, j, aW, cK, cL, aX, aY, X, cM, aZ, e, ap, a0, a1, k, cN int32
	var cO, a2, C, cP, aq, a3, ar, a4, as, a5, cQ, at, Y, au, a6, cR int32
	var cS, cT, a7, a8, a9, ba, o, bb, bc, cU, bd, cV, cW, av, be, cX int32
	var cY, cZ, c0, aw, bf, d, bg, bh, bi, bj, bk, p, bl, c1, bm, c2 int32
	var c3, c4, c5, bn, c6, c7, bo, c8, c9, bp, bq, br, ax, r, bs, bt int32
	var da, db, ay, bu, bv, dc, D, az, aA, aB, bw, E, bx, aC, l, n int32
	var dd, Z, by, bz, bA, F, bB, bC, bD, de, aa, df, N, bE, bF, dg int32
	var dh, di, dj, dk, dl, bG, dm, bH, bI, bJ, bK, bL, bM, w, bN, bO int32
	var bP, bQ, bR, dn, ab, do, O, bS, bT, dp, dq, dr, ds, dt, du, bU int32
	var dv, bV, dw, dx, dy, dz, x, bW, bX, bY, bZ, dA, ac, P, Q, b0 int32
	var b1, b2, b3, b4, b5, G, H, y, b6, b7, dB, b8, dC, b9, dD, dE int32
	var s, dF, aD, dG, aE, ca, cb, ad, R, aF, cc, cd, f, g, h, i int32
	var ae, ce, cf, af, ag, ah, ai, cg, ch, I, t, S, aj, ci, cj, ck int32
	var cl, cm, aG, z, A, cn, co, B, ak, cp, cq, T int32
	var dH int64
	_, _, _, _, _, _ = cx, cC, c4, dl, du, dz
	aH = 0
	cr = m.G0
	b = cr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	cs = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	if l3 == aH {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto b
	}
	if al == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 17485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 124857
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, W+124398, b+32)
	a = m.M
b:
	aS = m.G1
	Fn10027(m, aS+17456, 355, aS+1596)
	a = m.M
	T = 0
g:
	m.G0 = b + 112
	return T
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak == 0 {
		T = B
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cp {
		T = B
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cq
	if cq != 0 {
		T = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	T = B
	goto g
d:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		B = A
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		B = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = A
	goto h
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ci {
		goto k
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cj
	if cj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	cm = m.G1
	Fn10027(m, cm+17456, S, cm+1596)
	a = m.M
	aG = 0
	if I == aG {
		B = aG
		goto h
	}
	z = I
	A = aG
	goto d
A:
	L = 0
	q = 356
	c = m.Env.PyList_New(m, L)
	a = m.M
	if c != 0 {
		goto V
	}
	aT = 0
	f = aT
	g = L
	h = aT
	i = q
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ae == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	if f == 0 {
		I = g
		t = h
		S = i
		goto e
	}
	af = f
	ag = g
	ah = h
	ai = i
W:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		I = ag
		t = ah
		S = ai
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		I = ag
		t = ah
		S = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	I = ag
	t = ah
	S = ai
	goto e
X:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto B
	}
	cD = m.G22
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aP, cE)
	a = m.M
	if cF != 0 {
		goto Y
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	aR = aQ
Z:
	I = 0
	t = aR
	S = 356
	goto e
aa:
	if u == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
n:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	aL = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[120])))
	an = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[121])))
	cz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cy, an, cz)
	a = m.M
	if K == aK {
		goto X
	}
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aM + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	v = K
	goto A
y:
	if l2 != 1 {
		goto U
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	J = V
	goto n
z:
	ct = m.G1
	cu = Fn10147(m, l3, l1+l2<<2, b+88, b+96, l2, al, ct+17485)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cu < 0 {
		goto aa
	}
	if l2 != 0 {
		J = u
		goto n
	}
	if u != 0 {
		J = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U + 17485
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U + 124857
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, U+124398, b+64)
	a = m.M
	goto b
T:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	goto z
B:
	ao = Fn10030(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if ao != 0 {
		v = ao
		goto A
	}
	aR = 0
	goto Z
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
V:
	cG = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[122])))
	cH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aV == 0 {
		goto ae
	}
	cI = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, J, aU)
	a = m.M
	j = cI
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j != 0 {
		goto ag
	}
	f = c
	g = L
	h = 0
	i = q
	goto a
ae:
	cJ = m.Env.PyObject_GetAttr(m, J, aU)
	a = m.M
	j = cJ
	goto af
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = m.G14
	if aW == cK {
		goto ah
	}
	cL = m.G13
	if aW != cL {
		goto ai
	}
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
aj:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	e = j
	ap = aY
ak:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	k = 0
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ap != 0 {
		goto am
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G14
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cN != cO {
		goto an
	}
	if a2 <= C {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(cP+C<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a3 < 1073741824 {
		as = aq
		a5 = a3
		goto D
	}
	at = C
	Y = aq
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 1
	y = Y
ao:
	if k == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	dB = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[123])))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if b9 == 0 {
		goto ap
	}
	dD = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, y, b8)
	a = m.M
	s = dD
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if s == 0 {
		R = y
		goto F
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF <= aD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dG+aD<<2))) = s
	ad = 0
p:
	if ad == 0 {
		k = y
		goto al
	}
	R = y
F:
	aF = 0
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		f = c
		g = aF
		h = e
		i = q
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		f = c
		g = aF
		h = e
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	f = c
	g = aF
	h = e
	i = q
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	X = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if X == 0 {
		f = c
		g = L
		h = 0
		i = q
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)+112))
	if aZ == 0 {
		f = c
		g = L
		h = X
		i = q
		goto a
	}
	e = X
	ap = aZ
	goto ak
c:
	f = G
	g = 0
	h = H
	i = q
	goto a
as:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if bd == 0 {
		goto at
	}
	cV = m.G1
	cW = m.Env.Py_EnterRecursiveCall(m, cV+12755)
	a = m.M
	if cW == 0 {
		goto au
	}
	G = 0
	H = o
	goto c
av:
	if k != 0 {
		R = k
		goto F
	}
	G = c
	H = e
	goto c
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if k == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	o = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if o != 0 {
		goto as
	}
	G = c
	H = 0
	goto c
am:
	au = m.T0[ap].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if au != 0 {
		y = au
		goto ao
	}
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto i
	}
	cR = m.G25
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = Fn10051(m, a6, cS)
	a = m.M
	if cT == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(as))) = a5 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	at = cQ
	Y = as
	goto E
an:
	if a2 <= C {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+16+C<<2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a4 {
		at = C
		Y = ar
		goto E
	}
	as = ar
	a5 = a4
	goto D
I:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto aw
	}
	f = bi
	g = d
	h = 0
	i = 357
	goto a
at:
	aw = 0
	bf = m.Env.PyObject_Call(m, v, o, aw)
	a = m.M
	if bf == aw {
		G = aw
		H = o
		goto c
	}
	d = bf
	goto I
au:
	av = 0
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, v, o, av)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be != 0 {
		d = be
		goto I
	}
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX != 0 {
		G = av
		H = o
		goto c
	}
	cY = m.G1
	cZ = m.G20
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	m.Env.PyErr_SetString(m, c0, cY+51292)
	a = m.M
	G = av
	H = o
	goto c
aw:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	c1 = m.G5
	if d == c1 {
		bm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bm + 20011
		c2 = m.G4
		c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
		c4 = m.Env.PyErr_Format(m, c3, bm+124562, b)
		a = m.M
		c5 = m.G5
		f = p
		g = c5
		h = bl
		i = 359
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c6 = m.G16
	c7 = m.G1
	if bn == c6 {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[124])))
	c8 = m.G35
	if bn != c8 {
		goto ay
	}
ax:
	c9 = m.Env.PyDict_Size(m, d)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		br = 1
		goto az
	}
	bq = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + bq
	br = bq
az:
	bw = br
	E = d
	bx = c9
aA:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	l = aC
	n = aC
L:
	dd = Fn10179(m, E, bx, b+100, b+108, b+104, bw)
	a = m.M
	switch dd + 1 {
	case 0:
		P = l
		Q = n
		b0 = 359
		goto aB
	case 1:
		goto aC
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	if bz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	bD = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[120])))
	aa = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[125])))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, de, aa, df)
	a = m.M
	if N == 0 {
		goto aD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		w = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bE + 1
	w = N
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	bN = 360
	bO = m.Env.PyObject_HasAttrWithError(m, F, w)
	a = m.M
	if bO == -1 {
		ac = bN
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bO != 0 {
		goto aE
	}
	bR = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[120])))
	ab = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[126])))
	do = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ab, do)
	a = m.M
	if O == 0 {
		goto aF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		x = O
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	x = O
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	bW = m.Env.PyObject_HasAttrWithError(m, F, x)
	a = m.M
	if bW == -1 {
		ac = bN
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	if bW == bZ {
		l = Z
		n = F
		goto L
	}
aE:
	dA = m.Env.PyDict_SetItem(m, p, Z, F)
	a = m.M
	if dA == 0 {
		l = Z
		n = F
		goto L
	}
	ac = 358
t:
	P = Z
	Q = F
	b0 = ac
aB:
	if P == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	if Q == 0 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	f = p
	g = d
	h = E
	i = b0
	goto a
Q:
	af = p
	ag = d
	ah = b5
	ai = 359
	goto W
ay:
	if bo == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	ax = 0
	r = m.Env.PyObject_VectorcallMethod(m, bo, b+88, int32(-2147483647), ax)
	a = m.M
	if r != 0 {
		goto aH
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	b5 = bs
	goto Q
w:
	bw = aA
	E = aB
	bx = 0
	goto aA
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	az = 0
	if D == az {
		b5 = az
		goto Q
	}
	aA = az
	aB = D
	goto w
aG:
	dc = m.Env.PyObject_GetIter(m, d)
	a = m.M
	D = dc
	goto j
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	da = m.G13
	if bt == da {
		aA = ax
		aB = r
		goto w
	}
	db = m.G14
	if bt == db {
		aA = ax
		aB = r
		goto w
	}
	ay = m.Env.PyObject_GetIter(m, r)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		D = ay
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		D = ay
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = ay
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ac = 360
	goto t
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	dw = m.G1
	dx = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, dw+71259, b+16)
	a = m.M
	goto f
aC:
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if l == 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if n == 0 {
		z = d
		A = p
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		z = d
		A = p
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		z = d
		A = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = d
	A = p
	goto d
aD:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aI
	}
	dg = m.G22
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bF, dh)
	a = m.M
	if di == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[127])))
	dl = m.Env.PyObject_GetOptionalAttr(m, dk, aa, b+88)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bG != 0 {
		w = bG
		goto M
	}
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		bV = aa
		goto R
	}
	goto f
aF:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aJ
	}
	dp = m.G22
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bT, dq)
	a = m.M
	if dr == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[127])))
	du = m.Env.PyObject_GetOptionalAttr(m, dt, ab, b+88)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		x = bU
		goto O
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		goto f
	}
	bV = ab
	goto R
ap:
	dE = m.Env.PyObject_GetAttr(m, y, b8)
	a = m.M
	s = dE
	goto aq
ar:
	aE = m.Env.PyList_Append(m, c, s)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		ad = aE
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		ad = aE
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ad = aE
	goto p
}
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ds, b, aU, dt, aB, aC, aV, du, dv, aW, dw, aX, dx, aY, aD, dy int32
	var ao, dz, dA, dB, ap, aZ, a0, aE, a1, dC, a2, dD, a3, t, a4, c int32
	var dE, aF, dF, T, a5, aq, dG, dH, dI, ar, a6, a7, a8, a9, dJ, dK int32
	var dL, ba, h, dM, bb, dN, bc, dO, dP, k, E, dQ, bd, dR, be, dS int32
	var dT, j, bf, bg, dU, bh, dV, bi, dW, dX, l, dY, bj, dZ, bk, d0 int32
	var d1, p, bl, bm, d2, bn, d3, bo, d4, d5, n, d6, bp, d7, bq, d8 int32
	var d9, F, br, bs, ea, eb, aG, aH, bt, bu, bv, bw, bx, U, G, by int32
	var f, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, ec, ed, bK, bL int32
	var as, bM, ee, aI, at, bN, ef, bO, aJ, bP, bQ, V, eg, eh, ei, ej int32
	var aK, bR, bS, bT, ek, el, em, au, bU, av, bV, aL, bW, bX, bY, bZ int32
	var aM, W, X, Y, b0, b1, i, b2, b3, en, eo, aw, u, b4, ep, H int32
	var eq, Z, b5, er, es, b6, b7, b8, b9, ca, cb, d, g, e, et, eu int32
	var cc, ev, cd, ew, ex, o, ey, ce, ez, cf, eA, eB, I, cg, ch, ci int32
	var cj, eC, aa, ck, cl, cm, cn, co, eD, eE, aN, cp, cq, ab, cr, cs int32
	var ct, eF, eG, eH, cu, cv, cw, cx, cy, eI, eJ, aO, cz, cA, ac, cB int32
	var cC, cD, ad, cE, cF, cG, v, J, cH, ax, aP, aQ, cI, cJ, eK, eL int32
	var eM, eN, eO, cK, aR, aS, cL, ae, af, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, K, w, q, L, r, cW, cX, cY, cZ, c0 int32
	var c1, c2, x, c3, c4, c5, c6, ay, c7, c8, c9, N, O, P, Q, R int32
	var da, db, dc, dd, de, df, dg, y, S, z, A, dh, aT, aj, ak, al int32
	var am, di, dj, B, C, D, dk, dl, dm, dn, s, az, do, dp, aA, dq int32
	var dr, an int32
	var eP int64
	_, _, _, _, _ = dB, dI, ej, em, eO
	ds = m.G0
	b = ds - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aU = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dt
	eP = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eP
	if l3 == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto j
	}
	if aB == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 64754
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 124857
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, aq+124398, b+48)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	a8 = m.G1
	Fn10248(m, a8+64730, 164, a8+2765)
	a = m.M
	an = 0
g:
	m.G0 = b + 128
	return an
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		an = s
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		an = s
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		an = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	an = s
	goto g
h:
	if C == 0 {
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if D == 0 {
		s = B
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		s = B
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	s = B
	goto d
n:
	di = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < di {
		B = ak
		C = al
		D = am
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dj
	if dj != 0 {
		B = ak
		C = al
		D = am
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	B = ak
	C = al
	D = am
	goto h
a:
	dh = m.G1
	Fn10248(m, dh+64730, S, dh+2765)
	a = m.M
	aT = 0
	if y == aT {
		B = aT
		C = z
		D = A
		goto h
	}
	aj = y
	ak = aT
	al = z
	am = A
	goto n
A:
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	y = dd
	S = de
	z = df
	A = dg
	goto a
o:
	if N == 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < da {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = db
	if db != 0 {
		y = O
		S = P
		z = Q
		A = R
		goto a
	}
	dc = N
	dd = O
	de = P
	df = Q
	dg = R
	goto A
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto C
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	N = c3
	O = c4
	P = c6
	Q = c5
	R = c7
	goto o
e:
	cW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if q == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if r == 0 {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto q
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	c2 = 176
	x = 0
	if L == x {
		N = K
		O = x
		P = c2
		Q = x
		R = x
		goto o
	}
	c3 = K
	c4 = x
	c5 = x
	c6 = c2
	ay = L
	c7 = x
	goto B
E:
	cV = 0
	K = cS
	w = cT
	q = cV
	L = cV
	r = cU
	goto e
F:
	cS = cQ
	cT = cR
	cU = 0
	goto E
G:
	K = E
	w = h
	q = cO
	L = 0
	r = cP
	goto e
r:
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cM {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
	if cN != 0 {
		y = af
		S = ag
		z = ah
		A = ai
		goto a
	}
	dc = ae
	dd = af
	de = ag
	df = ah
	dg = ai
	goto A
s:
	cL = 0
	ae = f
	af = aR
	ag = aS
	ah = cL
	ai = cL
	goto r
t:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	eK = Fn10258(m)
	a = m.M
	if eK != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	eL = m.G1
	eM = m.G9
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, eL+52812, b+32)
	a = m.M
ad:
	if u != 0 {
		cQ = ax
		cR = u
		goto F
	}
	cK = 0
	N = ax
	O = cK
	P = 176
	Q = 0
	R = cK
	goto o
b:
	cH = m.G1
	Fn10248(m, cH+64730, J, cH+2765)
	a = m.M
	aj = d
	ak = 0
	al = g
	am = e
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	aj = d
	ak = v
	al = g
	am = e
	goto n
I:
	if cw == 0 {
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cx + 1
af:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, eJ, b+112, int32(-2147483647), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto J
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aO != 0 {
		goto ag
	}
	J = 183
	goto b
u:
	cv = m.G1
	Fn10248(m, cv+64730, 176, cv+2765)
	a = m.M
	s = 0
	goto d
v:
	dM = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[132])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bc == 0 {
		goto ah
	}
	dO = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	k = dO
ai:
	E = 0
	if k == E {
		cQ = E
		cR = h
		goto F
	}
	dQ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[133])))
	dR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if be == 0 {
		goto aj
	}
	dS = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	j = dS
ak:
	if j != 0 {
		goto al
	}
	cO = k
	cP = 0
	goto G
am:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto an
	}
	dJ = m.G22
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, a9, dK)
	a = m.M
	if dL == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	ba = Fn10251(m, aF)
	a = m.M
	if ba == 0 {
		goto u
	}
	h = ba
	goto v
w:
	a4 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[130])))
	aF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[131])))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aF, dF)
	a = m.M
	if T == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		h = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a5 + 1
	h = T
	goto v
y:
	if l2 != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	dC = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < a2 {
		goto ap
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = a2 + 1
ap:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	t = a3
	goto w
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		goto f
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0
	if a0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
z:
	du = m.G1
	dv = Fn10381(m, l3, l1+l2<<2, b+112, b+104, l2, aB, du+64754)
	a = m.M
	if dv < 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aW != 0 {
		aD = aW
		goto aq
	}
	dw = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < aX {
		goto ar
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = aX + 1
ar:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	aD = aY
aq:
	if l2 != 0 {
		t = aD
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy != 0 {
		t = aD
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao + 64754
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao + 124857
	dz = m.G15
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ao+124398, b+80)
	a = m.M
	goto j
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	goto z
ah:
	dP = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	k = dP
	goto ai
aj:
	dT = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	j = dT
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[132])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bi == 0 {
		goto at
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, c, bh)
	a = m.M
	l = dW
au:
	if l == 0 {
		cS = E
		cT = h
		cU = j
		goto E
	}
	dY = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[135])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bk == 0 {
		goto av
	}
	d0 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l, bj)
	a = m.M
	p = d0
aw:
	if p == 0 {
		cO = l
		cP = j
		goto G
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	d2 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[132])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bo == 0 {
		goto ax
	}
	d4 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	n = d4
ay:
	if n != 0 {
		goto az
	}
	K = E
	w = h
	q = 0
	L = p
	r = j
	goto e
at:
	dX = m.Env.PyObject_GetAttr(m, c, bh)
	a = m.M
	l = dX
	goto au
av:
	d1 = m.Env.PyObject_GetAttr(m, l, bj)
	a = m.M
	p = d1
	goto aw
ax:
	d5 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	n = d5
	goto ay
az:
	d6 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[136])))
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bq == 0 {
		goto aA
	}
	d8 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, n, bp)
	a = m.M
	F = d8
aB:
	if F == 0 {
		K = E
		w = h
		q = n
		L = p
		r = j
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ea = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = m.G12
	if ea == eb {
		goto aC
	}
	bx = b + 112 | 4
	U = h
	G = 0
	by = -2147483645
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	f = Fn10241(m, U, bx, by)
	a = m.M
	if G == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	if f == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = m.G13
	if bJ == ec {
		goto aE
	}
	ed = m.G14
	if bJ != ed {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bK != 3 {
		V = bK
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		aI = bL
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
	ee = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = ee
aG:
	at = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		bO = aI
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bO = ef
aH:
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bP <= 1073741823 {
		bX = as
		bY = bP
		bZ = at
		aM = aJ
		goto S
	}
	W = as
	X = at
	Y = aJ
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		d = W
		g = X
		e = Y
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 == 0 {
		b8 = f
		b9 = W
		ca = X
		cb = Y
		goto U
	}
	d = W
	g = X
	e = Y
i:
	et = m.G5
	if t != et {
		goto aI
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[132])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto aJ
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	o = ew
aK:
	if o != 0 {
		goto aL
	}
	J = 178
	goto b
aA:
	d9 = m.Env.PyObject_GetAttr(m, n, bp)
	a = m.M
	F = d9
	goto aB
aC:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bt + 1
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	bx = b + 112
	U = aG
	G = aH
	by = 4
	goto aD
U:
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	d = b9
	g = ca
	e = cb
	goto i
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eo)+112))
	u = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if u != 0 {
		goto aP
	}
	b4 = 0
	ax = b4
	aP = en + 27538
	aQ = b4
	goto t
X:
	aR = 0
	aS = 176
	goto s
aF:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto aO
	}
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(aM))) = bY + 1
	W = bX
	X = bZ
	Y = aM
	goto T
aQ:
	au = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bU + 1
aR:
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bV + 1
aS:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741824 <= bW {
		W = au
		X = av
		Y = aL
		goto T
	}
	bX = au
	bY = bW
	bZ = av
	aM = aL
	goto S
R:
	if V < 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	eg = m.G1
	eh = m.G9
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+124482, b)
	a = m.M
	goto X
aE:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bQ == 3 {
		goto aQ
	}
	V = bQ
	goto R
aT:
	aK = 0
	bR = 176
	if V < aK {
		aR = aK
		aS = bR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bS = m.G1
	if V == 1 {
		goto aU
	}
	bT = 27538
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G9
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+52812, b+16)
	a = m.M
	aR = aK
	aS = bR
	goto s
aU:
	bT = 124857
	goto aV
aP:
	ep = m.G1
	H = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if H == 0 {
		ax = 0
		aP = ep + 124857
		aQ = 1
		goto t
	}
	eq = m.G1
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Z == 0 {
		ax = H
		aP = eq + 27538
		aQ = 2
		goto t
	}
	b5 = 0
	er = m.T0[aw].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	es = Fn10405(m, er, 3)
	a = m.M
	if !(b5 <= es) {
		K = H
		w = u
		q = b5
		L = Z
		r = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		d = u
		g = H
		e = Z
		goto i
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 != 0 {
		d = u
		g = H
		e = Z
		goto i
	}
	b8 = i
	b9 = u
	ca = H
	cb = Z
	goto U
aI:
	eF = m.G18
	if t == eF {
		goto aW
	}
	eG = m.G17
	if t != eG {
		goto aX
	}
aW:
	eH = m.G18
	cw = base.B2i32(t == eH)
	goto I
aJ:
	ex = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	o = ex
	goto aK
aL:
	ey = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[137])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if cf == 0 {
		goto aY
	}
	eA = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, o, ce)
	a = m.M
	I = eA
aZ:
	if I != 0 {
		goto a0
	}
	ae = o
	af = d
	ag = 178
	ah = g
	ai = e
	goto r
aY:
	eB = m.Env.PyObject_GetAttr(m, o, ce)
	a = m.M
	I = eB
	goto aZ
a0:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ci {
		goto Z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	eC = m.G5
	if I != eC {
		goto a1
	}
	aa = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aa != 0 {
		goto a2
	}
	J = 179
	goto b
a1:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
a3:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, eE, b+112, int32(-2147483647), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aa
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aN != 0 {
		goto a4
	}
	J = 181
	goto b
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = d
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = e
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cm {
		v = aa
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cm + 1
	v = aa
	goto c
a4:
	ab = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ab == 0 {
		c3 = 0
		c4 = d
		c5 = g
		c6 = 181
		ay = aN
		c7 = e
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = d
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = e
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = aN
	v = ab
	goto c
aX:
	cu = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= cu {
		cw = cu
		goto I
	}
	J = 182
	goto b
ae:
	ad = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ad != 0 {
		goto ba
	}
	J = 186
	goto b
ag:
	ac = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ac == 0 {
		ae = aO
		af = d
		ag = 183
		ah = g
		ai = e
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cB + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cC + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = e
	cD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cD + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = aO
	v = ac
	goto c
ba:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = d
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cF + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cG {
		v = ad
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cG + 1
	v = ad
	goto c
}
